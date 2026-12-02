package settings_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func resetGatewayForwardingSettingsCacheForTest(t *testing.T) {
	t.Helper()
	svc_settings.GatewayForwardingSF.Forget("gateway_forwarding")
	svc_contracts.GatewayForwardingCache.Store(&svc_contracts.CachedGatewayForwardingSettings{})
	t.Cleanup(func() {
		svc_settings.GatewayForwardingSF.Forget("gateway_forwarding")
		svc_contracts.GatewayForwardingCache.Store(&svc_contracts.CachedGatewayForwardingSettings{})
	})
}

func TestSettingService_GetClaudeOAuthSystemPromptInjectionSettings(t *testing.T) {
	t.Run("defaults to enabled with empty prompt", func(t *testing.T) {
		resetGatewayForwardingSettingsCacheForTest(t)
		svc := svc_settings.NewSettingService(&gatewayTTLSettingRepo{data: map[string]string{}}, &config.Config{})

		enabled, prompt, blocks := svc.GetClaudeOAuthSystemPromptInjectionSettings(context.Background())

		require.True(t, enabled)
		require.Empty(t, prompt)
		require.Empty(t, blocks)
	})

	t.Run("uses configured switch prompt and blocks", func(t *testing.T) {
		resetGatewayForwardingSettingsCacheForTest(t)
		const customPrompt = "custom prompt\n\nkeep spacing"
		const customBlocks = `[{"type":"text","text":"custom block","cache_control":true}]`
		svc := svc_settings.NewSettingService(&gatewayTTLSettingRepo{data: map[string]string{
			svc_contracts.SettingKeyEnableClaudeOAuthSystemPromptInjection: "false",
			svc_contracts.SettingKeyClaudeOAuthSystemPrompt:                customPrompt,
			svc_contracts.SettingKeyClaudeOAuthSystemPromptBlocks:          customBlocks,
		}}, &config.Config{})

		enabled, prompt, blocks := svc.GetClaudeOAuthSystemPromptInjectionSettings(context.Background())

		require.False(t, enabled)
		require.Equal(t, customPrompt, prompt)
		require.Equal(t, customBlocks, blocks)
	})
}
