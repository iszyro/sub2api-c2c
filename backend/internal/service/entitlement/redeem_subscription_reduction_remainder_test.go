package entitlement_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestRedeemReductionPreservesRemainingTime(t *testing.T) {
	now := time.Date(2026, 9, 22, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name      string
		remaining time.Duration
		days      int
		expired   bool
	}{
		{"partial day", 36 * time.Hour, 1, false},
		{"one second left", 24*time.Hour + time.Second, 1, false},
		{"exact exhaustion", 24 * time.Hour, 1, true},
		{"excess deduction", 12 * time.Hour, 1, true},
		{"already expired", -time.Hour, 1, true},
		{"multiple days", 84 * time.Hour, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sub := svc_contracts.UserSubscription{ID: 7, ExpiresAt: now.Add(tc.remaining), Status: svc_contracts.SubscriptionStatusActive, Notes: "original"}
			repo := &lockingRenewalRepo{stale: sub, current: sub}
			subscriptions := svc_entitlement.NewSubscriptionService(nil, repo, nil, nil, nil)
			subscriptions.InternalNow = func() time.Time { return now }
			svc := &svc_entitlement.RedeemService{InternalSubscriptionService: subscriptions}
			require.NoError(t, svc.ReduceOrCancelSubscription(context.Background(), 11, 13, tc.days, "deduct"))
			want := sub.ExpiresAt.AddDate(0, 0, -tc.days)
			status := svc_contracts.SubscriptionStatusActive
			if tc.expired {
				want = now
				status = svc_contracts.SubscriptionStatusExpired
			}
			require.Equal(t, want, repo.current.ExpiresAt)
			require.Equal(t, status, repo.current.Status)
			require.Contains(t, repo.current.Notes, "original")
			require.Contains(t, repo.current.Notes, "deduct")
		})
	}
}
