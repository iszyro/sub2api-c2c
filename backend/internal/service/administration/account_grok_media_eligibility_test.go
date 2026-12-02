//go:build unit

package administration_test

import (
	context "context"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	xai "github.com/Wei-Shaw/sub2api/internal/pkg/xai"
	svc_accountusage "github.com/Wei-Shaw/sub2api/internal/service/accountusage"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	http "net/http"
	testing "testing"
)

func TestGrokMediaGenerationEligibility(t *testing.T) {
	weeklyUsagePercent := 12.5
	forbiddenBilling := &xai.BillingSummary{
		StatusCode:        http.StatusForbidden,
		WeeklyStatusCode:  http.StatusForbidden,
		MonthlyStatusCode: http.StatusForbidden,
	}
	weeklyAllowance := &xai.BillingSummary{
		PeriodType:       "weekly",
		UsagePercent:     &weeklyUsagePercent,
		StatusCode:       http.StatusOK,
		WeeklyStatusCode: http.StatusOK,
	}
	weeklyForbidden := &xai.BillingSummary{
		StatusCode:        http.StatusOK,
		WeeklyStatusCode:  http.StatusForbidden,
		MonthlyStatusCode: http.StatusOK,
	}
	monthlyForbidden := &xai.BillingSummary{
		StatusCode:        http.StatusOK,
		WeeklyStatusCode:  http.StatusOK,
		MonthlyStatusCode: http.StatusForbidden,
	}

	tests := []struct {
		name       string
		account    *svc_contracts.Account
		want       bool
		wantReason string
	}{
		{name: "nil account", account: nil, want: false, wantReason: "not_grok"},
		{name: "non grok account", account: &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI}, want: false, wantReason: "not_grok"},
		{name: "non oauth grok account stays eligible", account: &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeAPIKey}, want: true, wantReason: "non_oauth"},
		{name: "unobserved oauth fails closed", account: &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth}, want: false, wantReason: "billing_unobserved"},
		{name: "inconclusive successful billing remains eligible", account: &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Extra: map[string]any{svc_contracts.GrokBillingExtraKey: &xai.BillingSummary{StatusCode: http.StatusOK, Partial: true}}}, want: true, wantReason: "billing_inconclusive"},
		{name: "weekly paid usage is eligible without inferring from period type", account: &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Extra: map[string]any{svc_contracts.GrokBillingExtraKey: weeklyAllowance}}, want: true, wantReason: "eligible"},
		{name: "billing forbidden is rejected", account: &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Extra: map[string]any{svc_contracts.GrokBillingExtraKey: forbiddenBilling}}, want: false, wantReason: "billing_forbidden"},
		{name: "weekly billing forbidden is rejected after partial success", account: &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Extra: map[string]any{svc_contracts.GrokBillingExtraKey: weeklyForbidden}}, want: false, wantReason: "billing_forbidden"},
		{name: "monthly billing forbidden is rejected after partial success", account: &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Extra: map[string]any{svc_contracts.GrokBillingExtraKey: monthlyForbidden}}, want: false, wantReason: "billing_forbidden"},
		{name: "malformed billing observation fails closed", account: &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Extra: map[string]any{svc_contracts.GrokBillingExtraKey: make(chan int)}}, want: false, wantReason: "billing_unobserved"},
		{name: "malformed override falls back to observations", account: &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Extra: map[string]any{svc_administration.GrokMediaEligibleExtraKey: "false", svc_contracts.GrokBillingExtraKey: weeklyAllowance}}, want: true, wantReason: "eligible"},
		{name: "explicit disable wins", account: &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Extra: map[string]any{svc_administration.GrokMediaEligibleExtraKey: false}}, want: false, wantReason: "override_disabled"},
		{name: "explicit enable wins over forbidden probe", account: &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Extra: map[string]any{svc_administration.GrokMediaEligibleExtraKey: true, svc_contracts.GrokBillingExtraKey: forbiddenBilling}}, want: true, wantReason: "override_enabled"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, reason := tt.account.GrokMediaGenerationEligibility()
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.wantReason, reason)
		})
	}
}

func TestGrokMediaCapabilityKeepsUnobservedAndInconclusiveOAuthAsCandidates(t *testing.T) {
	unobserved := &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth}
	eligible, reason := unobserved.GrokMediaGenerationEligibility()
	require.False(t, eligible)
	require.Equal(t, "billing_unobserved", reason)
	require.True(t, unobserved.SupportsOpenAIEndpointCapability(svc_accountusage.OpenAIEndpointCapabilityGrokMediaGeneration))

	inconclusive := &svc_contracts.Account{
		Platform: svc_contracts.PlatformGrok,
		Type:     svc_contracts.AccountTypeOAuth,
		Extra: map[string]any{svc_contracts.GrokBillingExtraKey: &xai.BillingSummary{
			StatusCode: http.StatusOK,
			Partial:    true,
		}},
	}
	eligible, reason = inconclusive.GrokMediaGenerationEligibility()
	require.True(t, eligible)
	require.Equal(t, "billing_inconclusive", reason)
	require.True(t, inconclusive.SupportsOpenAIEndpointCapability(svc_accountusage.OpenAIEndpointCapabilityGrokMediaGeneration))
}

