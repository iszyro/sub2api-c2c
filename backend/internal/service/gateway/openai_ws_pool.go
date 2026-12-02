package gateway

import (
	context "context"
	errors "errors"
	fmt "fmt"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	errgroup "golang.org/x/sync/errgroup"
	math "math"
	http "net/http"
	sort "sort"
	strconv "strconv"
	strings "strings"
	sync "sync"
	atomic "sync/atomic"
	time "time"
)

const (
	openAIWSConnMaxAge          = 60 * time.Minute
	OpenAIWSConnHealthCheckIdle = 90 * time.Second
	// 仅对没有常驻读循环的连接实现生效：这类连接空闲时无人应答上游 ping，须在
	// 上游保活窗口到期前回收。coder/websocket 连接由池常驻读循环应答 ping，不受此阈值约束。
	OpenAIWSConnIdleRecycleAfter = 90 * time.Second
	OpenAIWSConnHealthCheckTO    = 2 * time.Second
	// 不在请求热路径上的探活（后台巡检、轮次间预检）给经代理链路的 pong 留足余量，
	// 实测最大往返约 1.7s；误判的代价是换连甚至断会话，比多等几秒重得多。
	openAIWSProbePingTO            = 10 * time.Second
	openAIWSConnPrewarmExtraDelay  = 2 * time.Second
	OpenAIWSAcquireCleanupInterval = 3 * time.Second
	openAIWSBackgroundPingInterval = 30 * time.Second
	OpenAIWSBackgroundSweepTicker  = 30 * time.Second

	OpenAIWSPrewarmFailureWindow   = 30 * time.Second
	OpenAIWSPrewarmFailureSuppress = 2
)

type OpenAIWSDialError struct {
	StatusCode      int
	ResponseHeaders http.Header
	ResponseBody    []byte
	Err             error
}

func (e *OpenAIWSDialError) Error() string {
	if e == nil {
		return ""
	}
	if e.StatusCode > 0 {
		return fmt.Sprintf("openai ws dial failed: status=%d err=%v", e.StatusCode, e.Err)
	}
	return fmt.Sprintf("openai ws dial failed: %v", e.Err)
}

func (e *OpenAIWSDialError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

type OpenAIWSAcquireRequest struct {
	Account *svc_contracts.Account
	WSURL   string
	Headers http.Header
	// HeadersFactory is evaluated inside dialConn. It exists so credentials
	// whose authorization is per-dial (Agent Identity) are never cached in
	// lastAcquire or delayed prewarm state.
	HeadersFactory  func(context.Context, http.Header) (http.Header, error)
	ProxyURL        string
	PreferredConnID string
	// ForceNewConn: 强制本次获取新连接（避免复用导致连接内续链状态互相污染）。
	ForceNewConn bool
	// ForcePreferredConn: 强制本次只使用 PreferredConnID，禁止漂移到其它连接。
	ForcePreferredConn bool
}

type OpenAIWSHandshakeCompatibilityKey struct {
	betaFeatures        string
	codexInstallationID string
	sessionIDHyphen     string
	sessionIDUnderscore string
	threadID            string
	clientRequestID     string
	codexWindowID       string
}

type OpenAIWSConnLease struct {
	InternalPool      *OpenAIWSConnPool `json:"-" yaml:"-" xml:"-"`
	InternalAccountID int64             `json:"-" yaml:"-" xml:"-"`
	Conn              *OpenAIWSConn     `json:"-" yaml:"-" xml:"-"`
	QueueWait         time.Duration     `json:"-" yaml:"-" xml:"-"`
	ConnPick          time.Duration     `json:"-" yaml:"-" xml:"-"`
	idleBefore        time.Duration
	ageBefore         time.Duration
	InternalReused    bool `json:"-" yaml:"-" xml:"-"`
	released          atomic.Bool
}

func (l *OpenAIWSConnLease) activeConn() (*OpenAIWSConn, error) {
	if l == nil || l.Conn == nil {
		return nil, svc_contracts.ErrOpenAIWSConnClosed
	}
	if l.released.Load() {
		return nil, svc_contracts.ErrOpenAIWSConnClosed
	}
	return l.Conn, nil
}

func (l *OpenAIWSConnLease) ConnID() string {
	if l == nil || l.Conn == nil {
		return ""
	}
	return l.Conn.Id
}

func (l *OpenAIWSConnLease) QueueWaitDuration() time.Duration {
	if l == nil {
		return 0
	}
	return l.QueueWait
}

func (l *OpenAIWSConnLease) ConnPickDuration() time.Duration {
	if l == nil {
		return 0
	}
	return l.ConnPick
}

func (l *OpenAIWSConnLease) Reused() bool {
	if l == nil {
		return false
	}
	return l.InternalReused
}

// IdleBefore 返回借出时该连接已空闲的时长。
func (l *OpenAIWSConnLease) IdleBefore() time.Duration {
	if l == nil {
		return 0
	}
	return l.idleBefore
}

// AgeBefore 返回借出时该连接自建立起的时长。
func (l *OpenAIWSConnLease) AgeBefore() time.Duration {
	if l == nil {
		return 0
	}
	return l.ageBefore
}

func (l *OpenAIWSConnLease) UpstreamPingCount() int64 {
	if l == nil || l.Conn == nil {
		return 0
	}
	return l.Conn.InternalUpstreamPingCount()
}

func (l *OpenAIWSConnLease) HandshakeHeader(name string) string {
	if l == nil || l.Conn == nil {
		return ""
	}
	return l.Conn.InternalHandshakeHeader(name)
}

func (l *OpenAIWSConnLease) HandshakeHeaders() http.Header {
	if l == nil || l.Conn == nil {
		return nil
	}
	return svc_contracts.CloneHeader(l.Conn.handshakeHeaders)
}

func (l *OpenAIWSConnLease) IsPrewarmed() bool {
	if l == nil || l.Conn == nil {
		return false
	}
	return l.Conn.InternalIsPrewarmed()
}

func (l *OpenAIWSConnLease) MarkPrewarmed() {
	if l == nil || l.Conn == nil {
		return
	}
	l.Conn.InternalMarkPrewarmed()
}

func (l *OpenAIWSConnLease) WriteJSON(value any, timeout time.Duration) error {
	conn, err := l.activeConn()
	if err != nil {
		return err
	}
	return conn.WriteJSONWithTimeout(context.Background(), value, timeout)
}

func (l *OpenAIWSConnLease) WriteJSONWithContextTimeout(ctx context.Context, value any, timeout time.Duration) error {
	conn, err := l.activeConn()
	if err != nil {
		return err
	}
	return conn.WriteJSONWithTimeout(ctx, value, timeout)
}

func (l *OpenAIWSConnLease) WriteJSONContext(ctx context.Context, value any) error {
	conn, err := l.activeConn()
	if err != nil {
		return err
	}
	return conn.InternalWriteJSON(value, ctx)
}

func (l *OpenAIWSConnLease) ReadMessage(timeout time.Duration) ([]byte, error) {
	conn, err := l.activeConn()
	if err != nil {
		return nil, err
	}
	return conn.ReadMessageWithTimeout(timeout)
}

func (l *OpenAIWSConnLease) ReadMessageContext(ctx context.Context) ([]byte, error) {
	conn, err := l.activeConn()
	if err != nil {
		return nil, err
	}
	return conn.InternalReadMessage(ctx)
}

func (l *OpenAIWSConnLease) ReadMessageWithContextTimeout(ctx context.Context, timeout time.Duration) ([]byte, error) {
	conn, err := l.activeConn()
	if err != nil {
		return nil, err
	}
	return conn.InternalReadMessageWithContextTimeout(ctx, timeout)
}

func (l *OpenAIWSConnLease) PingWithTimeout(timeout time.Duration) error {
	conn, err := l.activeConn()
	if err != nil {
		return err
	}
	return conn.InternalPingWithTimeout(timeout)
}

func (l *OpenAIWSConnLease) SupportsIdlePingWithoutReader() bool {
	conn, err := l.activeConn()
	if err != nil {
		return false
	}
	return conn.InternalSupportsIdlePingWithoutReader()
}

func (l *OpenAIWSConnLease) MarkBroken() {
	if l == nil || l.InternalPool == nil || l.Conn == nil || l.released.Load() {
		return
	}
	l.InternalPool.EvictConn(l.InternalAccountID, l.Conn.Id)
}

func (l *OpenAIWSConnLease) Release() {
	if l == nil || l.Conn == nil {
		return
	}
	if !l.released.CompareAndSwap(false, true) {
		return
	}
	l.Conn.InternalRelease()
	if l.InternalPool != nil {
		l.InternalPool.notifyAccountPoolChanged(l.InternalAccountID)
	}
}

type OpenAIWSConn struct {
	Id string `json:"-" yaml:"-" xml:"-"`
	ws svc_contracts.OpenAIWSClientConn

	handshakeHeaders       http.Header
	HandshakeCompatibility OpenAIWSHandshakeCompatibilityKey `json:"-" yaml:"-" xml:"-"`
	RoutingAffinity        string                            `json:"-" yaml:"-" xml:"-"`

	leaseCh   chan struct{}
	ClosedCh  chan struct{} `json:"-" yaml:"-" xml:"-"`
	closeOnce sync.Once

	ReadMu  sync.Mutex `json:"-" yaml:"-" xml:"-"`
	writeMu sync.Mutex

	// readerLoopResults 非 nil 表示池为该连接常驻了读循环：coder/websocket 只在
	// 阻塞读期间应答上游 ping，空闲连接没有读循环会被上游按保活超时关闭。
	readerLoopResults    chan []byte
	readerLoopErrMu      sync.Mutex
	readerLoopErr        error
	readerLoopPeerClosed atomic.Bool
	// onPeerClosed 由池在建连后设置：上游主动关闭时立刻把连接移出账号池，不等清理周期。
	onPeerClosed atomic.Pointer[func()]
	// unusable 表示空闲期收到数据被判为脏连接：持有令牌不再借出，由池在锁外关闭。
	unusable atomic.Bool

	Waiters       atomic.Int32 `json:"-" yaml:"-" xml:"-"`
	CreatedAtNano atomic.Int64 `json:"-" yaml:"-" xml:"-"`
	LastUsedNano  atomic.Int64 `json:"-" yaml:"-" xml:"-"`
	prewarmed     atomic.Bool
}

func NewOpenAIWSConn(id string, _ int64, ws svc_contracts.OpenAIWSClientConn, handshakeHeaders http.Header) *OpenAIWSConn {
	now := time.Now()
	conn := &OpenAIWSConn{
		Id:               id,
		ws:               ws,
		handshakeHeaders: svc_contracts.CloneHeader(handshakeHeaders),
		leaseCh:          make(chan struct{}, 1),
		ClosedCh:         make(chan struct{}),
	}
	conn.leaseCh <- struct{}{}
	conn.CreatedAtNano.Store(now.UnixNano())
	conn.LastUsedNano.Store(now.UnixNano())
	if capable, ok := ws.(OpenAIWSReaderLoopCapable); ok && capable.RequiresReaderLoop() {
		conn.readerLoopResults = make(chan []byte, 1)
		go conn.runReaderLoop()
	}
	return conn
}

func (c *OpenAIWSConn) runReaderLoop() {
	defer close(c.readerLoopResults)
	for {
		payload, err := c.ws.ReadMessage(context.Background())
		if err != nil {
			c.readerLoopErrMu.Lock()
			c.readerLoopErr = err
			c.readerLoopErrMu.Unlock()
			// 本地主动关闭时对端会回 close 帧，同样以读错误结束循环，不算上游事件。
			peerClosed := false
			select {
			case <-c.ClosedCh:
			default:
				peerClosed = true
				c.readerLoopPeerClosed.Store(true)
				now := time.Now()
				// 空闲连接被上游断开是常态，池已当场出池，只记 info；借出中断开会影响请求，记 warn。
				logClosed := logOpenAIWSModeInfo
				if c.IsLeased() {
					logClosed = logOpenAIWSModeWarn
				}
				logClosed(
					"conn_reader_loop_closed conn_id=%s leased=%v idle_ms=%d age_ms=%d upstream_pings=%d cause=%s",
					c.Id,
					c.IsLeased(),
					c.IdleDuration(now).Milliseconds(),
					c.Age(now).Milliseconds(),
					c.InternalUpstreamPingCount(),
					truncateOpenAIWSLogValue(err.Error(), openAIWSLogValueMaxLen),
				)
			}
			c.InternalClose()
			if evict := c.onPeerClosed.Load(); peerClosed && evict != nil {
				(*evict)()
			}
			return
		}
		select {
		case c.readerLoopResults <- payload:
		case <-c.ClosedCh:
			return
		}
	}
}

func (c *OpenAIWSConn) HasReaderLoop() bool {
	return c != nil && c.readerLoopResults != nil
}

func (c *OpenAIWSConn) ReaderLoopClosedByPeer() bool {
	return c != nil && c.readerLoopPeerClosed.Load()
}

func (c *OpenAIWSConn) InternalUpstreamPingCount() int64 {
	if c == nil || c.ws == nil {
		return 0
	}
	if counter, ok := c.ws.(OpenAIWSUpstreamPingCounter); ok {
		return counter.UpstreamPingCount()
	}
	return 0
}

// readerLoopPending 报告空闲期是否已有数据消息被读循环缓存。len 不消费消息；
// 缓存满时读循环阻塞在投递上，因此最多只有这一条待接管消息。
func (c *OpenAIWSConn) ReaderLoopPending() bool {
	return c.HasReaderLoop() && len(c.readerLoopResults) > 0
}

func (c *OpenAIWSConn) readerLoopError() error {
	c.readerLoopErrMu.Lock()
	defer c.readerLoopErrMu.Unlock()
	if c.readerLoopErr != nil {
		return c.readerLoopErr
	}
	return svc_contracts.ErrOpenAIWSConnClosed
}

// leaseTokenUsable 在拿到租约令牌后确认连接仍可借出：已关闭的连接退回令牌；
// 空闲期收到过数据消息的连接状态已不可信，直接关闭而不交给借用者。
func (c *OpenAIWSConn) leaseTokenUsable() bool {
	select {
	case <-c.ClosedCh:
		c.InternalRelease()
		return false
	default:
	}
	if c.ReaderLoopPending() {
		// 只记事件类型，不记报文原文，避免模型输出进日志。
		eventType := ""
		select {
		case payload := <-c.readerLoopResults:
			eventType = svc_contracts.EffectiveOpenAISSEEventType(payload, "")
		default:
		}
		logOpenAIWSModeWarn(
			"conn_idle_dirty_discard conn_id=%s idle_ms=%d upstream_pings=%d event=%s",
			c.Id,
			c.IdleDuration(time.Now()).Milliseconds(),
			c.InternalUpstreamPingCount(),
			normalizeOpenAIWSLogValue(eventType),
		)
		// 关闭握手可能阻塞到一个 RTT，而 tryAcquire 在池锁内调用，这里只标记，出池后再关闭。
		c.unusable.Store(true)
		return false
	}
	return true
}

func (c *OpenAIWSConn) IsClosed() bool {
	if c == nil {
		return true
	}
	select {
	case <-c.ClosedCh:
		return true
	default:
		return false
	}
}

func (c *OpenAIWSConn) IsUnusable() bool {
	return c != nil && c.unusable.Load()
}

func (c *OpenAIWSConn) TryAcquire() bool {
	if c == nil {
		return false
	}
	select {
	case <-c.ClosedCh:
		return false
	default:
	}
	select {
	case <-c.leaseCh:
		return c.leaseTokenUsable()
	default:
		return false
	}
}

func (c *OpenAIWSConn) InternalAcquire(ctx context.Context) error {
	if c == nil {
		return svc_contracts.ErrOpenAIWSConnClosed
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.ClosedCh:
			return svc_contracts.ErrOpenAIWSConnClosed
		case <-c.leaseCh:
			// A cancellation and a lease delivery can become ready together. Once
			// the semaphore token has been consumed, check the context again and
			// return it before reporting cancellation so a canceled waiter cannot
			// strand a pooled connection.
			if err := ctx.Err(); err != nil {
				c.InternalRelease()
				return err
			}
			if !c.leaseTokenUsable() {
				return svc_contracts.ErrOpenAIWSConnClosed
			}
			return nil
		}
	}
}

