package gateway_test

import (
	context "context"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	strconv "strconv"
	testing "testing"
	time "time"
)

type upstreamCostTrackingConcurrencyCache struct {
	svc_contracts.ConcurrencyCache
	loadMap       map[int64]*svc_contracts.AccountLoadInfo
	acquireLimits map[int64][]int
	releases      map[int64]int
	rejectAcquire bool
}

func (c *upstreamCostTrackingConcurrencyCache) AcquireAccountSlot(_ context.Context, accountID int64, maxConcurrency int, _ string) (bool, error) {
	if c.acquireLimits == nil {
		c.acquireLimits = make(map[int64][]int)
	}
	c.acquireLimits[accountID] = append(c.acquireLimits[accountID], maxConcurrency)
	return !c.rejectAcquire, nil
}

func (c *upstreamCostTrackingConcurrencyCache) ReleaseAccountSlot(_ context.Context, accountID int64, _ string) error {
	if c.releases == nil {
		c.releases = make(map[int64]int)
	}
	c.releases[accountID]++
	return nil
}

func (c *upstreamCostTrackingConcurrencyCache) GetAccountsLoadBatch(_ context.Context, accounts []svc_contracts.AccountWithConcurrency) (map[int64]*svc_contracts.AccountLoadInfo, error) {
	out := make(map[int64]*svc_contracts.AccountLoadInfo, len(accounts))
	for _, account := range accounts {
		if load := c.loadMap[account.ID]; load != nil {
			copied := *load
			out[account.ID] = &copied
		}
	}
	return out, nil
}

func (c *upstreamCostTrackingConcurrencyCache) limits(accountID int64) []int {
	return append([]int(nil), c.acquireLimits[accountID]...)
}

func (c *upstreamCostTrackingConcurrencyCache) releaseCount(accountID int64) int {
	return c.releases[accountID]
}

func (c *upstreamCostTrackingConcurrencyCache) totalAcquires() int {
	total := 0
	for _, limits := range c.acquireLimits {
		total += len(limits)
	}
	return total
}

type upstreamCostCountingAccountRepo struct {
	svc_contracts.AccountRepository
	accounts map[int64]*svc_contracts.Account
	getCalls int
}

func (r *upstreamCostCountingAccountRepo) GetByID(_ context.Context, accountID int64) (*svc_contracts.Account, error) {
	r.getCalls++
	account := r.accounts[accountID]
	if account == nil {
		return nil, errors.New("account not found")
	}
	cloned := *account
	return &cloned, nil
}

func (r *upstreamCostCountingAccountRepo) calls() int {
	return r.getCalls
}

func upstreamCostTestAccount(id int64, status string, rate float64, receivedAt time.Time, interval time.Duration) *svc_contracts.Account {
	return &svc_contracts.Account{
		ID:       id,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Extra: map[string]any{
			svc_contracts.UpstreamBillingProbeExtraKey: map[string]any{
				"status": status,
				"data": map[string]any{
					"billing_scope":             "token",
					"resolved_rate_multiplier":  rate,
					"peak_rate_enabled":         false,
					"effective_rate_multiplier": rate,
				},
				"received_at":     receivedAt.UTC().Format(time.RFC3339Nano),
				"fresh_until":     receivedAt.Add(2 * interval).UTC().Format(time.RFC3339Nano),
				"last_attempt_at": receivedAt.UTC().Format(time.RFC3339Nano),
				"next_probe_at":   receivedAt.Add(interval).UTC().Format(time.RFC3339Nano),
			},
		},
	}
}

func upstreamCostTestOAuthAccount(id int64) *svc_contracts.Account {
	return &svc_contracts.Account{ID: id, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
}

func TestAdvancedCostSchedulerUsesTopKOverflowWhenPreferredAccountIsKnownFull(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	defer svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	now := time.Now()
	cheap := upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.03, now.Add(-time.Minute), 30*time.Minute)
	expensive := upstreamCostTestAccount(2, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute)
	for _, account := range []*svc_contracts.Account{cheap, expensive} {
		account.Status = svc_contracts.StatusActive
		account.Schedulable = true
		account.Concurrency = 1
	}
	cache := &upstreamCostTrackingConcurrencyCache{loadMap: map[int64]*svc_contracts.AccountLoadInfo{
		cheap.ID:     {AccountID: cheap.ID, CurrentConcurrency: 1, LoadRate: 100},
		expensive.ID: {AccountID: expensive.ID},
	}}
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.LBTopK = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.UpstreamCost = 1
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{*cheap, *expensive}},
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(cache),
	}
	groupID := int64(1)

	selection, _, err := svc.SelectAccountWithScheduler(context.Background(), &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.Equal(t, expensive.ID, selection.Account.ID)
	require.Empty(t, cache.limits(cheap.ID))
	require.Equal(t, []int{1}, cache.limits(expensive.ID))
	selection.ReleaseFunc()
}

func TestAdvancedSchedulerCapsRejectedCostOverflowAcquires(t *testing.T) {
	selectionOrder := make([]svc_gateway.OpenAIAccountCandidateScore, 0, 15_000)
	for id := int64(1); id <= 15_000; id++ {
		account := &svc_contracts.Account{ID: id, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1}
		selectionOrder = append(selectionOrder, svc_gateway.OpenAIAccountCandidateScore{
			InternalAccount: account, LoadInfo: &svc_contracts.AccountLoadInfo{AccountID: id}, LoadKnown: false,
		})
	}
	cache := &upstreamCostTrackingConcurrencyCache{rejectAcquire: true}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(cache),
	}}

	selection, _, err := scheduler.TryAcquireOpenAISelectionOrder(
		context.Background(), svc_gateway.OpenAIAccountScheduleRequest{Platform: svc_contracts.PlatformOpenAI}, selectionOrder,
	)

	require.NoError(t, err)
	require.Nil(t, selection)
	require.Equal(t, svc_contracts.OpenAIAccountSelectionProbeLimit, cache.totalAcquires())
}

