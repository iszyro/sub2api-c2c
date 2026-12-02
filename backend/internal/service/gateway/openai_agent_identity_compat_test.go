package gateway_test

import (
	bytes "bytes"
	context "context"
	base64 "encoding/base64"
	json "encoding/json"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	io "io"
	http "net/http"
	httptest "net/http/httptest"
	strings "strings"
	testing "testing"
)

func TestAccountTestServiceOpenAICompactAgentIdentityUsesFreshAssertion(t *testing.T) {
	gin.SetMode(gin.TestMode)
	key, privateKey := newTestAgentIdentityKey(t)
	account := svc_contracts.Account{
		ID:          21,
		Name:        "agent-identity",
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeOAuth,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Credentials: map[string]any{
			"auth_mode":                  svc_gateway.OpenAIAuthModeAgentIdentity,
			"agent_runtime_id":           key.RuntimeID,
			"agent_private_key":          privateKey,
			"task_id":                    key.InternalTaskID,
			"chatgpt_account_id":         "account-agent-test",
			"chatgpt_account_is_fedramp": true,
		},
	}
	repo := &snapshotUpdateAccountRepo{stubOpenAIAccountRepo: stubOpenAIAccountRepo{accounts: []svc_contracts.Account{account}}}
	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"id":"compact-agent","status":"completed","output":[{"type":"compaction","id":"cmp_agent_fresh","encrypted_content":"blob"}]}`)),
	}}
	svc := &svc_accounttest.AccountTestService{InternalAccountRepo: repo, HttpUpstream: upstream}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/accounts/21/test", bytes.NewReader(nil))

	require.NoError(t, svc.TestAccountConnection(c, account.ID, "gpt-5.4", "", svc_accounttest.AccountTestModeCompact))
	require.Equal(t, "AgentAssertion", strings.SplitN(upstream.lastReq.Header.Get("Authorization"), " ", 2)[0])
	require.Equal(t, "account-agent-test", upstream.lastReq.Header.Get("chatgpt-account-id"))
	require.Equal(t, "true", upstream.lastReq.Header.Get("x-openai-fedramp"))
	require.NotContains(t, upstream.lastReq.Header.Get("Authorization"), privateKey)
}

func TestAccountTestServiceOpenAICompactAgentIdentityRecoversInvalidTaskOnce(t *testing.T) {
	gin.SetMode(gin.TestMode)
	key, privateKey := newTestAgentIdentityKey(t)
	account := &svc_contracts.Account{
		ID:          22,
		Name:        "agent-identity-recovery",
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeOAuth,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Credentials: map[string]any{
			"auth_mode":          svc_gateway.OpenAIAuthModeAgentIdentity,
			"agent_runtime_id":   key.RuntimeID,
			"agent_private_key":  privateKey,
			"task_id":            "task-compact-old",
			"chatgpt_account_id": "account-agent-compact-recovery",
		},
	}
	repo := &accountTestAgentIdentityRepo{account: account}
	registerCalls := 0
	registerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		registerCalls++
		_, _ = io.WriteString(w, `{"task_id":"task-compact-new"}`)
	}))
	defer registerServer.Close()
	oldBase := svc_contracts.OpenAIAgentIdentityAuthAPIBaseURL
	svc_contracts.OpenAIAgentIdentityAuthAPIBaseURL = registerServer.URL
	t.Cleanup(func() { svc_contracts.OpenAIAgentIdentityAuthAPIBaseURL = oldBase })

	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		{StatusCode: http.StatusUnauthorized, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"code":"invalid_task_id"}}`))},
		{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"id":"compact-agent","status":"completed","output":[{"type":"compaction","id":"cmp_agent","encrypted_content":"blob"}]}`))},
	}}
	invalidator := &agentIdentityWSInvalidationRecorder{}
	svc := &svc_accounttest.AccountTestService{InternalAccountRepo: repo, HttpUpstream: upstream, AgentIdentityWS: invalidator}
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/accounts/22/test", bytes.NewReader(nil))

	require.NoError(t, svc.TestAccountConnection(c, account.ID, "gpt-5.4", "", svc_accounttest.AccountTestModeCompact))
	require.Equal(t, 1, registerCalls)
	require.Len(t, upstream.requests, 2)
	require.Equal(t, "task-compact-new", account.GetCredential("task_id"))
	require.Equal(t, 0, repo.setErrorCalls)
	require.Equal(t, []int64{account.ID}, invalidator.accountIDs)
}

func TestOpenAIAgentIdentityPassthroughKeepsSessionAndPromptCacheHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	key, privateKey := newTestAgentIdentityKey(t)
	account := &svc_contracts.Account{
		ID:       24,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{
			"auth_mode":          svc_gateway.OpenAIAuthModeAgentIdentity,
			"agent_runtime_id":   key.RuntimeID,
			"agent_private_key":  privateKey,
			"task_id":            key.InternalTaskID,
			"chatgpt_account_id": "account-agent-passthrough",
		},
	}
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	body := []byte(`{"model":"gpt-5.4","instructions":"Reply OK","input":[],"stream":true,"prompt_cache_key":"cache-agent"}`)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(body))
	c.Request.Header.Set("session_id", "client-session")
	c.Request.Header.Set("conversation_id", "client-conversation")
	c.Request.Header.Set("Authorization", "Bearer inbound-must-not-forward")

	svc := &svc_gateway.OpenAIGatewayService{}
	req, err := svc.BuildUpstreamRequestOpenAIPassthrough(context.Background(), c, account, body, "")
	require.NoError(t, err)
	require.Equal(t, "AgentAssertion", strings.SplitN(req.Header.Get("Authorization"), " ", 2)[0])
	require.Equal(t, "account-agent-passthrough", req.Header.Get("chatgpt-account-id"))
	require.NotEqual(t, "client-session", req.Header.Get("session_id"))
	require.NotEqual(t, "client-conversation", req.Header.Get("conversation_id"))
	require.Equal(t, svc_gateway.IsolateOpenAIUpstreamSessionID(0, account, "client-session"), req.Header.Get("session_id"))
	require.Equal(t, svc_gateway.IsolateOpenAIUpstreamSessionID(0, account, "client-conversation"), req.Header.Get("conversation_id"))
	requestBody, err := io.ReadAll(req.Body)
	require.NoError(t, err)
	require.Contains(t, string(requestBody), `"prompt_cache_key":"cache-agent"`)

	// Authentication mode must not affect session isolation or prompt-cache
	// behavior. Compare the same request with the existing OAuth path instead
	// of pinning this test to an implementation-specific hash.
	oauthAccount := &svc_contracts.Account{
		ID:       26,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{
			"chatgpt_account_id": "account-agent-passthrough",
		},
	}
	oauthRecorder := httptest.NewRecorder()
	oauthContext, _ := gin.CreateTestContext(oauthRecorder)
	oauthContext.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(body))
	oauthContext.Request.Header.Set("session_id", "client-session")
	oauthContext.Request.Header.Set("conversation_id", "client-conversation")
	oauthReq, err := svc.BuildUpstreamRequestOpenAIPassthrough(context.Background(), oauthContext, oauthAccount, body, "oauth-token")
	require.NoError(t, err)
	require.Equal(t, oauthReq.Header.Get("session_id"), req.Header.Get("session_id"))
	require.Equal(t, oauthReq.Header.Get("conversation_id"), req.Header.Get("conversation_id"))
}

func TestOpenAIAgentIdentityErrorRedactionDoesNotLeakCredentialValues(t *testing.T) {
	key, privateKey := newTestAgentIdentityKey(t)
	account := &svc_contracts.Account{
		ID:       25,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{
			"auth_mode":         svc_gateway.OpenAIAuthModeAgentIdentity,
			"agent_runtime_id":  key.RuntimeID,
			"agent_private_key": privateKey,
			"task_id":           key.InternalTaskID,
			"access_token":      key.RuntimeID + "-oauth-value",
		},
	}
	svc := &svc_gateway.OpenAIGatewayService{}
	oauthValue := account.GetCredential("access_token")
	redacted := svc.RedactAgentIdentitySensitiveBody(context.Background(), account, []byte(`{"message":"runtime-test task-test `+oauthValue+` AgentAssertion abc123"}`))
	require.NotContains(t, string(redacted), key.RuntimeID)
	require.NotContains(t, string(redacted), key.InternalTaskID)
	require.NotContains(t, string(redacted), oauthValue)
	require.NotContains(t, string(redacted), "AgentAssertion abc123")
	require.Contains(t, string(redacted), "[redacted]")
}

func TestOpenAIAuthenticationHeadersPreserveOAuthPATAndAPIKeyBearerModes(t *testing.T) {
	svc := &svc_gateway.OpenAIGatewayService{}
	tests := []struct {
		name    string
		account *svc_contracts.Account
		token   string
	}{
		{name: "oauth", account: &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}, token: "oauth-runtime-token"},
		{name: "personal access token", account: &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"auth_mode": svc_orchestration.OpenAIAuthModePersonalAccessToken}}, token: "pat-runtime-token"},
		{name: "api key", account: &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}, token: "api-key-runtime-token"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			headers, err := svc.BuildOpenAIAuthenticationHeaders(context.Background(), tt.account, tt.token)
			require.NoError(t, err)
			require.Equal(t, "Bearer "+tt.token, headers.Get("Authorization"))
		})
	}
}

func TestOpenAIWSAgentIdentityRecoveryRequiresTaskInvalidBody(t *testing.T) {
	require.False(t, svc_gateway.IsAgentIdentityTaskInvalidWSDialError(&svc_gateway.OpenAIWSDialError{
		StatusCode:   http.StatusUnauthorized,
		ResponseBody: []byte(`{"error":{"code":"invalid_signature"}}`),
	}))
	require.True(t, svc_gateway.IsAgentIdentityTaskInvalidWSDialError(&svc_gateway.OpenAIWSDialError{
		StatusCode:   http.StatusUnauthorized,
		ResponseBody: []byte(`{"error":{"code":"invalid_task_id"}}`),
	}))
}

func TestValidateOpenAIWSBearerTokenAllowsAgentIdentityWithoutStoredToken(t *testing.T) {
	t.Run("Given Agent Identity When a WS path receives no bearer token Then dial-time assertion auth is allowed", func(t *testing.T) {
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeOAuth,
			Credentials: map[string]any{
				"auth_mode": svc_gateway.OpenAIAuthModeAgentIdentity,
			},
		}

		require.NoError(t, svc_gateway.ValidateOpenAIWSBearerToken(account, ""))
	})

	t.Run("Given bearer credentials When a WS path receives no token Then the request is rejected", func(t *testing.T) {
		accounts := []*svc_contracts.Account{
			{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth},
			{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"auth_mode": svc_orchestration.OpenAIAuthModePersonalAccessToken}},
			{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
		}

		for _, account := range accounts {
			require.EqualError(t, svc_gateway.ValidateOpenAIWSBearerToken(account, ""), "token is empty")
		}
	})
}

func TestOpenAIWSConnPoolHeadersFactoryRunsAtDialAndStalePrewarmIsDiscarded(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	defer pool.Close()
	pool.SetClientDialerForTest(&openAIWSFakeDialer{})

	accountID := int64(22)
	ap := pool.GetOrCreateAccountPool(accountID)
	factoryCalls := 0
	latestHeader := ""
	req := svc_gateway.OpenAIWSAcquireRequest{
		Account: &svc_contracts.Account{ID: accountID, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth},
		WSURL:   "wss://example.com/v1/responses",
		HeadersFactory: func(_ context.Context, headers http.Header) (http.Header, error) {
			factoryCalls++
			latestHeader = "AgentAssertion dial-" + string(rune('0'+factoryCalls))
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("Authorization", latestHeader)
			return headers, nil
		},
	}
	ap.Mu.Lock()
	ap.LastAcquire = &req
	generation := ap.Generation
	ap.Mu.Unlock()

	pool.PrewarmConns(accountID, req, 1, generation)
	require.Equal(t, 1, factoryCalls, "prewarm must generate authorization inside the actual dial")
	require.Equal(t, "AgentAssertion dial-1", latestHeader)

	pool.ClearAccount(accountID)
	ap.Mu.Lock()
	require.Empty(t, ap.Conns, "credential recovery must remove pooled connections")
	require.Nil(t, ap.LastAcquire, "credential recovery must discard delayed acquire state")
	require.Equal(t, generation+1, ap.Generation)
	ap.Mu.Unlock()

	// A prewarm captured before ClearAccount must not be admitted after recovery.
	pool.PrewarmConns(accountID, req, 1, generation)
	ap.Mu.Lock()
	require.Empty(t, ap.Conns)
	ap.Mu.Unlock()
}

func TestOpenAIAgentIdentityTaskInvalidRetriesExactlyOnce(t *testing.T) {
	gin.SetMode(gin.TestMode)
	key, privateKey := newTestAgentIdentityKey(t)
	account := &svc_contracts.Account{
		ID:          23,
		Name:        "agent-identity",
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeOAuth,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Credentials: map[string]any{
			"auth_mode":          svc_gateway.OpenAIAuthModeAgentIdentity,
			"agent_runtime_id":   key.RuntimeID,
			"agent_private_key":  privateKey,
			"task_id":            "task-old",
			"chatgpt_account_id": "account-agent-retry",
		},
	}
	repo := &agentIdentityForwardRepo{account: account}
	registerCalls := 0
	registerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		registerCalls++
		_, _ = io.WriteString(w, `{"task_id":"task-new"}`)
	}))
	defer registerServer.Close()
	oldBase := svc_contracts.OpenAIAgentIdentityAuthAPIBaseURL
	svc_contracts.OpenAIAgentIdentityAuthAPIBaseURL = registerServer.URL
	t.Cleanup(func() { svc_contracts.OpenAIAgentIdentityAuthAPIBaseURL = oldBase })

	successBody := `{"id":"resp-agent-retry","object":"response","model":"gpt-5.4","output":[],"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2}}`
	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		{StatusCode: http.StatusUnauthorized, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"code":"invalid_task_id"}}`))},
		{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(successBody))},
	}}
	require.True(t, svc_contracts.IsAgentIdentityTaskInvalidHTTPResponse(http.StatusUnauthorized, []byte(`{"error":{"code":"invalid_task_id"}}`)))
	svc := &svc_gateway.OpenAIGatewayService{Cfg: &config.Config{}, InternalAccountRepo: repo, HttpUpstream: upstream}
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(`{"model":"gpt-5.4","instructions":"Reply OK","input":[],"stream":false}`))

	_, err := svc.Forward(context.Background(), c, account, []byte(`{"model":"gpt-5.4","instructions":"Reply OK","input":[],"stream":false}`))
	require.NoError(t, err)
	require.Equal(t, 1, registerCalls)
	require.Len(t, upstream.requests, 2)
	require.NotEqual(t, upstream.requests[0].Header.Get("Authorization"), upstream.requests[1].Header.Get("Authorization"))
	require.Equal(t, "task-new", decodeAgentAssertionTask(t, upstream.requests[1].Header.Get("Authorization")))

	// Two consecutive invalid responses still produce only one retry for this
	// request; the recovery path must not loop indefinitely.
	upstream.responses = []*http.Response{
		{StatusCode: http.StatusUnauthorized, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"code":"invalid_task_id"}}`))},
		{StatusCode: http.StatusUnauthorized, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"code":"invalid_task_id"}}`))},
	}
	rec2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(rec2)
	c2.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(`{"model":"gpt-5.4","instructions":"Reply OK","input":[],"stream":false}`))
	_, err = svc.Forward(context.Background(), c2, account, []byte(`{"model":"gpt-5.4","instructions":"Reply OK","input":[],"stream":false}`))
	require.Error(t, err)
	require.Equal(t, 2, registerCalls)
	require.Len(t, upstream.requests, 4)

	// Passthrough uses the same one-shot task recovery contract.
	account.Extra = map[string]any{"openai_passthrough": true}
	account.Credentials["task_id"] = "task-old-passthrough"
	upstream.responses = []*http.Response{
		{StatusCode: http.StatusUnauthorized, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"code":"invalid_task_id"}}`))},
		{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"text/event-stream"}}, Body: io.NopCloser(strings.NewReader("data: {\"type\":\"response.completed\",\"response\":{\"usage\":{\"input_tokens\":1,\"output_tokens\":1,\"total_tokens\":2}}}\n\ndata: [DONE]\n\n"))},
	}
	rec3 := httptest.NewRecorder()
	c3, _ := gin.CreateTestContext(rec3)
	c3.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(`{"model":"gpt-5.4","instructions":"Reply OK","input":[],"stream":false}`))
	_, err = svc.Forward(context.Background(), c3, account, []byte(`{"model":"gpt-5.4","instructions":"Reply OK","input":[],"stream":false}`))
	require.NoError(t, err)
	require.Equal(t, 3, registerCalls)
	require.Len(t, upstream.requests, 6)
}

