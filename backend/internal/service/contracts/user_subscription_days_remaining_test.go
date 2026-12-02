//go:build unit

package contracts_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestUserSubscriptionDaysRemainingAt(t *testing.T) {
	now := time.Date(2026, time.July, 19, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		expiresAt time.Time
		want      int
	}{
		{name: "expired", expiresAt: now.Add(-time.Nanosecond), want: 0},
		{name: "expires now", expiresAt: now, want: 0},
		{name: "less than one day", expiresAt: now.Add(svc_contracts.SubscriptionDayDuration - time.Nanosecond), want: 1},
		{name: "exactly one day", expiresAt: now.Add(svc_contracts.SubscriptionDayDuration), want: 1},
		{name: "over one day", expiresAt: now.Add(svc_contracts.SubscriptionDayDuration + time.Nanosecond), want: 2},
		{name: "less than two days", expiresAt: now.Add(2*svc_contracts.SubscriptionDayDuration - time.Nanosecond), want: 2},
		{name: "exactly two days", expiresAt: now.Add(2 * svc_contracts.SubscriptionDayDuration), want: 2},
		{name: "over two days", expiresAt: now.Add(2*svc_contracts.SubscriptionDayDuration + time.Nanosecond), want: 3},
		{name: "exactly seven days", expiresAt: now.Add(7 * svc_contracts.SubscriptionDayDuration), want: 7},
		{name: "over seven days", expiresAt: now.Add(7*svc_contracts.SubscriptionDayDuration + time.Nanosecond), want: 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sub := &svc_contracts.UserSubscription{ExpiresAt: tt.expiresAt}
			require.Equal(t, tt.want, sub.DaysRemainingAt(now))
		})
	}
}
