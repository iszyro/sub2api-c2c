package gateway

import (
	context "context"
	errors "errors"
	fmt "fmt"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	coderws "github.com/coder/websocket"
	gin "github.com/gin-gonic/gin"
	uuid "github.com/google/uuid"
	strings "strings"
	sync "sync"
	atomic "sync/atomic"
	time "time"
)

var ErrOpenAIWSSessionPreempted = errors.New("openai ws session preempted by newer request")

const (
	openAIWSSessionPreemptOwnerTTL      = 2 * time.Hour
	openAIWSSessionPreemptWatchInterval = 2 * time.Second
	openAIWSSessionPreemptCachePrefix   = "wspreempt:"
	// openAIWSSessionPreemptCloseGrace 是被抢占连接从收到关闭帧到被取消的最长等待：
	// 关闭帧在 Close 一开始就写出，其余时间只是等对端回应，到点直接取消。
	OpenAIWSSessionPreemptCloseGrace    = time.Second
	OpenAIWSSessionPreemptedCloseReason = "session preempted by a newer connection"
)

// openAIWSPreemptClientCloser 是被抢占时用来给旧客户端发关闭帧的连接，*coderws.Conn 满足该接口。
type OpenAIWSPreemptClientCloser interface {
	Close(code coderws.StatusCode, reason string) error
}

// openAIWSSessionPreemptState 随抢占上下文传递：preempted 在关闭帧发出前就置位，
// 让旧连接在被取消之前遇到的读写错误也能归类为“被抢占”。
type OpenAIWSSessionPreemptState struct {
	preempted atomic.Bool
}

// OpenAIWSSessionPreemptionCache is an optional GatewayCache capability. The
// production Redis cache implements all operations atomically; cache stubs do
// not need to implement it for ordinary gateway tests.
type OpenAIWSSessionPreemptionCache interface {
	ClaimOpenAIResponsesSessionWindow(ctx context.Context, groupID int64, sessionHash string, owner []byte, ttl time.Duration) ([]byte, error)
	CompareAndRefreshOpenAIResponsesSessionWindow(ctx context.Context, groupID int64, sessionHash string, expected []byte, ttl time.Duration) (bool, error)
	CompareAndDeleteOpenAIResponsesSessionWindow(ctx context.Context, groupID int64, sessionHash string, expected []byte) (bool, error)
}

func NewOpenAIWSSessionPreemptedError() error {
	return ErrOpenAIWSSessionPreempted
}

type OpenAIWSSessionPreemptKey struct {
	InternalGroupID     int64  `json:"-" yaml:"-" xml:"-"`
	ApiKeyID            int64  `json:"-" yaml:"-" xml:"-"`
	InternalSessionHash string `json:"-" yaml:"-" xml:"-"`
}

type OpenAIWSSessionPreemptContextKey struct{}

// BeginOpenAIWSIngressSessionPreemption keeps a persistent inbound WS session
// registered across upstream retry attempts. Nested forwarding calls reuse the
// registration so returning from one attempt cannot create a preemption gap.
func (s *OpenAIGatewayService) BeginOpenAIWSIngressSessionPreemption(
	ctx context.Context,
	c *gin.Context,
	account *svc_contracts.Account,
	firstClientMessage []byte,
) (context.Context, func(), bool) {
	return s.BeginOpenAIWSIngressSessionPreemptionWithClient(ctx, c, account, firstClientMessage, nil)
}

