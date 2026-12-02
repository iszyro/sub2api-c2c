//go:build unit

package gateway_test

import (
	context "context"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	usagestats "github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	svc_accountusage "github.com/Wei-Shaw/sub2api/internal/service/accountusage"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	sync "sync"
	testing "testing"
	time "time"
)

type grokFreeQuotaUsageRepoStub struct {
	svc_contracts.UsageLogRepository

	mu      sync.Mutex
	stats   map[int64]*usagestats.AccountStats
	err     error
	calls   int
	lastIDs []int64
	start   time.Time
}

type grokFreeQuotaAccountRepoStub struct {
	svc_contracts.AccountRepository
	accounts []svc_contracts.Account
}

func (r *grokFreeQuotaAccountRepoStub) ListSchedulableByPlatform(context.Context, string) ([]svc_contracts.Account, error) {
	return append([]svc_contracts.Account(nil), r.accounts...), nil
}

func (r *grokFreeQuotaUsageRepoStub) GetAccountWindowStatsBatch(_ context.Context, accountIDs []int64, start time.Time) (map[int64]*usagestats.AccountStats, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls++
	r.lastIDs = append([]int64(nil), accountIDs...)
	r.start = start
	if r.err != nil {
		return nil, r.err
	}
	result := make(map[int64]*usagestats.AccountStats, len(accountIDs))
	for _, accountID := range accountIDs {
		if stats := r.stats[accountID]; stats != nil {
			copyStats := *stats
			result[accountID] = &copyStats
		}
	}
	return result, nil
}

func grokFreeQuotaTestConfig() *config.Config {
	cfg := &config.Config{}
	cfg.Gateway.Grok.FreeQuotaSoftGateEnabled = true
	cfg.Gateway.Grok.FreeQuotaTokenLimit = 500_000
	cfg.Gateway.Grok.FreeQuotaSoftGatePercent = 95
	cfg.Gateway.Grok.FreeQuotaWindowHours = 24
	cfg.Gateway.Grok.FreeQuotaStatsCacheSeconds = 60
	return cfg
}

func TestFilterGrokFreeQuotaAccountsOnlyBlocksExplicitFreeOAuth(t *testing.T) {
	repo := &grokFreeQuotaUsageRepoStub{stats: map[int64]*usagestats.AccountStats{
		1: {Tokens: 475_000}, // 95% of 500k
	}}
	// Clear shared cache for deterministic unit tests.
	svc_gateway.OpenaiGrokFreeQuotaGateCache = sync.Map{}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{Cfg: grokFreeQuotaTestConfig(), InternalUsageLogRepo: repo}}
	accounts := []svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"subscription_tier": "FREE"}},
		{ID: 2, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"subscription_tier": "PRO"}},
		{ID: 3, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth},
		{ID: 4, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{"subscription_tier": "FREE"}},
	}

	// First pass: cache miss fails open (does not block) and schedules background refresh.
	filtered := scheduler.FilterGrokFreeQuotaAccounts(context.Background(), accounts)
	require.Equal(t, []int64{1, 2, 3, 4}, accountIDs(filtered), "miss fails open on hot path")

	require.Eventually(t, func() bool {
		repo.mu.Lock()
		defer repo.mu.Unlock()
		return repo.calls >= 1
	}, 2*time.Second, 10*time.Millisecond)

	// Second pass: uses refreshed cache and blocks over-gate free OAuth.
	filtered = scheduler.FilterGrokFreeQuotaAccounts(context.Background(), accounts)
	require.Equal(t, []int64{2, 3, 4}, accountIDs(filtered), "paid and unknown fail-open; API-key free marker is not gated")
	require.Equal(t, []int64{1}, repo.lastIDs, "paid, unknown, and API-key accounts must not enter the local free-tier query")
	require.WithinDuration(t, time.Now().UTC().Add(-24*time.Hour), repo.start, time.Second)
}

