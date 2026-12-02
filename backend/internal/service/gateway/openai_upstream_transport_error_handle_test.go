//go:build unit

package gateway_test

import (
	context "context"
	errors "errors"
	fmt "fmt"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	tlsfingerprint "github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
	time "time"
)

// openaiTransportAccountRepoStub records SetTempUnschedulable calls. It embeds the
// (nil) AccountRepository interface so any other method call would panic — the
// helper under test must only touch SetTempUnschedulable. tempUnschedCall is shared
// with antigravity_internal500_penalty_test.go (same package).
type openaiTransportAccountRepoStub struct {
	svc_contracts.AccountRepository
	tempUnschedCalls []tempUnschedCall
}

func (r *openaiTransportAccountRepoStub) SetTempUnschedulable(_ context.Context, id int64, until time.Time, reason string) error {
	r.tempUnschedCalls = append(r.tempUnschedCalls, tempUnschedCall{accountID: id, until: until, reason: reason})
	return nil
}

func newOpenAITransportErrTestContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
	return c, rec
}

type failingOpenAIHTTPUpstream struct {
	err       error
	calls     int
	proxyURL  string
	proxyURLs []string
}

func (u *failingOpenAIHTTPUpstream) Do(_ *http.Request, proxyURL string, _ int64, _ int) (*http.Response, error) {
	u.calls++
	u.proxyURL = proxyURL
	u.proxyURLs = append(u.proxyURLs, proxyURL)
	return nil, u.err
}

func (u *failingOpenAIHTTPUpstream) DoWithTLS(_ *http.Request, proxyURL string, _ int64, _ int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	u.calls++
	u.proxyURL = proxyURL
	u.proxyURLs = append(u.proxyURLs, proxyURL)
	return nil, u.err
}

// A durable proxy/credential failure must (a) temporarily unschedule the account
// so it stops being hammered, and (b) return a failover error so the handler
// switches to a healthy account instead of writing a hard 502 itself.
func TestHandleOpenAIUpstreamTransportError_PersistentEvictsAndFailsOver(t *testing.T) {
	repo := &openaiTransportAccountRepoStub{}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: repo}
	proxyID := int64(10060)
	account := &svc_contracts.Account{
		ID:       4627,
		Name:     "proxy-expired",
		Platform: svc_contracts.PlatformOpenAI,
		ProxyID:  &proxyID,
		Proxy:    &svc_contracts.Proxy{ID: proxyID, Name: "wldsg82-ipv6-10060"},
	}
	c, rec := newOpenAITransportErrTestContext()

	before := time.Now()
	retErr := svc.HandleOpenAIUpstreamTransportError(context.Background(), c, account,
		errors.New(`Post "https://chatgpt.com/backend-api/codex/responses": socks connect tcp 85.255.176.68:12324->chatgpt.com:443: username/password authentication failed`), false)
	after := time.Now()

	// Failover error (handler will switch accounts), not a direct response.
	var fo *svc_gateway.UpstreamFailoverError
	require.True(t, errors.As(retErr, &fo), "persistent error must return *UpstreamFailoverError")
	require.Equal(t, http.StatusBadGateway, fo.StatusCode)

	// Persistent → account temporarily unscheduled for ~10min, reason carries cause.
	require.Len(t, repo.tempUnschedCalls, 1)
	require.Equal(t, int64(4627), repo.tempUnschedCalls[0].accountID)
	require.Contains(t, repo.tempUnschedCalls[0].reason, "authentication failed")
	require.True(t, repo.tempUnschedCalls[0].until.After(before.Add(svc_gateway.OpenAITransportErrorTempUnschedDuration-time.Second)))
	require.True(t, repo.tempUnschedCalls[0].until.Before(after.Add(svc_gateway.OpenAITransportErrorTempUnschedDuration+time.Second)))

	// Immediate in-memory effect so subsequent requests skip it before DB/cache catches up.
	require.True(t, svc.IsOpenAIAccountRuntimeBlocked(account))

	// Must NOT write a response body — the handler owns the (failover) response.
	require.Equal(t, 0, rec.Body.Len())

	rawEvents, ok := c.Get(svc_orchestration.OpsUpstreamErrorsKey)
	require.True(t, ok)
	events, ok := rawEvents.([]*svc_contracts.OpsUpstreamErrorEvent)
	require.True(t, ok)
	require.Len(t, events, 1)
	require.NotNil(t, events[0].ProxyID)
	require.Equal(t, proxyID, *events[0].ProxyID)
	require.Equal(t, "wldsg82-ipv6-10060", events[0].ProxyName)
}

