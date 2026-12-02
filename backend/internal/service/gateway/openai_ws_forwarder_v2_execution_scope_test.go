package gateway_test

import (
	context "context"
	fmt "fmt"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	gin "github.com/gin-gonic/gin"
	websocket "github.com/gorilla/websocket"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
)

// 场景：codex 子智能体经 HTTP 入站、网关内部走 WS 池转发时，与父线程共用 session_id 头。
// turn state 必须落在执行作用域键下，而不是按 session_id 算出的会话哈希下，
// 否则子智能体会覆盖父线程的绑定；同一线程在 WS 接入与 HTTP 路径之间也才能共享状态。
func TestOpenAIGatewayService_Forward_WSv2_TurnStateBoundToExecutionScope(t *testing.T) {
	gin.SetMode(gin.TestMode)

	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	wsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		respHeader := http.Header{}
		respHeader.Set("x-codex-turn-state", "turn-state-from-upstream")
		conn, err := upgrader.Upgrade(w, r, respHeader)
		if err != nil {
			t.Errorf("upgrade websocket failed: %v", err)
			return
		}
		defer func() { _ = conn.Close() }()
		var request map[string]any
		if err := conn.ReadJSON(&request); err != nil {
			t.Errorf("read ws request failed: %v", err)
			return
		}
		if err := conn.WriteJSON(map[string]any{
			"type": "response.completed",
			"response": map[string]any{
				"id":    "resp_exec_scope_http",
				"model": "gpt-5.1",
				"usage": map[string]any{"input_tokens": 2, "output_tokens": 1},
			},
		}); err != nil {
			t.Errorf("write response.completed failed: %v", err)
		}
	}))
	defer wsServer.Close()

	cfg := &config.Config{}
	cfg.Security.URLAllowlist.Enabled = false
	cfg.Security.URLAllowlist.AllowInsecureHTTP = true
	cfg.Gateway.OpenAIWS.Enabled = true
	cfg.Gateway.OpenAIWS.OAuthEnabled = true
	cfg.Gateway.OpenAIWS.APIKeyEnabled = true
	cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 0

	svc := &svc_gateway.OpenAIGatewayService{
		Cfg:              cfg,
		HttpUpstream:     &httpUpstreamRecorder{},
		Cache:            &stubGatewayCache{},
		OpenaiWSResolver: svc_gateway.NewOpenAIWSProtocolResolver(cfg),
		ToolCorrector:    svc_gateway.NewCodexToolCorrector(),
	}
	groupID := int64(9)
	account := &svc_contracts.Account{
		ID:          456,
		Name:        "openai-http-exec-scope",
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Credentials: map[string]any{"api_key": "sk-test", "base_url": wsServer.URL},
		Extra:       map[string]any{"responses_websockets_v2_enabled": true},
	}

	reqBody := []byte(`{"model":"gpt-5.1","stream":false,"input":[{"type":"input_text","text":"hello"}]}`)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/openai/v1/responses", nil)
	c.Request.Header.Set("session_id", "root-session")
	c.Request.Header.Set(svc_gateway.OpenAIWSTurnMetadataHeader, `{"session_id":"root-session","thread_id":"child-thread"}`)
	c.Set("api_key", &svc_contracts.APIKey{ID: 21, GroupID: &groupID})

	result, err := svc.Forward(context.Background(), c, account, reqBody)
	require.NoError(t, err)
	require.NotNil(t, result)

	legacyHash := svc.GenerateSessionHash(c, reqBody)
	scope, _ := svc_gateway.ResolveOpenAIWSExecutionScope(c, reqBody, 21)
	require.NotEmpty(t, legacyHash)
	require.Len(t, scope, 16)
	require.NotEqual(t, legacyHash, scope)

	store := svc.GetOpenAIWSStateStore()
	_, turnStateOnLegacy := store.GetSessionTurnState(groupID, legacyHash)
	require.False(t, turnStateOnLegacy, "turn state 不得绑定到按 session_id 算出的会话哈希")
	turnState, turnStateOnScope := store.GetSessionTurnState(groupID, scope)
	require.True(t, turnStateOnScope, "turn state 应绑定到执行作用域")
	require.Equal(t, "turn-state-from-upstream", turnState)
}

