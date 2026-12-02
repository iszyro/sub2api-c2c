package administration_test

import (
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestOpenCodeGoDefaultProtocolRules(t *testing.T) {
	t.Parallel()
	cases := []struct {
		model string
		want  string
	}{
		{"grok-4.6", svc_contracts.APIProtocolResponses},
		{"opencode-go/gpt-5.6-luna", svc_contracts.APIProtocolResponses},
		{"muse-spark-1.3-contributor", svc_contracts.APIProtocolResponses},
		{"minimax-m3", svc_contracts.APIProtocolAnthropic},
		{"qwen3.8-max", svc_contracts.APIProtocolAnthropic},
		{"qwen3.7-plus", svc_contracts.APIProtocolAnthropic},
		{"glm-5.3", svc_contracts.APIProtocolChatCompletions},
		{"kimi-k3", svc_contracts.APIProtocolChatCompletions},
		{"deepseek-v4-pro", svc_contracts.APIProtocolChatCompletions},
		{"mimo-v2.5-pro", svc_contracts.APIProtocolChatCompletions},
		{"hy4-preview", svc_contracts.APIProtocolChatCompletions},
		{"omen-alpha", svc_contracts.APIProtocolChatCompletions},
		{"", svc_contracts.APIProtocolChatCompletions},
		{"unknown-model", svc_contracts.APIProtocolChatCompletions},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, svc_orchestration.MatchProtocolRules(tc.model, svc_orchestration.DefaultOpenCodeGoProtocolRules()), "model=%s", tc.model)
	}
}

func TestOpenCodeGoModelRoutedProtocol(t *testing.T) {
	t.Parallel()
	adaptive := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenCodeGo, Credentials: map[string]any{"api_protocol": svc_contracts.APIProtocolAdaptive}}
	require.Equal(t, svc_contracts.APIProtocolAnthropic, adaptive.ResolveModelRoutedProtocol("minimax-m3"))
	require.Equal(t, svc_contracts.APIProtocolResponses, adaptive.ResolveModelRoutedProtocol("grok-4.6"))
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, adaptive.ResolveModelRoutedProtocol("glm-5.3"))

	pinned := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenCodeGo, Credentials: map[string]any{"api_protocol": svc_contracts.APIProtocolChatCompletions}}
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, pinned.ResolveModelRoutedProtocol("minimax-m3"))

	empty := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenCodeGo}
	require.Equal(t, svc_contracts.APIProtocolResponses, empty.ResolveModelRoutedProtocol("gpt-5.6-luna"))
	require.Equal(t, svc_orchestration.AccountModeGo, empty.GetOpenCodeAccountMode())
	require.True(t, empty.IsOpenCodeGoPlan())

	zen := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenCodeGo, Credentials: map[string]any{"account_mode": svc_orchestration.AccountModeZen, "api_protocol": svc_contracts.APIProtocolAdaptive}}
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, zen.ResolveModelRoutedProtocol("minimax-m3"))
	require.Equal(t, svc_contracts.APIProtocolAnthropic, zen.ResolveModelRoutedProtocol("claude-opus-4-6"))
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, zen.ResolveModelRoutedProtocol("qwen3.8-max"))
	require.Equal(t, svc_contracts.APIProtocolAnthropic, zen.ResolveModelRoutedProtocol("qwen3.8-flash"))
	require.Equal(t, svc_contracts.APIProtocolAnthropic, zen.ResolveModelRoutedProtocol("qwen3.7-max"))
	require.Equal(t, svc_contracts.DefaultOpenCodeZenBaseURL, zen.GetOpenAIBaseURL())

	goAccount := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenCodeGo, Credentials: map[string]any{"account_mode": svc_orchestration.AccountModeGo, "api_protocol": svc_contracts.APIProtocolAdaptive}}
	require.Equal(t, svc_contracts.APIProtocolAnthropic, goAccount.ResolveModelRoutedProtocol("qwen3.8-max"))

	require.False(t, (&svc_contracts.Account{Platform: svc_contracts.PlatformKimi}).RoutesByModel())
}

func TestOpenCodeGoModelRoutedProtocolUsesAccountRules(t *testing.T) {
	t.Parallel()
	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenCodeGo,
		Credentials: map[string]any{
			"api_protocol": svc_contracts.APIProtocolAdaptive,
			svc_administration.ProtocolRulesCredentialKey: []any{
				map[string]any{"pattern": "grok-*", "protocol": svc_contracts.APIProtocolChatCompletions},
				map[string]any{"pattern": "deepseek-v4-flash", "protocol": svc_contracts.APIProtocolResponses},
				map[string]any{"pattern": "qwen*", "protocol": svc_contracts.APIProtocolAnthropic},
			},
		},
	}
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, account.ResolveModelRoutedProtocol("grok-4.6"))
	require.Equal(t, svc_contracts.APIProtocolResponses, account.ResolveModelRoutedProtocol("deepseek-v4-flash"))
	require.Equal(t, svc_contracts.APIProtocolAnthropic, account.ResolveModelRoutedProtocol("qwen3.8-max"))
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, account.ResolveModelRoutedProtocol("glm-5.3"))
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, account.ResolveModelRoutedProtocol("minimax-m3"))
}

