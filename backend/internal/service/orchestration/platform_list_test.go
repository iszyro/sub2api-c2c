//go:build unit

package orchestration_test

import (
	domain "github.com/Wei-Shaw/sub2api/internal/domain"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

// 以下为重构前各处手写的平台列表 / switch，作为平台清单派生结果的等价基准；
// 重构后新登记的平台（Command Code、Cline）按同类平台（OpenCode）的位置补入。
var (
	legacyAllPlatforms = []string{
		svc_contracts.PlatformAnthropic, svc_contracts.PlatformOpenAI, svc_contracts.PlatformGemini, svc_contracts.PlatformAntigravity, svc_contracts.PlatformGrok,
		svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo, svc_contracts.PlatformTypeSafe,
		svc_contracts.PlatformCommandCode,
		svc_contracts.PlatformCline,
	}
	legacySchedulerSnapshotPlatforms = []string{
		svc_contracts.PlatformAnthropic, svc_contracts.PlatformGemini, svc_contracts.PlatformOpenAI, svc_contracts.PlatformAntigravity, svc_contracts.PlatformGrok,
		svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo, svc_contracts.PlatformTypeSafe,
		svc_contracts.PlatformCommandCode,
		svc_contracts.PlatformCline,
	}
	legacyCompositeMatchingPlatforms = legacySchedulerSnapshotPlatforms
	legacyMultiProtocolProviders     = []string{svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo, svc_contracts.PlatformCommandCode, svc_contracts.PlatformCline}
	platformProbeValues              = append(append([]string{}, legacyAllPlatforms...), svc_contracts.PlatformComposite, "", "moonshot", "Kimi", "openai ", "glm", "bogus")
	platformProbeAccountTypes        = []string{svc_contracts.AccountTypeAPIKey, svc_contracts.AccountTypeOAuth, svc_contracts.AccountTypeSetupToken, svc_contracts.AccountTypeUpstream, ""}
)

func legacyIsCNProvider(platform string) bool {
	switch platform {
	case svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax:
		return true
	}
	return false
}

func legacyIsOpenAICompatible(platform string) bool {
	return platform == svc_contracts.PlatformOpenAI || platform == svc_contracts.PlatformGrok || legacyIsCNProvider(platform) || platform == svc_contracts.PlatformOpenCodeGo || platform == svc_contracts.PlatformCommandCode || platform == svc_contracts.PlatformCline
}

func legacyNormalizeOpenAICompatiblePlatform(platform string) string {
	switch platform {
	case svc_contracts.PlatformGrok, svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo, svc_contracts.PlatformCommandCode, svc_contracts.PlatformCline:
		return platform
	}
	return svc_contracts.PlatformOpenAI
}

func legacyIsUpstreamBillingProbeIdentity(platform, accountType string) bool {
	if accountType != svc_contracts.AccountTypeAPIKey {
		return false
	}
	switch platform {
	case svc_contracts.PlatformOpenAI, svc_contracts.PlatformAnthropic, svc_contracts.PlatformGemini, svc_contracts.PlatformAntigravity, svc_contracts.PlatformGrok,
		svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo,
		svc_contracts.PlatformTypeSafe, svc_contracts.PlatformCommandCode, svc_contracts.PlatformCline:
		return true
	}
	return false
}

func legacyIsHeaderOverrideEligible(platform, accountType string) bool {
	switch platform {
	case svc_contracts.PlatformAnthropic, svc_contracts.PlatformOpenAI, svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo, svc_contracts.PlatformCommandCode, svc_contracts.PlatformCline:
		return accountType == svc_contracts.AccountTypeAPIKey
	case svc_contracts.PlatformGrok:
		return accountType == svc_contracts.AccountTypeAPIKey || accountType == svc_contracts.AccountTypeOAuth
	}
	return false
}

func legacyIsConcreteRequestPlatform(platform string) bool {
	for _, p := range legacyAllPlatforms {
		if p == platform {
			return true
		}
	}
	return false
}

func TestPlatformListDerivedListsMatchLegacy(t *testing.T) {
	require.Equal(t, legacyAllPlatforms, svc_settings.AllowedQuotaPlatforms)
	require.Equal(t, legacySchedulerSnapshotPlatforms, svc_orchestration.SchedulerSnapshotPlatforms())
	require.Equal(t, legacyCompositeMatchingPlatforms, svc_orchestration.MatchingPlatforms(svc_contracts.PlatformComposite))
	require.Equal(t, []string{svc_contracts.PlatformKimi}, svc_orchestration.MatchingPlatforms(svc_contracts.PlatformKimi))

	var multiProtocol []string
	for _, platform := range legacyAllPlatforms {
		if svc_orchestration.IsMultiProtocolAPIKeyProvider(platform) {
			multiProtocol = append(multiProtocol, platform)
		}
	}
	require.Equal(t, legacyMultiProtocolProviders, multiProtocol)
}

func TestPlatformListDerivedPredicatesMatchLegacy(t *testing.T) {
	for _, platform := range platformProbeValues {
		require.Equal(t, legacyIsCNProvider(platform), svc_orchestration.IsCNProvider(platform), platform)
		require.Equal(t, legacyIsConcreteRequestPlatform(platform), svc_contracts.IsConcreteRequestPlatform(platform), platform)
		require.Equal(t, legacyNormalizeOpenAICompatiblePlatform(platform), svc_contracts.NormalizeOpenAICompatiblePlatform(platform), platform)
		require.Equal(t, legacyIsOpenAICompatible(platform), (&svc_contracts.Account{Platform: platform}).IsOpenAICompatible(), platform)
		for _, accountType := range platformProbeAccountTypes {
			require.Equal(t, legacyIsUpstreamBillingProbeIdentity(platform, accountType),
				svc_contracts.IsUpstreamBillingProbeIdentity(platform, accountType), "%s/%s", platform, accountType)
			require.Equal(t, legacyIsHeaderOverrideEligible(platform, accountType),
				(&svc_contracts.Account{Platform: platform, Type: accountType}).IsHeaderOverrideEligible(), "%s/%s", platform, accountType)
		}
	}
}

// 多协议 API Key 供应商经 OpenAI 网关转发（NormalizeOpenAICompatiblePlatform、
// countTokens 路由等依赖此约束），ProviderProfile 登记的平台必须在平台清单中声明 openai 网关。
func TestProviderProfilesUseOpenAIGateway(t *testing.T) {
	for platform := range svc_identity.ProviderProfiles {
		spec, ok := domain.LookupPlatform(platform)
		require.True(t, ok, platform)
		require.Equal(t, domain.PlatformGatewayOpenAI, spec.Gateway, platform)
	}
}

// 转发、探测与计费中"多协议供应商"类判断改为查 profile：现有平台上与改动前的
// 国产厂商 / 国产厂商 ∪ OpenCode 判断逐一相同。
func TestProviderProfileAccountPredicatesMatchLegacy(t *testing.T) {
	for _, platform := range platformProbeValues {
		account := &svc_contracts.Account{Platform: platform, Type: svc_contracts.AccountTypeAPIKey}
		// Cline 只有 Chat Completions 一个端点，按入站协议分流（其余入站转换）。
		require.Equal(t, legacyIsCNProvider(platform) || platform == svc_contracts.PlatformCline, account.RoutesProtocolByInbound(), platform)
		require.Equal(t, legacyIsCNProvider(platform) || platform == svc_contracts.PlatformOpenCodeGo || platform == svc_contracts.PlatformCommandCode || platform == svc_contracts.PlatformCline, account.IsMultiProtocolAPIKey(), platform)
	}
	var nilAccount *svc_contracts.Account
	require.False(t, nilAccount.RoutesProtocolByInbound())
}

// 仅在 providerProfiles 中登记的新供应商按分流方式自动获得对应行为：按入站协议
// 分流的与国产厂商一致，按模型分流的与 OpenCode 一致。
func TestNewlyRegisteredProviderInheritsRoutingBehaviour(t *testing.T) {
	const byInbound, byModel = "test_inbound_provider", "test_model_provider"
	svc_identity.ProviderProfiles[byInbound] = &svc_contracts.ProviderProfile{
		Platform: byInbound, DefaultMode: svc_orchestration.AccountModePayG, Routing: svc_orchestration.ProviderRoutingByInbound,
		Modes: map[string]svc_orchestration.ProviderEndpoints{svc_orchestration.AccountModePayG: {BaseURLs: map[string]string{
			svc_contracts.APIProtocolChatCompletions: "https://inbound.example.com/v1",
			svc_contracts.APIProtocolAnthropic:       "https://inbound.example.com/anthropic",
		}}},
	}
	svc_identity.ProviderProfiles[byModel] = &svc_contracts.ProviderProfile{
		Platform: byModel, DefaultMode: svc_orchestration.AccountModePayG, Routing: svc_orchestration.ProviderRoutingByModel,
		Modes: map[string]svc_orchestration.ProviderEndpoints{svc_orchestration.AccountModePayG: {BaseURLs: map[string]string{
			svc_contracts.APIProtocolChatCompletions: "https://model.example.com/v1",
		}}},
	}
	t.Cleanup(func() {
		delete(svc_identity.ProviderProfiles, byInbound)
		delete(svc_identity.ProviderProfiles, byModel)
	})

	inbound := &svc_contracts.Account{Platform: byInbound, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{
		"api_key": "sk-test", "api_protocol": svc_contracts.APIProtocolAdaptive,
		"base_url": "https://inbound.example.com/v1",
	}}
	require.True(t, inbound.IsMultiProtocolAPIKey())
	require.True(t, inbound.RoutesProtocolByInbound())
	// 无原生 Responses 端点的 adaptive 账号回退 Chat Completions（与 GLM 相同）。
	require.True(t, svc_gateway.ShouldForwardOpenAIResponsesViaRawChatCompletions(inbound))
	require.True(t, svc_gateway.ShouldEstimateOpenAIInputTokensLocally(inbound))
	require.Equal(t, "https://inbound.example.com/v1", svc_accounttest.UpstreamModelRegistryBaseURL(inbound))

	model := &svc_contracts.Account{Platform: byModel, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{
		"api_key": "sk-test", "api_protocol": svc_contracts.APIProtocolAdaptive,
		"base_url": "https://model.example.com/v1",
	}}
	require.True(t, model.IsMultiProtocolAPIKey())
	require.False(t, model.RoutesProtocolByInbound())
	// 按模型分流：protocol_rules 决定协议，不按 Responses 能力标记回退（与 OpenCode 相同）。
	require.False(t, svc_gateway.ShouldForwardOpenAIResponsesViaRawChatCompletions(model))
	require.Equal(t, "https://model.example.com/v1", svc_accounttest.UpstreamModelRegistryBaseURL(model))
}
