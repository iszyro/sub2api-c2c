//go:build unit

package gateway_test

import (
	context "context"
	svc_accountusage "github.com/Wei-Shaw/sub2api/internal/service/accountusage"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestGrokModelQuotaBlock_FiltersOnlyNamedModel(t *testing.T) {
	id := time.Now().UnixNano()%1_000_000 + 5000
	svc_gateway.MarkGrokModelQuotaBlock(id, "grok-4.5", time.Now().Add(time.Hour))
	now := time.Now()
	require.True(t, svc_gateway.IsGrokModelQuotaBlocked(id, "grok-4.5", now))
	require.False(t, svc_gateway.IsGrokModelQuotaBlocked(id, "grok-4.3", now))

	accounts := []svc_contracts.Account{
		{ID: id, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth},
		{ID: id + 1, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth},
	}
	filtered := svc_gateway.FilterGrokModelQuotaBlockedAccounts(accounts, "grok-4.5", now)
	require.Len(t, filtered, 1)
	require.Equal(t, id+1, filtered[0].ID)
}

func TestGrokModelQuotaBlockFiltersMappedUpstreamModel(t *testing.T) {
	id := time.Now().UnixNano()%1_000_000 + 7000
	svc_gateway.MarkGrokModelQuotaBlock(id, "grok-4.5", time.Now().Add(time.Hour))
	account := svc_contracts.Account{
		ID:       id,
		Platform: svc_contracts.PlatformGrok,
		Type:     svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{
			"model_mapping": map[string]any{"gpt-*": "grok-4.5"},
		},
	}

	require.Empty(t, svc_gateway.FilterGrokModelQuotaBlockedAccounts([]svc_contracts.Account{account}, "gpt-5", time.Now()))
}

func TestIsGrokModelSpecificFreeUsage(t *testing.T) {
	require.True(t, svc_gateway.IsGrokModelSpecificFreeUsage(
		"you've used all the included free usage for model grok-4.5", "grok-4.5"))
	require.True(t, svc_gateway.IsGrokModelSpecificFreeUsage("模型额度用完 grok-4.3", "grok-4.3"))
	require.False(t, svc_gateway.IsGrokModelSpecificFreeUsage("free usage exhausted", "grok-4.5"))
}

func TestGrokStickyAffinitySeed_ScopesByModel(t *testing.T) {
	a := svc_gateway.GrokStickyAffinitySeed("session-1", []byte(`{"model":"grok-4.5"}`))
	b := svc_gateway.GrokStickyAffinitySeed("session-1", []byte(`{"model":"grok-4.3"}`))
	c := svc_gateway.GrokStickyAffinitySeed("session-1", []byte(`{"model":"grok-4.5"}`))
	require.NotEqual(t, a, b)
	require.Equal(t, a, c)
	require.Contains(t, a, "grok-affinity:v1:")
}

func TestExtractGrokModelIDsFromModelsBody(t *testing.T) {
	body := []byte(`{"object":"list","data":[{"id":"grok-4.5"},{"id":"grok-4.3"},{"id":"grok-4.5"}]}`)
	ids, err := svc_accountusage.ExtractGrokModelIDsFromModelsBody(body)
	require.NoError(t, err)
	require.Equal(t, []string{"grok-4.3", "grok-4.5"}, ids)
}

func TestAccountGrokNeedsReauth(t *testing.T) {
	require.False(t, svc_contracts.AccountGrokNeedsReauth(nil))
	require.True(t, svc_contracts.AccountGrokNeedsReauth(&svc_contracts.Account{
		Extra: map[string]any{"grok_needs_reauth": true},
	}))
	require.True(t, svc_contracts.AccountGrokNeedsReauth(&svc_contracts.Account{
		Status:       svc_contracts.StatusError,
		ErrorMessage: "Grok spending limit reached; reauthorize or wait for billing reset",
	}))
}

func TestApplyGrokUpstreamFailure_ModelSpecificFreeUsage(t *testing.T) {
	repo := &grokQuotaAccountRepo{}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: repo}
	account := &svc_contracts.Account{ID: 9109, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth}
	body := []byte(`{"error":{"code":"subscription:free-usage-exhausted","message":"You've used all the included free usage for model grok-4.5. Usage resets over a rolling 24-hour window."}}`)

	svc.HandleGrokAccountUpstreamError(context.Background(), account, 400, nil, body)

	require.Zero(t, repo.tempUnschedCalls, "model-scoped free usage must not cool sibling models")
	require.True(t, svc_gateway.IsGrokModelQuotaBlocked(account.ID, "grok-4.5", time.Now()))
	require.False(t, svc_gateway.IsGrokModelQuotaBlocked(account.ID, "grok-4.3", time.Now()))
}

func TestApplyGrokUpstreamFailure_SpendingLimitRemainsRecoverable(t *testing.T) {
	repo := &grokQuotaAccountRepo{}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: repo}
	account := &svc_contracts.Account{ID: 9110, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth}
	body := []byte(`{"code":"personal-team-blocked:spending-limit","error":"spending limit reached"}`)

	svc.HandleGrokAccountUpstreamError(context.Background(), account, 403, nil, body)

	require.Equal(t, 1, repo.rateLimitedCalls)
	require.Zero(t, repo.tempUnschedCalls)
	// Without a billing-period snapshot, use a short recoverable probe cooldown.
	require.WithinDuration(t, time.Now().Add(svc_contracts.GrokSpendingLimitProbeCooldown), repo.lastRateLimitResetAt, 2*time.Second)
}
