package entitlement_test

import (
	context "context"
	errors "errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	require "github.com/stretchr/testify/require"
	strconv "strconv"
	testing "testing"
)

func TestBuildUsageBillingCommandSimpleModeOnlyChargesAPIKeyWindows(t *testing.T) {
	apiKey := &svc_contracts.APIKey{ID: 13, Quota: 100, RateLimit5h: 10}
	user := &svc_contracts.User{ID: 7}
	account := &svc_contracts.Account{ID: 9, Type: svc_contracts.AccountTypeAPIKey}
	p := &svc_contracts.PostUsageBillingParams{
		Cost:                       &svc_contracts.CostBreakdown{ActualCost: 3.25, TotalCost: 2.5},
		User:                       user,
		APIKey:                     apiKey,
		Account:                    account,
		APIKeyService:              &apiKeyQuotaUpdaterStub{},
		SimpleModeKeyRateLimitOnly: true,
	}

	cmd := svc_entitlement.BuildUsageBillingCommand("simple-req", nil, p)
	require.NotNil(t, cmd)
	require.Zero(t, cmd.BalanceCost)
	require.Zero(t, cmd.SubscriptionCost)
	require.Zero(t, cmd.APIKeyQuotaCost)
	require.Zero(t, cmd.AccountQuotaCost)
	require.Equal(t, 3.25, cmd.APIKeyRateLimitCost)
}

type apiKeyQuotaUpdaterStub struct{}

func (apiKeyQuotaUpdaterStub) UpdateQuotaUsed(context.Context, int64, float64) error { return nil }

func (apiKeyQuotaUpdaterStub) UpdateRateLimitUsage(context.Context, int64, float64) error {
	return nil
}

type simpleModeUsageBillingRepoStub struct {
	svc_contracts.UsageBillingRepository
	seen map[string]struct{}
	cmds []*svc_entitlement.UsageBillingCommand
}

func (s *simpleModeUsageBillingRepoStub) Apply(_ context.Context, cmd *svc_entitlement.UsageBillingCommand) (*svc_entitlement.UsageBillingApplyResult, error) {
	s.cmds = append(s.cmds, cmd)
	if s.seen == nil {
		s.seen = make(map[string]struct{})
	}
	key := cmd.RequestID + ":" + strconv.FormatInt(cmd.APIKeyID, 10)
	if _, ok := s.seen[key]; ok {
		return &svc_entitlement.UsageBillingApplyResult{Applied: false}, nil
	}
	s.seen[key] = struct{}{}
	return &svc_entitlement.UsageBillingApplyResult{Applied: true}, nil
}

func TestApplyUsageBillingSimpleModeDeduplicatesWithoutBalanceEffects(t *testing.T) {
	repo := &simpleModeUsageBillingRepoStub{}
	p := &svc_contracts.PostUsageBillingParams{
		Cost:                       &svc_contracts.CostBreakdown{ActualCost: 3.25, TotalCost: 3.25},
		User:                       &svc_contracts.User{ID: 7, Balance: 0},
		APIKey:                     &svc_contracts.APIKey{ID: 13, Quota: 100, RateLimit5h: 10},
		Account:                    &svc_contracts.Account{ID: 9, Type: svc_contracts.AccountTypeAPIKey},
		APIKeyService:              &apiKeyQuotaUpdaterStub{},
		SimpleModeKeyRateLimitOnly: true,
	}

	first, err := svc_entitlement.ApplyUsageBilling(context.Background(), "simple-req", nil, p, &svc_entitlement.BillingDeps{InternalDeferredService: &svc_contracts.DeferredService{}}, repo)
	require.NoError(t, err)
	require.True(t, first)
	second, err := svc_entitlement.ApplyUsageBilling(context.Background(), "simple-req", nil, p, &svc_entitlement.BillingDeps{InternalDeferredService: &svc_contracts.DeferredService{}}, repo)
	require.NoError(t, err)
	require.False(t, second)
	require.Len(t, repo.cmds, 2)
	for _, cmd := range repo.cmds {
		require.Zero(t, cmd.BalanceCost)
		require.Zero(t, cmd.SubscriptionCost)
		require.Zero(t, cmd.APIKeyQuotaCost)
		require.Zero(t, cmd.AccountQuotaCost)
		require.Equal(t, 3.25, cmd.APIKeyRateLimitCost)
	}
}

func TestApplyUsageBillingSimpleModeRejectsLegacyFallback(t *testing.T) {
	for _, missing := range []string{"repository", "request_id", "api_key"} {
		t.Run(missing, func(t *testing.T) {
			p := &svc_contracts.PostUsageBillingParams{
				Cost: &svc_contracts.CostBreakdown{ActualCost: 1}, User: &svc_contracts.User{ID: 7},
				APIKey: &svc_contracts.APIKey{ID: 13, RateLimit5h: 10}, Account: &svc_contracts.Account{ID: 9},
				SimpleModeKeyRateLimitOnly: true,
			}
			var repo svc_contracts.UsageBillingRepository = &simpleModeUsageBillingRepoStub{}
			requestID := "simple-req"
			switch missing {
			case "repository":
				repo = nil
			case "request_id":
				requestID = ""
			case "api_key":
				p.APIKey = nil
			}
			_, err := svc_entitlement.ApplyUsageBilling(context.Background(), requestID, nil, p, &svc_entitlement.BillingDeps{InternalDeferredService: &svc_contracts.DeferredService{}}, repo)
			require.ErrorIs(t, err, svc_entitlement.ErrSimpleModeKeyRateLimitBillingUnavailable)
		})
	}
}

// A failed cache eviction must not fall through into standard-mode charges.
type simpleModeInvalidationCache struct {
	svc_contracts.BillingCache
	invalidated []int64
}

func (c *simpleModeInvalidationCache) InvalidateAPIKeyRateLimit(_ context.Context, keyID int64) error {
	c.invalidated = append(c.invalidated, keyID)
	return errors.New("redis unavailable")
}

func TestFinalizeSimpleModePreservesLastUsedWithoutFinancialCacheWrites(t *testing.T) {
	for _, subscription := range []bool{false, true} {
		t.Run(strconv.FormatBool(subscription), func(t *testing.T) {
			cache := &simpleModeInvalidationCache{}
			writes := make(chan svc_entitlement.CacheWriteTask, 4)
			deferred := &svc_contracts.DeferredService{}
			groupID := int64(5)
			p := &svc_contracts.PostUsageBillingParams{
				Cost: &svc_contracts.CostBreakdown{ActualCost: 3}, User: &svc_contracts.User{ID: 7},
				APIKey:  &svc_contracts.APIKey{ID: 13, GroupID: &groupID, RateLimit5h: 10},
				Account: &svc_contracts.Account{ID: 9}, IsSubscriptionBill: subscription,
				SimpleModeKeyRateLimitOnly: true,
			}
			svc_entitlement.FinalizePostUsageBilling(context.Background(), p, &svc_entitlement.BillingDeps{
				InternalBillingCacheService: &svc_entitlement.BillingCacheService{Cache: cache, CacheWriteChan: writes},
				InternalDeferredService:     deferred,
			}, &svc_entitlement.UsageBillingApplyResult{Applied: true})
			require.Equal(t, []int64{13}, cache.invalidated)
			require.Empty(t, writes, "simple mode must not enqueue balance, subscription or window increments")
			_, scheduled := deferred.LastUsedUpdates.Load(int64(9))
			require.True(t, scheduled, "early return must preserve the account activity update")
		})
	}
}
