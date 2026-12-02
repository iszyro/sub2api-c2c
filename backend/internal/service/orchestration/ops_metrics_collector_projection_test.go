package orchestration_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

type opsMetricsProjectionRepo struct {
	svc_contracts.AccountRepository
	accounts        []svc_contracts.Account
	accountLoads    []svc_contracts.AccountWithConcurrency
	listCalls       int
	projectionCalls int
}

func (r *opsMetricsProjectionRepo) ListSchedulable(context.Context) ([]svc_contracts.Account, error) {
	r.listCalls++
	return r.accounts, nil
}

func (r *opsMetricsProjectionRepo) ListSchedulableAccountLoads(context.Context) ([]svc_contracts.AccountWithConcurrency, error) {
	r.projectionCalls++
	return r.accountLoads, nil
}

type opsMetricsFallbackRepo struct {
	svc_contracts.AccountRepository
	accounts  []svc_contracts.Account
	listCalls int
}

func (r *opsMetricsFallbackRepo) ListSchedulable(context.Context) ([]svc_contracts.Account, error) {
	r.listCalls++
	return r.accounts, nil
}

type opsMetricsLoadCache struct {
	svc_contracts.ConcurrencyCache
	loads map[int64]*svc_contracts.AccountLoadInfo
	got   []svc_contracts.AccountWithConcurrency
}

func (c *opsMetricsLoadCache) GetAccountsLoadBatch(_ context.Context, accounts []svc_contracts.AccountWithConcurrency) (map[int64]*svc_contracts.AccountLoadInfo, error) {
	c.got = accounts
	return c.loads, nil
}

func TestCollectConcurrencyQueueDepthUsesProjectionAndPreservesFallbackResult(t *testing.T) {
	loadFactor := 7
	accounts := []svc_contracts.Account{
		{ID: 11, Concurrency: 2, LoadFactor: &loadFactor},
		{ID: 12, Concurrency: 3},
		{ID: 13},
	}
	accountLoads := []svc_contracts.AccountWithConcurrency{
		{ID: 11, MaxConcurrency: 7},
		{ID: 12, MaxConcurrency: 3},
		{ID: 13, MaxConcurrency: 1},
	}
	loads := map[int64]*svc_contracts.AccountLoadInfo{
		11: {AccountID: 11, WaitingCount: 2},
		12: {AccountID: 12, WaitingCount: 3},
		13: {AccountID: 13, WaitingCount: 0},
	}

	projectionRepo := &opsMetricsProjectionRepo{accounts: accounts, accountLoads: accountLoads}
	projectionCache := &opsMetricsLoadCache{loads: loads}
	projectionConcurrency := svc_orchestration.NewConcurrencyService(projectionCache)
	projectionConcurrency.SetAccountLoadBatchCacheTTL(0)
	projectionCollector := svc_orchestration.NewOpsMetricsCollector(nil, nil, projectionRepo, projectionConcurrency, nil, nil, nil)

	fallbackRepo := &opsMetricsFallbackRepo{accounts: accounts}
	fallbackCache := &opsMetricsLoadCache{loads: loads}
	fallbackConcurrency := svc_orchestration.NewConcurrencyService(fallbackCache)
	fallbackConcurrency.SetAccountLoadBatchCacheTTL(0)
	fallbackCollector := svc_orchestration.NewOpsMetricsCollector(nil, nil, fallbackRepo, fallbackConcurrency, nil, nil, nil)

	projectionDepth := projectionCollector.CollectConcurrencyQueueDepth(context.Background())
	fallbackDepth := fallbackCollector.CollectConcurrencyQueueDepth(context.Background())

	require.NotNil(t, projectionDepth)
	require.NotNil(t, fallbackDepth)
	require.Equal(t, 5, *projectionDepth)
	require.Equal(t, *fallbackDepth, *projectionDepth)
	require.Equal(t, 1, projectionRepo.projectionCalls)
	require.Zero(t, projectionRepo.listCalls)
	require.Equal(t, 1, fallbackRepo.listCalls)
	require.Equal(t, accountLoads, projectionCache.got)
	require.Equal(t, fallbackCache.got, projectionCache.got)
}

func BenchmarkOpsMetricsCollectorCollectConcurrencyQueueDepth(b *testing.B) {
	const accountCount = 1000
	loadFactor := 8
	accounts := make([]svc_contracts.Account, accountCount)
	accountLoads := make([]svc_contracts.AccountWithConcurrency, accountCount)
	for i := range accountCount {
		id := int64(i + 1)
		accounts[i] = svc_contracts.Account{
			ID:          id,
			Concurrency: 4,
			LoadFactor:  &loadFactor,
		}
		accountLoads[i] = svc_contracts.AccountWithConcurrency{ID: id, MaxConcurrency: loadFactor}
	}

	repo := &opsMetricsProjectionRepo{accounts: accounts, accountLoads: accountLoads}
	cache := &opsMetricsLoadCache{loads: map[int64]*svc_contracts.AccountLoadInfo{}}
	concurrency := svc_orchestration.NewConcurrencyService(cache)
	concurrency.SetAccountLoadBatchCacheTTL(0)
	collector := svc_orchestration.NewOpsMetricsCollector(nil, nil, repo, concurrency, nil, nil, nil)

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if depth := collector.CollectConcurrencyQueueDepth(context.Background()); depth == nil || *depth != 0 {
			b.Fatalf("unexpected queue depth: %v", depth)
		}
	}
}
