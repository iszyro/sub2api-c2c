package entitlement_test

import (
	context "context"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

type simpleModeRateLimitLoaderStub struct {
	data *svc_contracts.APIKeyRateLimitData
	err  error
}

func (s *simpleModeRateLimitLoaderStub) GetRateLimitData(context.Context, int64) (*svc_contracts.APIKeyRateLimitData, error) {
	return s.data, s.err
}

func TestCheckBillingEligibilitySimpleModeKeyRateLimitsAreOptInAndDBAuthoritative(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name      string
		enabled   bool
		data      *svc_contracts.APIKeyRateLimitData
		loaderErr error
		wantErr   error
	}{
		{
			name:    "disabled preserves simple mode bypass",
			enabled: false,
			data:    &svc_contracts.APIKeyRateLimitData{Usage5h: 100},
		},
		{
			name:    "enabled allows below all windows",
			enabled: true,
			data:    &svc_contracts.APIKeyRateLimitData{Usage5h: 9, Usage1d: 19, Usage7d: 29, Window5hStart: &now, Window1dStart: &now, Window7dStart: &now},
		},
		{
			name:    "enabled rejects 5h",
			enabled: true,
			data:    &svc_contracts.APIKeyRateLimitData{Usage5h: 10, Window5hStart: &now},
			wantErr: svc_contracts.ErrAPIKeyRateLimit5hExceeded,
		},
		{
			name:    "enabled rejects 1d",
			enabled: true,
			data:    &svc_contracts.APIKeyRateLimitData{Usage1d: 20, Window1dStart: &now},
			wantErr: svc_contracts.ErrAPIKeyRateLimit1dExceeded,
		},
		{
			name:    "enabled rejects 7d",
			enabled: true,
			data:    &svc_contracts.APIKeyRateLimitData{Usage7d: 30, Window7dStart: &now},
			wantErr: svc_contracts.ErrAPIKeyRateLimit7dExceeded,
		},
		{
			name:    "expired window resets for eligibility",
			enabled: true,
			data:    &svc_contracts.APIKeyRateLimitData{Usage5h: 10, Window5hStart: simplePtrTime(now.Add(-svc_contracts.RateLimitWindow5h - time.Minute))},
		},
		{
			name:      "database failure fails closed",
			enabled:   true,
			loaderErr: errors.New("database unavailable"),
			wantErr:   svc_entitlement.ErrBillingServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				RunMode:                       config.RunModeSimple,
				SimpleModeKeyRateLimitEnabled: tt.enabled,
			}
			svc := &svc_entitlement.BillingCacheService{
				Cfg:                   cfg,
				ApiKeyRateLimitLoader: &simpleModeRateLimitLoaderStub{data: tt.data, err: tt.loaderErr},
			}
			key := &svc_contracts.APIKey{ID: 42, RateLimit5h: 10, RateLimit1d: 20, RateLimit7d: 30}

			err := svc.CheckBillingEligibility(context.Background(), &svc_contracts.User{ID: 7, Balance: 0}, key, nil, nil, "")
			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func simplePtrTime(t time.Time) *time.Time {
	return &t
}