// Forward 在转发前会按账号 namespace 改写请求体里的 client_metadata，指纹 full 模式还会给每个
// 请求注入同一个 thread_id。执行作用域必须取自客户端原始请求：否则同一 API key 下不同
// session_id 的会话会落到同一个键共用 turn state，客户端自带线程标识时也会与 WS 接入路径
// 按原始报文算出的键对不上。
func TestOpenAIGatewayService_Forward_WSv2_ExecutionScopeUsesOriginalIdentity(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{}
	cfg.Security.URLAllowlist.Enabled = false
	cfg.Security.URLAllowlist.AllowInsecureHTTP = true
	cfg.Gateway.OpenAIWS.Enabled = true
	cfg.Gateway.OpenAIWS.OAuthEnabled = true
	cfg.Gateway.OpenAIWS.APIKeyEnabled = true
	cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1

	completed := func(id string) []byte {
		return []byte(`{"type":"response.completed","response":{"id":"` + id + `","model":"gpt-5.1","usage":{"input_tokens":1,"output_tokens":1}}}`)
	}
	captureConn := &openAIWSCaptureConn{events: [][]byte{completed("resp_a"), completed("resp_b"), completed("resp_c")}}
	handshake := http.Header{}
	handshake.Set(svc_gateway.OpenAIWSTurnStateHeader, "turn-state-from-upstream")
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	pool.SetClientDialerForTest(&openAIWSCaptureDialer{conn: captureConn, handshake: handshake})
	defer pool.Close()

	stateStore := svc_gateway.NewOpenAIWSStateStore(nil)
	svc := &svc_gateway.OpenAIGatewayService{
		Cfg:                cfg,
		HttpUpstream:       &httpUpstreamRecorder{},
		Cache:              &stubGatewayCache{},
		OpenaiWSResolver:   svc_gateway.NewOpenAIWSProtocolResolver(cfg),
		ToolCorrector:      svc_gateway.NewCodexToolCorrector(),
		OpenaiWSPool:       pool,
		OpenaiWSStateStore: stateStore,
	}
	groupID := int64(9)
	const apiKeyID = int64(21)
	account := &svc_contracts.Account{
		ID:          457,
		Name:        "openai-oauth-fingerprint-full",
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeOAuth,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Credentials: map[string]any{"access_token": "oauth-token-1"},
		Extra: map[string]any{
			"responses_websockets_v2_enabled":               true,
			svc_orchestration.CodexFingerprintModeExtraKey:  "full",
			svc_administration.CodexFingerprintSeedExtraKey: "11111111-1111-4111-8111-aaaaaaaaaaaa",
		},
	}

	forward := func(sessionID, body string) (*gin.Context, []byte) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/openai/v1/responses", nil)
		c.Request.Header.Set("session_id", sessionID)
		c.Set("api_key", &svc_contracts.APIKey{ID: apiKeyID, GroupID: &groupID})
		raw := []byte(body)
		result, err := svc.Forward(context.Background(), c, account, raw)
		require.NoError(t, err)
		require.NotNil(t, result)
		return c, raw
	}

	plainBody := `{"model":"gpt-5.1","stream":false,"input":[{"type":"input_text","text":"hello"}]}`
	cA, rawA := forward("session-a", plainBody)
	cB, rawB := forward("session-b", plainBody)

	scopeA, _ := svc_gateway.ResolveOpenAIWSExecutionScope(cA, rawA, apiKeyID)
	scopeB, _ := svc_gateway.ResolveOpenAIWSExecutionScope(cB, rawB, apiKeyID)
	require.NotEmpty(t, scopeA)
	require.NotEqual(t, scopeA, scopeB, "不同 session_id 的会话必须落在不同的作用域")
	_, boundA := stateStore.GetSessionTurnState(groupID, scopeA)
	require.True(t, boundA, "会话 A 的 turn state 应落在按原始 session_id 算出的作用域")
	_, boundB := stateStore.GetSessionTurnState(groupID, scopeB)
	require.True(t, boundB, "会话 B 的 turn state 应落在按原始 session_id 算出的作用域")

	injected := svc_contracts.ResolveCodexFingerprintIDs(account, "", svc_contracts.CodexFingerprintFull)
	require.NotNil(t, injected)
	injectedScope, _ := svc_gateway.DeriveOpenAISessionHashes(fmt.Sprintf("openai_ws_exec:%d|thread=%s", apiKeyID, injected.InternalThreadID))
	_, boundToInjected := stateStore.GetSessionTurnState(groupID, injectedScope)
	require.False(t, boundToInjected, "指纹收敛注入的固定 thread_id 不得成为状态键")

	threadBody := `{"model":"gpt-5.1","stream":false,"client_metadata":{"thread_id":"child-thread"},"input":[{"type":"input_text","text":"hello"}]}`
	cC, rawC := forward("session-c", threadBody)
	scopeC, threadC := svc_gateway.ResolveOpenAIWSExecutionScope(cC, rawC, apiKeyID)
	require.Equal(t, "child-thread", threadC)
	_, boundC := stateStore.GetSessionTurnState(groupID, scopeC)
	require.True(t, boundC, "客户端自带线程标识时，键必须与按原始报文算出的一致，不受账号 namespace 改写影响")
}