// acquireOrPoolChanged 与 acquire 相同，但同时监听账号池的变更信号：
// 别的连接释放、连接被剔除或新拨号完成都会触发它，此时返回 errOpenAIWSPoolChanged，
// 调用方应放弃只等这一条连接，回到选择逻辑重新挑选。
func (c *OpenAIWSConn) acquireOrPoolChanged(ctx context.Context, poolChanged <-chan struct{}) error {
	if c == nil {
		return svc_contracts.ErrOpenAIWSConnClosed
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.ClosedCh:
		return svc_contracts.ErrOpenAIWSConnClosed
	case <-poolChanged:
		return svc_contracts.ErrOpenAIWSPoolChanged
	case <-c.leaseCh:
		if err := ctx.Err(); err != nil {
			c.InternalRelease()
			return err
		}
		if !c.leaseTokenUsable() {
			return svc_contracts.ErrOpenAIWSConnClosed
		}
		return nil
	}
}

func (c *OpenAIWSConn) InternalRelease() {
	if c == nil {
		return
	}
	select {
	case c.leaseCh <- struct{}{}:
	default:
	}
	c.Touch()
}

func (c *OpenAIWSConn) InternalClose() {
	c.closeWith(false)
}

// abort 不做关闭握手直接切断。读循环常驻持有读锁，礼貌关闭要等对端回 close 帧，
// 对端已不响应时库会等满 5 秒；读超时这类场景必须立即返回。
func (c *OpenAIWSConn) abort() {
	c.closeWith(true)
}

func (c *OpenAIWSConn) closeWith(force bool) {
	if c == nil {
		return
	}
	c.closeOnce.Do(func() {
		close(c.ClosedCh)
		if c.ws != nil {
			if forceCloser, ok := c.ws.(OpenAIWSForceCloser); ok && force {
				_ = forceCloser.CloseNow()
			} else {
				_ = c.ws.Close()
			}
		}
		select {
		case c.leaseCh <- struct{}{}:
		default:
		}
	})
}

func (c *OpenAIWSConn) WriteJSONWithTimeout(parent context.Context, value any, timeout time.Duration) error {
	if c == nil {
		return svc_contracts.ErrOpenAIWSConnClosed
	}
	select {
	case <-c.ClosedCh:
		return svc_contracts.ErrOpenAIWSConnClosed
	default:
	}

	writeCtx := parent
	if writeCtx == nil {
		writeCtx = context.Background()
	}
	if timeout <= 0 {
		return c.InternalWriteJSON(value, writeCtx)
	}
	var cancel context.CancelFunc
	writeCtx, cancel = context.WithTimeout(writeCtx, timeout)
	defer cancel()
	return c.InternalWriteJSON(value, writeCtx)
}

func (c *OpenAIWSConn) InternalWriteJSON(value any, writeCtx context.Context) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.ws == nil {
		return svc_contracts.ErrOpenAIWSConnClosed
	}
	if writeCtx == nil {
		writeCtx = context.Background()
	}
	if err := c.ws.WriteJSON(writeCtx, value); err != nil {
		return err
	}
	c.Touch()
	return nil
}

func (c *OpenAIWSConn) ReadMessageWithTimeout(timeout time.Duration) ([]byte, error) {
	return c.InternalReadMessageWithContextTimeout(context.Background(), timeout)
}

func (c *OpenAIWSConn) InternalReadMessageWithContextTimeout(parent context.Context, timeout time.Duration) ([]byte, error) {
	if c == nil {
		return nil, svc_contracts.ErrOpenAIWSConnClosed
	}
	// 有读循环时连接关闭后缓冲里可能还有未取走的消息，交给 readMessage 先排空再报错。
	if c.readerLoopResults == nil {
		select {
		case <-c.ClosedCh:
			return nil, svc_contracts.ErrOpenAIWSConnClosed
		default:
		}
	}

	if parent == nil {
		parent = context.Background()
	}
	if timeout <= 0 {
		return c.InternalReadMessage(parent)
	}
	readCtx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	return c.InternalReadMessage(readCtx)
}

func (c *OpenAIWSConn) InternalReadMessage(readCtx context.Context) ([]byte, error) {
	c.ReadMu.Lock()
	defer c.ReadMu.Unlock()
	if c.ws == nil {
		return nil, svc_contracts.ErrOpenAIWSConnClosed
	}
	if readCtx == nil {
		readCtx = context.Background()
	}
	if c.readerLoopResults == nil {
		payload, err := c.ws.ReadMessage(readCtx)
		if err != nil {
			return nil, err
		}
		c.Touch()
		return payload, nil
	}
	select {
	case payload, ok := <-c.readerLoopResults:
		if !ok {
			return nil, c.readerLoopError()
		}
		c.Touch()
		return payload, nil
	case <-readCtx.Done():
		// 与库在 ctx 取消时切断连接的语义一致：读超时后消息边界已不可信，且对端多半
		// 已不响应，直接切断而不做关闭握手。
		c.abort()
		return nil, readCtx.Err()
	}
}

