//go:build unit

package orchestration_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

// legacyProviderDefaultBaseURL 复述 provider profile 引入前 account.go 中逐平台
// switch 的默认端点逻辑，作为等价性基准。
func legacyProviderDefaultBaseURL(platform, mode, protocol string) string {
	coding := mode == svc_orchestration.AccountModeCoding
	zen := mode == svc_orchestration.AccountModeZen
	switch protocol {
	case svc_contracts.APIProtocolAnthropic:
		switch platform {
		case svc_contracts.PlatformKimi:
			if coding {
				return svc_orchestration.DefaultKimiCodingAnthropicBaseURL
			}
			return svc_orchestration.DefaultKimiPayGAnthropicBaseURL
		case svc_contracts.PlatformZhipu:
			return svc_orchestration.DefaultZhipuAnthropicBaseURL
		case svc_contracts.PlatformDeepseek:
			return svc_orchestration.DefaultDeepseekAnthropicBaseURL
		case svc_contracts.PlatformMiniMax:
			return svc_orchestration.DefaultMiniMaxAnthropicBaseURL
		case svc_contracts.PlatformOpenCodeGo:
			if zen {
				return svc_orchestration.DefaultOpenCodeZenAnthropicBaseURL
			}
			return svc_orchestration.DefaultOpenCodeGoAnthropicBaseURL
		}
	case svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses:
		if platform == svc_contracts.PlatformZhipu && protocol == svc_contracts.APIProtocolResponses {
			// 唯一的函数级差异：旧 switch 对智谱 Responses 也返回 CC 基址，profile
			// 以"缺条目即不支持"建模后返回空串。所有运行时调用方都先经
			// UsesNativeCNResponses / SupportsNativeCNResponses 守卫，智谱不会走到这里。
			return ""
		}
		switch platform {
		case svc_contracts.PlatformKimi:
			if coding {
				return svc_contracts.DefaultKimiCodingBaseURL
			}
			return svc_contracts.DefaultKimiPayGBaseURL
		case svc_contracts.PlatformZhipu:
			if coding {
				return svc_contracts.DefaultZhipuCodingBaseURL
			}
			return svc_contracts.DefaultZhipuPayGBaseURL
		case svc_contracts.PlatformDeepseek:
			return svc_contracts.DefaultDeepseekBaseURL
		case svc_contracts.PlatformMiniMax:
			return svc_contracts.DefaultMiniMaxBaseURL
		case svc_contracts.PlatformOpenCodeGo:
			if zen {
				return svc_contracts.DefaultOpenCodeZenBaseURL
			}
			return svc_contracts.DefaultOpenCodeGoBaseURL
		}
	}
	return ""
}

func TestProviderProfile_DefaultBaseURLsMatchLegacySwitches(t *testing.T) {
	t.Parallel()

	platforms := []string{svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo}
	modes := []string{"", svc_orchestration.AccountModePayG, svc_orchestration.AccountModeCoding, svc_orchestration.AccountModeZen, svc_orchestration.AccountModeGo, " coding ", "unknown"}

	for _, platform := range platforms {
		for _, mode := range modes {
			legacyMode := mode
			if legacyMode == " coding " {
				legacyMode = svc_orchestration.AccountModeCoding
			}
			newAccount := func(protocol string) *svc_contracts.Account {
				return &svc_contracts.Account{
					Platform: platform,
					Type:     svc_contracts.AccountTypeAPIKey,
					Credentials: map[string]any{
						"api_key":      "sk-test",
						"account_mode": mode,
						"api_protocol": protocol,
					},
				}
			}
			name := platform + "/" + mode

			chat := newAccount(svc_contracts.APIProtocolChatCompletions)
			require.Equal(t, legacyProviderDefaultBaseURL(platform, legacyMode, svc_contracts.APIProtocolChatCompletions), chat.GetOpenAIBaseURL(), name)

			anthropic := newAccount(svc_contracts.APIProtocolAnthropic)
			require.Equal(t, legacyProviderDefaultBaseURL(platform, legacyMode, svc_contracts.APIProtocolAnthropic), anthropic.GetAnthropicProtocolBaseURL(), name)
			require.Equal(t, legacyProviderDefaultBaseURL(platform, legacyMode, svc_contracts.APIProtocolChatCompletions), anthropic.GetOpenAIFormatBaseURL(), name)

			adaptive := newAccount(svc_contracts.APIProtocolAdaptive)
			for _, protocol := range []string{svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses, svc_contracts.APIProtocolAnthropic, "unknown"} {
				require.Equal(t, legacyProviderDefaultBaseURL(platform, legacyMode, protocol), adaptive.GetCNProtocolBaseURL(protocol), name+"/"+protocol)
			}
		}
	}
}