// A transient blip should fail over but must NOT evict the account.
func TestHandleOpenAIUpstreamTransportError_TransientFailsOverWithoutEviction(t *testing.T) {
	repo := &openaiTransportAccountRepoStub{}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: repo}
	account := &svc_contracts.Account{ID: 99, Name: "flaky", Platform: svc_contracts.PlatformOpenAI}
	c, rec := newOpenAITransportErrTestContext()

	err := svc.HandleOpenAIUpstreamTransportError(context.Background(), c, account,
		errors.New(`Post "https://chatgpt.com/...": context deadline exceeded (Client.Timeout exceeded while awaiting headers)`), false)

	var fo *svc_gateway.UpstreamFailoverError
	require.True(t, errors.As(err, &fo), "transient error must return *UpstreamFailoverError")
	require.Equal(t, http.StatusBadGateway, fo.StatusCode)

	// Transient → do NOT evict.
	require.Empty(t, repo.tempUnschedCalls)
	require.False(t, svc.IsOpenAIAccountRuntimeBlocked(account))
	require.Equal(t, 0, rec.Body.Len())
}

// context.Canceled means the client disconnected — do NOT fail over to another
// account and do NOT temporarily evict this one.
func TestHandleOpenAIUpstreamTransportError_ContextCanceled_NoFailoverNoEviction(t *testing.T) {
	repo := &openaiTransportAccountRepoStub{}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: repo}
	account := &svc_contracts.Account{ID: 77, Name: "healthy", Platform: svc_contracts.PlatformOpenAI}
	c, rec := newOpenAITransportErrTestContext()

	err := svc.HandleOpenAIUpstreamTransportError(context.Background(), c, account,
		context.Canceled, false)

	// Must NOT be a failover error.
	var fo *svc_gateway.UpstreamFailoverError
	require.False(t, errors.As(err, &fo), "context.Canceled must NOT return *UpstreamFailoverError")
	require.NotNil(t, err, "must return a non-nil error")

	// Must NOT evict the account.
	require.Empty(t, repo.tempUnschedCalls, "context.Canceled must not trigger temp-unsched DB write")
	require.False(t, svc.IsOpenAIAccountRuntimeBlocked(account), "context.Canceled must not block account in-memory")

	// Must NOT write a response body.
	require.Equal(t, 0, rec.Body.Len())
}

// context.Canceled wrapped inside another error must also avoid failover.
func TestHandleOpenAIUpstreamTransportError_WrappedContextCanceled_NoFailover(t *testing.T) {
	repo := &openaiTransportAccountRepoStub{}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: repo}
	account := &svc_contracts.Account{ID: 78, Name: "healthy2", Platform: svc_contracts.PlatformOpenAI}
	c, _ := newOpenAITransportErrTestContext()

	wrapped := fmt.Errorf("http request failed: %w", context.Canceled)
	err := svc.HandleOpenAIUpstreamTransportError(context.Background(), c, account, wrapped, false)

	var fo *svc_gateway.UpstreamFailoverError
	require.False(t, errors.As(err, &fo), "wrapped context.Canceled must NOT return *UpstreamFailoverError")
	require.Empty(t, repo.tempUnschedCalls)
	require.False(t, svc.IsOpenAIAccountRuntimeBlocked(account))
}

// When accountRepo is nil (no DB), in-memory block must still happen but the
// success log "openai.account_temp_unscheduled_transport" must NOT fire (it
// would be misleading: the account is only blocked in memory, not persisted).
// We verify the in-memory block occurs and no DB call is made.
func TestTempUnscheduleOpenAITransportError_NilAccountRepo_InMemoryBlockOnly(t *testing.T) {
	// nil accountRepo → no DB write.
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: nil}
	account := &svc_contracts.Account{ID: 55, Name: "no-db", Platform: svc_contracts.PlatformOpenAI}

	svc.TempUnscheduleOpenAITransportError(context.Background(), account, "proxy refused")

	// In-memory block must still happen.
	require.True(t, svc.IsOpenAIAccountRuntimeBlocked(account),
		"in-memory block must apply even when accountRepo is nil")
}