func (c *OpenAIWSConn) InternalPingWithTimeout(timeout time.Duration) error {
	if c == nil {
		return svc_contracts.ErrOpenAIWSConnClosed
	}
	select {
	case <-c.ClosedCh:
		return svc_contracts.ErrOpenAIWSConnClosed
	default:
	}

	// coder/websocket 除 Reader/Read 外的方法都可并发调用，控制帧由库内 writeFrameMu 串行化，
	// 这里不持有 writeMu，避免等 pong 期间阻塞借用者写请求。
	if c.ws == nil {
		return svc_contracts.ErrOpenAIWSConnClosed
	}
	if timeout <= 0 {
		timeout = OpenAIWSConnHealthCheckTO
	}
	pingCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := c.ws.Ping(pingCtx); err != nil {
		return err
	}
	return nil
}

func (c *OpenAIWSConn) InternalSupportsIdlePingWithoutReader() bool {
	if c == nil || c.ws == nil {
		return false
	}
	if c.readerLoopResults != nil {
		return true
	}
	capable, ok := c.ws.(OpenAIWSIdlePingCapable)
	// Test and alternate implementations keep the historical probe behavior
	// unless they explicitly declare it unsafe.
	return !ok || capable.SupportsIdlePingWithoutReader()
}

func (c *OpenAIWSConn) Touch() {
	if c == nil {
		return
	}
	c.LastUsedNano.Store(time.Now().UnixNano())
}

func (c *OpenAIWSConn) InternalCreatedAt() time.Time {
	if c == nil {
		return time.Time{}
	}
	nano := c.CreatedAtNano.Load()
	if nano <= 0 {
		return time.Time{}
	}
	return time.Unix(0, nano)
}

func (c *OpenAIWSConn) InternalLastUsedAt() time.Time {
	if c == nil {
		return time.Time{}
	}
	nano := c.LastUsedNano.Load()
	if nano <= 0 {
		return time.Time{}
	}
	return time.Unix(0, nano)
}

func (c *OpenAIWSConn) IdleDuration(now time.Time) time.Duration {
	if c == nil {
		return 0
	}
	last := c.InternalLastUsedAt()
	if last.IsZero() {
		return 0
	}
	return now.Sub(last)
}

func (c *OpenAIWSConn) Age(now time.Time) time.Duration {
	if c == nil {
		return 0
	}
	created := c.InternalCreatedAt()
	if created.IsZero() {
		return 0
	}
	return now.Sub(created)
}

func (c *OpenAIWSConn) IsLeased() bool {
	if c == nil {
		return false
	}
	return len(c.leaseCh) == 0
}

func (c *OpenAIWSConn) InternalHandshakeHeader(name string) string {
	if c == nil || c.handshakeHeaders == nil {
		return ""
	}
	return strings.TrimSpace(c.handshakeHeaders.Get(strings.TrimSpace(name)))
}

func (c *OpenAIWSConn) matchesHandshakeCompatibility(compatibility OpenAIWSHandshakeCompatibilityKey) bool {
	return c != nil && c.HandshakeCompatibility == compatibility
}

func (c *OpenAIWSConn) matchesRoutingAffinity(routingAffinity string) bool {
	return c != nil && c.RoutingAffinity == routingAffinity
}

func (c *OpenAIWSConn) InternalIsPrewarmed() bool {
	if c == nil {
		return false
	}
	return c.prewarmed.Load()
}

func (c *OpenAIWSConn) InternalMarkPrewarmed() {
	if c == nil {
		return
	}
	c.prewarmed.Store(true)
}

type OpenAIWSAccountPool struct {
	Mu                    sync.Mutex               `json:"-" yaml:"-" xml:"-"`
	Conns                 map[string]*OpenAIWSConn `json:"-" yaml:"-" xml:"-"`
	PinnedConns           map[string]int           `json:"-" yaml:"-" xml:"-"`
	changedCh             chan struct{}
	Creating              int                     `json:"-" yaml:"-" xml:"-"`
	Generation            uint64                  `json:"-" yaml:"-" xml:"-"`
	InternalLastCleanupAt time.Time               `json:"-" yaml:"-" xml:"-"`
	LastAcquire           *OpenAIWSAcquireRequest `json:"-" yaml:"-" xml:"-"`
	PrewarmActive         bool                    `json:"-" yaml:"-" xml:"-"`
	prewarmUntil          time.Time
	PrewarmFails          int       `json:"-" yaml:"-" xml:"-"`
	PrewarmFailAt         time.Time `json:"-" yaml:"-" xml:"-"`
}

func (ap *OpenAIWSAccountPool) changeChannelLocked() chan struct{} {
	if ap.changedCh == nil {
		ap.changedCh = make(chan struct{})
	}
	return ap.changedCh
}

func (ap *OpenAIWSAccountPool) SignalChangedLocked() {
	if ap == nil {
		return
	}
	if ap.changedCh != nil {
		close(ap.changedCh)
	}
	ap.changedCh = make(chan struct{})
}

type OpenAIWSPoolMetricsSnapshot struct {
	AcquireTotal            int64
	AcquireReuseTotal       int64
	AcquireCreateTotal      int64
	AcquireQueueWaitTotal   int64
	AcquireQueueWaitMsTotal int64
	ConnPickTotal           int64
	ConnPickMsTotal         int64
	ScaleUpTotal            int64
	ScaleDownTotal          int64
}

type OpenAIWSPoolMetrics struct {
	InternalAcquireTotal      atomic.Int64 `json:"-" yaml:"-" xml:"-"`
	InternalAcquireReuseTotal atomic.Int64 `json:"-" yaml:"-" xml:"-"`
	acquireCreateTotal        atomic.Int64
	acquireQueueWaitTotal     atomic.Int64
	acquireQueueWaitMs        atomic.Int64
	InternalConnPickTotal     atomic.Int64 `json:"-" yaml:"-" xml:"-"`
	connPickMs                atomic.Int64
	scaleUpTotal              atomic.Int64
	scaleDownTotal            atomic.Int64
}

type OpenAIWSConnPool struct {
	Cfg *config.Config `json:"-" yaml:"-" xml:"-"`
	// 通过接口解耦底层 WS 客户端实现，默认使用 coder/websocket。
	ClientDialer svc_contracts.OpenAIWSClientDialer `json:"-" yaml:"-" xml:"-"`

	InternalAccounts sync.Map `json:"-" yaml:"-" xml:"-"` // key: int64(accountID), value: *openAIWSAccountPool
	seq              atomic.Uint64

	Metrics OpenAIWSPoolMetrics `json:"-" yaml:"-" xml:"-"`

	WorkerStopCh chan struct{}  `json:"-" yaml:"-" xml:"-"`
	WorkerWg     sync.WaitGroup `json:"-" yaml:"-" xml:"-"`
	closeOnce    sync.Once
}

func NewOpenAIWSConnPool(cfg *config.Config) *OpenAIWSConnPool {
	pool := &OpenAIWSConnPool{
		Cfg:          cfg,
		ClientDialer: svc_contracts.NewDefaultOpenAIWSClientDialer(),
		WorkerStopCh: make(chan struct{}),
	}
	pool.StartBackgroundWorkers()
	return pool
}

func (p *OpenAIWSConnPool) SnapshotMetrics() OpenAIWSPoolMetricsSnapshot {
	if p == nil {
		return OpenAIWSPoolMetricsSnapshot{}
	}
	return OpenAIWSPoolMetricsSnapshot{
		AcquireTotal:            p.Metrics.InternalAcquireTotal.Load(),
		AcquireReuseTotal:       p.Metrics.InternalAcquireReuseTotal.Load(),
		AcquireCreateTotal:      p.Metrics.acquireCreateTotal.Load(),
		AcquireQueueWaitTotal:   p.Metrics.acquireQueueWaitTotal.Load(),
		AcquireQueueWaitMsTotal: p.Metrics.acquireQueueWaitMs.Load(),
		ConnPickTotal:           p.Metrics.InternalConnPickTotal.Load(),
		ConnPickMsTotal:         p.Metrics.connPickMs.Load(),
		ScaleUpTotal:            p.Metrics.scaleUpTotal.Load(),
		ScaleDownTotal:          p.Metrics.scaleDownTotal.Load(),
	}
}

func (p *OpenAIWSConnPool) SnapshotTransportMetrics() svc_contracts.OpenAIWSTransportMetricsSnapshot {
	if p == nil {
		return svc_contracts.OpenAIWSTransportMetricsSnapshot{}
	}
	if dialer, ok := p.ClientDialer.(OpenAIWSTransportMetricsDialer); ok {
		return dialer.SnapshotTransportMetrics()
	}
	return svc_contracts.OpenAIWSTransportMetricsSnapshot{}
}

func (p *OpenAIWSConnPool) SetClientDialerForTest(dialer svc_contracts.OpenAIWSClientDialer) {
	if p == nil || dialer == nil {
		return
	}
	p.ClientDialer = dialer
}

// Close 停止后台 worker 并关闭所有空闲连接，应在优雅关闭时调用。
func (p *OpenAIWSConnPool) Close() {
	if p == nil {
		return
	}
	p.closeOnce.Do(func() {
		if p.WorkerStopCh != nil {
			close(p.WorkerStopCh)
		}
		p.WorkerWg.Wait()
		// 遍历所有账户池，关闭全部空闲连接。
		p.InternalAccounts.Range(func(key, value any) bool {
			ap, ok := value.(*OpenAIWSAccountPool)
			if !ok || ap == nil {
				return true
			}
			ap.Mu.Lock()
			for _, conn := range ap.Conns {
				if conn != nil && !conn.IsLeased() {
					conn.InternalClose()
				}
			}
			ap.Mu.Unlock()
			return true
		})
	})
}

func (p *OpenAIWSConnPool) StartBackgroundWorkers() {
	if p == nil || p.WorkerStopCh == nil {
		return
	}
	p.WorkerWg.Add(2)
	go func() {
		defer p.WorkerWg.Done()
		p.RunBackgroundPingWorker()
	}()
	go func() {
		defer p.WorkerWg.Done()
		p.RunBackgroundCleanupWorker()
	}()
}

type OpenAIWSIdlePingCandidate struct {
	accountID int64
	Conn      *OpenAIWSConn `json:"-" yaml:"-" xml:"-"`
}

func (p *OpenAIWSConnPool) RunBackgroundPingWorker() {
	if p == nil {
		return
	}
	ticker := time.NewTicker(openAIWSBackgroundPingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			p.RunBackgroundPingSweep()
		case <-p.WorkerStopCh:
			return
		}
	}
}