// BeginOpenAIWSIngressSessionPreemptionWithClient 与 BeginOpenAIWSIngressSessionPreemption 相同，
// 另外登记客户端连接：本连接被更新的连接取代时，先给它发带原因的关闭帧，再取消上下文，
// 客户端因此能立即重试，而不是在裸断开后静默等到空闲超时。
func (s *OpenAIGatewayService) BeginOpenAIWSIngressSessionPreemptionWithClient(
	ctx context.Context,
	c *gin.Context,
	account *svc_contracts.Account,
	firstClientMessage []byte,
	clientConn OpenAIWSPreemptClientCloser,
) (context.Context, func(), bool) {
	if ctx == nil {
		ctx = context.Background()
	}
	if state, _ := ctx.Value(OpenAIWSSessionPreemptContextKey{}).(*OpenAIWSSessionPreemptState); state != nil {
		return ctx, func() {}, true
	}
	var notifyPreempted func()
	if clientConn != nil {
		notifyPreempted = func() {
			_ = clientConn.Close(coderws.StatusTryAgainLater, OpenAIWSSessionPreemptedCloseReason)
		}
	}
	if s != nil && s.Cfg != nil && s.Cfg.Gateway.OpenAIWS.ModeRouterV2Enabled && account != nil {
		switch account.ResolveOpenAIResponsesWebSocketV2Mode(s.Cfg.Gateway.OpenAIWS.IngressModeDefault) {
		case OpenAIWSIngressModePassthrough, OpenAIWSIngressModeHTTPBridge:
			// These modes own their upstream transport and replay state per
			// inbound connection. Sharing a sticky/cache identity does not mean
			// a new connection should cancel an independent in-flight request.
			return ctx, func() {}, false
		}
	}

	preemptScope := ""
	preemptThreadID := ""
	preemptGroupID := getOpenAIGroupIDFromContext(c)
	preemptAPIKeyID := GetAPIKeyIDFromContext(c)
	if account != nil && account.Platform == svc_contracts.PlatformOpenAI && account.Type == svc_contracts.AccountTypeOAuth {
		// Codex multi-agent sessions share one session-id across the parent thread
		// and every sub-agent. Key preemption by the declared execution identity
		// (thread first, explicit session otherwise) so siblings never cancel each
		// other while a reconnect of the same thread still replaces it. Requests
		// without any declared identity are not registered at all.
		preemptScope, preemptThreadID = ResolveOpenAIWSExecutionScope(c, firstClientMessage, preemptAPIKeyID)
	}
	preemptCtx, cleanup, armed, preemptedPrevious := s.BeginOpenAIWSSessionPreemptContext(
		ctx,
		account,
		preemptGroupID,
		preemptAPIKeyID,
		preemptScope,
		false,
		notifyPreempted,
	)
	if !armed {
		return ctx, func() {}, false
	}
	if preemptedPrevious {
		if stateStore := s.GetOpenAIWSStateStore(); stateStore != nil {
			stateStore.DeleteSessionTurnState(preemptGroupID, preemptScope)
			stateStore.DeleteSessionConn(preemptGroupID, preemptScope)
		}
		lane := ResolveOpenAIWSExecutionLane(c, firstClientMessage)
		if lane == "" {
			lane = "main"
		}
		logOpenAIWSModeInfo(
			"ingress_ws_session_preempted account_id=%d group_id=%d api_key_id=%d scope=%s thread_id=%s lane=%s",
			account.ID,
			preemptGroupID,
			preemptAPIKeyID,
			truncateOpenAIWSLogValue(preemptScope, 12),
			truncateOpenAIWSLogValue(preemptThreadID, openAIWSIDValueMaxLen),
			truncateOpenAIWSLogValue(lane, openAIWSIDValueMaxLen),
		)
	}
	return preemptCtx, cleanup, true
}

func NewOpenAIWSSessionPreemptKey(groupID, apiKeyID int64, sessionHash string) (OpenAIWSSessionPreemptKey, bool) {
	sessionHash = strings.TrimSpace(sessionHash)
	if groupID <= 0 || apiKeyID <= 0 || sessionHash == "" {
		return OpenAIWSSessionPreemptKey{}, false
	}
	return OpenAIWSSessionPreemptKey{InternalGroupID: groupID, ApiKeyID: apiKeyID, InternalSessionHash: sessionHash}, true
}

func OpenAIWSSessionPreemptCacheHash(apiKeyID int64, sessionHash string) string {
	return fmt.Sprintf("%s%d:%s", openAIWSSessionPreemptCachePrefix, apiKeyID, strings.TrimSpace(sessionHash))
}

