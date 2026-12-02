package gateway_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func pricingMultiplier(value float64) *float64 { return &value }

func TestAnthropicSpeedServiceTier(t *testing.T) {
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformAnthropic}

	for _, model := range []string{"claude-opus-5", "claude-opus-4-8", "claude-opus-4.8"} {
		tier := svc_gateway.AnthropicSpeedServiceTier(account, "fast", model)
		require.NotNil(t, tier, "model %s should bill as fast", model)
		require.Equal(t, "fast", *tier)
	}

	require.Nil(t, svc_gateway.AnthropicSpeedServiceTier(&svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI}, "fast", "claude-opus-5"))
	require.Nil(t, svc_gateway.AnthropicSpeedServiceTier(account, "standard", "claude-opus-5"))
}

// fast mode 不存在于这些模型/承载上，即便客户端传了 speed=fast 也不能计 2x。
func TestAnthropicSpeedServiceTierRejectsUnsupportedTargets(t *testing.T) {
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformAnthropic}

	for _, model := range []string{
		"claude-opus-4-7",  // fast mode 已被移除
		"claude-opus-4-6",  //
		"claude-opus-4-5",  // 不能被 "opus-5" 规则误判
		"claude-sonnet-5",  // 非 Opus
		"claude-haiku-4-5", //
		"",                 //
	} {
		require.Nil(t, svc_gateway.AnthropicSpeedServiceTier(account, "fast", model),
			"model %q must not bill as fast", model)
	}

	bedrock := &svc_contracts.Account{Platform: svc_contracts.PlatformAnthropic, Type: svc_contracts.AccountTypeBedrock}
	require.Nil(t, svc_gateway.AnthropicSpeedServiceTier(bedrock, "fast", "claude-opus-5"))
}

func TestAnthropicSpeedModelPrefersMappedUpstreamModel(t *testing.T) {
	parsed := &svc_contracts.ParsedRequest{Model: "claude-opus-5"}
	require.Equal(t, "claude-opus-4-7", svc_gateway.AnthropicSpeedModel(parsed, &svc_gateway.ForwardResult{
		UpstreamModel: "claude-opus-4-7",
	}))
	require.Equal(t, "claude-opus-5", svc_gateway.AnthropicSpeedModel(parsed, &svc_gateway.ForwardResult{}))
}