func (p *OpenAIWSConnPool) RunBackgroundPingSweep() {
	if p == nil {
		return
	}
	candidates := p.SnapshotIdleConnsForPing()
	var g errgroup.Group
	g.SetLimit(10)
	for _, item := range candidates {
		item := item
		if item.Conn == nil || item.Conn.IsLeased() || item.Conn.Waiters.Load() > 0 || !item.Conn.InternalSupportsIdlePingWithoutReader() {
			continue
		}
		g.Go(func() error {
			started := time.Now()
			idleMs := item.Conn.IdleDuration(started).Milliseconds()
			if err := item.Conn.InternalPingWithTimeout(openAIWSProbePingTO); err != nil {
				// 只有拿到租约令牌才能剔除：判断与占有必须是同一个原子动作，否则
				// 等 pong 期间刚借出的连接会被从借用者手里关掉。已关闭或已判脏的连接
				// 没有借用者，照常剔除。
				if !item.Conn.TryAcquire() && !item.Conn.IsClosed() && !item.Conn.IsUnusable() {
					logOpenAIWSModeWarn(
						"conn_background_ping_skip_leased conn_id=%s idle_ms=%d upstream_pings=%d cause=%s",
						item.Conn.Id,
						idleMs,
						item.Conn.InternalUpstreamPingCount(),
						truncateOpenAIWSLogValue(err.Error(), openAIWSLogValueMaxLen),
					)
					return nil
				}
				logOpenAIWSModeWarn(
					"conn_background_ping_evict conn_id=%s idle_ms=%d upstream_pings=%d cause=%s",
					item.Conn.Id,
					idleMs,
					item.Conn.InternalUpstreamPingCount(),
					truncateOpenAIWSLogValue(err.Error(), openAIWSLogValueMaxLen),
				)
				p.EvictConn(item.accountID, item.Conn.Id)
				return nil
			}
			logOpenAIWSModeDebug(
				"conn_background_ping_ok conn_id=%s idle_ms=%d rtt_ms=%d upstream_pings=%d",
				item.Conn.Id,
				idleMs,
				time.Since(started).Milliseconds(),
				item.Conn.InternalUpstreamPingCount(),
			)
			return nil
		})
	}
	_ = g.Wait()
}

func (p *OpenAIWSConnPool) SnapshotIdleConnsForPing() []OpenAIWSIdlePingCandidate {
	if p == nil {
		return nil
	}
	candidates := make([]OpenAIWSIdlePingCandidate, 0)
	p.InternalAccounts.Range(func(key, value any) bool {
		accountID, ok := key.(int64)
		if !ok || accountID <= 0 {
			return true
		}
		ap, ok := value.(*OpenAIWSAccountPool)
		if !ok || ap == nil {
			return true
		}
		ap.Mu.Lock()
		for _, conn := range ap.Conns {
			if conn == nil || conn.IsLeased() || conn.Waiters.Load() > 0 {
				continue
			}
			candidates = append(candidates, OpenAIWSIdlePingCandidate{
				accountID: accountID,
				Conn:      conn,
			})
		}
		ap.Mu.Unlock()
		return true
	})
	return candidates
}

func (p *OpenAIWSConnPool) RunBackgroundCleanupWorker() {
	if p == nil {
		return
	}
	ticker := time.NewTicker(OpenAIWSBackgroundSweepTicker)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			p.RunBackgroundCleanupSweep(time.Now())
		case <-p.WorkerStopCh:
			return
		}
	}
}

func (p *OpenAIWSConnPool) RunBackgroundCleanupSweep(now time.Time) {
	if p == nil {
		return
	}
	type cleanupResult struct {
		evicted []*OpenAIWSConn
	}
	results := make([]cleanupResult, 0)
	p.InternalAccounts.Range(func(_ any, value any) bool {
		ap, ok := value.(*OpenAIWSAccountPool)
		if !ok || ap == nil {
			return true
		}
		maxConns := p.MaxConnsHardCap()
		ap.Mu.Lock()
		if ap.LastAcquire != nil && ap.LastAcquire.Account != nil {
			maxConns = p.EffectiveMaxConnsByAccount(ap.LastAcquire.Account)
		}
		evicted := p.CleanupAccountLocked(ap, now, maxConns)
		ap.InternalLastCleanupAt = now
		ap.Mu.Unlock()
		if len(evicted) > 0 {
			results = append(results, cleanupResult{evicted: evicted})
		}
		return true
	})
	for _, result := range results {
		CloseOpenAIWSConns(result.evicted)
	}
}

// openAIWSAcquireQueueWait 跨广播重选与递归重试累计一次获取的排队耗时，
// 由 Acquire 在统一出口写入租约与指标，任何成功路径都不会漏记。
type OpenAIWSAcquireQueueWait struct {
	queued  bool
	rewoken bool
	total   time.Duration
}

func (p *OpenAIWSConnPool) Acquire(ctx context.Context, req OpenAIWSAcquireRequest) (*OpenAIWSConnLease, error) {
	if p != nil {
		p.Metrics.InternalAcquireTotal.Add(1)
	}
	queueWait := &OpenAIWSAcquireQueueWait{}
	lease, err := p.InternalAcquire(ctx, cloneOpenAIWSAcquireRequest(req), 0, queueWait)
	if lease != nil && queueWait.rewoken {
		// 广播重选经 tryAcquire 拿令牌，不像排队分支那样在取得令牌后检查取消，
		// 这里补上复查：上下文已取消就归还令牌并按取消返回。
		if ctxErr := ctx.Err(); ctxErr != nil {
			lease.Release()
			return nil, ctxErr
		}
	}
	if lease != nil && queueWait.total > 0 {
		lease.QueueWait = queueWait.total
		p.Metrics.acquireQueueWaitMs.Add(queueWait.total.Milliseconds())
	}
	if lease != nil && lease.Conn != nil {
		now := time.Now()
		lease.idleBefore = lease.Conn.IdleDuration(now)
		lease.ageBefore = lease.Conn.Age(now)
	}
	return lease, err
}

