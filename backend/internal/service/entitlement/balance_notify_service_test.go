//go:build unit

package entitlement_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestResolveBalanceThreshold_Fixed(t *testing.T) {
	// Fixed type always returns the raw threshold regardless of totalRecharged.
	require.Equal(t, 10.0, svc_entitlement.ResolveBalanceThreshold(10, svc_orchestration.ThresholdTypeFixed, 1000))
	require.Equal(t, 10.0, svc_entitlement.ResolveBalanceThreshold(10, svc_orchestration.ThresholdTypeFixed, 0))
	require.Equal(t, 0.0, svc_entitlement.ResolveBalanceThreshold(0, svc_orchestration.ThresholdTypeFixed, 1000))
}

func TestResolveBalanceThreshold_Percentage(t *testing.T) {
	// 10% of 1000 = 100
	require.Equal(t, 100.0, svc_entitlement.ResolveBalanceThreshold(10, svc_entitlement.ThresholdTypePercentage, 1000))
	// 50% of 200 = 100
	require.Equal(t, 100.0, svc_entitlement.ResolveBalanceThreshold(50, svc_entitlement.ThresholdTypePercentage, 200))
}

func TestResolveBalanceThreshold_PercentageZeroRecharged(t *testing.T) {
	// When totalRecharged is 0, percentage falls through to raw threshold
	// (treated as fixed). This is the defensive behavior.
	require.Equal(t, 10.0, svc_entitlement.ResolveBalanceThreshold(10, svc_entitlement.ThresholdTypePercentage, 0))
}

func TestResolveBalanceThreshold_EmptyType(t *testing.T) {
	// Empty type is treated as fixed (not percentage).
	require.Equal(t, 10.0, svc_entitlement.ResolveBalanceThreshold(10, "", 1000))
}

func TestResolvedThreshold_FixedNormal(t *testing.T) {
	// threshold=400 remaining, limit=1000 → usage trigger at 600
	d := svc_entitlement.QuotaDim{Threshold: 400, ThresholdType: svc_orchestration.ThresholdTypeFixed, InternalLimit: 1000}
	require.Equal(t, 600.0, d.ResolvedThreshold())
}

func TestResolvedThreshold_FixedThresholdExceedsLimit(t *testing.T) {
	// threshold=1200, limit=1000 → returns negative, callers must skip
	d := svc_entitlement.QuotaDim{Threshold: 1200, ThresholdType: svc_orchestration.ThresholdTypeFixed, InternalLimit: 1000}
	require.Equal(t, -200.0, d.ResolvedThreshold())
}

func TestResolvedThreshold_FixedThresholdEqualsLimit(t *testing.T) {
	// threshold=1000, limit=1000 → returns 0 (alert fires at 0 usage)
	d := svc_entitlement.QuotaDim{Threshold: 1000, ThresholdType: svc_orchestration.ThresholdTypeFixed, InternalLimit: 1000}
	require.Equal(t, 0.0, d.ResolvedThreshold())
}

func TestResolvedThreshold_PercentageNormal(t *testing.T) {
	// threshold=30%, limit=1000 → usage trigger at 700 (remaining drops to 30%)
	d := svc_entitlement.QuotaDim{Threshold: 30, ThresholdType: svc_entitlement.ThresholdTypePercentage, InternalLimit: 1000}
	require.InDelta(t, 700.0, d.ResolvedThreshold(), 0.001)
}

func TestResolvedThreshold_PercentageZeroPercent(t *testing.T) {
	// threshold=0%, limit=1000 → fires when remaining drops to 0 (usage=1000)
	d := svc_entitlement.QuotaDim{Threshold: 0, ThresholdType: svc_entitlement.ThresholdTypePercentage, InternalLimit: 1000}
	require.InDelta(t, 1000.0, d.ResolvedThreshold(), 0.001)
}

func TestResolvedThreshold_PercentageHundredPercent(t *testing.T) {
	// threshold=100%, limit=1000 → fires immediately (remaining drops to 100% i.e. nothing used yet)
	d := svc_entitlement.QuotaDim{Threshold: 100, ThresholdType: svc_entitlement.ThresholdTypePercentage, InternalLimit: 1000}
	require.InDelta(t, 0.0, d.ResolvedThreshold(), 0.001)
}

func TestResolvedThreshold_PercentageOverHundred(t *testing.T) {
	// threshold=150%, limit=1000 → returns negative (never triggers; callers skip)
	d := svc_entitlement.QuotaDim{Threshold: 150, ThresholdType: svc_entitlement.ThresholdTypePercentage, InternalLimit: 1000}
	require.Less(t, d.ResolvedThreshold(), 0.0)
}