type OpenAIWSSessionPreemptEntry struct {
	generation uint64
	cancel     func()
}

type OpenAIWSSessionPreemptRegistry struct {
	mu     sync.Mutex
	next   uint64
	active map[OpenAIWSSessionPreemptKey]OpenAIWSSessionPreemptEntry
}

func (r *OpenAIWSSessionPreemptRegistry) Begin(key OpenAIWSSessionPreemptKey, cancel func()) (cleanup func(), preemptedPrevious bool) {
	if r == nil || strings.TrimSpace(key.InternalSessionHash) == "" {
		return func() {}, false
	}
	r.mu.Lock()
	if r.active == nil {
		r.active = make(map[OpenAIWSSessionPreemptKey]OpenAIWSSessionPreemptEntry)
	}
	r.next++
	generation := r.next
	previous, hadPrevious := r.active[key]
	r.active[key] = OpenAIWSSessionPreemptEntry{generation: generation, cancel: cancel}
	r.mu.Unlock()
	if hadPrevious && previous.cancel != nil {
		previous.cancel()
	}
	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		current, ok := r.active[key]
		if ok && current.generation == generation {
			delete(r.active, key)
		}
	}, hadPrevious
}

func (s *OpenAIGatewayService) BeginOpenAIWSSessionPreemptContext(
	ctx context.Context,
	account *svc_contracts.Account,
	groupID, apiKeyID int64,
	sessionHash string,
	httpIngressWSOneShot bool,
	notifyPreempted func(),
) (context.Context, func(), bool, bool) {
	if ctx == nil {
		ctx = context.Background()
	}
	if s == nil || account == nil || account.Platform != svc_contracts.PlatformOpenAI || account.Type != svc_contracts.AccountTypeOAuth || httpIngressWSOneShot {
		return ctx, func() {}, false, false
	}
	key, ok := NewOpenAIWSSessionPreemptKey(groupID, apiKeyID, sessionHash)
	if !ok {
		return ctx, func() {}, false, false
	}

	state := &OpenAIWSSessionPreemptState{}
	preemptCtx, cancel := context.WithCancelCause(context.WithValue(ctx, OpenAIWSSessionPreemptContextKey{}, state))
	ownerToken := uuid.NewString()
	var preemptOnce sync.Once
	preempt := func() {
		preemptOnce.Do(func() {
			state.preempted.Store(true)
			if stateStore := s.GetOpenAIWSStateStore(); stateStore != nil {
				stateStore.DeleteSessionTurnState(key.InternalGroupID, key.InternalSessionHash)
				stateStore.DeleteSessionConn(key.InternalGroupID, key.InternalSessionHash)
			}
			if notifyPreempted == nil {
				cancel(ErrOpenAIWSSessionPreempted)
				return
			}
			// 取消会让 coder 立即关掉正在读写的客户端连接，关闭帧必须先于取消发出；
			// 通知在独立协程里做，不阻塞取代它的新连接。
			notified := make(chan struct{})
			go func() {
				defer close(notified)
				notifyPreempted()
			}()
			go func() {
				select {
				case <-notified:
				case <-time.After(OpenAIWSSessionPreemptCloseGrace):
				}
				cancel(ErrOpenAIWSSessionPreempted)
			}()
		})
	}
	previousRemoteOwner, remoteClaimed := s.ClaimOpenAIWSSessionPreemptOwner(ctx, key, ownerToken)
	preemptedPrevious := remoteClaimed && previousRemoteOwner != "" && previousRemoteOwner != ownerToken
	cleanupLocal, hadLocalPrevious := s.openaiWSSessionPreemptions.Begin(key, preempt)
	preemptedPrevious = preemptedPrevious || hadLocalPrevious
	stopWatch := func() {}
	if remoteClaimed {
		stopWatch = s.watchOpenAIWSSessionPreemptOwner(preemptCtx, key, ownerToken, preempt)
	}

	return preemptCtx, func() {
		stopWatch()
		cleanupLocal()
		if remoteClaimed {
			s.ReleaseOpenAIWSSessionPreemptOwner(context.Background(), key, ownerToken)
		}
		cancel(nil)
	}, true, preemptedPrevious
}