func (p *OpenAIWSConnPool) InternalAcquire(ctx context.Context, req OpenAIWSAcquireRequest, retry int, queueWait *OpenAIWSAcquireQueueWait) (*OpenAIWSConnLease, error) {
	if p == nil || req.Account == nil || req.Account.ID <= 0 {
		return nil, errors.New("invalid ws acquire request")
	}
	if stringsTrim(req.WSURL) == "" {
		return nil, errors.New("ws url is empty")
	}
	if queueWait == nil {
		queueWait = &OpenAIWSAcquireQueueWait{}
	}

retryAcquire:
	accountID := req.Account.ID
	compatibility := NormalizeOpenAIWSHandshakeCompatibility(req.Account, req.Headers)
	routingAffinity := NormalizeOpenAIWSRoutingAffinity(req.Headers)
	effectiveMaxConns := p.EffectiveMaxConnsByAccount(req.Account)
	if effectiveMaxConns <= 0 {
		return nil, svc_contracts.ErrOpenAIWSConnQueueFull
	}
	var evicted []*OpenAIWSConn
	ap := p.GetOrCreateAccountPool(accountID)
	ap.Mu.Lock()
	acquireGeneration := ap.Generation
	now := time.Now()
	if ap.InternalLastCleanupAt.IsZero() || now.Sub(ap.InternalLastCleanupAt) >= OpenAIWSAcquireCleanupInterval {
		evicted = p.CleanupAccountLocked(ap, now, effectiveMaxConns)
		ap.InternalLastCleanupAt = now
	}
	pickStartedAt := time.Now()
	allowReuse := !req.ForceNewConn
	preferredConnID := stringsTrim(req.PreferredConnID)
	forcePreferredConn := allowReuse && req.ForcePreferredConn

	if allowReuse {
		if forcePreferredConn {
			if preferredConnID == "" {
				p.RecordConnPickDuration(time.Since(pickStartedAt))
				ap.Mu.Unlock()
				CloseOpenAIWSConns(evicted)
				return nil, svc_contracts.ErrOpenAIWSPreferredConnUnavailable
			}
			preferredConn, ok := ap.Conns[preferredConnID]
			if !ok || !preferredConn.matchesHandshakeCompatibility(compatibility) {
				p.RecordConnPickDuration(time.Since(pickStartedAt))
				ap.Mu.Unlock()
				CloseOpenAIWSConns(evicted)
				return nil, svc_contracts.ErrOpenAIWSPreferredConnUnavailable
			}
			if preferredConn.TryAcquire() {
				connPick := time.Since(pickStartedAt)
				p.RecordConnPickDuration(connPick)
				ap.Mu.Unlock()
				CloseOpenAIWSConns(evicted)
				if p.ShouldHealthCheckConn(preferredConn) {
					if err := preferredConn.InternalPingWithTimeout(OpenAIWSConnHealthCheckTO); err != nil {
						preferredConn.InternalClose()
						p.EvictConn(accountID, preferredConn.Id)
						if retry < 1 {
							return p.InternalAcquire(ctx, req, retry+1, queueWait)
						}
						return nil, err
					}
				}
				lease := &OpenAIWSConnLease{
					InternalPool:      p,
					InternalAccountID: accountID,
					Conn:              preferredConn,
					ConnPick:          connPick,
					InternalReused:    true,
				}
				p.Metrics.InternalAcquireReuseTotal.Add(1)
				p.recordLastSuccessfulAcquire(accountID, acquireGeneration, req)
				p.EnsureTargetIdleAsync(accountID)
				return lease, nil
			}

			if p.dropDeadConnLocked(ap, preferredConn, &evicted) {
				p.RecordConnPickDuration(time.Since(pickStartedAt))
				ap.Mu.Unlock()
				CloseOpenAIWSConns(evicted)
				return nil, svc_contracts.ErrOpenAIWSPreferredConnUnavailable
			}
			connPick := time.Since(pickStartedAt)
			p.RecordConnPickDuration(connPick)
			if int(preferredConn.Waiters.Load()) >= p.QueueLimitPerConn() {
				ap.Mu.Unlock()
				CloseOpenAIWSConns(evicted)
				return nil, svc_contracts.ErrOpenAIWSConnQueueFull
			}
			preferredConn.Waiters.Add(1)
			ap.Mu.Unlock()
			CloseOpenAIWSConns(evicted)
			defer preferredConn.Waiters.Add(-1)
			waitStart := time.Now()
			p.Metrics.acquireQueueWaitTotal.Add(1)

			if err := preferredConn.InternalAcquire(ctx); err != nil {
				if errors.Is(err, svc_contracts.ErrOpenAIWSConnClosed) {
					p.EvictConn(accountID, preferredConn.Id)
					if retry < 1 {
						return p.InternalAcquire(ctx, req, retry+1, queueWait)
					}
				}
				return nil, err
			}
			if p.ShouldHealthCheckConn(preferredConn) {
				if err := preferredConn.InternalPingWithTimeout(OpenAIWSConnHealthCheckTO); err != nil {
					preferredConn.InternalRelease()
					preferredConn.InternalClose()
					p.EvictConn(accountID, preferredConn.Id)
					if retry < 1 {
						return p.InternalAcquire(ctx, req, retry+1, queueWait)
					}
					return nil, err
				}
			}

			queueWait := time.Since(waitStart)
			p.Metrics.acquireQueueWaitMs.Add(queueWait.Milliseconds())
			lease := &OpenAIWSConnLease{
				InternalPool:      p,
				InternalAccountID: accountID,
				Conn:              preferredConn,
				QueueWait:         queueWait,
				ConnPick:          connPick,
				InternalReused:    true,
			}
			p.Metrics.InternalAcquireReuseTotal.Add(1)
			p.recordLastSuccessfulAcquire(accountID, acquireGeneration, req)
			p.EnsureTargetIdleAsync(accountID)
			return lease, nil
		}

		if preferredConnID != "" {
			if conn, ok := ap.Conns[preferredConnID]; ok && conn.matchesHandshakeCompatibility(compatibility) && conn.TryAcquire() {
				connPick := time.Since(pickStartedAt)
				p.RecordConnPickDuration(connPick)
				ap.Mu.Unlock()
				CloseOpenAIWSConns(evicted)
				if p.ShouldHealthCheckConn(conn) {
					if err := conn.InternalPingWithTimeout(OpenAIWSConnHealthCheckTO); err != nil {
						conn.InternalClose()
						p.EvictConn(accountID, conn.Id)
						if retry < 1 {
							return p.InternalAcquire(ctx, req, retry+1, queueWait)
						}
						return nil, err
					}
				}
				lease := &OpenAIWSConnLease{InternalPool: p, InternalAccountID: accountID, Conn: conn, ConnPick: connPick, InternalReused: true}
				p.Metrics.InternalAcquireReuseTotal.Add(1)
				p.recordLastSuccessfulAcquire(accountID, acquireGeneration, req)
				p.EnsureTargetIdleAsync(accountID)
				return lease, nil
			} else if conn, ok := ap.Conns[preferredConnID]; ok {
				p.dropDeadConnLocked(ap, conn, &evicted)
			}
		}

		// A routing hint is advisory at WebSocket dial time. Prefer a pooled
		// connection whose handshake used the same hint, but do not make that
		// preference a continuation compatibility requirement.
		best := p.pickLeastBusyConnWithRoutingAffinityLocked(ap, compatibility, routingAffinity)
		if best != nil && best.TryAcquire() {
			connPick := time.Since(pickStartedAt)
			p.RecordConnPickDuration(connPick)
			ap.Mu.Unlock()
			CloseOpenAIWSConns(evicted)
			if p.ShouldHealthCheckConn(best) {
				if err := best.InternalPingWithTimeout(OpenAIWSConnHealthCheckTO); err != nil {
					best.InternalClose()
					p.EvictConn(accountID, best.Id)
					if retry < 1 {
						return p.InternalAcquire(ctx, req, retry+1, queueWait)
					}
					return nil, err
				}
			}
			lease := &OpenAIWSConnLease{InternalPool: p, InternalAccountID: accountID, Conn: best, ConnPick: connPick, InternalReused: true}
			p.Metrics.InternalAcquireReuseTotal.Add(1)
			p.recordLastSuccessfulAcquire(accountID, acquireGeneration, req)
			p.EnsureTargetIdleAsync(accountID)
			return lease, nil
		} else if best != nil {
			p.dropDeadConnLocked(ap, best, &evicted)
		}
		if routingAffinity == "" || len(ap.Conns)+ap.Creating >= effectiveMaxConns {
			for _, conn := range ap.Conns {
				if conn == nil || conn == best || !conn.matchesHandshakeCompatibility(compatibility) {
					continue
				}
				if conn.TryAcquire() {
					connPick := time.Since(pickStartedAt)
					p.RecordConnPickDuration(connPick)
					ap.Mu.Unlock()
					CloseOpenAIWSConns(evicted)
					if p.ShouldHealthCheckConn(conn) {
						if err := conn.InternalPingWithTimeout(OpenAIWSConnHealthCheckTO); err != nil {
							conn.InternalClose()
							p.EvictConn(accountID, conn.Id)
							if retry < 1 {
								return p.InternalAcquire(ctx, req, retry+1, queueWait)
							}
							return nil, err
						}
					}
					lease := &OpenAIWSConnLease{InternalPool: p, InternalAccountID: accountID, Conn: conn, ConnPick: connPick, InternalReused: true}
					p.Metrics.InternalAcquireReuseTotal.Add(1)
					p.recordLastSuccessfulAcquire(accountID, acquireGeneration, req)
					p.EnsureTargetIdleAsync(accountID)
					return lease, nil
				}
				p.dropDeadConnLocked(ap, conn, &evicted)
			}
		}
	}

	if !req.ForceNewConn && len(ap.Conns)+ap.Creating >= effectiveMaxConns {
		affine := p.pickLeastBusyConnWithRoutingAffinityLocked(ap, compatibility, routingAffinity)
		if idle := p.pickOldestIdleConnWithoutHandshakeCompatibilityLocked(ap, compatibility); idle != nil {
			delete(ap.Conns, idle.Id)
			evicted = append(evicted, idle)
			p.Metrics.scaleDownTotal.Add(1)
		} else if affine == nil {
			compatible := p.pickLeastBusyConnLocked(ap, "", compatibility)
			if compatible != nil {
				// Capacity is full and every compatible connection is busy. The
				// hint remains soft here: queue on a compatible connection below.
				goto acquireAtCapacity
			}
			hasConnection := false
			for _, conn := range ap.Conns {
				if conn != nil {
					hasConnection = true
					break
				}
			}
			if !hasConnection && ap.Creating == 0 {
				ap.Mu.Unlock()
				CloseOpenAIWSConns(evicted)
				return nil, svc_contracts.ErrOpenAIWSConnClosed
			}
			changedCh := ap.changeChannelLocked()
			ap.Mu.Unlock()
			CloseOpenAIWSConns(evicted)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-changedCh:
				goto retryAcquire
			}
		}
	}

	if req.ForceNewConn && len(ap.Conns)+ap.Creating >= effectiveMaxConns {
		if idle := p.PickOldestIdleConnLocked(ap); idle != nil {
			delete(ap.Conns, idle.Id)
			evicted = append(evicted, idle)
			p.Metrics.scaleDownTotal.Add(1)
		}
	}

	if len(ap.Conns)+ap.Creating < effectiveMaxConns {
		connPick := time.Since(pickStartedAt)
		p.RecordConnPickDuration(connPick)
		ap.Creating++
		ap.Mu.Unlock()
		CloseOpenAIWSConns(evicted)

		conn, dialErr := p.dialConn(ctx, req)

		ap = p.GetOrCreateAccountPool(accountID)
		ap.Mu.Lock()
		ap.Creating--
		if ap.Generation != acquireGeneration {
			ap.SignalChangedLocked()
			ap.Mu.Unlock()
			if conn != nil {
				conn.InternalClose()
			}
			if retry < 1 {
				return p.InternalAcquire(ctx, req, retry+1, queueWait)
			}
			return nil, svc_contracts.ErrOpenAIWSConnClosed
		}
		if dialErr != nil {
			ap.PrewarmFails++
			ap.PrewarmFailAt = time.Now()
			ap.SignalChangedLocked()
			ap.Mu.Unlock()
			return nil, dialErr
		}
		// Claim the freshly dialed connection before publishing it. Otherwise a
		// topology waiter awakened below can take the free semaphore first and
		// make the caller that paid for the dial queue behind it.
		if !conn.TryAcquire() {
			ap.SignalChangedLocked()
			ap.Mu.Unlock()
			conn.InternalClose()
			return nil, svc_contracts.ErrOpenAIWSConnClosed
		}
		ap.Conns[conn.Id] = conn
		ap.PrewarmFails = 0
		ap.PrewarmFailAt = time.Time{}
		// Wake acquires that observed creating>0 with no compatible connection.
		// Without this signal they can remain asleep until the new lease is
		// released, even though the pool topology already changed.
		ap.SignalChangedLocked()
		ap.Mu.Unlock()
		p.Metrics.acquireCreateTotal.Add(1)
		lease := &OpenAIWSConnLease{InternalPool: p, InternalAccountID: accountID, Conn: conn, ConnPick: connPick}
		p.recordLastSuccessfulAcquire(accountID, acquireGeneration, req)
		p.EnsureTargetIdleAsync(accountID)
		return lease, nil
	}

	if req.ForceNewConn {
		p.RecordConnPickDuration(time.Since(pickStartedAt))
		ap.Mu.Unlock()
		CloseOpenAIWSConns(evicted)
		return nil, svc_contracts.ErrOpenAIWSConnQueueFull
	}

acquireAtCapacity:
	target := p.pickLeastBusyConnLocked(ap, req.PreferredConnID, compatibility)
	connPick := time.Since(pickStartedAt)
	p.RecordConnPickDuration(connPick)
	if target == nil {
		ap.Mu.Unlock()
		CloseOpenAIWSConns(evicted)
		return nil, svc_contracts.ErrOpenAIWSConnClosed
	}
	if int(target.Waiters.Load()) >= p.QueueLimitPerConn() {
		ap.Mu.Unlock()
		CloseOpenAIWSConns(evicted)
		return nil, svc_contracts.ErrOpenAIWSConnQueueFull
	}
	target.Waiters.Add(1)
	// 排队时不只等这一条连接的令牌：账号池任何容量变化（别的连接释放、被剔除、
	// 新拨号完成）都会唤醒等待者回到 retryAcquire 重新选择。变更通道必须在锁内取，
	// 否则会漏掉解锁到开始等待之间的信号。
	changedCh := ap.changeChannelLocked()
	ap.Mu.Unlock()
	CloseOpenAIWSConns(evicted)
	waitStart := time.Now()
	if !queueWait.queued {
		queueWait.queued = true
		p.Metrics.acquireQueueWaitTotal.Add(1)
	}

	waitErr := target.acquireOrPoolChanged(ctx, changedCh)
	target.Waiters.Add(-1)
	queueWait.total += time.Since(waitStart)
	if waitErr != nil {
		if errors.Is(waitErr, svc_contracts.ErrOpenAIWSPoolChanged) {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			queueWait.rewoken = true
			goto retryAcquire
		}
		if errors.Is(waitErr, svc_contracts.ErrOpenAIWSConnClosed) {
			p.EvictConn(accountID, target.Id)
			if retry < 1 {
				return p.InternalAcquire(ctx, req, retry+1, queueWait)
			}
		}
		return nil, waitErr
	}
	if p.ShouldHealthCheckConn(target) {
		if err := target.InternalPingWithTimeout(OpenAIWSConnHealthCheckTO); err != nil {
			target.InternalRelease()
			target.InternalClose()
			p.EvictConn(accountID, target.Id)
			if retry < 1 {
				return p.InternalAcquire(ctx, req, retry+1, queueWait)
			}
			return nil, err
		}
	}

	lease := &OpenAIWSConnLease{InternalPool: p, InternalAccountID: accountID, Conn: target, ConnPick: connPick, InternalReused: true}
	p.Metrics.InternalAcquireReuseTotal.Add(1)
	p.recordLastSuccessfulAcquire(accountID, acquireGeneration, req)
	p.EnsureTargetIdleAsync(accountID)
	return lease, nil
}