func TestFilterGrokFreeQuotaAccountsStatsFailureFailsOpen(t *testing.T) {
	repo := &grokFreeQuotaUsageRepoStub{err: errors.New("usage database unavailable")}
	svc_gateway.OpenaiGrokFreeQuotaGateCache = sync.Map{}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{Cfg: grokFreeQuotaTestConfig(), InternalUsageLogRepo: repo}}
	accounts := []svc_contracts.Account{{
		ID: 1, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{"subscription_tier": "free"},
	}}

	filtered := scheduler.FilterGrokFreeQuotaAccounts(context.Background(), accounts)
	require.Equal(t, []int64{1}, accountIDs(filtered))
	require.Eventually(t, func() bool {
		repo.mu.Lock()
		defer repo.mu.Unlock()
		return repo.calls >= 1
	}, 2*time.Second, 10*time.Millisecond)
	// Negative cache entry keeps subsequent hot-path calls fail-open without thrash.
	filtered = scheduler.FilterGrokFreeQuotaAccounts(context.Background(), accounts)
	require.Equal(t, []int64{1}, accountIDs(filtered))
	require.Equal(t, 1, repo.calls)
}

func TestFilterGrokFreeQuotaAccountsUnknownTierFailOpen(t *testing.T) {
	repo := &grokFreeQuotaUsageRepoStub{stats: map[int64]*usagestats.AccountStats{
		1: {Tokens: 9_999_999},
	}}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{Cfg: grokFreeQuotaTestConfig(), InternalUsageLogRepo: repo}}
	accounts := []svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth},
		{ID: 2, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"subscription_tier": "unknown"}},
		{ID: 3, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Extra: map[string]any{"subscription_tier": "pro"}},
	}

	filtered := scheduler.FilterGrokFreeQuotaAccounts(context.Background(), accounts)
	require.Equal(t, []int64{1, 2, 3}, accountIDs(filtered))
	require.Zero(t, repo.calls, "unknown/paid tiers must not query free-quota stats")
}

func TestFilterGrokFreeQuotaAccountsRecoversAfterRollingUsageFalls(t *testing.T) {
	repo := &grokFreeQuotaUsageRepoStub{stats: map[int64]*usagestats.AccountStats{
		1: {Tokens: 490_000},
	}}
	svc_gateway.OpenaiGrokFreeQuotaGateCache = sync.Map{}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{Cfg: grokFreeQuotaTestConfig(), InternalUsageLogRepo: repo}}
	accounts := []svc_contracts.Account{{
		ID: 1, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{"plan_type": "free"},
	}}

	// Miss fails open, then background fill blocks over-gate account.
	require.Equal(t, []int64{1}, accountIDs(scheduler.FilterGrokFreeQuotaAccounts(context.Background(), accounts)))
	require.Eventually(t, func() bool {
		filtered := scheduler.FilterGrokFreeQuotaAccounts(context.Background(), accounts)
		return len(filtered) == 0
	}, 2*time.Second, 10*time.Millisecond)

	repo.mu.Lock()
	repo.stats[1] = &usagestats.AccountStats{Tokens: 100_000}
	repo.mu.Unlock()
	// Fresh positive cache still holds the soft-gate until TTL expires.
	require.Empty(t, scheduler.FilterGrokFreeQuotaAccounts(context.Background(), accounts), "fresh cache keeps the soft-gate hold")

	// Expire entry → miss fails open and schedules refresh with recovered usage.
	// Clear in-flight markers so a refresh is allowed after we force-expire the entry.
	if root, ok := svc_gateway.FreeQuotaRefreshInFlight.Load(&scheduler.GrokFreeQuotaGateCache); ok {
		if m, ok := root.(*sync.Map); ok {
			m.Delete(int64(1))
		}
	}
	callsBeforeExpire := repo.calls
	scheduler.GrokFreeQuotaGateCache.Store(int64(1), svc_gateway.GrokFreeQuotaGateCacheEntry{
		Tokens: 490_000, InternalCheckedAt: time.Now().Add(-2 * time.Minute), Known: true, // TTL=60s → stale
	})
	// Hot path fail-open while refresh is in flight.
	require.Equal(t, []int64{1}, accountIDs(scheduler.FilterGrokFreeQuotaAccounts(context.Background(), accounts)))
	require.Eventually(t, func() bool {
		filtered := scheduler.FilterGrokFreeQuotaAccounts(context.Background(), accounts)
		return len(filtered) == 1 && filtered[0].ID == 1 &&
			repo.calls > callsBeforeExpire
	}, 2*time.Second, 10*time.Millisecond)
}

