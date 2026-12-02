//go:build unit

package gateway_test

import (
	context "context"
	openai_compat "github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	strings "strings"
	testing "testing"
)

func routingTestAccount(platform, accountType string, credentials, extra map[string]any) *svc_contracts.Account {
	if credentials == nil {
		credentials = map[string]any{}
	}
	credentials["api_key"] = "sk-test"
	return &svc_contracts.Account{Platform: platform, Type: accountType, Credentials: credentials, Extra: extra}
}

func TestResolveUpstreamProtocol(t *testing.T) {
	t.Parallel()

	const (
		cc        = svc_contracts.APIProtocolChatCompletions
		responses = svc_contracts.APIProtocolResponses
		anthropic = svc_contracts.APIProtocolAnthropic
	)
	adaptive := func(platform string) *svc_contracts.Account {
		return routingTestAccount(platform, svc_contracts.AccountTypeAPIKey, map[string]any{"api_protocol": svc_contracts.APIProtocolAdaptive}, nil)
	}
	pinned := func(platform, protocol string) *svc_contracts.Account {
		return routingTestAccount(platform, svc_contracts.AccountTypeAPIKey, map[string]any{"api_protocol": protocol}, nil)
	}
	openCode := func(mode string, credentials map[string]any) *svc_contracts.Account {
		if credentials == nil {
			credentials = map[string]any{}
		}
		credentials["account_mode"] = mode
		return routingTestAccount(svc_contracts.PlatformOpenCodeGo, svc_contracts.AccountTypeAPIKey, credentials, nil)
	}
	openAIWithProbe := func(accountType string, supported any) *svc_contracts.Account {
		extra := map[string]any{}
		if supported != nil {
			extra[openai_compat.ExtraKeyResponsesSupported] = supported
		}
		return routingTestAccount(svc_contracts.PlatformOpenAI, accountType, nil, extra)
	}

	cases := []struct {
		name    string
		account *svc_contracts.Account
		inbound string
		model   string
		want    string
	}{
		// 按入站协议分流（国产单一厂商 adaptive）
		{"kimi adaptive anthropic inbound", adaptive(svc_contracts.PlatformKimi), anthropic, "", anthropic},
		{"kimi adaptive cc inbound", adaptive(svc_contracts.PlatformKimi), cc, "", cc},
		{"kimi adaptive responses inbound", adaptive(svc_contracts.PlatformKimi), responses, "", responses},
		{"zhipu adaptive responses inbound falls back to cc", adaptive(svc_contracts.PlatformZhipu), responses, "", cc},
		{"zhipu adaptive anthropic inbound", adaptive(svc_contracts.PlatformZhipu), anthropic, "", anthropic},

		// 显式固定协议，与入站无关
		{"kimi pinned anthropic", pinned(svc_contracts.PlatformKimi, anthropic), cc, "", anthropic},
		{"kimi pinned cc", pinned(svc_contracts.PlatformKimi, cc), responses, "", cc},
		{"kimi pinned responses", pinned(svc_contracts.PlatformKimi, responses), anthropic, "", responses},
		{"zhipu pinned responses is unsupported and stays cc", pinned(svc_contracts.PlatformZhipu, responses), responses, "", cc},

		// 按模型分流（多模型聚合平台），与入站无关
		{"opencode go gpt", openCode(svc_orchestration.AccountModeGo, nil), anthropic, "gpt-5.6-luna", responses},
		{"opencode go minimax", openCode(svc_orchestration.AccountModeGo, nil), responses, "minimax-m3", anthropic},
		{"opencode go glm falls back to cc", openCode(svc_orchestration.AccountModeGo, nil), anthropic, "glm-5.3", cc},
		{"opencode go claude has no rule", openCode(svc_orchestration.AccountModeGo, nil), anthropic, "claude-sonnet-4", cc},
		{"opencode zen claude", openCode(svc_orchestration.AccountModeZen, nil), cc, "claude-sonnet-4", anthropic},
		{"opencode account rules override defaults", openCode(svc_orchestration.AccountModeGo, map[string]any{
			"protocol_rules": []any{map[string]any{"pattern": "glm-*", "protocol": anthropic}},
		}), cc, "glm-5.3", anthropic},
		{"opencode account rules miss falls back to cc", openCode(svc_orchestration.AccountModeGo, map[string]any{
			"protocol_rules": []any{map[string]any{"pattern": "glm-*", "protocol": anthropic}},
		}), cc, "gpt-5.6-luna", cc},
		{"opencode pinned protocol beats rules", openCode(svc_orchestration.AccountModeGo, map[string]any{"api_protocol": cc}), anthropic, "gpt-5.6-luna", cc},
		{"opencode ignores responses probe", func() *svc_contracts.Account {
			account := openCode(svc_orchestration.AccountModeGo, nil)
			account.Extra = map[string]any{openai_compat.ExtraKeyResponsesSupported: false}
			return account
		}(), cc, "gpt-5.6-luna", responses},

		// 无 profile 的账号按探针决定 Responses / CC
		{"openai apikey unknown probe", openAIWithProbe(svc_contracts.AccountTypeAPIKey, nil), cc, "", responses},
		{"openai apikey probe unsupported", openAIWithProbe(svc_contracts.AccountTypeAPIKey, false), anthropic, "", cc},
		{"openai oauth ignores probe", openAIWithProbe(svc_contracts.AccountTypeOAuth, false), cc, "", responses},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, svc_gateway.ResolveUpstreamProtocol(tc.account, tc.inbound, tc.model, nil), tc.name)
	}
}

