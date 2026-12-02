package gateway_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestShouldFlattenOpenAIResponsesNamespaces(t *testing.T) {
	oauth := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	apiKey := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	grokOAuth := &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth}

	flattenOAuth := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeOAuth,
		Extra:    map[string]any{"openai_responses_flatten_namespaces": true},
	}
	flattenAPIKey := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Extra:    map[string]any{"openai_responses_flatten_namespaces": true},
	}

	tests := []struct {
		name               string
		account            *svc_contracts.Account
		transport          svc_gateway.OpenAIUpstreamTransport
		passthroughEnabled bool
		compactPath        bool
		want               bool
	}{

		{name: "oauth_http_default_preserves", account: oauth, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: false},
		{name: "oauth_http_passthrough_default_preserves", account: oauth, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, passthroughEnabled: true, want: false},
		{name: "oauth_wsv2_default_preserves", account: oauth, transport: svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, want: false},

		{name: "oauth_compact_flattens", account: oauth, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, compactPath: true, want: true},
		{name: "oauth_compact_wsv2_preserves", account: oauth, transport: svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, compactPath: true, want: false},
		{name: "apikey_compact", account: apiKey, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, compactPath: true, want: false},
		{name: "oauth_flatten_enabled_http", account: flattenOAuth, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: true},
		{name: "oauth_flatten_enabled_http_passthrough", account: flattenOAuth, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, passthroughEnabled: true, want: true},

		{name: "oauth_flatten_enabled_wsv2", account: flattenOAuth, transport: svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, want: false},

		{name: "oauth_flatten_enabled_wsv2_passthrough", account: flattenOAuth, transport: svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, passthroughEnabled: true, want: true},

		{name: "apikey_flatten_enabled_http", account: flattenAPIKey, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: false},
		{name: "apikey_http", account: apiKey, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: false},
		{name: "grok_oauth_http", account: grokOAuth, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: false},
		{name: "nil_account", account: nil, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, svc_gateway.ShouldFlattenOpenAIResponsesNamespaces(
				tt.account, tt.transport, tt.passthroughEnabled, tt.compactPath,
			))
		})
	}
}

func TestShouldKeepOpenAIResponsesToolCallNamespaces(t *testing.T) {
	oauth := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	apiKey := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	setupToken := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeSetupToken}
	flattenOAuth := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeOAuth,
		Extra:    map[string]any{"openai_responses_flatten_namespaces": true},
	}

	tests := []struct {
		name               string
		account            *svc_contracts.Account
		transport          svc_gateway.OpenAIUpstreamTransport
		passthroughEnabled bool
		compactPath        bool
		body               []byte
		want               bool
	}{

		{name: "oauth_http_keeps", account: oauth, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: true},
		{name: "oauth_http_passthrough_keeps", account: oauth, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, passthroughEnabled: true, want: true},

		{name: "oauth_compact_strips", account: oauth, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, compactPath: true, want: false},

		{name: "oauth_flatten_enabled_strips", account: flattenOAuth, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: false},

		{name: "oauth_wsv2_keeps", account: oauth, transport: svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, want: true},

		{name: "oauth_compact_wsv2_strips", account: oauth, transport: svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, compactPath: true, want: false},

		{name: "apikey_without_namespace_tool_strips", account: apiKey, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: false},
		{name: "apikey_with_namespace_tool_keeps", account: apiKey, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, body: []byte(`{"tools":[{"type":"namespace","name":"mcp__codex_app","tools":[]}]}`), want: true},
		{name: "apikey_with_mixed_case_namespace_tool_keeps", account: apiKey, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, body: []byte(`{"tools":[{"type":" Namespace ","name":"mcp__codex_app","tools":[]}]}`), want: true},
		{name: "apikey_with_lite_additional_namespace_tool_keeps", account: apiKey, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, body: []byte(`{"input":[{"type":"additional_tools","role":"developer","tools":[{"type":"namespace","name":"mcp__cua_repl","tools":[{"type":"function","name":"js"}]}]}]}`), want: true},
		{name: "apikey_with_mixed_case_lite_carrier_keeps", account: apiKey, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, body: []byte(`{"input":[{"type":" Additional_Tools ","tools":[{"type":" Namespace ","name":"mcp__cua_repl","tools":[]}]}]}`), want: true},
		{name: "apikey_with_lite_function_only_strips", account: apiKey, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, body: []byte(`{"input":[{"type":"additional_tools","tools":[{"type":"function","name":"js","namespace":"mcp__cua_repl"}]}]}`), want: false},
		{name: "apikey_function_tool_with_namespace_field_strips", account: apiKey, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, body: []byte(`{"tools":[{"type":"function","name":"automation_update","namespace":"mcp__codex_app"}]}`), want: false},
		{name: "apikey_compact_with_namespace_tool_strips", account: apiKey, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, compactPath: true, body: []byte(`{"tools":[{"type":"namespace","name":"mcp__codex_app","tools":[]}]}`), want: false},
		{name: "setup_token_keeps", account: setupToken, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: true},
		{name: "nil_account", account: nil, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, svc_gateway.ShouldKeepOpenAIResponsesToolCallNamespaces(
				tt.account, tt.transport, tt.passthroughEnabled, tt.compactPath, tt.body,
			))
		})
	}
}

func TestShouldStripOpenAIResponsesInputNamespaces(t *testing.T) {
	oauth := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	apiKey := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	setupToken := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeSetupToken}
	grokOAuth := &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth}

	tests := []struct {
		name               string
		account            *svc_contracts.Account
		transport          svc_gateway.OpenAIUpstreamTransport
		passthroughEnabled bool
		want               bool
	}{
		{name: "oauth_http", account: oauth, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: true},
		{name: "apikey_http", account: apiKey, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: true},
		{name: "oauth_wsv2", account: oauth, transport: svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, want: false},
		{name: "apikey_wsv2", account: apiKey, transport: svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, want: false},
		{name: "oauth_wsv2_passthrough", account: oauth, transport: svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, passthroughEnabled: true, want: true},
		{name: "apikey_wsv2_passthrough", account: apiKey, transport: svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2, passthroughEnabled: true, want: true},
		{name: "setup_token_http", account: setupToken, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: true},
		{name: "grok_oauth_http", account: grokOAuth, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: false},
		{name: "nil_account", account: nil, transport: svc_gateway.OpenAIUpstreamTransportHTTPSSE, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, svc_gateway.ShouldStripOpenAIResponsesInputNamespaces(tt.account, tt.transport, tt.passthroughEnabled))
		})
	}
}