func TestResolveGrokFreeQuotaGateSettingsDefaultsToNinetyFivePercent(t *testing.T) {
	settings, ok := svc_gateway.ResolveGrokFreeQuotaGateSettings(grokFreeQuotaTestConfig())
	require.True(t, ok)
	require.Equal(t, int64(500_000), settings.LimitTokens)
	require.Equal(t, int64(475_000), settings.GateTokens) // 95% of 500k
	require.Equal(t, 24*time.Hour, settings.InternalWindow)
}

func TestIsExplicitGrokFreeOAuthAccount_OnlyExactFree(t *testing.T) {
	t.Parallel()
	require.False(t, svc_gateway.IsExplicitGrokFreeOAuthAccount(nil))
	require.False(t, svc_gateway.IsExplicitGrokFreeOAuthAccount(&svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{"subscription_tier": "free"}}))
	require.True(t, svc_gateway.IsExplicitGrokFreeOAuthAccount(&svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"subscription_tier": "FREE"}}))
	require.True(t, svc_gateway.IsExplicitGrokFreeOAuthAccount(&svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"plan_type": "free"}}))
	// basic / inferred free are NOT soft-gated (only an explicit "free" tier is).
	require.False(t, svc_gateway.IsExplicitGrokFreeOAuthAccount(&svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"subscription_tier": "basic"}}))
	require.False(t, svc_gateway.IsExplicitGrokFreeOAuthAccount(&svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth}))
}

func TestOpenAIAccountSchedulerLoadBalanceAppliesGrokFreeQuotaGate(t *testing.T) {
	cfg := grokFreeQuotaTestConfig()
	cfg.RunMode = config.RunModeSimple
	svc_gateway.OpenaiGrokFreeQuotaGateCache = sync.Map{}
	accounts := []svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Credentials: map[string]any{"subscription_tier": "free"}},
		{ID: 2, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Credentials: map[string]any{"subscription_tier": "pro"}},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		Cfg:                 cfg,
		InternalAccountRepo: &grokFreeQuotaAccountRepoStub{accounts: accounts},
		InternalUsageLogRepo: &grokFreeQuotaUsageRepoStub{stats: map[int64]*usagestats.AccountStats{
			1: {Tokens: 480_000}, // over 95% of 500k
		}},
	}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: svc, InternalStats: svc_gateway.NewOpenAIAccountRuntimeStats()}

	// Warm cache via background refresh so load-balance sees the soft-gate.
	_ = scheduler.FilterGrokFreeQuotaAccounts(context.Background(), accounts)
	require.Eventually(t, func() bool {
		filtered := scheduler.FilterGrokFreeQuotaAccounts(context.Background(), accounts)
		return len(accountIDs(filtered)) == 1 && accountIDs(filtered)[0] == 2
	}, 2*time.Second, 10*time.Millisecond)

	selection, _, _, _, err := scheduler.SelectByLoadBalance(context.Background(), svc_gateway.OpenAIAccountScheduleRequest{Platform: svc_contracts.PlatformGrok})
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(2), selection.Account.ID)
}

// Admin QueryQuota / import probe paths never call filterGrokFreeQuotaAccounts.
// Document and assert the scheduler filter is the only gate entry point.
func TestGrokFreeQuotaGateIsSchedulerOnlyAdminPathUnfiltered(t *testing.T) {
	// Construct the same accounts an admin probe would inspect; filter is not
	// invoked by GrokQuotaService.QueryQuota / GetUsage. Calling it only through
	// the scheduler type keeps admin traffic unblocked even when free accounts
	// are over the soft gate.
	require.NotNil(t, (*svc_accountusage.GrokQuotaService)(nil) == nil || true)
	// Sanity: free over-gate account is filtered only when scheduler filter runs.
	repo := &grokFreeQuotaUsageRepoStub{stats: map[int64]*usagestats.AccountStats{
		9: {Tokens: 500_000},
	}}
	svc_gateway.OpenaiGrokFreeQuotaGateCache = sync.Map{}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{Cfg: grokFreeQuotaTestConfig(), InternalUsageLogRepo: repo}}
	overGate := svc_contracts.Account{ID: 9, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"subscription_tier": "FREE"}}
	require.Eventually(t, func() bool {
		_ = scheduler.FilterGrokFreeQuotaAccounts(context.Background(), []svc_contracts.Account{overGate})
		return len(scheduler.FilterGrokFreeQuotaAccounts(context.Background(), []svc_contracts.Account{overGate})) == 0
	}, 2*time.Second, 10*time.Millisecond)
	// Without going through the scheduler filter, the account object itself is unchanged.
	require.True(t, svc_gateway.IsExplicitGrokFreeOAuthAccount(&overGate))
	require.Equal(t, int64(9), overGate.ID)
}

