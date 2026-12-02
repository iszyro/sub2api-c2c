//go:build unit

package settings_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func newSettingServiceForPlatformThresholdTest(seed map[string]string) *svc_settings.SettingService {
	svc_settings.AccountSchedulingThresholdsSF.Forget(svc_settings.SettingKeyAccountSchedulingThresholds)
	svc_settings.AccountSchedulingThresholdsCache.Store(&svc_settings.CachedAccountSchedulingThresholds{})
	repo := newMockSettingRepo()
	for k, v := range seed {
		repo.data[k] = v
	}
	return svc_settings.NewSettingService(repo, &config.Config{})
}

func TestPlatformSchedulingThresholds_RoundTrip_DefaultsAndStoredValues(t *testing.T) {
	svc := newSettingServiceForPlatformThresholdTest(nil)

	got := svc.ParseSettings(map[string]string{})
	require.Equal(t, map[string]int{
		svc_contracts.PlatformOpenAI:    100,
		svc_contracts.PlatformAnthropic: 100,
		svc_contracts.PlatformGrok:      100,
	}, got.AccountSchedulingThresholds)

	got = svc.ParseSettings(map[string]string{
		svc_settings.SettingKeyAccountSchedulingThresholds: `{"openai":91,"grok":77,"gemini":85,"kiro":99}`,
	})
	require.Equal(t, 91, got.AccountSchedulingThresholds[svc_contracts.PlatformOpenAI])
	require.Equal(t, 100, got.AccountSchedulingThresholds[svc_contracts.PlatformAnthropic])
	require.Equal(t, 77, got.AccountSchedulingThresholds[svc_contracts.PlatformGrok])
	require.NotContains(t, got.AccountSchedulingThresholds, svc_contracts.PlatformGemini)
	require.NotContains(t, got.AccountSchedulingThresholds, "kiro")
}

func TestBuildSystemSettingsUpdates_PersistsAccountSchedulingThresholds(t *testing.T) {
	svc := newSettingServiceForPlatformThresholdTest(nil)

	updates, err := svc.BuildSystemSettingsUpdates(context.Background(), &svc_settings.SystemSettings{
		AccountSchedulingThresholds: map[string]int{
			svc_contracts.PlatformOpenAI:    91,
			svc_contracts.PlatformAnthropic: 88,
			svc_contracts.PlatformGrok:      77,
		},
	})
	require.NoError(t, err)
	require.JSONEq(t, `{"openai":91,"anthropic":88,"grok":77}`, updates[svc_settings.SettingKeyAccountSchedulingThresholds])
}

func TestValidateAndNormalizeAccountSchedulingThresholds_FillsMissingPlatforms(t *testing.T) {
	normalized, err := svc_settings.ValidateAndNormalizeAccountSchedulingThresholds(map[string]int{
		svc_contracts.PlatformOpenAI: 91,
	})
	require.NoError(t, err)
	require.Equal(t, 91, normalized[svc_contracts.PlatformOpenAI])
	require.Equal(t, 100, normalized[svc_contracts.PlatformAnthropic])
	require.Equal(t, 100, normalized[svc_contracts.PlatformGrok])
	require.NotContains(t, normalized, svc_contracts.PlatformGemini)
	require.NotContains(t, normalized, "kiro")
	require.NotContains(t, normalized, svc_contracts.PlatformAntigravity)
}

func TestValidateAndNormalizeAccountSchedulingThresholds_RejectsUnsupportedPlatforms(t *testing.T) {
	_, err := svc_settings.ValidateAndNormalizeAccountSchedulingThresholds(map[string]int{
		svc_contracts.PlatformGemini: 85,
	})
	require.Error(t, err)
}

func TestUpdateSettings_StoresAccountSchedulingThresholds(t *testing.T) {
	svc := newSettingServiceForPlatformThresholdTest(nil)

	err := svc.UpdateSettings(context.Background(), &svc_settings.SystemSettings{
		AccountSchedulingThresholds: map[string]int{
			svc_contracts.PlatformOpenAI:    92,
			svc_contracts.PlatformAnthropic: 89,
			svc_contracts.PlatformGrok:      76,
		},
	})
	require.NoError(t, err)

	got := svc.ParseSettings(map[string]string{
		svc_settings.SettingKeyAccountSchedulingThresholds: svc.SettingRepo.(*mockSettingRepo).data[svc_settings.SettingKeyAccountSchedulingThresholds],
	})
	require.Equal(t, 92, got.AccountSchedulingThresholds[svc_contracts.PlatformOpenAI])
	require.Equal(t, 89, got.AccountSchedulingThresholds[svc_contracts.PlatformAnthropic])
	require.Equal(t, 76, got.AccountSchedulingThresholds[svc_contracts.PlatformGrok])
	require.NotContains(t, got.AccountSchedulingThresholds, "kiro")
}