func TestOpenAICostOverflowExpandedOnlyWhenCostAddsCandidates(t *testing.T) {
	candidates := []svc_gateway.OpenAIAccountCandidateScore{
		{InternalAccount: &svc_contracts.Account{ID: 1, Extra: map[string]any{"openai_compact_supported": true}}},
		{InternalAccount: &svc_contracts.Account{ID: 2}},
	}
	plan := svc_gateway.OpenAIAccountLoadPlan{Candidates: candidates, InternalTopK: 1, IncludeOverflowFallback: true}
	require.True(t, svc_gateway.OpenAICostOverflowExpanded(svc_gateway.OpenAIAccountScheduleRequest{}, plan))
	require.False(t, svc_gateway.OpenAICostOverflowExpanded(svc_gateway.OpenAIAccountScheduleRequest{RequireCompact: true}, plan),
		"one candidate per compact tier does not expand either tier's top-k")
	plan.InternalTopK = len(candidates)
	require.False(t, svc_gateway.OpenAICostOverflowExpanded(svc_gateway.OpenAIAccountScheduleRequest{}, plan))
	plan.IncludeOverflowFallback = false
	plan.InternalTopK = 1
	require.False(t, svc_gateway.OpenAICostOverflowExpanded(svc_gateway.OpenAIAccountScheduleRequest{}, plan))
}

func TestAdvancedSchedulerKnownFullOverflowStillFindsAvailableAccount(t *testing.T) {
	selectionOrder := make([]svc_gateway.OpenAIAccountCandidateScore, 0, svc_contracts.OpenAIAccountSelectionProbeLimit+2)
	for id := int64(1); id <= svc_contracts.OpenAIAccountSelectionProbeLimit+1; id++ {
		account := &svc_contracts.Account{ID: id, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1}
		selectionOrder = append(selectionOrder, svc_gateway.OpenAIAccountCandidateScore{
			InternalAccount: account,
			LoadInfo:        &svc_contracts.AccountLoadInfo{AccountID: id, CurrentConcurrency: 1, LoadRate: 100},
			LoadKnown:       true,
		})
	}
	availableID := int64(svc_contracts.OpenAIAccountSelectionProbeLimit + 2)
	available := &svc_contracts.Account{ID: availableID, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1}
	selectionOrder = append(selectionOrder, svc_gateway.OpenAIAccountCandidateScore{
		InternalAccount: available, LoadInfo: &svc_contracts.AccountLoadInfo{AccountID: availableID}, LoadKnown: true,
	})
	cache := &upstreamCostTrackingConcurrencyCache{}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(cache),
	}}

	selection, _, err := scheduler.TryAcquireOpenAISelectionOrder(
		context.Background(), svc_gateway.OpenAIAccountScheduleRequest{Platform: svc_contracts.PlatformOpenAI}, selectionOrder,
	)

	require.NoError(t, err)
	require.NotNil(t, selection)
	require.Equal(t, availableID, selection.Account.ID)
	require.Equal(t, 1, cache.totalAcquires())
	selection.ReleaseFunc()
}

func TestAdvancedSchedulerSharesProbeBudgetWithFallbackDBRechecks(t *testing.T) {
	const size = 15_000
	latestAccounts := make(map[int64]*svc_contracts.Account, size)
	snapshotAccounts := make(map[int64]*svc_contracts.Account, size)
	selectionOrder := make([]svc_gateway.OpenAIAccountCandidateScore, 0, size)
	for id := int64(1); id <= size; id++ {
		stale := &svc_contracts.Account{ID: id, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1}
		latest := *stale
		latest.Status = svc_contracts.StatusDisabled
		snapshotAccounts[id] = stale
		latestAccounts[id] = &latest
		selectionOrder = append(selectionOrder, svc_gateway.OpenAIAccountCandidateScore{
			InternalAccount: stale, LoadInfo: &svc_contracts.AccountLoadInfo{AccountID: id}, LoadKnown: false,
		})
	}
	repo := &upstreamCostCountingAccountRepo{accounts: latestAccounts}
	cache := &upstreamCostTrackingConcurrencyCache{}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        repo,
		SchedulerSnapshot:          svc_orchestration.NewSchedulerSnapshotService(&openAISnapshotCacheStub{accountsByID: snapshotAccounts}, nil, nil, nil, nil),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(cache),
	}}
	budget := svc_gateway.NewOpenAISelectionProbeBudget()
	budget.EnableLimit()
	req := svc_gateway.OpenAIAccountScheduleRequest{Platform: svc_contracts.PlatformOpenAI}

	selection, _, err := scheduler.TryAcquireOpenAISelectionOrderWithBudget(context.Background(), req, selectionOrder, budget)
	require.NoError(t, err)
	require.Nil(t, selection)
	selection, _, _, _, err = scheduler.FinishLoadBalanceSelectionFallback(
		context.Background(), req, svc_gateway.OpenAIAccountLoadSelectionAttempt{SelectionOrder: selectionOrder}, budget, svc_gateway.OpenAISelectionFilterStats{},
	)

	require.Error(t, err)
	require.Nil(t, selection)
	require.Equal(t, svc_contracts.OpenAIAccountSelectionProbeLimit, cache.totalAcquires())
	require.Equal(t, svc_contracts.OpenAIAccountSelectionProbeLimit, repo.calls())
}