func (p *OpenAIWSConnPool) RecordConnPickDuration(duration time.Duration) {
	if p == nil {
		return
	}
	if duration < 0 {
		duration = 0
	}
	p.Metrics.InternalConnPickTotal.Add(1)
	p.Metrics.connPickMs.Add(duration.Milliseconds())
}

func (p *OpenAIWSConnPool) recordLastSuccessfulAcquire(accountID int64, generation uint64, req OpenAIWSAcquireRequest) {
	if p == nil || accountID <= 0 {
		return
	}
	ap, ok := p.GetAccountPool(accountID)
	if !ok || ap == nil {
		return
	}
	ap.Mu.Lock()
	if ap.Generation != generation {
		ap.Mu.Unlock()
		return
	}
	ap.LastAcquire = CloneOpenAIWSAcquireRequestPtr(&req)
	ap.Mu.Unlock()
}

func (p *OpenAIWSConnPool) PickOldestIdleConnLocked(ap *OpenAIWSAccountPool) *OpenAIWSConn {
	if ap == nil || len(ap.Conns) == 0 {
		return nil
	}
	var oldest *OpenAIWSConn
	for _, conn := range ap.Conns {
		if conn == nil || conn.IsLeased() || conn.Waiters.Load() > 0 || p.isConnPinnedLocked(ap, conn.Id) {
			continue
		}
		if oldest == nil || conn.InternalLastUsedAt().Before(oldest.InternalLastUsedAt()) {
			oldest = conn
		}
	}
	return oldest
}

func (p *OpenAIWSConnPool) pickOldestIdleConnWithoutHandshakeCompatibilityLocked(
	ap *OpenAIWSAccountPool,
	compatibility OpenAIWSHandshakeCompatibilityKey,
) *OpenAIWSConn {
	if ap == nil || len(ap.Conns) == 0 {
		return nil
	}
	var oldest *OpenAIWSConn
	for _, conn := range ap.Conns {
		if conn == nil ||
			conn.matchesHandshakeCompatibility(compatibility) ||
			conn.IsLeased() || conn.Waiters.Load() > 0 || p.isConnPinnedLocked(ap, conn.Id) {
			continue
		}
		if oldest == nil || conn.InternalLastUsedAt().Before(oldest.InternalLastUsedAt()) {
			oldest = conn
		}
	}
	return oldest
}

func (p *OpenAIWSConnPool) GetOrCreateAccountPool(accountID int64) *OpenAIWSAccountPool {
	if p == nil || accountID <= 0 {
		return nil
	}
	if existing, ok := p.InternalAccounts.Load(accountID); ok {
		if ap, typed := existing.(*OpenAIWSAccountPool); typed && ap != nil {
			return ap
		}
	}
	ap := &OpenAIWSAccountPool{
		Conns:       make(map[string]*OpenAIWSConn),
		PinnedConns: make(map[string]int),
		changedCh:   make(chan struct{}),
	}
	actual, _ := p.InternalAccounts.LoadOrStore(accountID, ap)
	if typed, ok := actual.(*OpenAIWSAccountPool); ok && typed != nil {
		return typed
	}
	return ap
}

// ensureAccountPoolLocked 兼容旧调用。
func (p *OpenAIWSConnPool) EnsureAccountPoolLocked(accountID int64) *OpenAIWSAccountPool {
	return p.GetOrCreateAccountPool(accountID)
}

func (p *OpenAIWSConnPool) GetAccountPool(accountID int64) (*OpenAIWSAccountPool, bool) {
	if p == nil || accountID <= 0 {
		return nil, false
	}
	value, ok := p.InternalAccounts.Load(accountID)
	if !ok || value == nil {
		return nil, false
	}
	ap, typed := value.(*OpenAIWSAccountPool)
	return ap, typed && ap != nil
}

func (p *OpenAIWSConnPool) notifyAccountPoolChanged(accountID int64) {
	ap, ok := p.GetAccountPool(accountID)
	if !ok || ap == nil {
		return
	}
	ap.Mu.Lock()
	ap.SignalChangedLocked()
	ap.Mu.Unlock()
}

func (p *OpenAIWSConnPool) isConnPinnedLocked(ap *OpenAIWSAccountPool, connID string) bool {
	if ap == nil || connID == "" || len(ap.PinnedConns) == 0 {
		return false
	}
	return ap.PinnedConns[connID] > 0
}

func (p *OpenAIWSConnPool) CleanupAccountLocked(ap *OpenAIWSAccountPool, now time.Time, maxConns int) []*OpenAIWSConn {
	if ap == nil {
		return nil
	}
	maxAge := p.maxConnAge()

	evicted := make([]*OpenAIWSConn, 0)
	for id, conn := range ap.Conns {
		if conn == nil {
			delete(ap.Conns, id)
			if len(ap.PinnedConns) > 0 {
				delete(ap.PinnedConns, id)
			}
			continue
		}
		if conn.IsClosed() || conn.IsUnusable() {
			delete(ap.Conns, id)
			if len(ap.PinnedConns) > 0 {
				delete(ap.PinnedConns, id)
			}
			evicted = append(evicted, conn)
			continue
		}
		if p.isConnPinnedLocked(ap, id) {
			continue
		}
		if !conn.IsLeased() && conn.Waiters.Load() == 0 &&
			!conn.InternalSupportsIdlePingWithoutReader() &&
			conn.IdleDuration(now) >= OpenAIWSConnIdleRecycleAfter {
			delete(ap.Conns, id)
			if len(ap.PinnedConns) > 0 {
				delete(ap.PinnedConns, id)
			}
			evicted = append(evicted, conn)
			p.Metrics.scaleDownTotal.Add(1)
			continue
		}
		if maxAge > 0 && !conn.IsLeased() && conn.Age(now) > maxAge {
			delete(ap.Conns, id)
			if len(ap.PinnedConns) > 0 {
				delete(ap.PinnedConns, id)
			}
			evicted = append(evicted, conn)
		}
	}

	if maxConns <= 0 {
		maxConns = p.MaxConnsHardCap()
	}
	maxIdle := p.MaxIdlePerAccount()
	if maxIdle < 0 || maxIdle > maxConns {
		maxIdle = maxConns
	}
	if maxIdle >= 0 && len(ap.Conns) > maxIdle {
		idleConns := make([]*OpenAIWSConn, 0, len(ap.Conns))
		for id, conn := range ap.Conns {
			if conn == nil {
				delete(ap.Conns, id)
				if len(ap.PinnedConns) > 0 {
					delete(ap.PinnedConns, id)
				}
				continue
			}
			// 有等待者的连接不能在清理阶段被淘汰，否则等待中的 acquire 会收到 closed 错误。
			if conn.IsLeased() || conn.Waiters.Load() > 0 || p.isConnPinnedLocked(ap, conn.Id) {
				continue
			}
			idleConns = append(idleConns, conn)
		}
		sort.SliceStable(idleConns, func(i, j int) bool {
			return idleConns[i].InternalLastUsedAt().Before(idleConns[j].InternalLastUsedAt())
		})
		redundant := len(ap.Conns) - maxIdle
		if redundant > len(idleConns) {
			redundant = len(idleConns)
		}
		for i := 0; i < redundant; i++ {
			conn := idleConns[i]
			delete(ap.Conns, conn.Id)
			if len(ap.PinnedConns) > 0 {
				delete(ap.PinnedConns, conn.Id)
			}
			evicted = append(evicted, conn)
		}
		if redundant > 0 {
			p.Metrics.scaleDownTotal.Add(int64(redundant))
		}
	}
	if len(evicted) > 0 {
		ap.SignalChangedLocked()
	}

	return evicted
}

func (p *OpenAIWSConnPool) pickLeastBusyConnLocked(
	ap *OpenAIWSAccountPool,
	preferredConnID string,
	compatibility OpenAIWSHandshakeCompatibilityKey,
) *OpenAIWSConn {
	if ap == nil || len(ap.Conns) == 0 {
		return nil
	}
	preferredConnID = stringsTrim(preferredConnID)
	if preferredConnID != "" {
		if conn, ok := ap.Conns[preferredConnID]; ok && conn.matchesHandshakeCompatibility(compatibility) {
			return conn
		}
	}
	var best *OpenAIWSConn
	var bestWaiters int32
	var bestLastUsed time.Time
	for _, conn := range ap.Conns {
		if conn == nil || !conn.matchesHandshakeCompatibility(compatibility) {
			continue
		}
		waiters := conn.Waiters.Load()
		lastUsed := conn.InternalLastUsedAt()
		if best == nil ||
			waiters < bestWaiters ||
			(waiters == bestWaiters && lastUsed.Before(bestLastUsed)) {
			best = conn
			bestWaiters = waiters
			bestLastUsed = lastUsed
		}
	}
	return best
}

func (p *OpenAIWSConnPool) pickLeastBusyConnWithRoutingAffinityLocked(
	ap *OpenAIWSAccountPool,
	compatibility OpenAIWSHandshakeCompatibilityKey,
	routingAffinity string,
) *OpenAIWSConn {
	if ap == nil || len(ap.Conns) == 0 {
		return nil
	}
	var best *OpenAIWSConn
	var bestWaiters int32
	var bestLastUsed time.Time
	for _, conn := range ap.Conns {
		if conn == nil ||
			!conn.matchesHandshakeCompatibility(compatibility) ||
			!conn.matchesRoutingAffinity(routingAffinity) {
			continue
		}
		waiters := conn.Waiters.Load()
		lastUsed := conn.InternalLastUsedAt()
		if best == nil ||
			waiters < bestWaiters ||
			(waiters == bestWaiters && lastUsed.Before(bestLastUsed)) {
			best = conn
			bestWaiters = waiters
			bestLastUsed = lastUsed
		}
	}
	return best
}

func AccountPoolLoadLocked(ap *OpenAIWSAccountPool) (inflight int, waiters int) {
	if ap == nil {
		return 0, 0
	}
	for _, conn := range ap.Conns {
		if conn == nil {
			continue
		}
		if conn.IsLeased() {
			inflight++
		}
		waiters += int(conn.Waiters.Load())
	}
	return inflight, waiters
}

// AccountPoolLoad 返回指定账号连接池的并发与排队快照。
func (p *OpenAIWSConnPool) AccountPoolLoad(accountID int64) (inflight int, waiters int, conns int) {
	if p == nil || accountID <= 0 {
		return 0, 0, 0
	}
	ap, ok := p.GetAccountPool(accountID)
	if !ok || ap == nil {
		return 0, 0, 0
	}
	ap.Mu.Lock()
	defer ap.Mu.Unlock()
	inflight, waiters = AccountPoolLoadLocked(ap)
	return inflight, waiters, len(ap.Conns)
}

