package gateway_test

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestOpenAIWSProtocolResolver_Resolve(t *testing.T) {
	baseCfg := &config.Config{}
	baseCfg.Gateway.OpenAIWS.Enabled = true
	baseCfg.Gateway.OpenAIWS.OAuthEnabled = true
	baseCfg.Gateway.OpenAIWS.APIKeyEnabled = true
	baseCfg.Gateway.OpenAIWS.ResponsesWebsockets = false
	baseCfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true

	openAIOAuthEnabled := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeOAuth,
		Extra: map[string]any{
			"openai_oauth_responses_websockets_v2_enabled": true,
		},
	}

	t.Run("v2优先", func(t *testing.T) {
		decision := svc_gateway.NewOpenAIWSProtocolResolver(baseCfg).Resolve(openAIOAuthEnabled)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, decision.Transport)
		require.Equal(t, "ws_v2_enabled", decision.Reason)
	})

	t.Run("OpenAI setup token复用OAuth开关", func(t *testing.T) {
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeSetupToken,
			Extra: map[string]any{
				"openai_oauth_responses_websockets_v2_enabled": true,
			},
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(baseCfg).Resolve(account)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, decision.Transport)
		require.Equal(t, "ws_v2_enabled", decision.Reason)
	})

	t.Run("非OpenAI setup token不进入OAuth WS", func(t *testing.T) {
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformAnthropic,
			Type:     svc_contracts.AccountTypeSetupToken,
			Extra: map[string]any{
				"openai_oauth_responses_websockets_v2_enabled": true,
			},
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(baseCfg).Resolve(account)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportHTTPSSE, decision.Transport)
		require.Equal(t, "platform_not_openai", decision.Reason)
	})

	t.Run("v2关闭时回退v1", func(t *testing.T) {
		cfg := *baseCfg
		cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = false
		cfg.Gateway.OpenAIWS.ResponsesWebsockets = true

		decision := svc_gateway.NewOpenAIWSProtocolResolver(&cfg).Resolve(openAIOAuthEnabled)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportResponsesWebsocket, decision.Transport)
		require.Equal(t, "ws_v1_enabled", decision.Reason)
	})

	t.Run("透传开关不影响WS协议判定", func(t *testing.T) {
		account := *openAIOAuthEnabled
		account.Extra = map[string]any{
			"openai_oauth_responses_websockets_v2_enabled": true,
			"openai_passthrough":                           true,
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(baseCfg).Resolve(&account)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, decision.Transport)
		require.Equal(t, "ws_v2_enabled", decision.Reason)
	})

	t.Run("账号级强制HTTP", func(t *testing.T) {
		account := *openAIOAuthEnabled
		account.Extra = map[string]any{
			"openai_oauth_responses_websockets_v2_enabled": true,
			"openai_ws_force_http":                         true,
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(baseCfg).Resolve(&account)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportHTTPSSE, decision.Transport)
		require.Equal(t, "account_force_http", decision.Reason)
	})

	t.Run("全局强制HTTP无需启用mode router", func(t *testing.T) {
		cfg := *baseCfg
		cfg.Gateway.OpenAIWS.ForceHTTP = true

		decision := svc_gateway.NewOpenAIWSProtocolResolver(&cfg).Resolve(openAIOAuthEnabled)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportHTTPSSE, decision.Transport)
		require.Equal(t, "global_force_http", decision.Reason)
	})

	t.Run("全局关闭保持HTTP", func(t *testing.T) {
		cfg := *baseCfg
		cfg.Gateway.OpenAIWS.Enabled = false
		decision := svc_gateway.NewOpenAIWSProtocolResolver(&cfg).Resolve(openAIOAuthEnabled)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportHTTPSSE, decision.Transport)
		require.Equal(t, "global_disabled", decision.Reason)
	})

	t.Run("账号开关关闭保持HTTP", func(t *testing.T) {
		account := *openAIOAuthEnabled
		account.Extra = map[string]any{
			"openai_oauth_responses_websockets_v2_enabled": false,
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(baseCfg).Resolve(&account)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportHTTPSSE, decision.Transport)
		require.Equal(t, "account_disabled", decision.Reason)
	})

	t.Run("OAuth账号不会读取API Key专用开关", func(t *testing.T) {
		account := *openAIOAuthEnabled
		account.Extra = map[string]any{
			"openai_apikey_responses_websockets_v2_enabled": true,
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(baseCfg).Resolve(&account)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportHTTPSSE, decision.Transport)
		require.Equal(t, "account_disabled", decision.Reason)
	})

	t.Run("兼容旧键openai_ws_enabled", func(t *testing.T) {
		account := *openAIOAuthEnabled
		account.Extra = map[string]any{
			"openai_ws_enabled": true,
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(baseCfg).Resolve(&account)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, decision.Transport)
		require.Equal(t, "ws_v2_enabled", decision.Reason)
	})

	t.Run("按账号类型开关控制", func(t *testing.T) {
		cfg := *baseCfg
		cfg.Gateway.OpenAIWS.OAuthEnabled = false
		decision := svc_gateway.NewOpenAIWSProtocolResolver(&cfg).Resolve(openAIOAuthEnabled)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportHTTPSSE, decision.Transport)
		require.Equal(t, "oauth_disabled", decision.Reason)
	})

	t.Run("API Key 账号关闭开关时回退HTTP", func(t *testing.T) {
		cfg := *baseCfg
		cfg.Gateway.OpenAIWS.APIKeyEnabled = false
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeAPIKey,
			Extra: map[string]any{
				"openai_apikey_responses_websockets_v2_enabled": true,
			},
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(&cfg).Resolve(account)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportHTTPSSE, decision.Transport)
		require.Equal(t, "apikey_disabled", decision.Reason)
	})

	t.Run("未知认证类型回退HTTP", func(t *testing.T) {
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformOpenAI,
			Type:     "unknown_type",
			Extra: map[string]any{
				"responses_websockets_v2_enabled": true,
			},
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(baseCfg).Resolve(account)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportHTTPSSE, decision.Transport)
		require.Equal(t, "unknown_auth_type", decision.Reason)
	})
}