func TestAdvancedCostSchedulerKeepsCompactSupportedOverflowAheadOfUnknown(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	defer svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	now := time.Now()
	preferred := upstreamCostTestAccount(11, svc_contracts.UpstreamBillingProbeStatusOK, 0.01, now.Add(-time.Minute), 30*time.Minute)
	overflow := upstreamCostTestAccount(12, svc_contracts.UpstreamBillingProbeStatusOK, 0.1, now.Add(-time.Minute), 30*time.Minute)
	unknown := upstreamCostTestAccount(13, svc_contracts.UpstreamBillingProbeStatusOK, 0.001, now.Add(-time.Minute), 30*time.Minute)
	preferred.Extra["openai_compact_supported"] = true
	overflow.Extra["openai_compact_supported"] = true
	for _, account := range []*svc_contracts.Account{preferred, overflow, unknown} {
		account.Status = svc_contracts.StatusActive
		account.Schedulable = true
		account.Concurrency = 1
	}
	cache := &upstreamCostTrackingConcurrencyCache{loadMap: map[int64]*svc_contracts.AccountLoadInfo{
		preferred.ID: {AccountID: preferred.ID, CurrentConcurrency: 1, LoadRate: 100},
		overflow.ID:  {AccountID: overflow.ID},
		unknown.ID:   {AccountID: unknown.ID},
	}}
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.LBTopK = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.UpstreamCost = 1
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{*preferred, *overflow, *unknown}},
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(cache),
	}
	groupID := int64(1)

	selection, _, err := svc.SelectAccountWithScheduler(context.Background(), &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, true)
	require.NoError(t, err)
	require.Equal(t, overflow.ID, selection.Account.ID)
	require.Empty(t, cache.limits(preferred.ID))
	require.Equal(t, []int{1}, cache.limits(overflow.ID))
	require.Empty(t, cache.limits(unknown.ID))
	selection.ReleaseFunc()
}

func TestAdvancedSchedulerUnknownLoadFailsOpen(t *testing.T) {
	account := &svc_contracts.Account{ID: 21, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1}
	cache := &upstreamCostTrackingConcurrencyCache{}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{InternalConcurrencyService: svc_orchestration.NewConcurrencyService(cache)}}

	selection, _, err := scheduler.TryAcquireOpenAISelectionOrder(context.Background(), svc_gateway.OpenAIAccountScheduleRequest{Platform: svc_contracts.PlatformOpenAI}, []svc_gateway.OpenAIAccountCandidateScore{{
		InternalAccount: account, LoadInfo: &svc_contracts.AccountLoadInfo{AccountID: account.ID, CurrentConcurrency: 99}, LoadKnown: false,
	}})
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.Equal(t, []int{1}, cache.limits(account.ID))
	selection.ReleaseFunc()
}

func TestAdvancedSchedulerReleasesSlotWhenDBDisablesCandidate(t *testing.T) {
	stale := &svc_contracts.Account{ID: 31, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1}
	backup := &svc_contracts.Account{ID: 32, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1}
	disabled := *stale
	disabled.Status = svc_contracts.StatusDisabled
	repo := &upstreamCostCountingAccountRepo{accounts: map[int64]*svc_contracts.Account{stale.ID: &disabled, backup.ID: backup}}
	snapshot := &openAISnapshotCacheStub{accountsByID: map[int64]*svc_contracts.Account{stale.ID: stale, backup.ID: backup}}
	cache := &upstreamCostTrackingConcurrencyCache{}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        repo,
		SchedulerSnapshot:          svc_orchestration.NewSchedulerSnapshotService(snapshot, nil, nil, nil, nil),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(cache),
	}}

	selection, _, err := scheduler.TryAcquireOpenAISelectionOrder(context.Background(), svc_gateway.OpenAIAccountScheduleRequest{Platform: svc_contracts.PlatformOpenAI}, []svc_gateway.OpenAIAccountCandidateScore{
		{InternalAccount: stale, LoadInfo: &svc_contracts.AccountLoadInfo{AccountID: stale.ID}, LoadKnown: true},
		{InternalAccount: backup, LoadInfo: &svc_contracts.AccountLoadInfo{AccountID: backup.ID}, LoadKnown: true},
	})
	require.NoError(t, err)
	require.Equal(t, backup.ID, selection.Account.ID)
	require.Equal(t, 1, cache.releaseCount(stale.ID))
	selection.ReleaseFunc()
}

func TestAdvancedSchedulerReacquiresOnceWhenDBConcurrencyChanges(t *testing.T) {
	stale := &svc_contracts.Account{ID: 41, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 10}
	latest := *stale
	latest.Concurrency = 1
	repo := &upstreamCostCountingAccountRepo{accounts: map[int64]*svc_contracts.Account{stale.ID: &latest}}
	snapshot := &openAISnapshotCacheStub{accountsByID: map[int64]*svc_contracts.Account{stale.ID: stale}}
	cache := &upstreamCostTrackingConcurrencyCache{}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        repo,
		SchedulerSnapshot:          svc_orchestration.NewSchedulerSnapshotService(snapshot, nil, nil, nil, nil),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(cache),
	}}

	selection, _, err := scheduler.TryAcquireOpenAISelectionOrder(context.Background(), svc_gateway.OpenAIAccountScheduleRequest{Platform: svc_contracts.PlatformOpenAI}, []svc_gateway.OpenAIAccountCandidateScore{{
		InternalAccount: stale, LoadInfo: &svc_contracts.AccountLoadInfo{AccountID: stale.ID}, LoadKnown: true,
	}})
	require.NoError(t, err)
	require.Equal(t, 1, selection.Account.Concurrency)
	require.Equal(t, []int{10, 1}, cache.limits(stale.ID))
	require.Equal(t, 1, cache.releaseCount(stale.ID))
	selection.ReleaseFunc()
}