func (p *OpenAIWSConnPool) EnsureTargetIdleAsync(accountID int64) {
	if p == nil || accountID <= 0 {
		return
	}

	var req OpenAIWSAcquireRequest
	generation := uint64(0)
	need := 0
	ap, ok := p.GetAccountPool(accountID)
	if !ok || ap == nil {
		return
	}
	ap.Mu.Lock()
	defer ap.Mu.Unlock()
	if ap.LastAcquire == nil {
		return
	}
	if ap.PrewarmActive {
		return
	}
	now := time.Now()
	if !ap.prewarmUntil.IsZero() && now.Before(ap.prewarmUntil) {
		return
	}
	if p.ShouldSuppressPrewarmLocked(ap, now) {
		return
	}
	effectiveMaxConns := p.MaxConnsHardCap()
	if ap.LastAcquire != nil && ap.LastAcquire.Account != nil {
		effectiveMaxConns = p.EffectiveMaxConnsByAccount(ap.LastAcquire.Account)
	}
	target := p.TargetConnCountLocked(ap, effectiveMaxConns)
	current := len(ap.Conns) + ap.Creating
	if current >= target {
		return
	}
	need = target - current
	if need <= 0 {
		return
	}
	req = cloneOpenAIWSAcquireRequest(*ap.LastAcquire)
	generation = ap.Generation
	ap.PrewarmActive = true
	if cooldown := p.PrewarmCooldown(); cooldown > 0 {
		ap.prewarmUntil = now.Add(cooldown)
	}
	ap.Creating += need
	p.Metrics.scaleUpTotal.Add(int64(need))

	go p.PrewarmConns(accountID, req, need, generation)
}

func (p *OpenAIWSConnPool) TargetConnCountLocked(ap *OpenAIWSAccountPool, maxConns int) int {
	if ap == nil {
		return 0
	}

	if maxConns <= 0 {
		return 0
	}

	minIdle := p.MinIdlePerAccount()
	if minIdle < 0 {
		minIdle = 0
	}
	if minIdle > maxConns {
		minIdle = maxConns
	}

	inflight, waiters := AccountPoolLoadLocked(ap)
	utilization := p.TargetUtilization()
	demand := inflight + waiters
	if demand <= 0 {
		return minIdle
	}

	target := 1
	if demand > 1 {
		target = int(math.Ceil(float64(demand) / utilization))
	}
	if waiters > 0 && target < len(ap.Conns)+1 {
		target = len(ap.Conns) + 1
	}
	if target < minIdle {
		target = minIdle
	}
	if target > maxConns {
		target = maxConns
	}
	return target
}

func (p *OpenAIWSConnPool) PrewarmConns(accountID int64, req OpenAIWSAcquireRequest, total int, generations ...uint64) {
	generation := uint64(0)
	if len(generations) > 0 {
		generation = generations[0]
	}
	staleTarget := false
	defer func() {
		if ap, ok := p.GetAccountPool(accountID); ok && ap != nil {
			ap.Mu.Lock()
			ap.PrewarmActive = false
			ap.SignalChangedLocked()
			ap.Mu.Unlock()
		}
		if staleTarget {
			// A newer acquire arrived while the old dial was in flight. Re-run
			// target selection only after clearing prewarmActive so the latest
			// beta/hint target can fill the idle budget.
			p.EnsureTargetIdleAsync(accountID)
		}
	}()

	for i := 0; i < total; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), p.DialTimeout()+openAIWSConnPrewarmExtraDelay)
		conn, err := p.dialConn(ctx, req)
		cancel()

		ap, ok := p.GetAccountPool(accountID)
		if !ok || ap == nil {
			if conn != nil {
				conn.InternalClose()
			}
			return
		}
		ap.Mu.Lock()
		if ap.Creating > 0 {
			ap.Creating--
		}
		if err != nil {
			ap.PrewarmFails++
			ap.PrewarmFailAt = time.Now()
			ap.SignalChangedLocked()
			ap.Mu.Unlock()
			continue
		}
		if ap.Generation != generation || ap.LastAcquire == nil {
			ap.Mu.Unlock()
			conn.InternalClose()
			continue
		}
		if !sameOpenAIWSPrewarmTarget(req, *ap.LastAcquire) {
			staleTarget = true
			ap.SignalChangedLocked()
			ap.Mu.Unlock()
			conn.InternalClose()
			continue
		}
		if len(ap.Conns) >= p.EffectiveMaxConnsByAccount(req.Account) {
			ap.SignalChangedLocked()
			ap.Mu.Unlock()
			conn.InternalClose()
			continue
		}
		ap.Conns[conn.Id] = conn
		ap.PrewarmFails = 0
		ap.PrewarmFailAt = time.Time{}
		ap.SignalChangedLocked()
		ap.Mu.Unlock()
	}
}

// ClearAccount closes all pooled connections and discards delayed prewarm
// state for one account. The generation guard prevents an in-flight prewarm
// started before credential recovery from re-entering the pool afterwards.
func (p *OpenAIWSConnPool) ClearAccount(accountID int64) {
	if p == nil || accountID <= 0 {
		return
	}
	ap, ok := p.GetAccountPool(accountID)
	if !ok || ap == nil {
		return
	}
	ap.Mu.Lock()
	ap.Generation++
	conns := make([]*OpenAIWSConn, 0, len(ap.Conns))
	for id, conn := range ap.Conns {
		delete(ap.Conns, id)
		delete(ap.PinnedConns, id)
		if conn != nil {
			conns = append(conns, conn)
		}
	}
	ap.LastAcquire = nil
	ap.prewarmUntil = time.Time{}
	ap.PrewarmFails = 0
	ap.PrewarmFailAt = time.Time{}
	ap.SignalChangedLocked()
	ap.Mu.Unlock()
	CloseOpenAIWSConns(conns)
}

// dropDeadConnLocked 在池锁内把已关闭或已判脏的连接移出账号池并释放容量，
// 连接本身交给调用方在解锁后关闭。
func (p *OpenAIWSConnPool) dropDeadConnLocked(ap *OpenAIWSAccountPool, conn *OpenAIWSConn, evicted *[]*OpenAIWSConn) bool {
	if ap == nil || conn == nil || (!conn.IsClosed() && !conn.IsUnusable()) {
		return false
	}
	if _, exists := ap.Conns[conn.Id]; !exists {
		return false
	}
	delete(ap.Conns, conn.Id)
	if len(ap.PinnedConns) > 0 {
		delete(ap.PinnedConns, conn.Id)
	}
	ap.SignalChangedLocked()
	*evicted = append(*evicted, conn)
	return true
}

func (p *OpenAIWSConnPool) EvictConn(accountID int64, connID string) {
	if p == nil || accountID <= 0 || stringsTrim(connID) == "" {
		return
	}
	var conn *OpenAIWSConn
	ap, ok := p.GetAccountPool(accountID)
	if ok && ap != nil {
		ap.Mu.Lock()
		if c, exists := ap.Conns[connID]; exists {
			conn = c
			delete(ap.Conns, connID)
			if len(ap.PinnedConns) > 0 {
				delete(ap.PinnedConns, connID)
			}
			ap.SignalChangedLocked()
		}
		ap.Mu.Unlock()
	}
	if conn != nil {
		conn.InternalClose()
	}
}

func (p *OpenAIWSConnPool) PinConn(accountID int64, connID string) bool {
	if p == nil || accountID <= 0 {
		return false
	}
	connID = stringsTrim(connID)
	if connID == "" {
		return false
	}
	ap, ok := p.GetAccountPool(accountID)
	if !ok || ap == nil {
		return false
	}
	ap.Mu.Lock()
	defer ap.Mu.Unlock()
	if _, exists := ap.Conns[connID]; !exists {
		return false
	}
	if ap.PinnedConns == nil {
		ap.PinnedConns = make(map[string]int)
	}
	ap.PinnedConns[connID]++
	return true
}

func (p *OpenAIWSConnPool) UnpinConn(accountID int64, connID string) {
	if p == nil || accountID <= 0 {
		return
	}
	connID = stringsTrim(connID)
	if connID == "" {
		return
	}
	ap, ok := p.GetAccountPool(accountID)
	if !ok || ap == nil {
		return
	}
	ap.Mu.Lock()
	defer ap.Mu.Unlock()
	if len(ap.PinnedConns) == 0 {
		return
	}
	count := ap.PinnedConns[connID]
	if count <= 1 {
		delete(ap.PinnedConns, connID)
		ap.SignalChangedLocked()
		return
	}
	ap.PinnedConns[connID] = count - 1
	ap.SignalChangedLocked()
}

func (p *OpenAIWSConnPool) dialConn(ctx context.Context, req OpenAIWSAcquireRequest) (*OpenAIWSConn, error) {
	if p == nil || p.ClientDialer == nil {
		return nil, errors.New("openai ws client dialer is nil")
	}
	headers := svc_contracts.CloneHeader(req.Headers)
	var err error
	if req.HeadersFactory != nil {
		headers, err = req.HeadersFactory(ctx, headers)
		if err != nil {
			return nil, err
		}
	}
	conn, status, handshakeHeaders, err := p.ClientDialer.Dial(ctx, req.WSURL, headers, req.ProxyURL)
	if err != nil {
		var handshakeErr *svc_contracts.OpenAIWSHandshakeError
		var responseBody []byte
		if errors.As(err, &handshakeErr) && handshakeErr != nil {
			responseBody = append([]byte(nil), handshakeErr.Body...)
		}
		return nil, &OpenAIWSDialError{
			StatusCode:      status,
			ResponseHeaders: svc_contracts.CloneHeader(handshakeHeaders),
			ResponseBody:    responseBody,
			Err:             err,
		}
	}
	if conn == nil {
		return nil, &OpenAIWSDialError{
			StatusCode:      status,
			ResponseHeaders: svc_contracts.CloneHeader(handshakeHeaders),
			Err:             errors.New("openai ws dialer returned nil connection"),
		}
	}
	id := p.NextConnID(req.Account.ID)
	pooledConn := NewOpenAIWSConn(id, req.Account.ID, conn, handshakeHeaders)
	accountID := req.Account.ID
	evict := func() { p.EvictConn(accountID, id) }
	pooledConn.onPeerClosed.Store(&evict)
	pooledConn.HandshakeCompatibility = NormalizeOpenAIWSHandshakeCompatibility(req.Account, req.Headers)
	pooledConn.RoutingAffinity = NormalizeOpenAIWSRoutingAffinity(req.Headers)
	return pooledConn, nil
}