func TestOpenCodeGoModelRoutedProtocolEmptyRulesAreAllChatCompletions(t *testing.T) {
	t.Parallel()
	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenCodeGo,
		Credentials: map[string]any{
			svc_administration.ProtocolRulesCredentialKey: []any{},
		},
	}
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, account.ResolveModelRoutedProtocol("grok-4.6"))
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, account.ResolveModelRoutedProtocol("minimax-m3"))
}

func TestOpenCodeGoModelRoutedProtocolFirstMatchWins(t *testing.T) {
	t.Parallel()
	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenCodeGo,
		Credentials: map[string]any{
			svc_administration.ProtocolRulesCredentialKey: []any{
				map[string]any{"pattern": "gpt-5.6-luna", "protocol": svc_contracts.APIProtocolChatCompletions},
				map[string]any{"pattern": "gpt-*", "protocol": svc_contracts.APIProtocolResponses},
			},
		},
	}
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, account.ResolveModelRoutedProtocol("gpt-5.6-luna"))
	require.Equal(t, svc_contracts.APIProtocolResponses, account.ResolveModelRoutedProtocol("gpt-5.4"))
}

func TestOpenCodeGoUnmatchedFallsBackToChatCompletions(t *testing.T) {
	t.Parallel()
	withRules := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenCodeGo,
		Credentials: map[string]any{
			"api_protocol": svc_contracts.APIProtocolAdaptive,
			svc_administration.ProtocolRulesCredentialKey: []any{
				map[string]any{"pattern": "grok-*", "protocol": svc_contracts.APIProtocolResponses},
				map[string]any{"pattern": "gpt-*", "protocol": svc_contracts.APIProtocolResponses},
				map[string]any{"pattern": "qwen*", "protocol": svc_contracts.APIProtocolAnthropic},
			},
		},
	}
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, withRules.ResolveModelRoutedProtocol("deepseek-v4-flash"))
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, withRules.ResolveModelRoutedProtocol("glm-5.3"))
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, withRules.ResolveModelRoutedProtocol("omen-alpha"))
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, withRules.ResolveModelRoutedProtocol("kimi-k3"))
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, withRules.ResolveModelRoutedProtocol("unknown-model"))
	require.Equal(t, svc_contracts.APIProtocolResponses, withRules.ResolveModelRoutedProtocol("grok-4.6"))
	require.Equal(t, svc_contracts.APIProtocolAnthropic, withRules.ResolveModelRoutedProtocol("qwen3.8-flash"))

	defaults := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenCodeGo}
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, defaults.ResolveModelRoutedProtocol("deepseek-v4-flash"))
}

func TestParseOpenCodeGoProtocolRulesAcceptsTypedMaps(t *testing.T) {
	t.Parallel()
	rules, err := svc_administration.ParseProtocolRules([]map[string]any{
		{"pattern": "grok-*", "protocol": svc_contracts.APIProtocolResponses},
		{"pattern": "qwen*", "protocol": svc_contracts.APIProtocolAnthropic},
	})
	require.NoError(t, err)
	require.Equal(t, []svc_contracts.ProtocolRule{
		{Pattern: "grok-*", Protocol: svc_contracts.APIProtocolResponses},
		{Pattern: "qwen*", Protocol: svc_contracts.APIProtocolAnthropic},
	}, rules)
}

func TestShouldForwardOpenAIResponsesViaRawChatCompletions_OpenCodeGoIgnoresProbe(t *testing.T) {
	t.Parallel()
	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenCodeGo,
		Type:     svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_protocol": svc_contracts.APIProtocolAdaptive,
		},
		Extra: map[string]any{
			"openai_responses_supported": false,
		},
	}
	require.False(t, svc_gateway.ShouldForwardOpenAIResponsesViaRawChatCompletions(account))
	require.Equal(t, svc_contracts.APIProtocolResponses, account.ResolveModelRoutedProtocol("grok-4.6"))
	require.Equal(t, svc_contracts.APIProtocolResponses, account.ResolveModelRoutedProtocol("gpt-5.6-luna"))
	require.Equal(t, svc_contracts.APIProtocolAnthropic, account.ResolveModelRoutedProtocol("qwen3.8-flash"))
}