func TestAdvancedSchedulerKnownFullPoolsDoNotRecheckDB(t *testing.T) {
	for _, size := range []int{100, 15_000} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			accounts := make(map[int64]*svc_contracts.Account, size)
			selectionOrder := make([]svc_gateway.OpenAIAccountCandidateScore, 0, size)
			for i := 1; i <= size; i++ {
				account := &svc_contracts.Account{ID: int64(i), Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1}
				accounts[account.ID] = account
				selectionOrder = append(selectionOrder, svc_gateway.OpenAIAccountCandidateScore{
					InternalAccount: account,
					LoadInfo:        &svc_contracts.AccountLoadInfo{AccountID: account.ID, CurrentConcurrency: 1, LoadRate: 100},
					LoadKnown:       true,
				})
			}
			repo := &upstreamCostCountingAccountRepo{accounts: accounts}
			cache := &upstreamCostTrackingConcurrencyCache{}
			scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{
				InternalAccountRepo:        repo,
				SchedulerSnapshot:          svc_orchestration.NewSchedulerSnapshotService(&openAISnapshotCacheStub{accountsByID: accounts}, nil, nil, nil, nil),
				InternalConcurrencyService: svc_orchestration.NewConcurrencyService(cache),
			}}

			selection, _, err := scheduler.TryAcquireOpenAISelectionOrder(context.Background(), svc_gateway.OpenAIAccountScheduleRequest{Platform: svc_contracts.PlatformOpenAI}, selectionOrder)
			require.NoError(t, err)
			require.Nil(t, selection)
			require.Zero(t, repo.calls())
			require.Zero(t, cache.totalAcquires())
		})
	}
}

func TestOpenAIFreshUpstreamBillingRateRecomputesPeakAtSelectionTime(t *testing.T) {
	receivedAt := time.Date(2026, 7, 13, 17, 30, 0, 0, time.UTC)
	account := upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.4, receivedAt, time.Hour)
	snapshot, ok := account.Extra[svc_contracts.UpstreamBillingProbeExtraKey].(map[string]any)
	require.True(t, ok)
	snapshot["data"] = map[string]any{
		"billing_scope":             "token",
		"resolved_rate_multiplier":  0.4,
		"peak_rate_enabled":         true,
		"peak_start":                "09:00",
		"peak_end":                  "18:00",
		"peak_rate_multiplier":      2.0,
		"applied_peak_multiplier":   2.0,
		"effective_rate_multiplier": 0.8,
		"timezone":                  "UTC",
	}

	account.RateMultiplier = floatPtr(0.1)
	duringPeak, ok := svc_gateway.OpenAISchedulingRate(account, time.Date(2026, 7, 13, 17, 59, 0, 0, time.UTC), nil)
	require.True(t, ok)
	require.Equal(t, 0.8, duringPeak)

	afterPeak, ok := svc_gateway.OpenAISchedulingRate(account, time.Date(2026, 7, 13, 18, 1, 0, 0, time.UTC), nil)
	require.True(t, ok)
	require.Equal(t, 0.4, afterPeak)
}

func TestOpenAIUpstreamCostFactorsEqualProbeAndFallbackRatesAreNeutral(t *testing.T) {
	now := time.Date(2026, 7, 13, 12, 0, 0, 0, time.UTC)
	accounts := make([]*svc_contracts.Account, 0, 10)
	accounts = append(accounts, upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 1, now.Add(-time.Minute), 30*time.Minute))
	for id := int64(2); id <= 10; id++ {
		accounts = append(accounts, &svc_contracts.Account{
			ID:       id,
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeAPIKey,
			Extra: map[string]any{
				svc_contracts.UpstreamBillingProbeExtraKey: map[string]any{
					"status":          svc_contracts.UpstreamBillingProbeStatusFailed,
					"last_attempt_at": now.UTC().Format(time.RFC3339Nano),
					"next_probe_at":   now.Add(time.Hour).UTC().Format(time.RFC3339Nano),
				},
			},
		})
	}

	factors := svc_gateway.OpenAIUpstreamCostFactors(accounts, now, floatPtr(svc_contracts.DefaultOpenAIOAuthSchedulingRateMultiplier))
	for id := int64(1); id <= 10; id++ {
		require.Equal(t, svc_contracts.OpenAIUpstreamCostNeutralFactor, factors[id])
	}
}

func TestOpenAIUpstreamCostFactorsIncludeAccountFallbacksInCoverage(t *testing.T) {
	now := time.Date(2026, 7, 13, 12, 0, 0, 0, time.UTC)
	accounts := []*svc_contracts.Account{
		upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.03, now.Add(-time.Minute), 30*time.Minute),
		upstreamCostTestAccount(2, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute),
	}
	for id := int64(3); id <= 10; id++ {
		accounts = append(accounts, &svc_contracts.Account{ID: id, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey})
	}

	factors := svc_gateway.OpenAIUpstreamCostFactors(accounts, now, floatPtr(svc_contracts.DefaultOpenAIOAuthSchedulingRateMultiplier))
	// Eight unprobed accounts default to 1x, so the median is 1 and coverage is complete.
	require.InDelta(t, 1/(1+0.03), factors[1], 1e-12)
	require.InDelta(t, 1/(1+0.8), factors[2], 1e-12)
	require.Equal(t, svc_contracts.OpenAIUpstreamCostNeutralFactor, factors[3])
}