func TestOpenAIAgentIdentityCompatRoutesRecoverInvalidTaskOnce(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name string
		path string
		body []byte
		call func(*svc_gateway.OpenAIGatewayService, context.Context, *gin.Context, *svc_contracts.Account, []byte) (*svc_gateway.OpenAIForwardResult, error)
	}{
		{
			name: "chat completions",
			path: "/v1/chat/completions",
			body: []byte(`{"model":"gpt-5.4","stream":false,"messages":[{"role":"user","content":"hi"}]}`),
			call: func(s *svc_gateway.OpenAIGatewayService, ctx context.Context, c *gin.Context, account *svc_contracts.Account, body []byte) (*svc_gateway.OpenAIForwardResult, error) {
				return s.ForwardAsChatCompletions(ctx, c, account, body, "", "gpt-5.4")
			},
		},
		{
			name: "anthropic messages",
			path: "/v1/messages",
			body: []byte(`{"model":"gpt-5.4","stream":false,"max_tokens":32,"messages":[{"role":"user","content":"hi"}]}`),
			call: func(s *svc_gateway.OpenAIGatewayService, ctx context.Context, c *gin.Context, account *svc_contracts.Account, body []byte) (*svc_gateway.OpenAIForwardResult, error) {
				return s.ForwardAsAnthropic(ctx, c, account, body, "", "gpt-5.4")
			},
		},
	}

	for index, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, privateKey := newTestAgentIdentityKey(t)
			account := &svc_contracts.Account{
				ID:          int64(40 + index),
				Name:        "agent-identity-compat",
				Platform:    svc_contracts.PlatformOpenAI,
				Type:        svc_contracts.AccountTypeOAuth,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Concurrency: 1,
				Credentials: map[string]any{
					"auth_mode":          svc_gateway.OpenAIAuthModeAgentIdentity,
					"agent_runtime_id":   key.RuntimeID,
					"agent_private_key":  privateKey,
					"task_id":            "task-compat-old",
					"chatgpt_account_id": "account-compat-recovery",
				},
			}
			repo := &agentIdentityForwardRepo{account: account}
			registerCalls := 0
			registerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				registerCalls++
				_, _ = io.WriteString(w, `{"task_id":"task-compat-new"}`)
			}))
			defer registerServer.Close()
			oldBase := svc_contracts.OpenAIAgentIdentityAuthAPIBaseURL
			svc_contracts.OpenAIAgentIdentityAuthAPIBaseURL = registerServer.URL
			t.Cleanup(func() { svc_contracts.OpenAIAgentIdentityAuthAPIBaseURL = oldBase })

			upstream := &httpUpstreamRecorder{responses: []*http.Response{
				{StatusCode: http.StatusUnauthorized, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"code":"invalid_task_id"}}`))},
				{StatusCode: http.StatusUnauthorized, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"code":"invalid_task_id"}}`))},
			}}
			svc := &svc_gateway.OpenAIGatewayService{Cfg: &config.Config{}, InternalAccountRepo: repo, HttpUpstream: upstream}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, tt.path, bytes.NewReader(tt.body))

			_, err := tt.call(svc, context.Background(), c, account, tt.body)
			require.Error(t, err)
			require.Equal(t, 1, registerCalls)
			require.Len(t, upstream.requests, 2)
			require.Equal(t, "task-compat-new", account.GetCredential("task_id"))
		})
	}
}