func TestResolvedThreshold_ZeroLimit(t *testing.T) {
	// limit=0 → returns 0 to avoid division and false alerts on unlimited quotas
	d := svc_entitlement.QuotaDim{Threshold: 100, ThresholdType: svc_orchestration.ThresholdTypeFixed, InternalLimit: 0}
	require.Equal(t, 0.0, d.ResolvedThreshold())
}

func TestResolvedThreshold_NegativeLimit(t *testing.T) {
	// Negative limit treated as 0
	d := svc_entitlement.QuotaDim{Threshold: 100, ThresholdType: svc_orchestration.ThresholdTypeFixed, InternalLimit: -10}
	require.Equal(t, 0.0, d.ResolvedThreshold())
}

func TestSanitizeEmailHeader_CRLF(t *testing.T) {
	require.Equal(t, "Subject injected", svc_contracts.SanitizeEmailHeader("Subject\r\n injected"))
}

func TestSanitizeEmailHeader_OnlyCR(t *testing.T) {
	require.Equal(t, "foobar", svc_contracts.SanitizeEmailHeader("foo\rbar"))
}

func TestSanitizeEmailHeader_OnlyLF(t *testing.T) {
	require.Equal(t, "foobar", svc_contracts.SanitizeEmailHeader("foo\nbar"))
}

func TestSanitizeEmailHeader_Clean(t *testing.T) {
	require.Equal(t, "Sub2API", svc_contracts.SanitizeEmailHeader("Sub2API"))
}

func TestSanitizeEmailHeader_Empty(t *testing.T) {
	require.Equal(t, "", svc_contracts.SanitizeEmailHeader(""))
}

func TestSanitizeEmailHeader_MultipleNewlines(t *testing.T) {
	require.Equal(t, "abc", svc_contracts.SanitizeEmailHeader("a\r\nb\r\nc"))
}

func TestBuildQuotaDims_AllDimensionsReturned(t *testing.T) {
	// Use an account with quota notify config across all 3 dimensions.
	a := &svc_contracts.Account{
		Platform: svc_contracts.PlatformAnthropic,
		Type:     svc_contracts.AccountTypeAPIKey,
		Extra: map[string]any{
			"quota_notify_daily_enabled":         true,
			"quota_notify_daily_threshold":       100.0,
			"quota_notify_daily_threshold_type":  svc_orchestration.ThresholdTypeFixed,
			"quota_notify_weekly_enabled":        true,
			"quota_notify_weekly_threshold":      20.0,
			"quota_notify_weekly_threshold_type": svc_entitlement.ThresholdTypePercentage,
			"quota_notify_total_enabled":         false,
			"quota_daily_limit":                  500.0,
			"quota_weekly_limit":                 2000.0,
			"quota_limit":                        10000.0,
			"quota_daily_used":                   50.0,
			"quota_weekly_used":                  300.0,
			"quota_used":                         1000.0,
		},
	}

	dims := svc_entitlement.BuildQuotaDims(a)
	require.Len(t, dims, 3)

	// Daily
	require.Equal(t, svc_entitlement.QuotaDimDaily, dims[0].InternalName)
	require.True(t, dims[0].InternalEnabled)
	require.Equal(t, 100.0, dims[0].Threshold)
	require.Equal(t, svc_orchestration.ThresholdTypeFixed, dims[0].ThresholdType)
	require.Equal(t, 500.0, dims[0].InternalLimit)
	require.Equal(t, 50.0, dims[0].CurrentUsed)

	// Weekly
	require.Equal(t, svc_entitlement.QuotaDimWeekly, dims[1].InternalName)
	require.True(t, dims[1].InternalEnabled)
	require.Equal(t, 20.0, dims[1].Threshold)
	require.Equal(t, svc_entitlement.ThresholdTypePercentage, dims[1].ThresholdType)
	require.Equal(t, 2000.0, dims[1].InternalLimit)

	// Total
	require.Equal(t, svc_entitlement.QuotaDimTotal, dims[2].InternalName)
	require.False(t, dims[2].InternalEnabled)
	require.Equal(t, 10000.0, dims[2].InternalLimit)
	require.Equal(t, 1000.0, dims[2].CurrentUsed)
}

func TestBuildQuotaDims_EmptyExtra(t *testing.T) {
	// Missing fields default to zero/disabled.
	a := &svc_contracts.Account{
		Platform: svc_contracts.PlatformAnthropic,
		Type:     svc_contracts.AccountTypeAPIKey,
		Extra:    map[string]any{},
	}
	dims := svc_entitlement.BuildQuotaDims(a)
	require.Len(t, dims, 3)
	for _, d := range dims {
		require.False(t, d.InternalEnabled)
		require.Equal(t, 0.0, d.Threshold)
		require.Equal(t, 0.0, d.InternalLimit)
	}
}