func TestGrokMediaCapabilityFiltersOnlyGeneration(t *testing.T) {
	account := &svc_contracts.Account{
		ID:          1,
		Platform:    svc_contracts.PlatformGrok,
		Type:        svc_contracts.AccountTypeOAuth,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Extra:       map[string]any{svc_administration.GrokMediaEligibleExtraKey: false},
	}

	require.True(t, account.SupportsOpenAIEndpointCapability(svc_administration.OpenAIEndpointCapabilityChatCompletions))
	require.False(t, account.SupportsOpenAIEndpointCapability(svc_accountusage.OpenAIEndpointCapabilityGrokMediaGeneration))
	require.False(t, svc_accountusage.IsOpenAICompatibleAccountEligibleForRequest(
		context.Background(), account, svc_contracts.PlatformGrok, "grok-imagine-video", false,
		svc_accountusage.OpenAIEndpointCapabilityGrokMediaGeneration,
	))
}

func TestNormalizeGrokMediaEligibilityExtra(t *testing.T) {
	t.Run("boolean override is accepted", func(t *testing.T) {
		extra, err := svc_administration.NormalizeGrokMediaEligibilityExtra(svc_contracts.PlatformGrok, map[string]any{svc_administration.GrokMediaEligibleExtraKey: false})

		require.NoError(t, err)
		require.Equal(t, false, extra[svc_administration.GrokMediaEligibleExtraKey])
	})

	t.Run("null clears override", func(t *testing.T) {
		extra, err := svc_administration.NormalizeGrokMediaEligibilityExtra(svc_contracts.PlatformGrok, map[string]any{svc_administration.GrokMediaEligibleExtraKey: nil})

		require.NoError(t, err)
		require.NotContains(t, extra, svc_administration.GrokMediaEligibleExtraKey)
	})

	t.Run("malformed override is rejected", func(t *testing.T) {
		_, err := svc_administration.NormalizeGrokMediaEligibilityExtra(svc_contracts.PlatformGrok, map[string]any{svc_administration.GrokMediaEligibleExtraKey: "false"})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	})

	t.Run("other platforms ignore provider owned value", func(t *testing.T) {
		extra := map[string]any{svc_administration.GrokMediaEligibleExtraKey: "provider-owned"}
		normalized, err := svc_administration.NormalizeGrokMediaEligibilityExtra(svc_contracts.PlatformOpenAI, extra)

		require.NoError(t, err)
		require.Equal(t, extra, normalized)
	})
}

func TestNormalizeGrokMediaEligibilityUpdateExtra(t *testing.T) {
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Extra: map[string]any{svc_administration.GrokMediaEligibleExtraKey: false}}

	t.Run("omitted override preserves current value", func(t *testing.T) {
		input := &svc_contracts.UpdateAccountInput{Extra: map[string]any{"quota_used": float64(1)}}
		normalized, err := svc_administration.NormalizeGrokMediaEligibilityUpdateExtra(account, input, map[string]any{"quota_used": float64(1)})

		require.NoError(t, err)
		require.Equal(t, false, normalized[svc_administration.GrokMediaEligibleExtraKey])
	})

	t.Run("null removes current override", func(t *testing.T) {
		input := &svc_contracts.UpdateAccountInput{Extra: map[string]any{svc_administration.GrokMediaEligibleExtraKey: nil}}
		normalized, err := svc_administration.NormalizeGrokMediaEligibilityUpdateExtra(account, input, map[string]any{svc_administration.GrokMediaEligibleExtraKey: nil})

		require.NoError(t, err)
		require.NotContains(t, normalized, svc_administration.GrokMediaEligibleExtraKey)
		require.Contains(t, input.Extra, svc_administration.GrokMediaEligibleExtraKey)
	})

	t.Run("provided boolean replaces current override", func(t *testing.T) {
		input := &svc_contracts.UpdateAccountInput{Extra: map[string]any{svc_administration.GrokMediaEligibleExtraKey: true}}
		normalized, err := svc_administration.NormalizeGrokMediaEligibilityUpdateExtra(account, input, map[string]any{svc_administration.GrokMediaEligibleExtraKey: true})

		require.NoError(t, err)
		require.Equal(t, true, normalized[svc_administration.GrokMediaEligibleExtraKey])
	})

	t.Run("malformed override is rejected on update", func(t *testing.T) {
		input := &svc_contracts.UpdateAccountInput{Extra: map[string]any{svc_administration.GrokMediaEligibleExtraKey: "false"}}
		_, err := svc_administration.NormalizeGrokMediaEligibilityUpdateExtra(account, input, nil)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	})

	t.Run("non grok update is unchanged", func(t *testing.T) {
		input := &svc_contracts.UpdateAccountInput{Extra: map[string]any{svc_administration.GrokMediaEligibleExtraKey: "provider-owned"}}
		normalized := map[string]any{svc_administration.GrokMediaEligibleExtraKey: "provider-owned"}
		got, err := svc_administration.NormalizeGrokMediaEligibilityUpdateExtra(&svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI}, input, normalized)

		require.NoError(t, err)
		require.Equal(t, normalized, got)
	})
}