func TestOpenAIAgentIdentityChatRecoveryKeepsAutoDerivedSessionIsolationStable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	key, privateKey := newTestAgentIdentityKey(t)
	account := &svc_contracts.Account{
		ID: 52, Name: "agent-identity", Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1,
		Credentials: map[string]any{
			"auth_mode":         svc_gateway.OpenAIAuthModeAgentIdentity,
			"agent_runtime_id":  key.RuntimeID,
			"agent_private_key": privateKey,
			"task_id":           "task-cache-old",
		},
		Extra: map[string]any{"openai_responses_supported": true},
	}
	repo := &agentIdentityForwardRepo{account: account}
	registerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"task_id":"task-cache-new"}`)
	}))
	defer registerServer.Close()
	oldBase := svc_contracts.OpenAIAgentIdentityAuthAPIBaseURL
	svc_contracts.OpenAIAgentIdentityAuthAPIBaseURL = registerServer.URL
	t.Cleanup(func() { svc_contracts.OpenAIAgentIdentityAuthAPIBaseURL = oldBase })

	invalidTask := func() *http.Response {
		return &http.Response{StatusCode: http.StatusUnauthorized, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"code":"invalid_task_id"}}`))}
	}
	upstream := &httpUpstreamRecorder{responses: []*http.Response{invalidTask(), invalidTask()}}
	svc := &svc_gateway.OpenAIGatewayService{Cfg: &config.Config{}, InternalAccountRepo: repo, HttpUpstream: upstream}
	body := []byte(`{"model":"gpt-5.4","stream":false,"messages":[{"role":"user","content":"hi"}]}`)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
	c.Set("api_key", &svc_contracts.APIKey{ID: 99})

	_, err := svc.ForwardAsChatCompletions(context.Background(), c, account, body, "", "gpt-5.4")
	require.Error(t, err)
	require.Len(t, upstream.requests, 2)
	firstKey := gjson.GetBytes(upstream.bodies[0], "prompt_cache_key").String()
	secondKey := gjson.GetBytes(upstream.bodies[1], "prompt_cache_key").String()
	require.NotEmpty(t, firstKey)
	require.Equal(t, firstKey, secondKey)
	require.Equal(t, svc_gateway.InternalGenerateSessionUUID(svc_gateway.IsolateOpenAIUpstreamSessionID(99, svc_gateway.CodexAccountIdentitySource(c, account), firstKey)), upstream.requests[0].Header.Get("session_id"))
	require.Equal(t, upstream.requests[0].Header.Get("session_id"), upstream.requests[1].Header.Get("session_id"))
}