func (p *OpenAIWSConnPool) NextConnID(accountID int64) string {
	seq := p.seq.Add(1)
	buf := make([]byte, 0, 32)
	buf = append(buf, "oa_ws_"...)
	buf = strconv.AppendInt(buf, accountID, 10)
	buf = append(buf, '_')
	buf = strconv.AppendUint(buf, seq, 10)
	return string(buf)
}

func (p *OpenAIWSConnPool) ShouldHealthCheckConn(conn *OpenAIWSConn) bool {
	if conn == nil || !conn.InternalSupportsIdlePingWithoutReader() {
		return false
	}
	// 有读循环的连接能即时感知上游关闭，半开探测已由后台巡检覆盖，借出前不再多付一个往返。
	if conn.HasReaderLoop() {
		return false
	}
	return conn.IdleDuration(time.Now()) >= OpenAIWSConnHealthCheckIdle
}

func (p *OpenAIWSConnPool) MaxConnsHardCap() int {
	if p != nil && p.Cfg != nil && p.Cfg.Gateway.OpenAIWS.MaxConnsPerAccount > 0 {
		return p.Cfg.Gateway.OpenAIWS.MaxConnsPerAccount
	}
	return 8
}

func (p *OpenAIWSConnPool) DynamicMaxConnsEnabled() bool {
	if p != nil && p.Cfg != nil {
		return p.Cfg.Gateway.OpenAIWS.DynamicMaxConnsByAccountConcurrencyEnabled
	}
	return false
}

func (p *OpenAIWSConnPool) modeRouterV2Enabled() bool {
	if p != nil && p.Cfg != nil {
		return p.Cfg.Gateway.OpenAIWS.ModeRouterV2Enabled
	}
	return false
}

func (p *OpenAIWSConnPool) MaxConnsFactorByAccount(account *svc_contracts.Account) float64 {
	if p == nil || p.Cfg == nil || account == nil {
		return 1.0
	}
	switch account.Type {
	case svc_contracts.AccountTypeOAuth:
		if p.Cfg.Gateway.OpenAIWS.OAuthMaxConnsFactor > 0 {
			return p.Cfg.Gateway.OpenAIWS.OAuthMaxConnsFactor
		}
	case svc_contracts.AccountTypeAPIKey:
		if p.Cfg.Gateway.OpenAIWS.APIKeyMaxConnsFactor > 0 {
			return p.Cfg.Gateway.OpenAIWS.APIKeyMaxConnsFactor
		}
	}
	return 1.0
}

func (p *OpenAIWSConnPool) EffectiveMaxConnsByAccount(account *svc_contracts.Account) int {
	hardCap := p.MaxConnsHardCap()
	if hardCap <= 0 {
		return 0
	}
	if p.modeRouterV2Enabled() && account != nil && account.Concurrency <= 0 {
		return 0
	}
	if account == nil || !p.DynamicMaxConnsEnabled() {
		return hardCap
	}
	if account.Concurrency <= 0 {
		// 0/-1 等“无限制”并发场景下，仍由全局硬上限兜底。
		return hardCap
	}
	factor := p.MaxConnsFactorByAccount(account)
	if factor <= 0 {
		factor = 1.0
	}
	effective := int(math.Ceil(float64(account.Concurrency) * factor))
	if effective < 1 {
		effective = 1
	}
	if effective > hardCap {
		effective = hardCap
	}
	return effective
}

func (p *OpenAIWSConnPool) MinIdlePerAccount() int {
	if p != nil && p.Cfg != nil && p.Cfg.Gateway.OpenAIWS.MinIdlePerAccount >= 0 {
		return p.Cfg.Gateway.OpenAIWS.MinIdlePerAccount
	}
	return 0
}

func (p *OpenAIWSConnPool) MaxIdlePerAccount() int {
	if p != nil && p.Cfg != nil && p.Cfg.Gateway.OpenAIWS.MaxIdlePerAccount >= 0 {
		return p.Cfg.Gateway.OpenAIWS.MaxIdlePerAccount
	}
	return 4
}

func (p *OpenAIWSConnPool) maxConnAge() time.Duration {
	return openAIWSConnMaxAge
}

func (p *OpenAIWSConnPool) QueueLimitPerConn() int {
	if p != nil && p.Cfg != nil && p.Cfg.Gateway.OpenAIWS.QueueLimitPerConn > 0 {
		return p.Cfg.Gateway.OpenAIWS.QueueLimitPerConn
	}
	return 256
}

func (p *OpenAIWSConnPool) TargetUtilization() float64 {
	if p != nil && p.Cfg != nil {
		ratio := p.Cfg.Gateway.OpenAIWS.PoolTargetUtilization
		if ratio > 0 && ratio <= 1 {
			return ratio
		}
	}
	return 0.7
}

func (p *OpenAIWSConnPool) PrewarmCooldown() time.Duration {
	if p != nil && p.Cfg != nil && p.Cfg.Gateway.OpenAIWS.PrewarmCooldownMS > 0 {
		return time.Duration(p.Cfg.Gateway.OpenAIWS.PrewarmCooldownMS) * time.Millisecond
	}
	return 0
}

func (p *OpenAIWSConnPool) ShouldSuppressPrewarmLocked(ap *OpenAIWSAccountPool, now time.Time) bool {
	if ap == nil {
		return true
	}
	if ap.PrewarmFails <= 0 {
		return false
	}
	if ap.PrewarmFailAt.IsZero() {
		ap.PrewarmFails = 0
		return false
	}
	if now.Sub(ap.PrewarmFailAt) > OpenAIWSPrewarmFailureWindow {
		ap.PrewarmFails = 0
		ap.PrewarmFailAt = time.Time{}
		return false
	}
	return ap.PrewarmFails >= OpenAIWSPrewarmFailureSuppress
}

func (p *OpenAIWSConnPool) DialTimeout() time.Duration {
	if p != nil && p.Cfg != nil && p.Cfg.Gateway.OpenAIWS.DialTimeoutSeconds > 0 {
		return time.Duration(p.Cfg.Gateway.OpenAIWS.DialTimeoutSeconds) * time.Second
	}
	return 10 * time.Second
}

func cloneOpenAIWSAcquireRequest(req OpenAIWSAcquireRequest) OpenAIWSAcquireRequest {
	copied := req
	copied.Headers = svc_contracts.CloneHeader(req.Headers)
	copied.WSURL = stringsTrim(req.WSURL)
	copied.ProxyURL = stringsTrim(req.ProxyURL)
	copied.PreferredConnID = stringsTrim(req.PreferredConnID)
	return copied
}

func CloneOpenAIWSAcquireRequestPtr(req *OpenAIWSAcquireRequest) *OpenAIWSAcquireRequest {
	if req == nil {
		return nil
	}
	copied := cloneOpenAIWSAcquireRequest(*req)
	return &copied
}

func sameOpenAIWSPrewarmTarget(a, b OpenAIWSAcquireRequest) bool {
	return stringsTrim(a.WSURL) == stringsTrim(b.WSURL) &&
		stringsTrim(a.ProxyURL) == stringsTrim(b.ProxyURL) &&
		NormalizeOpenAIWSHandshakeCompatibility(a.Account, a.Headers) == NormalizeOpenAIWSHandshakeCompatibility(b.Account, b.Headers)
}

func normalizeOpenAIWSBetaFeatures(headers http.Header) string {
	features := make(map[string]struct{})
	for name, values := range headers {
		if !strings.EqualFold(strings.TrimSpace(name), "x-codex-beta-features") {
			continue
		}
		for _, value := range values {
			for _, feature := range strings.Split(value, ",") {
				if feature = strings.TrimSpace(feature); feature != "" {
					features[feature] = struct{}{}
				}
			}
		}
	}
	if len(features) == 0 {
		return ""
	}
	normalized := make([]string, 0, len(features))
	for feature := range features {
		normalized = append(normalized, feature)
	}
	sort.Strings(normalized)
	return strings.Join(normalized, ",")
}

func NormalizeOpenAIWSHandshakeCompatibility(account *svc_contracts.Account, headers http.Header) OpenAIWSHandshakeCompatibilityKey {
	key := OpenAIWSHandshakeCompatibilityKey{
		betaFeatures: normalizeOpenAIWSBetaFeatures(headers),
	}
	mode := activeCodexFingerprintMode(account)
	if mode == svc_contracts.CodexFingerprintOff {
		return key
	}
	key.codexInstallationID = normalizeOpenAIWSStableIdentityHeader(headers, "x-codex-installation-id")
	if mode == svc_contracts.CodexFingerprintDevice {
		return key
	}
	key.sessionIDHyphen = normalizeOpenAIWSStableIdentityHeader(headers, "session-id")
	key.sessionIDUnderscore = normalizeOpenAIWSStableIdentityHeader(headers, "session_id")
	key.threadID = normalizeOpenAIWSStableIdentityHeader(headers, "thread-id")
	key.clientRequestID = normalizeOpenAIWSStableIdentityHeader(headers, "x-client-request-id")
	key.codexWindowID = normalizeOpenAIWSStableIdentityHeader(headers, "x-codex-window-id")
	return key
}

func activeCodexFingerprintMode(account *svc_contracts.Account) svc_contracts.CodexFingerprintMode {
	if account == nil || account.GetCodexFingerprintMode() == svc_contracts.CodexFingerprintOff {
		return svc_contracts.CodexFingerprintOff
	}
	if _, ok := svc_contracts.CodexFingerprintSeed(account.Extra); !ok {
		return svc_contracts.CodexFingerprintOff
	}
	return account.GetCodexFingerprintMode()
}

func normalizeOpenAIWSStableIdentityHeader(headers http.Header, name string) string {
	if headers == nil {
		return ""
	}
	return strings.TrimSpace(headers.Get(name))
}

func NormalizeOpenAIWSRoutingAffinity(headers http.Header) string {
	canonicalName := http.CanonicalHeaderKey(OpenAICodexRoutingHintHeader)
	if values, ok := headers[canonicalName]; ok {
		for _, value := range values {
			if value = strings.TrimSpace(value); value != "" {
				return value
			}
		}
	}

	variantNames := make([]string, 0)
	for name := range headers {
		if name != canonicalName && strings.EqualFold(strings.TrimSpace(name), OpenAICodexRoutingHintHeader) {
			variantNames = append(variantNames, name)
		}
	}
	sort.Strings(variantNames)
	for _, name := range variantNames {
		for _, value := range headers[name] {
			if value = strings.TrimSpace(value); value != "" {
				return value
			}
		}
	}
	return ""
}

func CloseOpenAIWSConns(conns []*OpenAIWSConn) {
	if len(conns) == 0 {
		return
	}
	for _, conn := range conns {
		if conn == nil {
			continue
		}
		conn.InternalClose()
	}
}

func stringsTrim(value string) string {
	return strings.TrimSpace(value)
}