func TestOpenAIUpstreamCostFactorsUseMedianAgainstOutlier(t *testing.T) {
	now := time.Date(2026, 7, 13, 12, 0, 0, 0, time.UTC)
	accounts := []*svc_contracts.Account{
		upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.1, now.Add(-time.Minute), 30*time.Minute),
		upstreamCostTestAccount(2, svc_contracts.UpstreamBillingProbeStatusOK, 0.2, now.Add(-time.Minute), 30*time.Minute),
		upstreamCostTestAccount(3, svc_contracts.UpstreamBillingProbeStatusOK, 100, now.Add(-time.Minute), 30*time.Minute),
	}

	factors := svc_gateway.OpenAIUpstreamCostFactors(accounts, now, floatPtr(svc_contracts.DefaultOpenAIOAuthSchedulingRateMultiplier))
	require.InDelta(t, 2.0/3.0, factors[1], 1e-12)
	require.InDelta(t, 0.5, factors[2], 1e-12)
	require.InDelta(t, 1/(1+100/0.2), factors[3], 1e-12)
}

func TestOpenAILegacyUpstreamRateOrderRequiresComparableRates(t *testing.T) {
	now := time.Now()
	oneKnown := svc_gateway.NewOpenAILegacyUpstreamRateOrder([]*svc_contracts.Account{
		upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.03, now.Add(-time.Minute), 30*time.Minute),
		{ID: 2, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
	}, now, floatPtr(svc_contracts.DefaultOpenAIOAuthSchedulingRateMultiplier))
	require.True(t, oneKnown.InternalEnabled)
	require.Equal(t, 1.0, oneKnown.Rates[2])

	allEqual := svc_gateway.NewOpenAILegacyUpstreamRateOrder([]*svc_contracts.Account{
		upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.3, now.Add(-time.Minute), 30*time.Minute),
		upstreamCostTestAccount(2, svc_contracts.UpstreamBillingProbeStatusOK, 0.3, now.Add(-time.Minute), 30*time.Minute),
	}, now, floatPtr(svc_contracts.DefaultOpenAIOAuthSchedulingRateMultiplier))
	require.False(t, allEqual.InternalEnabled)

	distinct := svc_gateway.NewOpenAILegacyUpstreamRateOrder([]*svc_contracts.Account{
		upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.03, now.Add(-time.Minute), 30*time.Minute),
		upstreamCostTestAccount(2, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute),
		{ID: 3, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
	}, now, floatPtr(svc_contracts.DefaultOpenAIOAuthSchedulingRateMultiplier))
	require.True(t, distinct.InternalEnabled)
	require.Negative(t, distinct.Compare(&svc_contracts.Account{ID: 1}, &svc_contracts.Account{ID: 2}))
	require.Negative(t, distinct.Compare(&svc_contracts.Account{ID: 2}, &svc_contracts.Account{ID: 3}))
}

// 探测资格已放宽到全部 API-key 平台，但调度侧的信任面没有跟着扩大：
// 只有 OpenAI 平台账号的上游自报倍率参与 legacy 低倍率优先排序，
// 否则中转方自报低价即可吸走流量，而实际结算走本地倍率。
// 本用例钉死 newOpenAILegacyUpstreamRateOrder 与 openAIUpstreamCostFactors
// 使用同一道平台门控。
func TestOpenAILegacyUpstreamRateOrderIgnoresNonOpenAIPlatforms(t *testing.T) {
	now := time.Now()
	nonOpenAI := func(id int64, platform string, rate float64) *svc_contracts.Account {
		account := upstreamCostTestAccount(id, svc_contracts.UpstreamBillingProbeStatusOK, rate, now.Add(-time.Minute), 30*time.Minute)
		account.Platform = platform
		return account
	}
	grokCheap := nonOpenAI(1, svc_contracts.PlatformGrok, 0.01)
	anthropicExpensive := nonOpenAI(2, svc_contracts.PlatformAnthropic, 0.9)

	order := svc_gateway.NewOpenAILegacyUpstreamRateOrder([]*svc_contracts.Account{grokCheap, anthropicExpensive, nil}, now, floatPtr(svc_contracts.DefaultOpenAIOAuthSchedulingRateMultiplier))
	require.False(t, order.InternalEnabled)
	require.Empty(t, order.Rates)
	require.Zero(t, order.Compare(grokCheap, anthropicExpensive))

	factors := svc_gateway.OpenAIUpstreamCostFactors([]*svc_contracts.Account{grokCheap, anthropicExpensive}, now, floatPtr(svc_contracts.DefaultOpenAIOAuthSchedulingRateMultiplier))
	require.Equal(t, svc_contracts.OpenAIUpstreamCostNeutralFactor, factors[grokCheap.ID])
	require.Equal(t, svc_contracts.OpenAIUpstreamCostNeutralFactor, factors[anthropicExpensive.ID])

	// 混合候选集里，非 OpenAI 账号既不进 rates 也不影响 OpenAI 账号之间的排序。
	openAICheap := upstreamCostTestAccount(3, svc_contracts.UpstreamBillingProbeStatusOK, 0.02, now.Add(-time.Minute), 30*time.Minute)
	openAIExpensive := upstreamCostTestAccount(4, svc_contracts.UpstreamBillingProbeStatusOK, 0.12, now.Add(-time.Minute), 30*time.Minute)
	mixed := svc_gateway.NewOpenAILegacyUpstreamRateOrder(
		[]*svc_contracts.Account{grokCheap, openAICheap, anthropicExpensive, openAIExpensive},
		now, floatPtr(svc_contracts.DefaultOpenAIOAuthSchedulingRateMultiplier),
	)
	require.True(t, mixed.InternalEnabled)
	require.Len(t, mixed.Rates, 2)
	require.NotContains(t, mixed.Rates, grokCheap.ID)
	require.NotContains(t, mixed.Rates, anthropicExpensive.ID)
	require.Negative(t, mixed.Compare(openAICheap, openAIExpensive))
	// 自报 0.01 的 grok 账号没有已知倍率，排在有倍率的 OpenAI 账号之后。
	require.Positive(t, mixed.Compare(grokCheap, openAIExpensive))
}