func TestStampOpenAIResponsesUpstreamEndpoint(t *testing.T) {
	t.Parallel()
	result := &svc_gateway.OpenAIForwardResult{}
	svc_gateway.StampOpenAIResponsesUpstreamEndpoint(nil, result)
	require.Equal(t, "/v1/responses", result.UpstreamEndpoint)

	existing := &svc_gateway.OpenAIForwardResult{UpstreamEndpoint: "/v1/messages"}
	svc_gateway.StampOpenAIResponsesUpstreamEndpoint(nil, existing)
	require.Equal(t, "/v1/messages", existing.UpstreamEndpoint)
}

func TestNormalizeOpenCodeGoProtocolRulesCredentials(t *testing.T) {
	t.Parallel()
	require.NoError(t, svc_administration.NormalizeProtocolRulesCredentials(nil))
	require.NoError(t, svc_administration.NormalizeProtocolRulesCredentials(map[string]any{}))

	creds := map[string]any{
		svc_administration.ProtocolRulesCredentialKey: []any{
			map[string]any{"pattern": " Grok-* ", "protocol": svc_contracts.APIProtocolResponses},
		},
	}
	require.NoError(t, svc_administration.NormalizeProtocolRulesCredentials(creds))
	rules, ok := creds[svc_administration.ProtocolRulesCredentialKey].([]any)
	require.True(t, ok)
	require.NotEmpty(t, rules)
	entry, ok := rules[0].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "grok-*", entry["pattern"])

	err := svc_administration.NormalizeProtocolRulesCredentials(map[string]any{
		svc_administration.ProtocolRulesCredentialKey: []any{
			map[string]any{"pattern": "*grok", "protocol": svc_contracts.APIProtocolResponses},
		},
	})
	require.Error(t, err)

	err = svc_administration.NormalizeProtocolRulesCredentials(map[string]any{
		svc_administration.ProtocolRulesCredentialKey: []any{
			map[string]any{"pattern": "grok-*", "protocol": "adaptive"},
		},
	})
	require.Error(t, err)
}

func TestOpenCodeGoQuotaURL(t *testing.T) {
	t.Parallel()
	const want = "https://opencode.ai/zen/go/v1/usage"
	cases := []struct {
		name    string
		baseURL string
		want    string
	}{
		{"empty falls back to default", "", want},
		{"chat base (/v1)", svc_contracts.DefaultOpenCodeGoBaseURL, want},
		{"chat base trailing slash", svc_contracts.DefaultOpenCodeGoBaseURL + "/", want},
		{"anthropic base (no /v1)", svc_orchestration.DefaultOpenCodeGoAnthropicBaseURL, want},
		{"anthropic base trailing slash", svc_orchestration.DefaultOpenCodeGoAnthropicBaseURL + "/", want},
		{"zen base stays idempotent", svc_contracts.DefaultOpenCodeZenBaseURL, "https://opencode.ai/zen/v1/usage"},
		{"custom base with /v1", "https://custom.example/v1", "https://custom.example/v1/usage"},
		{"custom base with /v1 trailing slash", "https://custom.example/v1/", "https://custom.example/v1/usage"},
		// 与 kimiQuotaURL 同语义：无条件补 /v1，非官方域名同样归一。
		{"custom base without /v1", "https://custom.example", "https://custom.example/v1/usage"},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, svc_gateway.OpenCodeGoQuotaURL(tc.baseURL), "case=%s", tc.name)
	}
}

func TestDefaultOpenCodeGoModelIDsCoverDocumentedCatalog(t *testing.T) {
	t.Parallel()
	ids := svc_administration.DefaultOpenCodeGoModelIDs()
	require.Contains(t, ids, "grok-4.6")
	require.Contains(t, ids, "minimax-m3")
	require.Contains(t, ids, "glm-5.3")
	require.NotEmpty(t, ids)
}

func TestIsOpenCodeUnsupportedModel(t *testing.T) {
	t.Parallel()
	cases := []struct {
		model string
		want  bool
	}{
		{"gemini-3.8-flash", true},
		{"gemini-3.7-flash", true},
		{"opencode/gemini-3.8-flash", true},
		{"opencode-go/gemini-3.1-pro", true},
		{"jev-1.13", true},
		{"jev-1.13-free", true},
		{"opencode/jev-1.13", true},
		{"qwen3.8-max", false},
		{"qwen3.8-flash", false},
		{"gpt-5.6-luna", false},
		{"grok-4.6", false},
		{"minimax-m3", false},
		{"glm-5.3", false},
		{"", false},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, svc_contracts.IsOpenCodeUnsupportedModel(tc.model), "model=%s", tc.model)
	}
}