// context.DeadlineExceeded is NOT special-cased — a slow upstream is worth failing over.
func TestHandleOpenAIUpstreamTransportError_DeadlineExceeded_StillFailsOver(t *testing.T) {
	repo := &openaiTransportAccountRepoStub{}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: repo}
	account := &svc_contracts.Account{ID: 79, Name: "slow", Platform: svc_contracts.PlatformOpenAI}
	c, _ := newOpenAITransportErrTestContext()

	err := svc.HandleOpenAIUpstreamTransportError(context.Background(), c, account,
		context.DeadlineExceeded, false)

	var fo *svc_gateway.UpstreamFailoverError
	require.True(t, errors.As(err, &fo), "context.DeadlineExceeded must still return *UpstreamFailoverError")
}

func TestForwardAsRawChatCompletions_TransportErrorFailsOver(t *testing.T) {
	repo := &openaiTransportAccountRepoStub{}
	upstream := &failingOpenAIHTTPUpstream{
		err: errors.New(`Post "https://opencode.ai/zen/v1/chat/completions": EOF`),
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo: repo,
		HttpUpstream:        upstream,
		Cfg: &config.Config{
			Security: config.SecurityConfig{
				URLAllowlist: config.URLAllowlistConfig{Enabled: false},
			},
		},
	}
	proxyID := int64(8001)
	proxy := &svc_contracts.Proxy{
		ID:       proxyID,
		Name:     "oxylabs-uk-8001",
		Protocol: "http",
		Host:     "proxy.example",
		Port:     8080,
	}
	account := &svc_contracts.Account{
		ID:          81,
		Name:        "oc-20053",
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "sk-test", "base_url": "https://opencode.ai/zen/v1"},
		ProxyID:     &proxyID,
		Proxy:       proxy,
	}
	c, rec := newOpenAITransportErrTestContext()
	body := []byte(`{"model":"deepseek-v4-flash-free","messages":[{"role":"user","content":"hello"}]}`)

	_, err := svc.ForwardAsRawChatCompletions(context.Background(), c, account, body, "")

	require.Equal(t, 1, upstream.calls)
	require.Equal(t, proxy.URL(), upstream.proxyURL)
	var fo *svc_gateway.UpstreamFailoverError
	require.True(t, errors.As(err, &fo), "transport error must trigger account failover")
	require.Equal(t, http.StatusBadGateway, fo.StatusCode)
	require.Empty(t, repo.tempUnschedCalls, "plain EOF is transient: fail over but do not evict")
	require.Equal(t, 0, rec.Body.Len(), "service must not write a hard 502 before handler can fail over")

	rawEvents, ok := c.Get(svc_orchestration.OpsUpstreamErrorsKey)
	require.True(t, ok)
	events, ok := rawEvents.([]*svc_contracts.OpsUpstreamErrorEvent)
	require.True(t, ok)
	require.Len(t, events, 1)
	require.NotNil(t, events[0].ProxyID)
	require.Equal(t, proxyID, *events[0].ProxyID)
	require.Equal(t, proxy.Name, events[0].ProxyName)
}

func TestForwardAsRawChatCompletions_RecordsProxyPerAccountAttempt(t *testing.T) {
	upstream := &failingOpenAIHTTPUpstream{err: errors.New("EOF")}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo: &openaiTransportAccountRepoStub{},
		HttpUpstream:        upstream,
		Cfg: &config.Config{Security: config.SecurityConfig{
			URLAllowlist: config.URLAllowlistConfig{Enabled: false},
		}},
	}
	proxyA := &svc_contracts.Proxy{ID: 10060, Name: "proxy-a", Protocol: "http", Host: "proxy-a.example", Port: 8080}
	proxyB := &svc_contracts.Proxy{ID: 8001, Name: "proxy-b", Protocol: "http", Host: "proxy-b.example", Port: 8080}
	fallbackOriginID := int64(10150)
	accounts := []*svc_contracts.Account{
		{ID: 81, Name: "account-a", Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{"api_key": "a", "base_url": "https://example.com/v1"}, ProxyID: &proxyA.ID, Proxy: proxyA},
		{ID: 82, Name: "account-b", Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{"api_key": "b", "base_url": "https://example.com/v1"}, ProxyID: &proxyB.ID, Proxy: proxyB, ProxyFallbackOriginID: &fallbackOriginID},
		{ID: 83, Name: "account-direct", Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{"api_key": "c", "base_url": "https://example.com/v1"}},
	}
	c, _ := newOpenAITransportErrTestContext()
	body := []byte(`{"model":"test","messages":[{"role":"user","content":"hello"}]}`)

	for _, account := range accounts {
		_, err := svc.ForwardAsRawChatCompletions(context.Background(), c, account, body, "")
		var failoverErr *svc_gateway.UpstreamFailoverError
		require.ErrorAs(t, err, &failoverErr)
	}

	require.Equal(t, []string{proxyA.URL(), proxyB.URL(), ""}, upstream.proxyURLs)
	rawEvents, ok := c.Get(svc_orchestration.OpsUpstreamErrorsKey)
	require.True(t, ok)
	events, ok := rawEvents.([]*svc_contracts.OpsUpstreamErrorEvent)
	require.True(t, ok)
	require.Len(t, events, 3)
	for i, proxy := range []*svc_contracts.Proxy{proxyA, proxyB} {
		require.NotNil(t, events[i].ProxyID)
		require.Equal(t, proxy.ID, *events[i].ProxyID)
		require.Equal(t, proxy.Name, events[i].ProxyName)
	}
	require.Nil(t, events[2].ProxyID)
	require.Equal(t, svc_orchestration.OpsProxyNameDirect, events[2].ProxyName)
}