func TestProviderProfile_ProfilesMatchMultiProtocolPlatforms(t *testing.T) {
	t.Parallel()

	for _, platform := range []string{
		svc_contracts.PlatformAnthropic, svc_contracts.PlatformOpenAI, svc_contracts.PlatformGemini, svc_contracts.PlatformAntigravity, svc_contracts.PlatformGrok,
		svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo, svc_contracts.PlatformComposite, "",
	} {
		want := svc_orchestration.IsCNProvider(platform) || platform == svc_contracts.PlatformOpenCodeGo
		require.Equal(t, want, svc_orchestration.IsMultiProtocolAPIKeyProvider(platform), platform)
		require.Equal(t, want, svc_contracts.LookupProviderProfile(platform) != nil, platform)
	}

	for platform, profile := range svc_identity.ProviderProfiles {
		require.Equal(t, platform, profile.Platform)
		_, ok := profile.Modes[profile.DefaultMode]
		require.True(t, ok, "%s default mode %q must be registered", platform, profile.DefaultMode)
	}
}

func TestProviderProfile_NativeResponsesMatchesLegacy(t *testing.T) {
	t.Parallel()

	legacy := map[string]bool{
		svc_contracts.PlatformDeepseek:   true,
		svc_contracts.PlatformKimi:       true,
		svc_contracts.PlatformMiniMax:    true,
		svc_contracts.PlatformOpenCodeGo: true,
	}
	modes := []string{"", svc_orchestration.AccountModePayG, svc_orchestration.AccountModeCoding, svc_orchestration.AccountModeZen, svc_orchestration.AccountModeGo, "unknown"}
	for _, platform := range []string{svc_contracts.PlatformOpenAI, svc_contracts.PlatformGrok, svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo} {
		for _, mode := range modes {
			account := &svc_contracts.Account{Platform: platform, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{"account_mode": mode}}
			require.Equal(t, legacy[platform], account.SupportsNativeCNResponses(), platform+"/"+mode)
		}
	}
	require.False(t, (*svc_contracts.Account)(nil).SupportsNativeCNResponses())
}

func TestProviderProfile_BaseURLKeysAreNativeProtocols(t *testing.T) {
	t.Parallel()

	for platform, profile := range svc_identity.ProviderProfiles {
		for mode, endpoints := range profile.Modes {
			require.NotEmpty(t, endpoints.BaseURLs[svc_contracts.APIProtocolChatCompletions], "%s/%s must have a chat_completions base", platform, mode)
			for protocol, baseURL := range endpoints.BaseURLs {
				require.True(t, svc_orchestration.IsNativeUpstreamProtocol(protocol), "%s/%s has unknown protocol key %q", platform, mode, protocol)
				require.NotEmpty(t, baseURL, "%s/%s/%s", platform, mode, protocol)
			}
		}
	}
}

func TestProviderProfile_ResponsesPathMatchesLegacy(t *testing.T) {
	t.Parallel()

	legacy := func(platform, base string) string {
		if platform == svc_contracts.PlatformDeepseek {
			return svc_contracts.BuildOpenAIEndpointURL(base, "/responses")
		}
		return svc_contracts.BuildOpenAIResponsesURL(base)
	}
	bases := []string{
		"https://api.deepseek.com", "https://relay.example.com", "https://relay.example.com/v1",
		"https://opencode.ai/zen/go/v1", "https://open.bigmodel.cn/api/paas/v4", "https://api.moonshot.cn/v1",
	}
	for _, platform := range []string{svc_contracts.PlatformOpenAI, svc_contracts.PlatformGrok, svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo} {
		for _, base := range bases {
			require.Equal(t, legacy(platform, base), svc_contracts.BuildOpenAIResponsesURLForPlatform(platform, base), platform+" "+base)
		}
	}
}

func TestProviderProfile_OpenCodeProtocolRulesByMode(t *testing.T) {
	t.Parallel()

	openCode := svc_contracts.LookupProviderProfile(svc_contracts.PlatformOpenCodeGo)
	require.Equal(t, svc_orchestration.DefaultOpenCodeGoProtocolRules(), openCode.Endpoints(svc_orchestration.AccountModeGo).ProtocolRules)
	require.Equal(t, svc_orchestration.DefaultOpenCodeGoProtocolRules(), openCode.Endpoints("").ProtocolRules)
	require.Equal(t, svc_orchestration.DefaultOpenCodeZenProtocolRules(), openCode.Endpoints(svc_orchestration.AccountModeZen).ProtocolRules)
	require.Empty(t, svc_contracts.LookupProviderProfile(svc_contracts.PlatformKimi).Endpoints(svc_orchestration.AccountModeCoding).ProtocolRules)
}