func TestOpenAISchedulingRatePlacesOAuthAtConfiguredReference(t *testing.T) {
	now := time.Now()
	cheap := upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.02, now.Add(-time.Minute), 30*time.Minute)
	oauth := upstreamCostTestOAuthAccount(2)
	expensive := upstreamCostTestAccount(3, svc_contracts.UpstreamBillingProbeStatusOK, 0.12, now.Add(-time.Minute), 30*time.Minute)

	order := svc_gateway.NewOpenAILegacyUpstreamRateOrder([]*svc_contracts.Account{cheap, oauth, expensive}, now, floatPtr(0.05))
	require.True(t, order.InternalEnabled)
	require.Negative(t, order.Compare(cheap, oauth))
	require.Negative(t, order.Compare(oauth, expensive))

	factors := svc_gateway.OpenAIUpstreamCostFactors([]*svc_contracts.Account{cheap, oauth, expensive}, now, floatPtr(0.05))
	require.Greater(t, factors[cheap.ID], factors[oauth.ID])
	require.Greater(t, factors[oauth.ID], factors[expensive.ID])
}

func TestOpenAIGatewayServiceLegacyLowRatePriorityUsesConfiguredOAuthReference(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	defer svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	now := time.Now()
	cheap := upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.02, now.Add(-time.Minute), 30*time.Minute)
	oauth := upstreamCostTestOAuthAccount(2)
	expensive := upstreamCostTestAccount(3, svc_contracts.UpstreamBillingProbeStatusOK, 0.12, now.Add(-time.Minute), 30*time.Minute)
	for _, account := range []*svc_contracts.Account{cheap, oauth, expensive} {
		account.Status = svc_contracts.StatusActive
		account.Schedulable = true
		account.Concurrency = 1
	}
	cheap.Priority, oauth.Priority, expensive.Priority = 20, 10, 0

	settings := &openAIAdvancedSchedulerSettingRepoStub{values: map[string]string{
		svc_contracts.OpenAIAdvancedSchedulerSettingKey:              "false",
		svc_contracts.SettingKeyOpenAILowUpstreamRatePriorityEnabled: "true",
		svc_contracts.SettingKeyOpenAIOAuthSchedulingRateMultiplier:  "0.05",
	}}
	cfg := &config.Config{}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:      schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{*cheap, *oauth, *expensive}},
		Cache:                    &schedulerTestGatewayCache{},
		Cfg:                      cfg,
		InternalRateLimitService: &svc_gateway.RateLimitService{InternalSettingService: svc_settings.NewSettingService(settings, cfg)},
	}
	groupID := int64(1)

	first, _, err := svc.SelectAccountWithScheduler(context.Background(), &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.Equal(t, cheap.ID, first.Account.ID)

	second, _, err := svc.SelectAccountWithScheduler(context.Background(), &groupID, "", "", "gpt-test", map[int64]struct{}{cheap.ID: {}}, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.Equal(t, oauth.ID, second.Account.ID)
}

func TestOpenAIModelsSelectionIgnoresTokenCostSignal(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	defer svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	now := time.Now()
	cheap := upstreamCostTestAccount(51, svc_contracts.UpstreamBillingProbeStatusOK, 0.02, now.Add(-time.Minute), 30*time.Minute)
	expensive := upstreamCostTestAccount(52, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute)
	for _, account := range []*svc_contracts.Account{cheap, expensive} {
		account.Status = svc_contracts.StatusActive
		account.Schedulable = true
		account.Concurrency = 1
	}
	cheap.Priority = 10
	expensive.Priority = 0
	settings := &openAIAdvancedSchedulerSettingRepoStub{values: map[string]string{
		svc_contracts.SettingKeyOpenAILowUpstreamRatePriorityEnabled: "true",
	}}
	cfg := &config.Config{}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:      schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{*cheap, *expensive}},
		Cfg:                      cfg,
		InternalRateLimitService: &svc_gateway.RateLimitService{InternalSettingService: svc_settings.NewSettingService(settings, cfg)},
	}

	account, err := svc.SelectAccountForModelWithExclusions(context.Background(), nil, "", "", nil)
	require.NoError(t, err)
	require.Equal(t, expensive.ID, account.ID)
}

