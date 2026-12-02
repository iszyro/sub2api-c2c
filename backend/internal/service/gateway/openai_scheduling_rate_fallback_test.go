package gateway_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	math "math"
	testing "testing"
	time "time"
)

func TestOpenAISchedulingRateFallback(t *testing.T) {
	now := time.Now()
	for _, tt := range []struct {
		name   string
		status string
		age    time.Duration
		probe  float64
		want   float64
	}{
		{"fresh snapshot wins", svc_contracts.UpstreamBillingProbeStatusOK, time.Minute, 0.6, 0.6},
		{"fresh snapshot survives failed refresh", svc_contracts.UpstreamBillingProbeStatusFailed, time.Minute, 0.6, 0.6},
		{"expired snapshot falls back", svc_contracts.UpstreamBillingProbeStatusOK, 3 * time.Hour, 0.6, 0.3},
		{"future snapshot falls back", svc_contracts.UpstreamBillingProbeStatusOK, -time.Hour, 0.6, 0.3},
		{"invalid snapshot falls back", svc_contracts.UpstreamBillingProbeStatusOK, time.Minute, -1, 0.3},
		{"zero snapshot remains valid", svc_contracts.UpstreamBillingProbeStatusOK, time.Minute, 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			account := upstreamCostTestAccount(1, tt.status, tt.probe, now.Add(-tt.age), time.Hour)
			account.RateMultiplier = floatPtr(0.3)
			rate, ok := svc_gateway.OpenAISchedulingRate(account, now, floatPtr(0.9))
			require.True(t, ok)
			require.Equal(t, tt.want, rate)
		})
	}

	for _, accountType := range []string{svc_contracts.AccountTypeAPIKey, svc_contracts.AccountTypeOAuth} {
		t.Run(accountType+" without probe or override", func(t *testing.T) {
			account := &svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: accountType}
			for _, tt := range []struct {
				configured *float64
				want       float64
				known      bool
			}{
				{floatPtr(0.3), 0.3, true},
				{floatPtr(0), 0, true},
				{nil, 1, true},
				{floatPtr(-1), 1, true},
				{floatPtr(math.NaN()), 0, false},
				{floatPtr(math.Inf(1)), 0, false},
			} {
				account.RateMultiplier = tt.configured
				rate, ok := svc_gateway.OpenAISchedulingRate(account, now, nil)
				require.Equal(t, tt.known, ok)
				if ok {
					require.Equal(t, tt.want, rate)
				}
			}
		})
	}

	oauth := upstreamCostTestOAuthAccount(1)
	oauth.RateMultiplier = floatPtr(0.3)
	for _, override := range []float64{0, 0.7} {
		rate, ok := svc_gateway.OpenAISchedulingRate(oauth, now, &override)
		require.True(t, ok)
		require.Equal(t, override, rate)
	}
	for _, override := range []float64{-1, math.NaN(), math.Inf(1)} {
		rate, ok := svc_gateway.OpenAISchedulingRate(oauth, now, &override)
		require.True(t, ok)
		require.Equal(t, 0.3, rate)
	}
	_, ok := svc_gateway.OpenAISchedulingRate(nil, now, nil)
	require.False(t, ok)
}

func TestOpenAISchedulingRateFallbackSharedByBothModes(t *testing.T) {
	now := time.Now()
	for _, accountType := range []string{svc_contracts.AccountTypeAPIKey, svc_contracts.AccountTypeOAuth} {
		t.Run(accountType, func(t *testing.T) {
			cheap := &svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: accountType, RateMultiplier: floatPtr(0.3)}
			expensive := &svc_contracts.Account{ID: 2, Platform: svc_contracts.PlatformOpenAI, Type: accountType, RateMultiplier: floatPtr(0.8)}
			accounts := []*svc_contracts.Account{cheap, expensive}
			order := svc_gateway.NewOpenAILegacyUpstreamRateOrder(accounts, now, nil)
			require.True(t, order.InternalEnabled)
			require.Negative(t, order.Compare(cheap, expensive))
			factors := svc_gateway.OpenAIUpstreamCostFactors(accounts, now, nil)
			require.Greater(t, factors[cheap.ID], factors[expensive.ID])
			if accountType == svc_contracts.AccountTypeOAuth {
				order = svc_gateway.NewOpenAILegacyUpstreamRateOrder(accounts, now, floatPtr(0.7))
				require.False(t, order.InternalEnabled)
				factors = svc_gateway.OpenAIUpstreamCostFactors(accounts, now, floatPtr(0.7))
				require.Equal(t, factors[cheap.ID], factors[expensive.ID])
			}
		})
	}
}

func TestOpenAIOAuthSchedulingRateRuntimePreservesExplicitClear(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	defer svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	for _, tt := range []struct {
		name   string
		values map[string]string
		want   *float64
	}{
		{"absent", map[string]string{}, floatPtr(1)},
		{"cleared", map[string]string{svc_contracts.SettingKeyOpenAIOAuthSchedulingRateMultiplier: ""}, nil},
		{"zero", map[string]string{svc_contracts.SettingKeyOpenAIOAuthSchedulingRateMultiplier: "0"}, floatPtr(0)},
		{"override", map[string]string{svc_contracts.SettingKeyOpenAIOAuthSchedulingRateMultiplier: "0.7"}, floatPtr(0.7)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
			svc := &svc_gateway.OpenAIGatewayService{
				InternalRateLimitService: &svc_gateway.RateLimitService{InternalSettingService: &svc_settings.SettingService{
					SettingRepo: &openAIAdvancedSchedulerSettingRepoStub{values: tt.values},
				}},
			}
			for i := 0; i < 2; i++ {
				require.Equal(t, tt.want, svc.InternalOpenAIOAuthSchedulingRateMultiplier(context.Background()))
			}
		})
	}
}
