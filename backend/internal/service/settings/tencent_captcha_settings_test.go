//go:build unit

package settings_test

import (
	context "context"
	json "encoding/json"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestSettingService_ParseSettingsMasksTencentCaptchaCredentials(t *testing.T) {
	svc := svc_settings.NewSettingService(&settingGetAllRepoStub{values: map[string]string{
		svc_contracts.SettingKeyTencentCaptchaEnabled:        "true",
		svc_contracts.SettingKeyTencentCaptchaAppID:          "123456789",
		svc_contracts.SettingKeyTencentCaptchaAppSecretKey:   "app-secret",
		svc_contracts.SettingKeyTencentCaptchaCloudSecretID:  "cloud-secret-id",
		svc_contracts.SettingKeyTencentCaptchaCloudSecretKey: "cloud-secret-key",
	}}, &config.Config{})

	settings, err := svc.GetAllSettings(context.Background())

	require.NoError(t, err)
	require.True(t, settings.TencentCaptchaEnabled)
	require.Equal(t, "123456789", settings.TencentCaptchaAppID)
	require.True(t, settings.TencentCaptchaAppSecretKeyConfigured)
	require.True(t, settings.TencentCaptchaCloudSecretIDConfigured)
	require.True(t, settings.TencentCaptchaCloudSecretKeyConfigured)
	require.Equal(t, "app-secret", settings.TencentCaptchaAppSecretKey)
	require.Equal(t, "cloud-secret-id", settings.TencentCaptchaCloudSecretID)
	require.Equal(t, "cloud-secret-key", settings.TencentCaptchaCloudSecretKey)
}

func TestSettingService_GetPublicSettingsExposesOnlyTencentCaptchaAppID(t *testing.T) {
	svc := svc_settings.NewSettingService(&settingPublicRepoStub{values: map[string]string{
		svc_contracts.SettingKeyTencentCaptchaEnabled:        "true",
		svc_contracts.SettingKeyTencentCaptchaAppID:          "123456789",
		svc_contracts.SettingKeyTencentCaptchaAppSecretKey:   "app-secret",
		svc_contracts.SettingKeyTencentCaptchaCloudSecretID:  "cloud-secret-id",
		svc_contracts.SettingKeyTencentCaptchaCloudSecretKey: "cloud-secret-key",
		svc_contracts.SettingKeyTencentCaptchaRegion:         svc_contracts.TencentCaptchaRegionINTL,
	}}, &config.Config{})

	settings, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.True(t, settings.TencentCaptchaEnabled)
	require.Equal(t, "123456789", settings.TencentCaptchaAppID)
	// 站点必须原样公开下发：前端据此决定加载哪个站点的 SDK 脚本与构造函数形态。
	require.Equal(t, svc_contracts.TencentCaptchaRegionINTL, settings.TencentCaptchaRegion)

	raw, err := json.Marshal(settings)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "app-secret")
	require.NotContains(t, string(raw), "cloud-secret-id")
	require.NotContains(t, string(raw), "cloud-secret-key")
}

func TestSettingService_GetTencentCaptchaConfig(t *testing.T) {
	repo := &settingPublicRepoStub{values: map[string]string{
		svc_contracts.SettingKeyTencentCaptchaEnabled:        "true",
		svc_contracts.SettingKeyTencentCaptchaAppID:          "123456789",
		svc_contracts.SettingKeyTencentCaptchaAppSecretKey:   "app-secret",
		svc_contracts.SettingKeyTencentCaptchaCloudSecretID:  "cloud-secret-id",
		svc_contracts.SettingKeyTencentCaptchaCloudSecretKey: "cloud-secret-key",
	}}
	svc := svc_settings.NewSettingService(repo, &config.Config{})

	got := svc.GetTencentCaptchaConfig(context.Background())

	require.Equal(t, svc_contracts.TencentCaptchaConfig{
		Enabled:        true,
		AppID:          "123456789",
		AppSecretKey:   "app-secret",
		CloudSecretID:  "cloud-secret-id",
		CloudSecretKey: "cloud-secret-key",
		// 未配置站点时回落中国站，保持存量部署行为不变
		Region: svc_contracts.TencentCaptchaRegionCN,
	}, got)
}