func TestOpenAIGatewayServiceLegacyLowRatePriorityIsIndependentFromAdvancedScheduler(t *testing.T) {
	now := time.Now()
	cheap := upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.03, now.Add(-time.Minute), 30*time.Minute)
	cheap.Status, cheap.Schedulable, cheap.Concurrency, cheap.Priority = svc_contracts.StatusActive, true, 1, 10
	expensive := upstreamCostTestAccount(2, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute)
	expensive.Status, expensive.Schedulable, expensive.Concurrency, expensive.Priority = svc_contracts.StatusActive, true, 1, 0
	accounts := []svc_contracts.Account{*cheap, *expensive}
	groupID := int64(1)

	tests := []struct {
		name      string
		enabled   bool
		loadBatch bool
		loadErr   error
		wantID    int64
	}{
		{name: "switch off keeps priority first", loadBatch: true, wantID: 2},
		{name: "load batch", enabled: true, loadBatch: true, wantID: 1},
		{name: "load batch disabled", enabled: true, wantID: 1},
		{name: "load lookup failure", enabled: true, loadBatch: true, loadErr: errors.New("load unavailable"), wantID: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
			settings := &openAIAdvancedSchedulerSettingRepoStub{values: map[string]string{
				svc_contracts.OpenAIAdvancedSchedulerSettingKey:              "false",
				svc_contracts.SettingKeyOpenAILowUpstreamRatePriorityEnabled: strconv.FormatBool(tt.enabled),
			}}
			cfg := &config.Config{}
			cfg.Gateway.Scheduling.LoadBatchEnabled = tt.loadBatch
			svc := &svc_gateway.OpenAIGatewayService{
				InternalAccountRepo:      schedulerTestOpenAIAccountRepo{accounts: accounts},
				Cache:                    &schedulerTestGatewayCache{},
				Cfg:                      cfg,
				InternalRateLimitService: &svc_gateway.RateLimitService{InternalSettingService: svc_settings.NewSettingService(settings, cfg)},
				InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{
					loadBatchErr: tt.loadErr,
					loadMap: map[int64]*svc_contracts.AccountLoadInfo{
						1: {AccountID: 1, LoadRate: 90},
						2: {AccountID: 2, LoadRate: 10},
					},
				}),
			}

			selection, _, err := svc.SelectAccountWithScheduler(context.Background(), &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
			require.NoError(t, err)
			require.Equal(t, tt.wantID, selection.Account.ID)
			if selection.ReleaseFunc != nil {
				selection.ReleaseFunc()
			}
		})
	}
}

func TestOpenAIGatewayServiceAdvancedSchedulerIgnoresLegacyLowRateSwitch(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	defer svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	now := time.Now()
	cheap := upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.03, now.Add(-time.Minute), 30*time.Minute)
	cheap.Status, cheap.Schedulable, cheap.Concurrency, cheap.Priority = svc_contracts.StatusActive, true, 1, 10
	expensive := upstreamCostTestAccount(2, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute)
	expensive.Status, expensive.Schedulable, expensive.Concurrency, expensive.Priority = svc_contracts.StatusActive, true, 1, 0
	settings := &openAIAdvancedSchedulerSettingRepoStub{values: map[string]string{
		svc_contracts.OpenAIAdvancedSchedulerSettingKey:              "true",
		svc_contracts.SettingKeyOpenAILowUpstreamRatePriorityEnabled: "true",
	}}
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.LBTopK = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Priority = 1
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{*cheap, *expensive}},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalRateLimitService:   &svc_gateway.RateLimitService{InternalSettingService: svc_settings.NewSettingService(settings, cfg)},
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}
	groupID := int64(1)

	selection, _, err := svc.SelectAccountWithScheduler(context.Background(), &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.Equal(t, int64(2), selection.Account.ID)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayServiceLegacyLowRatePrioritySkipsCooledDownAccount(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	defer svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	now := time.Now()
	cheap := upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.03, now.Add(-time.Minute), 30*time.Minute)
	cheap.Status, cheap.Schedulable, cheap.Concurrency, cheap.Priority = svc_contracts.StatusActive, true, 1, 10
	cooldownUntil := now.Add(time.Minute)
	cheap.TempUnschedulableUntil = &cooldownUntil
	expensive := upstreamCostTestAccount(2, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute)
	expensive.Status, expensive.Schedulable, expensive.Concurrency, expensive.Priority = svc_contracts.StatusActive, true, 1, 0
	settings := &openAIAdvancedSchedulerSettingRepoStub{values: map[string]string{
		svc_contracts.OpenAIAdvancedSchedulerSettingKey:              "false",
		svc_contracts.SettingKeyOpenAILowUpstreamRatePriorityEnabled: "true",
	}}
	cfg := &config.Config{}
	cfg.Gateway.Scheduling.LoadBatchEnabled = true
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:      schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{*cheap, *expensive}},
		Cache:                    &schedulerTestGatewayCache{},
		Cfg:                      cfg,
		InternalRateLimitService: &svc_gateway.RateLimitService{InternalSettingService: svc_settings.NewSettingService(settings, cfg)},
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{loadMap: map[int64]*svc_contracts.AccountLoadInfo{
			1: {AccountID: 1},
			2: {AccountID: 2},
		}}),
	}
	groupID := int64(1)

	selection, _, err := svc.SelectAccountWithScheduler(context.Background(), &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.Equal(t, int64(2), selection.Account.ID)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIFreshUpstreamBillingRateUsesFreshCachedSuccessOnly(t *testing.T) {
	now := time.Date(2026, 7, 13, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		account *svc_contracts.Account
		wantOK  bool
	}{
		{name: "fresh", account: upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.3, now.Add(-time.Minute), 30*time.Minute), wantOK: true},
		{name: "zero rate", account: upstreamCostTestAccount(2, svc_contracts.UpstreamBillingProbeStatusOK, 0, now.Add(-time.Minute), 30*time.Minute), wantOK: true},
		{name: "transient failure with fresh cache", account: upstreamCostTestAccount(3, svc_contracts.UpstreamBillingProbeStatusFailed, 0.3, now.Add(-time.Minute), 30*time.Minute), wantOK: true},
		{name: "stale", account: upstreamCostTestAccount(4, svc_contracts.UpstreamBillingProbeStatusOK, 0.3, now.Add(-61*time.Minute), 30*time.Minute)},
		{name: "future", account: upstreamCostTestAccount(5, svc_contracts.UpstreamBillingProbeStatusOK, 0.3, now.Add(time.Minute), 30*time.Minute)},
		{name: "unsupported", account: upstreamCostTestAccount(6, svc_contracts.UpstreamBillingProbeStatusUnsupported, 0.3, now.Add(-time.Minute), 30*time.Minute)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := svc_gateway.OpenAIFreshUpstreamBillingRate(tt.account, now)
			require.Equal(t, tt.wantOK, ok)
		})
	}
}