func TestHandleOpenAIUpstreamTransportError_RecordsOllamaActivityOnly(t *testing.T) {
	deferred := svc_orchestration.NewDeferredService(nil, nil, time.Second)
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:     &openaiTransportAccountRepoStub{},
		InternalDeferredService: deferred,
	}
	ollama := &svc_contracts.Account{
		ID: 501, Name: "ollama-cloud", Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "k-ollama", "base_url": "https://ollama.com"},
	}
	other := &svc_contracts.Account{
		ID: 502, Name: "openai-official", Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "k-openai", "base_url": "https://api.openai.com"},
	}
	c, _ := newOpenAITransportErrTestContext()

	_ = svc.HandleOpenAIUpstreamTransportError(context.Background(), c, ollama, errors.New("connection reset"), false)
	_ = svc.HandleOpenAIUpstreamTransportError(context.Background(), c, other, errors.New("connection reset"), false)

	_, ok := deferred.LastUsedUpdates.Load(int64(501))
	require.True(t, ok, "Ollama Cloud transport error must schedule last_used activity")
	_, ok = deferred.LastUsedUpdates.Load(int64(502))
	require.False(t, ok, "non-Ollama transport error must not schedule Ollama activity")
}

func TestHandleOpenAIUpstreamTransportError_ContextCanceledSkipsOllamaActivity(t *testing.T) {
	deferred := svc_orchestration.NewDeferredService(nil, nil, time.Second)
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:     &openaiTransportAccountRepoStub{},
		InternalDeferredService: deferred,
	}
	ollama := &svc_contracts.Account{
		ID: 503, Name: "ollama-canceled", Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "k-ollama", "base_url": "https://ollama.com"},
	}
	c, _ := newOpenAITransportErrTestContext()

	err := svc.HandleOpenAIUpstreamTransportError(context.Background(), c, ollama, context.Canceled, false)

	require.ErrorIs(t, err, context.Canceled)
	_, ok := deferred.LastUsedUpdates.Load(int64(503))
	require.False(t, ok, "context.Canceled is client disconnect before a fault; do not count as Ollama activity")
}

func TestHandleOpenAIAccountUpstreamError_RecordsOllamaActivityOnly(t *testing.T) {
	deferred := svc_orchestration.NewDeferredService(nil, nil, time.Second)
	svc := &svc_gateway.OpenAIGatewayService{InternalDeferredService: deferred}
	ollama := &svc_contracts.Account{
		ID: 504, Name: "ollama-429", Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "k-ollama", "base_url": "https://ollama.com"},
	}
	other := &svc_contracts.Account{
		ID: 505, Name: "openai-429", Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "k-openai", "base_url": "https://api.openai.com"},
	}

	_ = svc.HandleOpenAIAccountUpstreamError(context.Background(), ollama, http.StatusTooManyRequests, http.Header{}, []byte(`{"error":{"message":"rate"}}`), "gpt-test")
	_ = svc.HandleOpenAIAccountUpstreamError(context.Background(), other, http.StatusTooManyRequests, http.Header{}, []byte(`{"error":{"message":"rate"}}`), "gpt-test")

	_, ok := deferred.LastUsedUpdates.Load(int64(504))
	require.True(t, ok, "Ollama Cloud non-2xx must schedule last_used activity")
	_, ok = deferred.LastUsedUpdates.Load(int64(505))
	require.False(t, ok, "non-Ollama non-2xx must not schedule Ollama activity")
}