func TestBuildQuotaDimsFromState_UsesStateValues(t *testing.T) {
	// Usage values should come from the state, not the account.
	a := &svc_contracts.Account{
		Platform: svc_contracts.PlatformAnthropic,
		Type:     svc_contracts.AccountTypeAPIKey,
		Extra: map[string]any{
			"quota_notify_daily_enabled":   true,
			"quota_notify_daily_threshold": 100.0,
			"quota_daily_used":             999.0, // should be ignored
			"quota_daily_limit":            999.0, // should be ignored
		},
	}
	state := &svc_entitlement.AccountQuotaState{
		DailyUsed:   77.0,
		DailyLimit:  500.0,
		WeeklyUsed:  88.0,
		WeeklyLimit: 2000.0,
		TotalUsed:   99.0,
		TotalLimit:  10000.0,
	}
	dims := svc_entitlement.BuildQuotaDimsFromState(a, state)
	require.Len(t, dims, 3)
	// Settings from account (enabled, threshold, thresholdType)
	require.True(t, dims[0].InternalEnabled)
	require.Equal(t, 100.0, dims[0].Threshold)
	// Usage from state
	require.Equal(t, 77.0, dims[0].CurrentUsed)
	require.Equal(t, 500.0, dims[0].InternalLimit)
	require.Equal(t, 88.0, dims[1].CurrentUsed)
	require.Equal(t, 2000.0, dims[1].InternalLimit)
	require.Equal(t, 99.0, dims[2].CurrentUsed)
	require.Equal(t, 10000.0, dims[2].InternalLimit)
}

func TestCollectBalanceNotifyRecipients_Empty(t *testing.T) {
	s := &svc_entitlement.BalanceNotifyService{}
	u := &svc_contracts.User{BalanceNotifyExtraEmails: nil}
	require.Empty(t, s.CollectBalanceNotifyRecipients(u))
}

func TestCollectBalanceNotifyRecipients_FiltersDisabledAndUnverified(t *testing.T) {
	s := &svc_entitlement.BalanceNotifyService{}
	u := &svc_contracts.User{
		BalanceNotifyExtraEmails: []svc_contracts.NotifyEmailEntry{
			{Email: "a@example.com", Verified: true, Disabled: false},
			{Email: "b@example.com", Verified: true, Disabled: true},   // disabled
			{Email: "c@example.com", Verified: false, Disabled: false}, // unverified
			{Email: "d@example.com", Verified: true, Disabled: false},
		},
	}
	got := s.CollectBalanceNotifyRecipients(u)
	require.Equal(t, []string{"a@example.com", "d@example.com"}, got)
}

func TestCollectBalanceNotifyRecipients_DeduplicatesCaseInsensitive(t *testing.T) {
	s := &svc_entitlement.BalanceNotifyService{}
	u := &svc_contracts.User{
		BalanceNotifyExtraEmails: []svc_contracts.NotifyEmailEntry{
			{Email: "User@Example.com", Verified: true},
			{Email: "user@example.com", Verified: true},
			{Email: "USER@EXAMPLE.COM", Verified: true},
		},
	}
	got := s.CollectBalanceNotifyRecipients(u)
	require.Len(t, got, 1)
	// The original casing of the first entry is preserved.
	require.Equal(t, "User@Example.com", got[0])
}

func TestCollectBalanceNotifyRecipients_SkipsEmpty(t *testing.T) {
	s := &svc_entitlement.BalanceNotifyService{}
	u := &svc_contracts.User{
		BalanceNotifyExtraEmails: []svc_contracts.NotifyEmailEntry{
			{Email: "  ", Verified: true},
			{Email: "", Verified: true},
			{Email: "valid@example.com", Verified: true},
		},
	}
	got := s.CollectBalanceNotifyRecipients(u)
	require.Equal(t, []string{"valid@example.com"}, got)
}

func TestCollectBalanceNotifyRecipients_TrimsWhitespace(t *testing.T) {
	s := &svc_entitlement.BalanceNotifyService{}
	u := &svc_contracts.User{
		BalanceNotifyExtraEmails: []svc_contracts.NotifyEmailEntry{
			{Email: "  trimmed@example.com  ", Verified: true},
		},
	}
	got := s.CollectBalanceNotifyRecipients(u)
	require.Equal(t, []string{"trimmed@example.com"}, got)
}