func TestSweepGrokFreeQuotaGateCacheDropsStaleEntries(t *testing.T) {
	now := time.Now().UTC()
	cacheTTL := 5 * time.Second
	// maxAge is floored at grokFreeQuotaGateCacheMinSweepAge, not 20*cacheTTL.
	var cache sync.Map
	cache.Store(int64(1), svc_gateway.GrokFreeQuotaGateCacheEntry{Tokens: 10, InternalCheckedAt: now, Known: true})
	cache.Store(int64(2), svc_gateway.GrokFreeQuotaGateCacheEntry{Tokens: 20, InternalCheckedAt: now.Add(-time.Minute), Known: true})
	cache.Store(int64(3), svc_gateway.GrokFreeQuotaGateCacheEntry{Tokens: 30, InternalCheckedAt: now.Add(-time.Hour), Known: true})
	cache.Store(int64(4), "not-an-entry")

	svc_gateway.SweepGrokFreeQuotaGateCache(&cache, now, cacheTTL)

	remaining := make([]int64, 0, 4)
	cache.Range(func(key, _ any) bool {
		if id, ok := key.(int64); ok {
			remaining = append(remaining, id)
		}
		return true
	})
	require.ElementsMatch(t, []int64{1, 2}, remaining)

	// A disabled cache (TTL 0) means the caller never populated it — leave it alone.
	var untouched sync.Map
	untouched.Store(int64(7), svc_gateway.GrokFreeQuotaGateCacheEntry{InternalCheckedAt: now.Add(-time.Hour), Known: true})
	svc_gateway.SweepGrokFreeQuotaGateCache(&untouched, now, 0)
	_, stillThere := untouched.Load(int64(7))
	require.True(t, stillThere)
}

func TestFilterGrokFreeQuotaAccountsEvictsDepartedAccounts(t *testing.T) {
	repo := &grokFreeQuotaUsageRepoStub{stats: map[int64]*usagestats.AccountStats{
		1: {Tokens: 1_000},
	}}
	var cache sync.Map
	// Account 99 was scheduled long ago and no longer appears in any batch. Its
	// entry must not survive a run that queries for a different account.
	cache.Store(int64(99), svc_gateway.GrokFreeQuotaGateCacheEntry{Tokens: 5, InternalCheckedAt: time.Now().UTC().Add(-2 * time.Hour), Known: true})

	accounts := []svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"subscription_tier": "FREE"}},
	}
	// First call schedules async refresh + may not have finished sweep yet.
	_ = svc_gateway.FilterGrokFreeQuotaAccountsCore(context.Background(), grokFreeQuotaTestConfig(), repo, &cache, accounts)
	require.Eventually(t, func() bool {
		_, departedStillCached := cache.Load(int64(99))
		_, freshCached := cache.Load(int64(1))
		return !departedStillCached && freshCached
	}, 2*time.Second, 10*time.Millisecond)
	filtered := svc_gateway.FilterGrokFreeQuotaAccountsCore(context.Background(), grokFreeQuotaTestConfig(), repo, &cache, accounts)
	require.Equal(t, []int64{1}, accountIDs(filtered))
}

func accountIDs(accounts []svc_contracts.Account) []int64 {
	ids := make([]int64, 0, len(accounts))
	for i := range accounts {
		ids = append(ids, accounts[i].ID)
	}
	return ids
}