func TestGetAccountSchedulingThresholds_ReadsStoredValue(t *testing.T) {
	svc := newSettingServiceForPlatformThresholdTest(map[string]string{
		svc_settings.SettingKeyAccountSchedulingThresholds: `{"openai":93,"grok":88,"kiro":87}`,
	})

	got := svc.GetAccountSchedulingThresholds(context.Background())

	require.Equal(t, 93, got[svc_contracts.PlatformOpenAI])
	require.Equal(t, 100, got[svc_contracts.PlatformAnthropic])
	require.Equal(t, 88, got[svc_contracts.PlatformGrok])
	require.NotContains(t, got, "kiro")
}

func TestGetAccountSchedulingThresholds_MissingSettingUsesDefaultsAndNormalCacheTTL(t *testing.T) {
	svc := newSettingServiceForPlatformThresholdTest(nil)
	repo := svc.SettingRepo.(*mockSettingRepo)
	repo.getValueErr = svc_contracts.ErrSettingNotFound

	got := svc.GetAccountSchedulingThresholds(context.Background())
	require.Equal(t, svc_settings.DefaultAccountSchedulingThresholds(), got)
	require.Equal(t, 1, repo.getValueCalls)

	repo.data[svc_settings.SettingKeyAccountSchedulingThresholds] = `{"openai":91}`
	got = svc.GetAccountSchedulingThresholds(context.Background())
	require.Equal(t, 100, got[svc_contracts.PlatformOpenAI], "missing-setting defaults should remain cached for the normal TTL")
	require.Equal(t, 1, repo.getValueCalls)

	cached, ok := svc_settings.AccountSchedulingThresholdsCache.Load().(*svc_settings.CachedAccountSchedulingThresholds)
	require.True(t, ok)
	require.Greater(t, cached.InternalExpiresAt, time.Now().Add(svc_settings.AccountSchedulingThresholdsCacheTTL-time.Second).UnixNano())
}

func TestUpdateSettings_OmittedAccountSchedulingThresholdsDoesNotCacheDefaults(t *testing.T) {
	svc := newSettingServiceForPlatformThresholdTest(map[string]string{
		svc_settings.SettingKeyAccountSchedulingThresholds: `{"openai":85,"grok":88,"kiro":87}`,
	})

	err := svc.UpdateSettings(context.Background(), &svc_settings.SystemSettings{
		FrontendURL: "https://example.test",
	})
	require.NoError(t, err)

	got := svc.GetAccountSchedulingThresholds(context.Background())
	require.Equal(t, 85, got[svc_contracts.PlatformOpenAI])
	require.Equal(t, 88, got[svc_contracts.PlatformGrok])
	require.NotContains(t, got, "kiro")
}

func TestAccountSchedulingThresholds_InvalidStoredValueUsesSameDefaultsInSettingsAndCache(t *testing.T) {
	svc := newSettingServiceForPlatformThresholdTest(map[string]string{
		svc_settings.SettingKeyAccountSchedulingThresholds: `{"openai":0,"grok":88,"kiro":87}`,
	})

	settings := svc.ParseSettings(map[string]string{
		svc_settings.SettingKeyAccountSchedulingThresholds: `{"openai":0,"grok":88,"kiro":87}`,
	})
	cached := svc.GetAccountSchedulingThresholds(context.Background())

	require.Equal(t, settings.AccountSchedulingThresholds, cached)
	require.Equal(t, 100, cached[svc_contracts.PlatformOpenAI])
	require.Equal(t, 88, cached[svc_contracts.PlatformGrok])
	require.NotContains(t, cached, "kiro")
}

func TestGetAccountSchedulingThresholds_NilRepoReturnsDefaults(t *testing.T) {
	svc := &svc_settings.SettingService{}
	got := svc.GetAccountSchedulingThresholds(context.Background())
	require.Equal(t, map[string]int{
		svc_contracts.PlatformOpenAI:    100,
		svc_contracts.PlatformAnthropic: 100,
		svc_contracts.PlatformGrok:      100,
	}, got)
}
