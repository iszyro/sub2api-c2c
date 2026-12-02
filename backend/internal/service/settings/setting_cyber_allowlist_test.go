//go:build unit

package settings_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

type cyberAllowlistSettingsRepo struct {
	authSourceDefaultsRepoStub
}

func (r *cyberAllowlistSettingsRepo) GetValue(_ context.Context, key string) (string, error) {
	value, ok := r.values[key]
	if !ok {
		return "", svc_contracts.ErrSettingNotFound
	}
	return value, nil
}

func TestUpdateSettingsCyberAllowlistRoundTripAndImmediateRefresh(t *testing.T) {
	ctx := context.Background()
	repo := &cyberAllowlistSettingsRepo{authSourceDefaultsRepoStub{values: map[string]string{}}}
	svc := svc_settings.NewSettingService(repo, &config.Config{})
	resetGatewayForwardingSettingsCacheForTest(t)
	defer svc.RefreshCachedSettings(&svc_settings.SystemSettings{})
	require.False(t, svc.IsCyberPolicyUserAllowlisted(ctx, 12))
	settings := &svc_settings.SystemSettings{CyberPolicyUserAllowlist: "12, 34"}
	require.NoError(t, svc.UpdateSettings(ctx, settings))
	require.True(t, svc.IsCyberPolicyUserAllowlisted(ctx, 12))
	require.Equal(t, "12, 34", svc.ParseSettings(repo.values).CyberPolicyUserAllowlist)
	settings.CyberPolicyUserAllowlist = "12, invalid"
	require.Error(t, svc.UpdateSettings(ctx, settings))
	require.Equal(t, "12, 34", repo.values[svc_contracts.SettingKeyCyberPolicyUserAllowlist])
	settings.CyberPolicyUserAllowlist = ""
	require.NoError(t, svc.UpdateSettings(ctx, settings))
	require.False(t, svc.IsCyberPolicyUserAllowlisted(ctx, 12))
}
