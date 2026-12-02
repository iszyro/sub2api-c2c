//go:build unit

package gateway_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

type thresholdSelectionAccountRepoStub struct {
	rateLimitAccountRepoStub
	accounts []svc_contracts.Account
}

func (r *thresholdSelectionAccountRepoStub) ListSchedulableByPlatform(_ context.Context, platform string) ([]svc_contracts.Account, error) {
	filtered := make([]svc_contracts.Account, 0, len(r.accounts))
	for _, account := range r.accounts {
		if account.Platform == platform {
			filtered = append(filtered, account)
		}
	}
	return filtered, nil
}

func (r *thresholdSelectionAccountRepoStub) ListSchedulableByGroupIDAndPlatform(ctx context.Context, _ int64, platform string) ([]svc_contracts.Account, error) {
	return r.ListSchedulableByPlatform(ctx, platform)
}

func (r *thresholdSelectionAccountRepoStub) ListSchedulableUngroupedByPlatform(ctx context.Context, platform string) ([]svc_contracts.Account, error) {
	return r.ListSchedulableByPlatform(ctx, platform)
}

func TestGatewayService_ListSchedulableAccounts_DoesNotFilterUnsupportedThresholdPlatforms(t *testing.T) {
	svc_settings.AccountSchedulingThresholdsSF.Forget(svc_settings.SettingKeyAccountSchedulingThresholds)
	svc_settings.AccountSchedulingThresholdsCache.Store(&svc_settings.CachedAccountSchedulingThresholds{})

	settingsRepo := newMockSettingRepo()
	settingsRepo.data[svc_settings.SettingKeyAccountSchedulingThresholds] = `{"openai":90}`

	accountRepo := &thresholdSelectionAccountRepoStub{
		accounts: []svc_contracts.Account{
			{
				ID:          3101,
				Platform:    svc_contracts.PlatformKiro,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Credentials: map[string]any{
					"account_scheduling_threshold": 1,
				},
				Extra: map[string]any{
					"kiro_sched_utilization": 95.0,
					"kiro_sched_reset_at":    time.Now().UTC().Add(2 * time.Hour).Format(time.RFC3339),
				},
			},
			{
				ID:          3102,
				Platform:    svc_contracts.PlatformKiro,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Extra: map[string]any{
					"kiro_sched_utilization": 42.0,
					"kiro_sched_reset_at":    time.Now().UTC().Add(2 * time.Hour).Format(time.RFC3339),
				},
			},
		},
	}

	rateLimitService := svc_gateway.NewRateLimitService(accountRepo, nil, &config.Config{}, nil, nil)
	rateLimitService.SetSettingService(svc_settings.NewSettingService(settingsRepo, &config.Config{}))
	svc := &svc_gateway.GatewayService{
		InternalAccountRepo:      accountRepo,
		Cfg:                      &config.Config{},
		InternalRateLimitService: rateLimitService,
	}

	accounts, useMixed, err := svc.ListSchedulableAccounts(context.Background(), nil, svc_contracts.PlatformKiro, false)

	require.NoError(t, err)
	require.False(t, useMixed)
	require.Len(t, accounts, 2)
	require.Equal(t, int64(3101), accounts[0].ID)
	require.Equal(t, int64(3102), accounts[1].ID)
	require.Equal(t, 0, accountRepo.tempCalls)
}

func TestOpenAIGatewayService_ListSchedulableAccounts_FiltersThresholdBlockedAccounts(t *testing.T) {
	svc_settings.AccountSchedulingThresholdsSF.Forget(svc_settings.SettingKeyAccountSchedulingThresholds)
	svc_settings.AccountSchedulingThresholdsCache.Store(&svc_settings.CachedAccountSchedulingThresholds{})

	settingsRepo := newMockSettingRepo()
	settingsRepo.data[svc_settings.SettingKeyAccountSchedulingThresholds] = `{"openai":85}`

	accountRepo := &thresholdSelectionAccountRepoStub{
		accounts: []svc_contracts.Account{
			{
				ID:          4101,
				Platform:    svc_contracts.PlatformOpenAI,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Extra: map[string]any{
					"codex_7d_used_percent": 91.0,
					"codex_7d_reset_at":     time.Now().UTC().Add(12 * time.Hour).Format(time.RFC3339),
				},
			},
			{
				ID:          4102,
				Platform:    svc_contracts.PlatformOpenAI,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Extra: map[string]any{
					"codex_7d_used_percent": 40.0,
					"codex_7d_reset_at":     time.Now().UTC().Add(12 * time.Hour).Format(time.RFC3339),
				},
			},
		},
	}

	rateLimitService := svc_gateway.NewRateLimitService(accountRepo, nil, &config.Config{}, nil, nil)
	rateLimitService.SetSettingService(svc_settings.NewSettingService(settingsRepo, &config.Config{}))
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:      accountRepo,
		Cfg:                      &config.Config{},
		InternalRateLimitService: rateLimitService,
	}

	accounts, err := svc.ListSchedulableAccounts(context.Background(), nil, svc_contracts.PlatformOpenAI)

	require.NoError(t, err)
	require.Len(t, accounts, 1)
	require.Equal(t, int64(4102), accounts[0].ID)
	require.Equal(t, 1, accountRepo.tempCalls)
}