func (s *OpenAIGatewayService) openAIWSSessionPreemptionCache() OpenAIWSSessionPreemptionCache {
	if s == nil || s.Cache == nil {
		return nil
	}
	cache, _ := s.Cache.(OpenAIWSSessionPreemptionCache)
	return cache
}

func (s *OpenAIGatewayService) ClaimOpenAIWSSessionPreemptOwner(ctx context.Context, key OpenAIWSSessionPreemptKey, ownerToken string) (string, bool) {
	cache := s.openAIWSSessionPreemptionCache()
	if cache == nil || strings.TrimSpace(ownerToken) == "" {
		return "", false
	}
	cacheCtx, cancel := context.WithTimeout(ctx, OpenAIWSStateStoreRedisTimeout)
	defer cancel()
	previous, err := cache.ClaimOpenAIResponsesSessionWindow(
		cacheCtx,
		key.InternalGroupID,
		OpenAIWSSessionPreemptCacheHash(key.ApiKeyID, key.InternalSessionHash),
		[]byte(strings.TrimSpace(ownerToken)),
		openAIWSSessionPreemptOwnerTTL,
	)
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(previous)), true
}

func (s *OpenAIGatewayService) ReleaseOpenAIWSSessionPreemptOwner(ctx context.Context, key OpenAIWSSessionPreemptKey, ownerToken string) {
	cache := s.openAIWSSessionPreemptionCache()
	if cache == nil || strings.TrimSpace(ownerToken) == "" {
		return
	}
	cacheCtx, cancel := context.WithTimeout(ctx, OpenAIWSStateStoreRedisTimeout)
	defer cancel()
	_, _ = cache.CompareAndDeleteOpenAIResponsesSessionWindow(
		cacheCtx,
		key.InternalGroupID,
		OpenAIWSSessionPreemptCacheHash(key.ApiKeyID, key.InternalSessionHash),
		[]byte(strings.TrimSpace(ownerToken)),
	)
}

func (s *OpenAIGatewayService) watchOpenAIWSSessionPreemptOwner(ctx context.Context, key OpenAIWSSessionPreemptKey, ownerToken string, onLost func()) func() {
	cache := s.openAIWSSessionPreemptionCache()
	if cache == nil || onLost == nil || strings.TrimSpace(ownerToken) == "" {
		return func() {}
	}
	stopCh := make(chan struct{})
	var once sync.Once
	go func() {
		ticker := time.NewTicker(openAIWSSessionPreemptWatchInterval)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-ctx.Done():
				return
			case <-ticker.C:
				cacheCtx, cancel := context.WithTimeout(context.Background(), OpenAIWSStateStoreRedisTimeout)
				owned, err := cache.CompareAndRefreshOpenAIResponsesSessionWindow(
					cacheCtx,
					key.InternalGroupID,
					OpenAIWSSessionPreemptCacheHash(key.ApiKeyID, key.InternalSessionHash),
					[]byte(strings.TrimSpace(ownerToken)),
					openAIWSSessionPreemptOwnerTTL,
				)
				cancel()
				if err == nil && !owned {
					onLost()
					return
				}
			}
		}
	}()
	return func() { once.Do(func() { close(stopCh) }) }
}

func IsOpenAIWSSessionPreempted(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	if state, _ := ctx.Value(OpenAIWSSessionPreemptContextKey{}).(*OpenAIWSSessionPreemptState); state != nil && state.preempted.Load() {
		return true
	}
	return errors.Is(context.Cause(ctx), ErrOpenAIWSSessionPreempted)
}

func IsOpenAIWSSessionPreemptedError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrOpenAIWSSessionPreempted) {
		return true
	}
	var fallbackErr *OpenAIWSFallbackError
	return errors.As(err, &fallbackErr) && fallbackErr != nil && strings.TrimPrefix(strings.TrimSpace(fallbackErr.Reason), "prewarm_") == "session_preempted"
}
