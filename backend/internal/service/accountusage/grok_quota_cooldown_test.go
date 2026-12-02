//go:build unit

package accountusage_test

import (
	context "context"
	svc_accountusage "github.com/Wei-Shaw/sub2api/internal/service/accountusage"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_credentials "github.com/Wei-Shaw/sub2api/internal/service/credentials"
	require "github.com/stretchr/testify/require"
	http "net/http"
	testing "testing"
	time "time"
)

func TestGrokQuotaQueryRemainsAvailableWhileSchedulingIsPaused(t *testing.T) {
	future := time.Now().Add(time.Hour)
	cases := []struct {
		name  string
		pause func(*svc_contracts.Account)
	}{
		{"payment cooldown", func(a *svc_contracts.Account) {
			a.TempUnschedulableUntil = &future
			a.TempUnschedulableReason = "grok payment required"
		}},
		{"rate limited", func(a *svc_contracts.Account) { a.RateLimitResetAt = &future }},
		{"overloaded", func(a *svc_contracts.Account) { a.OverloadUntil = &future }},
		{"manually paused", func(a *svc_contracts.Account) { a.Schedulable = false }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			account := healthyGrokQuotaOAuthAccount(100)
			tc.pause(account)
			repo := &grokQuotaAccountRepo{mockAccountRepoForPlatform: &mockAccountRepoForPlatform{accountsByID: map[int64]*svc_contracts.Account{account.ID: account}}}
			provider := svc_credentials.NewGrokTokenProvider(repo, nil)
			used := 100.0
			upstream := &grokHybridUpstream{weeklyUsagePercent: &used}
			svc := svc_accountusage.NewGrokQuotaService(repo, nil, provider, upstream, nil)

			result, err := svc.QueryQuota(context.Background(), account.ID)
			require.NoError(t, err)
			require.NotNil(t, result.Billing)
			require.Equal(t, used, *result.Billing.UsagePercent)
			requests, _ := upstream.quotaSnapshot()
			require.Len(t, requests, 2)
			for _, req := range requests {
				require.Equal(t, http.MethodGet, req.Method)
				require.Equal(t, "/v1/billing", req.URL.Path)
			}
			// Observing quota must not resume model traffic or alter cooldowns.
			require.False(t, account.IsSchedulable())
			_, err = provider.GetAccessToken(context.Background(), account)
			require.ErrorIs(t, err, svc_contracts.ErrOAuthRefreshAccountStateChanged)
			require.Zero(t, repo.tempUnschedCalls)
			require.Zero(t, repo.rateLimitedCalls)
			require.Zero(t, repo.recoveryClearCalls)
		})
	}
}

func TestGrokQuotaBillingStillRejectsUnavailableCredentialsDuringCooldown(t *testing.T) {
	cases := []struct {
		name       string
		invalidate func(*svc_contracts.Account)
	}{
		{"missing refresh token", func(a *svc_contracts.Account) { delete(a.Credentials, "refresh_token") }},
		{"expired access token without refresh service", func(a *svc_contracts.Account) {
			a.Credentials["expires_at"] = time.Now().Add(-time.Hour).Format(time.RFC3339)
		}},
		{"missing configured proxy", func(a *svc_contracts.Account) { id := int64(42); a.ProxyID = &id }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			account := healthyGrokQuotaOAuthAccount(101)
			future := time.Now().Add(time.Hour)
			account.TempUnschedulableUntil = &future
			tc.invalidate(account)
			repo := &grokQuotaAccountRepo{mockAccountRepoForPlatform: &mockAccountRepoForPlatform{accountsByID: map[int64]*svc_contracts.Account{account.ID: account}}}
			upstream := &grokHybridUpstream{}
			svc := svc_accountusage.NewGrokQuotaService(repo, nil, svc_credentials.NewGrokTokenProvider(repo, nil), upstream, nil)
			_, err := svc.ProbeBilling(context.Background(), account.ID)
			require.ErrorContains(t, err, "GROK_QUOTA_TOKEN_UNAVAILABLE")
			requests, _ := upstream.InternalSnapshot()
			require.Empty(t, requests)
		})
	}
}
