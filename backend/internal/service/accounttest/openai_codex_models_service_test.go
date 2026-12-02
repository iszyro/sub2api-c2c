package accounttest_test

import (
	context "context"
	json "encoding/json"

	http "net/http"
	httptest "net/http/httptest"

	atomic "sync/atomic"
	testing "testing"

	config "github.com/Wei-Shaw/sub2api/internal/config"

	tlsfingerprint "github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	require "github.com/stretchr/testify/require"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
)

type codexModelsHTTPUpstreamStub struct {
	do func(req *http.Request, proxyURL string, accountID int64, accountConcurrency int) (*http.Response, error)
}

type codexModelsVisibilityAccountRepo struct {
	svc_contracts.AccountRepository
	byGroup map[int64][]svc_contracts.Account
}

func (r codexModelsVisibilityAccountRepo) ListSchedulableByGroupID(_ context.Context, groupID int64) ([]svc_contracts.Account, error) {
	accounts := r.byGroup[groupID]
	return append([]svc_contracts.Account(nil), accounts...), nil
}

func (r codexModelsVisibilityAccountRepo) ListModelAvailabilityCandidates(_ context.Context, groupID *int64, _ []string, _ bool) ([]svc_contracts.Account, error) {
	if groupID == nil {
		return nil, nil
	}
	accounts := r.byGroup[*groupID]
	return append([]svc_contracts.Account(nil), accounts...), nil
}

func decodeCodexManifestModels(t *testing.T, body []byte) []map[string]any {
	t.Helper()

	var envelope struct {
		Models []map[string]any `json:"models"`
	}
	require.NoError(t, json.Unmarshal(body, &envelope))
	return envelope.Models
}

func (s *codexModelsHTTPUpstreamStub) Do(req *http.Request, proxyURL string, accountID int64, accountConcurrency int) (*http.Response, error) {
	return s.do(req, proxyURL, accountID, accountConcurrency)
}

func (s *codexModelsHTTPUpstreamStub) DoWithTLS(req *http.Request, proxyURL string, accountID int64, accountConcurrency int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return s.Do(req, proxyURL, accountID, accountConcurrency)
}

func newCodexModelsAPIKeyTestService(upstream svc_contracts.HTTPUpstream) *svc_gateway.OpenAIGatewayService {
	return &svc_gateway.OpenAIGatewayService{
		Cfg: &config.Config{Security: config.SecurityConfig{URLAllowlist: config.URLAllowlistConfig{
			Enabled: false,
		}}},
		HttpUpstream: upstream,
	}
}

func newCodexModelsAPIKeyTestAccount(baseURL string) *svc_contracts.Account {
	credentials := map[string]any{"api_key": "sk-upstream"}
	if baseURL != "" {
		credentials["base_url"] = baseURL
	}
	return &svc_contracts.Account{
		ID:          2,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Credentials: credentials,
		Concurrency: 3,
	}
}

func newCodexModelsTestAccount() *svc_contracts.Account {
	return &svc_contracts.Account{
		ID:       1,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{
			"access_token":       "test-access-token",
			"chatgpt_account_id": "acc-123",
		},
	}
}

// newCodexModelsOAuthCacheServer 返回一个记录调用次数、返回给定 manifest 的
// ChatGPT Codex models 测试上游。
func newCodexModelsOAuthCacheServer(t *testing.T, body string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	calls := &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	original := svc_contracts.ChatgptCodexModelsURL
	svc_contracts.ChatgptCodexModelsURL = server.URL
	t.Cleanup(func() { svc_contracts.ChatgptCodexModelsURL = original })
	return server, calls
}