func TestBuildOpenAISelectionOrderIncludesOverflowOnlyForCostScheduling(t *testing.T) {
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{}
	candidates := []svc_gateway.OpenAIAccountCandidateScore{
		{InternalAccount: &svc_contracts.Account{ID: 1}, LoadInfo: &svc_contracts.AccountLoadInfo{}, InternalScore: 3},
		{InternalAccount: &svc_contracts.Account{ID: 2}, LoadInfo: &svc_contracts.AccountLoadInfo{}, InternalScore: 2},
		{InternalAccount: &svc_contracts.Account{ID: 3}, LoadInfo: &svc_contracts.AccountLoadInfo{}, InternalScore: 1},
	}

	legacy := scheduler.BuildOpenAISelectionOrder(svc_gateway.OpenAIAccountScheduleRequest{}, svc_gateway.OpenAIAccountLoadPlan{
		Candidates:   candidates,
		InternalTopK: 1,
	})
	require.Len(t, legacy, 1)

	costAware := scheduler.BuildOpenAISelectionOrder(svc_gateway.OpenAIAccountScheduleRequest{}, svc_gateway.OpenAIAccountLoadPlan{
		Candidates:              candidates,
		InternalTopK:            1,
		IncludeOverflowFallback: true,
	})
	require.Equal(t, []int64{1, 2, 3}, []int64{
		costAware[0].InternalAccount.ID,
		costAware[1].InternalAccount.ID,
		costAware[2].InternalAccount.ID,
	})
}

func TestBuildOpenAIAccountLoadPlanUsesCostOnlyForTokenScope(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	defer svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	now := time.Now()
	accounts := []*svc_contracts.Account{
		upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.03, now.Add(-time.Minute), 30*time.Minute),
		upstreamCostTestOAuthAccount(2),
		upstreamCostTestAccount(3, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute),
	}
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.LBTopK = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.UpstreamCost = 1.5
	settings := &openAIAdvancedSchedulerSettingRepoStub{values: map[string]string{
		svc_contracts.SettingKeyOpenAIOAuthSchedulingRateMultiplier: "0.05",
	}}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{
		Cfg:                      cfg,
		InternalRateLimitService: &svc_gateway.RateLimitService{InternalSettingService: svc_settings.NewSettingService(settings, cfg)},
	}}
	loadMap := map[int64]*svc_contracts.AccountLoadInfo{
		1: {AccountID: 1},
		2: {AccountID: 2},
		3: {AccountID: 3},
	}

	tokenPlan := scheduler.BuildOpenAIAccountLoadPlan(context.Background(), svc_gateway.OpenAIAccountScheduleRequest{UseUpstreamTokenCost: true}, accounts, loadMap)
	require.Greater(t, tokenPlan.Candidates[0].InternalScore, tokenPlan.Candidates[1].InternalScore)
	require.Greater(t, tokenPlan.Candidates[1].InternalScore, tokenPlan.Candidates[2].InternalScore)
	require.True(t, tokenPlan.IncludeOverflowFallback)

	otherPlan := scheduler.BuildOpenAIAccountLoadPlan(context.Background(), svc_gateway.OpenAIAccountScheduleRequest{}, accounts, loadMap)
	require.Equal(t, otherPlan.Candidates[0].InternalScore, otherPlan.Candidates[1].InternalScore)
	require.Equal(t, otherPlan.Candidates[1].InternalScore, otherPlan.Candidates[2].InternalScore)
	require.False(t, otherPlan.IncludeOverflowFallback)
}

func TestBuildOpenAIAccountSchedulerScoreSnapshotUpstreamCostIsExactNoOpWithoutSignal(t *testing.T) {
	accounts := []*svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
		{ID: 2, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
	}
	loadMap := map[int64]*svc_contracts.AccountLoadInfo{
		1: {AccountID: 1, LoadRate: 20},
		2: {AccountID: 2, LoadRate: 80},
	}
	weights := svc_gateway.GatewayOpenAIWSSchedulerScoreWeightsView{Priority: 1, Load: 1, Queue: 0.7, ErrorRate: 0.8, TTFT: 0.5}
	baseline := svc_gateway.InternalBuildOpenAIAccountSchedulerScoreSnapshot(accounts, loadMap, weights, false, floatPtr(svc_contracts.DefaultOpenAIOAuthSchedulingRateMultiplier))
	weights.UpstreamCost = 1.5
	withCost := svc_gateway.InternalBuildOpenAIAccountSchedulerScoreSnapshot(accounts, loadMap, weights, false, floatPtr(svc_contracts.DefaultOpenAIOAuthSchedulingRateMultiplier))

	require.Equal(t, baseline, withCost)
}

func TestBuildOpenAIAccountSchedulerScoreSnapshotUsesUpstreamCostSignal(t *testing.T) {
	now := time.Now()
	accounts := []*svc_contracts.Account{
		upstreamCostTestAccount(1, svc_contracts.UpstreamBillingProbeStatusOK, 0.03, now.Add(-time.Minute), 30*time.Minute),
		upstreamCostTestAccount(2, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute),
	}
	weights := svc_gateway.GatewayOpenAIWSSchedulerScoreWeightsView{UpstreamCost: 1.5}
	scores := svc_gateway.InternalBuildOpenAIAccountSchedulerScoreSnapshot(accounts, nil, weights, false, floatPtr(svc_contracts.DefaultOpenAIOAuthSchedulingRateMultiplier))

	require.Greater(t, scores[1].BaseScore, scores[2].BaseScore)
}
