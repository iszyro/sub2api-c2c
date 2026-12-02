//go:build unit

package gateway_test

import (
	fmt "fmt"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	testing "testing"
	time "time"
)

// commandCodeTestAccount 只带 api_key：端点与分流规则全部来自 provider profile。
func commandCodeTestAccount(id int64) *svc_contracts.Account {
	return &svc_contracts.Account{
		ID:          id,
		Name:        "cc",
		Platform:    svc_contracts.PlatformCommandCode,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Concurrency: 1,
		Credentials: map[string]any{"api_key": "user_test_key"},
	}
}

func TestCommandCodeProfileRoutesByModel(t *testing.T) {
	account := commandCodeTestAccount(1)
	require.True(t, account.IsMultiProtocolAPIKey())
	require.True(t, account.RoutesByModel())
	require.False(t, account.RoutesProtocolByInbound())
	require.Equal(t, svc_contracts.APIProtocolAdaptive, account.GetAPIProtocol())
	require.Equal(t, svc_contracts.DefaultCommandCodeBaseURL, account.GetOpenAIBaseURL())
	require.Equal(t, svc_orchestration.DefaultCommandCodeAnthropicBaseURL, account.GetCNProtocolBaseURL(svc_contracts.APIProtocolAnthropic))
	require.Equal(t, svc_contracts.DefaultCommandCodeBaseURL, account.GetCNProtocolBaseURL(svc_contracts.APIProtocolResponses))

	// 未取到模型目录时按内置规则：Claude 只走 Anthropic；GPT 支持 Responses 与 Chat
	// Completions（同协议直通，Anthropic 入站走首选 Responses）；其余只保证 Chat Completions。
	for _, inbound := range []string{svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses, svc_contracts.APIProtocolAnthropic} {
		require.Equal(t, svc_contracts.APIProtocolAnthropic, svc_gateway.ResolveUpstreamProtocol(account, inbound, "claude-sonnet-4-6", nil), inbound)
		require.Equal(t, svc_contracts.APIProtocolChatCompletions, svc_gateway.ResolveUpstreamProtocol(account, inbound, "deepseek/deepseek-v4-flash", nil), inbound)
	}
	require.Equal(t, svc_contracts.APIProtocolResponses, svc_gateway.ResolveUpstreamProtocol(account, svc_contracts.APIProtocolResponses, "gpt-5.5", nil))
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, svc_gateway.ResolveUpstreamProtocol(account, svc_contracts.APIProtocolChatCompletions, "gpt-5.5", nil))
	require.Equal(t, svc_contracts.APIProtocolResponses, svc_gateway.ResolveUpstreamProtocol(account, svc_contracts.APIProtocolAnthropic, "gpt-5.5", nil))

	// 显式协议优先于内置规则。
	account.Credentials["api_protocol"] = svc_contracts.APIProtocolChatCompletions
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, svc_gateway.ResolveUpstreamProtocol(account, svc_contracts.APIProtocolAnthropic, "claude-sonnet-4-6", nil))
}

func TestCommandCodeNativeAnthropicTargetURL(t *testing.T) {
	svc := &svc_gateway.OpenAIGatewayService{}
	targetURL, err := svc.NativeAnthropicTargetURL(commandCodeTestAccount(2))
	require.NoError(t, err)
	require.Equal(t, "https://api.commandcode.ai/provider/v1/messages", targetURL)
}

func TestAccountTestService_CommandCodeClaudeUsesAnthropicMessages(t *testing.T) {
	account := commandCodeTestAccount(501)
	svc, upstream := adaptiveCNAccountTestService(account, adaptiveCNAnthropicTestResponse())
	c, recorder := newTestContext()

	err := svc.TestAccountConnection(c, account.ID, "claude-sonnet-4-6", "hi", svc_accounttest.AccountTestModeDefault)

	require.NoError(t, err)
	require.Len(t, upstream.requests, 1)
	require.Equal(t, "https://api.commandcode.ai/provider/v1/messages", upstream.requests[0].URL.String())
	require.Equal(t, "user_test_key", upstream.requests[0].Header.Get("x-api-key"))
	require.Contains(t, recorder.Body.String(), `"type":"test_complete"`)
}

// 连接测试与转发共用端点拼接：按模型分流的平台，Anthropic 基址带 /v1 也合法。
func TestAccountTestService_CommandCodeAnthropicBaseWithVersion(t *testing.T) {
	account := commandCodeTestAccount(504)
	account.Credentials["api_base_urls"] = map[string]any{svc_contracts.APIProtocolAnthropic: "https://api.commandcode.ai/provider/v1"}
	svc, upstream := adaptiveCNAccountTestService(account, adaptiveCNAnthropicTestResponse())
	c, recorder := newTestContext()

	err := svc.TestAccountConnection(c, account.ID, "claude-sonnet-4-6", "hi", svc_accounttest.AccountTestModeDefault)

	require.NoError(t, err)
	require.Len(t, upstream.requests, 1)
	require.Equal(t, "https://api.commandcode.ai/provider/v1/messages", upstream.requests[0].URL.String())
	require.Contains(t, recorder.Body.String(), `"type":"test_complete"`)

	target, err := (&svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig()}).NativeAnthropicTargetURL(account)
	require.NoError(t, err)
	require.Equal(t, upstream.requests[0].URL.String(), target)
}