func decodeAgentAssertionTask(t *testing.T, header string) string {
	t.Helper()
	encoded := strings.TrimPrefix(header, "AgentAssertion ")
	decoded, err := base64.RawURLEncoding.DecodeString(encoded)
	require.NoError(t, err)
	var envelope struct {
		TaskID string `json:"task_id"`
	}
	require.NoError(t, json.Unmarshal(decoded, &envelope))
	return envelope.TaskID
}

type agentIdentityForwardRepo struct {
	svc_contracts.AccountRepository
	account *svc_contracts.Account
}

type agentIdentityWSInvalidationRecorder struct {
	accountIDs []int64
}

func (r *agentIdentityWSInvalidationRecorder) InvalidateAgentIdentityWSConnections(accountID int64) {
	r.accountIDs = append(r.accountIDs, accountID)
}

type accountTestAgentIdentityRepo struct {
	svc_contracts.AccountRepository
	account       *svc_contracts.Account
	setErrorCalls int
}

func (r *accountTestAgentIdentityRepo) GetByID(_ context.Context, _ int64) (*svc_contracts.Account, error) {
	return r.account, nil
}

func (r *accountTestAgentIdentityRepo) UpdateCredentials(_ context.Context, _ int64, credentials map[string]any) error {
	r.account.Credentials = credentials
	return nil
}

func (r *accountTestAgentIdentityRepo) UpdateExtra(_ context.Context, _ int64, _ map[string]any) error {
	return nil
}

func (r *accountTestAgentIdentityRepo) SetError(_ context.Context, _ int64, _ string) error {
	r.setErrorCalls++
	return nil
}

func (r *agentIdentityForwardRepo) GetByID(_ context.Context, _ int64) (*svc_contracts.Account, error) {
	return r.account, nil
}

func (r *agentIdentityForwardRepo) UpdateCredentials(_ context.Context, _ int64, credentials map[string]any) error {
	r.account.Credentials = credentials
	return nil
}