func TestRoutesByModelOnlyForAggregators(t *testing.T) {
	t.Parallel()

	aggregators := map[string]bool{svc_contracts.PlatformOpenCodeGo: true, svc_contracts.PlatformCommandCode: true}
	for platform, profile := range svc_identity.ProviderProfiles {
		account := &svc_contracts.Account{Platform: platform}
		require.Equal(t, aggregators[platform], account.RoutesByModel(), platform)
		require.Equal(t, aggregators[platform], profile.Routing == svc_orchestration.ProviderRoutingByModel, platform)
	}
	require.False(t, (&svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI}).RoutesByModel())
	require.False(t, (*svc_contracts.Account)(nil).RoutesByModel())
}

func TestUpstreamRoutingModelOnlyForModelRoutedAccounts(t *testing.T) {
	t.Parallel()

	body := []byte(`{"model":"gpt-5.6-luna","input":"hi"}`)
	openCode := routingTestAccount(svc_contracts.PlatformOpenCodeGo, svc_contracts.AccountTypeAPIKey, map[string]any{
		"model_mapping": map[string]any{"gpt-5.6-luna": "glm-5.3"},
	}, nil)
	require.Equal(t, "glm-5.3", svc_gateway.UpstreamRoutingModel(openCode, body, ""))
	require.Empty(t, svc_gateway.UpstreamRoutingModel(routingTestAccount(svc_contracts.PlatformKimi, svc_contracts.AccountTypeAPIKey, nil, nil), body, ""))
}

// /v1/responses 转 Anthropic 上游时，计费模型名与上游模型名都应是去除首尾空白的
// 请求模型；按模型分流（OpenCode）与显式 anthropic 协议（Kimi）账号行为一致。
func TestResponsesToNativeAnthropicTrimsBillingModel(t *testing.T) {
	gin.SetMode(gin.TestMode)

	openCode := &svc_contracts.Account{
		ID:          703,
		Name:        "opencode-go",
		Platform:    svc_contracts.PlatformOpenCodeGo,
		Type:        svc_contracts.AccountTypeAPIKey,
		Concurrency: 1,
		Credentials: map[string]any{
			"api_key":      "sk-test",
			"account_mode": svc_orchestration.AccountModeGo,
			"api_base_urls": map[string]any{
				svc_contracts.APIProtocolAnthropic: "http://anthropic.example",
			},
		},
	}
	for _, tc := range []struct {
		name    string
		account *svc_contracts.Account
		model   string
	}{
		{"opencode by model", openCode, "minimax-m3"},
		{"kimi pinned anthropic", nativeAnthropicTestAccount(), "kimi-k2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(`{"model":" ` + tc.model + ` ","input":"hello","stream":false}`)
			upstream := &httpUpstreamRecorder{resp: nativeAnthropicStreamResponse()}
			svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}

			result, err := svc.Forward(context.Background(), adaptiveProtocolTestContext("/v1/responses", body), tc.account, body)
			require.NoError(t, err)
			require.True(t, strings.HasSuffix(upstream.lastReq.URL.Path, "/v1/messages"), upstream.lastReq.URL.String())
			require.Equal(t, tc.model, gjson.GetBytes(upstream.lastBody, "model").String())
			require.Equal(t, tc.model, result.BillingModel)
		})
	}
}