func TestOpenAIWSProtocolResolver_Resolve_ModeRouterV2(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.Enabled = true
	cfg.Gateway.OpenAIWS.OAuthEnabled = true
	cfg.Gateway.OpenAIWS.APIKeyEnabled = true
	cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true
	cfg.Gateway.OpenAIWS.ModeRouterV2Enabled = true
	cfg.Gateway.OpenAIWS.IngressModeDefault = svc_gateway.OpenAIWSIngressModeCtxPool

	account := &svc_contracts.Account{
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeOAuth,
		Concurrency: 1,
		Extra: map[string]any{
			"openai_oauth_responses_websockets_v2_mode": svc_gateway.OpenAIWSIngressModeCtxPool,
		},
	}

	t.Run("ctx_pool mode routes to ws v2", func(t *testing.T) {
		decision := svc_gateway.NewOpenAIWSProtocolResolver(cfg).Resolve(account)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, decision.Transport)
		require.Equal(t, "ws_v2_mode_ctx_pool", decision.Reason)
	})

	t.Run("off mode routes to http", func(t *testing.T) {
		offAccount := &svc_contracts.Account{
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeOAuth,
			Concurrency: 1,
			Extra: map[string]any{
				"openai_oauth_responses_websockets_v2_mode": svc_gateway.OpenAIWSIngressModeOff,
			},
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(cfg).Resolve(offAccount)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportHTTPSSE, decision.Transport)
		require.Equal(t, "account_mode_off", decision.Reason)
	})

	t.Run("legacy boolean maps to ctx_pool in v2 router", func(t *testing.T) {
		legacyAccount := &svc_contracts.Account{
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Concurrency: 1,
			Extra: map[string]any{
				"openai_apikey_responses_websockets_v2_enabled": true,
			},
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(cfg).Resolve(legacyAccount)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, decision.Transport)
		require.Equal(t, "ws_v2_mode_ctx_pool", decision.Reason)
	})

	t.Run("passthrough mode routes to ws v2", func(t *testing.T) {
		passthroughAccount := &svc_contracts.Account{
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeOAuth,
			Concurrency: 1,
			Extra: map[string]any{
				"openai_oauth_responses_websockets_v2_mode": svc_gateway.OpenAIWSIngressModePassthrough,
			},
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(cfg).Resolve(passthroughAccount)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, decision.Transport)
		require.Equal(t, "ws_v2_mode_passthrough", decision.Reason)
	})

	t.Run("http_bridge mode routes to http_sse", func(t *testing.T) {
		httpBridgeAccount := &svc_contracts.Account{
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeOAuth,
			Concurrency: 1,
			Extra: map[string]any{
				"openai_oauth_responses_websockets_v2_mode": svc_gateway.OpenAIWSIngressModeHTTPBridge,
			},
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(cfg).Resolve(httpBridgeAccount)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportHTTPSSE, decision.Transport)
		require.Equal(t, "ws_v2_mode_http_bridge", decision.Reason)
	})

	t.Run("non-positive concurrency is rejected in v2 router", func(t *testing.T) {
		invalidConcurrency := &svc_contracts.Account{
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeOAuth,
			Extra: map[string]any{
				"openai_oauth_responses_websockets_v2_mode": svc_gateway.OpenAIWSIngressModeCtxPool,
			},
		}
		decision := svc_gateway.NewOpenAIWSProtocolResolver(cfg).Resolve(invalidConcurrency)
		require.Equal(t, svc_gateway.OpenAIUpstreamTransportHTTPSSE, decision.Transport)
		require.Equal(t, "account_concurrency_invalid", decision.Reason)
	})
}