// 连接测试与网关同一判定：模型目录决定协议时，测试也按目录选择端点。
func TestAccountTestService_CommandCodeUsesModelCatalog(t *testing.T) {
	base := fmt.Sprintf("http://cc-test-%d.example/provider/v1", time.Now().UnixNano())
	account := commandCodeTestAccount(505)
	account.Credentials["api_base_urls"] = map[string]any{
		svc_contracts.APIProtocolChatCompletions: base,
		svc_contracts.APIProtocolResponses:       base,
	}
	url := svc_contracts.BuildOpenAIModelsURL(base)
	svc_gateway.UpstreamModelProtocols.InternalStore(svc_gateway.ModelProtocolCatalogKey(account, url),
		map[string][]string{"vendor/responses-only": {svc_contracts.APIProtocolResponses}}, nil, time.Now())
	svc, upstream := adaptiveCNAccountTestService(account, adaptiveCNResponsesTestResponse())
	svc.OpenaiGatewayService = &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
	c, recorder := newTestContext()

	err := svc.TestAccountConnection(c, account.ID, "vendor/responses-only", "hi", svc_accounttest.AccountTestModeDefault)

	require.NoError(t, err)
	require.Len(t, upstream.requests, 1)
	require.Equal(t, base+"/responses", upstream.requests[0].URL.String())
	require.Contains(t, recorder.Body.String(), `"type":"test_complete"`)
}

func TestAccountTestService_CommandCodeGPTUsesResponses(t *testing.T) {
	account := commandCodeTestAccount(502)
	svc, upstream := adaptiveCNAccountTestService(account, adaptiveCNResponsesTestResponse())
	c, recorder := newTestContext()

	err := svc.TestAccountConnection(c, account.ID, "gpt-5.5", "hi", svc_accounttest.AccountTestModeDefault)

	require.NoError(t, err)
	require.Len(t, upstream.requests, 1)
	require.Equal(t, "https://api.commandcode.ai/provider/v1/responses", upstream.requests[0].URL.String())
	require.Equal(t, "Bearer user_test_key", upstream.requests[0].Header.Get("Authorization"))
	require.Contains(t, recorder.Body.String(), `"type":"test_complete"`)
}

func TestAccountTestService_CommandCodeEmptyModelUsesProfileDefault(t *testing.T) {
	account := commandCodeTestAccount(503)
	svc, upstream := adaptiveCNAccountTestService(account, adaptiveCNChatTestResponse())
	c, recorder := newTestContext()

	err := svc.TestAccountConnection(c, account.ID, "", "hi", svc_accounttest.AccountTestModeDefault)

	require.NoError(t, err)
	require.Len(t, upstream.requests, 1)
	require.Equal(t, "https://api.commandcode.ai/provider/v1/chat/completions", upstream.requests[0].URL.String())
	require.Equal(t, svc_orchestration.DefaultCommandCodeTestModel, gjson.GetBytes(upstream.lastBody, "model").String())
	require.Contains(t, recorder.Body.String(), `"type":"test_complete"`)
}

// 仅在 profile 登记、按入站协议分流的新供应商：adaptive 测试走原生端点探测，
// 跳过 profile 未提供的 Anthropic 端点，不再落入 Claude 测试路径。
func TestAccountTestService_ByInboundProviderSkipsMissingNativeEndpoints(t *testing.T) {
	const platform = "test_inbound_only_chat"
	svc_identity.ProviderProfiles[platform] = &svc_contracts.ProviderProfile{
		Platform: platform, DefaultMode: svc_orchestration.AccountModePayG, Routing: svc_orchestration.ProviderRoutingByInbound,
		DefaultTestModel: "inbound-test-model",
		Modes: map[string]svc_orchestration.ProviderEndpoints{svc_orchestration.AccountModePayG: {BaseURLs: map[string]string{
			svc_contracts.APIProtocolChatCompletions: "https://inbound.example.com/v1",
		}}},
	}
	t.Cleanup(func() { delete(svc_identity.ProviderProfiles, platform) })

	account := &svc_contracts.Account{
		ID: 601, Name: "inbound", Platform: platform, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Concurrency: 1,
		Credentials: map[string]any{"api_key": "sk-inbound", "api_protocol": svc_contracts.APIProtocolAdaptive},
	}
	svc, upstream := adaptiveCNAccountTestService(account, adaptiveCNChatTestResponse())
	c, recorder := newTestContext()

	err := svc.TestAccountConnection(c, account.ID, "", "hi", svc_accounttest.AccountTestModeDefault)

	require.NoError(t, err)
	require.Len(t, upstream.requests, 1)
	require.Equal(t, "https://inbound.example.com/v1/chat/completions", upstream.requests[0].URL.String())
	require.Equal(t, "inbound-test-model", gjson.GetBytes(upstream.lastBody, "model").String())
	require.Contains(t, recorder.Body.String(), `"type":"test_complete"`)
}

// 官方主机不做上游计费探测：中转站的计费接口在官方 API 上不存在，只会把 Key 发往官方主机。
func TestCommandCodeOfficialHostSkipsUpstreamBillingProbe(t *testing.T) {
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI(svc_contracts.DefaultCommandCodeBaseURL))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI(svc_orchestration.DefaultCommandCodeAnthropicBaseURL))
}
