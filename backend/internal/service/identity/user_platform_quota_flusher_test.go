package identity_test

import (
	context "context"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	testing "testing"
	time "time"
)

type mockQuotaDirtyCache struct {
	// popSequence: 第 0 次 Pop 返回 popSequence[0]，之后返回 nil（空集）
	popSequence [][]svc_contracts.UserPlatformQuotaKey
	popCallIdx  int

	// getEntries: BatchGetUserPlatformQuotaCache 返回的 entries（与 keys 对齐）
	getEntries []*svc_contracts.UserPlatformQuotaCacheEntry
	getErr     error

	// readdCalled: 记录 Readd 收到的 keys（累积所有次调用）
	readdCalled [][]svc_contracts.UserPlatformQuotaKey
	readdErr    error
}

func (m *mockQuotaDirtyCache) PopDirtyUserPlatformQuotaKeys(_ context.Context, _ int) ([]svc_contracts.UserPlatformQuotaKey, error) {
	if m.popCallIdx < len(m.popSequence) {
		keys := m.popSequence[m.popCallIdx]
		m.popCallIdx++
		return keys, nil
	}
	// 超出序列 → 空集（模拟脏集已清空）
	return nil, nil
}

func (m *mockQuotaDirtyCache) ReaddDirtyUserPlatformQuotaKeys(_ context.Context, keys []svc_contracts.UserPlatformQuotaKey) error {
	m.readdCalled = append(m.readdCalled, keys)
	return m.readdErr
}

func (m *mockQuotaDirtyCache) BatchGetUserPlatformQuotaCache(_ context.Context, _ []svc_contracts.UserPlatformQuotaKey) ([]*svc_contracts.UserPlatformQuotaCacheEntry, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.getEntries, nil
}

type mockQuotaSnapshotWriter struct {
	receivedSnaps []svc_contracts.UserPlatformQuotaSnapshot
	returnErr     error
}

func (m *mockQuotaSnapshotWriter) BatchSnapshotUsage(_ context.Context, snaps []svc_contracts.UserPlatformQuotaSnapshot, _ time.Time) error {
	m.receivedSnaps = append(m.receivedSnaps, snaps...)
	return m.returnErr
}

func flusherPtrTime(t time.Time) *time.Time { return &t }

func makeEntry(daily, weekly, monthly float64) *svc_contracts.UserPlatformQuotaCacheEntry {
	now := time.Now().UTC()
	return &svc_contracts.UserPlatformQuotaCacheEntry{
		DailyUsageUSD:      daily,
		WeeklyUsageUSD:     weekly,
		MonthlyUsageUSD:    monthly,
		DailyWindowStart:   flusherPtrTime(now),
		WeeklyWindowStart:  flusherPtrTime(now),
		MonthlyWindowStart: flusherPtrTime(now),
	}
}

func newTestFlusher(cache svc_contracts.QuotaDirtyCache, writer svc_contracts.QuotaSnapshotWriter) *svc_contracts.UserPlatformQuotaUsageFlusher {
	return &svc_contracts.UserPlatformQuotaUsageFlusher{
		Cache:        cache,
		QuotaRepo:    writer,
		TimingWheel:  nil, // 单测不启动 TimingWheel
		Interval:     5 * time.Second,
		BatchSize:    100,
		FlushTimeout: 5 * time.Second,
		Metrics:      &svc_contracts.FlusherMetrics{},
	}
}

func TestFlusher_PopSnapshotUpsert(t *testing.T) {
	keys := []svc_contracts.UserPlatformQuotaKey{
		{UserID: 1, Platform: "anthropic"},
		{UserID: 2, Platform: "openai"},
	}
	cache := &mockQuotaDirtyCache{
		popSequence: [][]svc_contracts.UserPlatformQuotaKey{keys}, // 第 1 次返回 keys，之后空
		getEntries: []*svc_contracts.UserPlatformQuotaCacheEntry{
			makeEntry(1.0, 2.0, 3.0),
			makeEntry(4.0, 5.0, 6.0),
		},
	}
	writer := &mockQuotaSnapshotWriter{}
	f := newTestFlusher(cache, writer)

	f.InternalFlush()

	if len(writer.receivedSnaps) != 2 {
		t.Fatalf("expected 2 snaps, got %d", len(writer.receivedSnaps))
	}
	if f.Metrics.FlushBatchSizeTotal.Load() != 2 {
		t.Errorf("FlushBatchSizeTotal = %d, want 2", f.Metrics.FlushBatchSizeTotal.Load())
	}
	if f.Metrics.FlushSuccessTotal.Load() != 1 {
		t.Errorf("FlushSuccessTotal = %d, want 1", f.Metrics.FlushSuccessTotal.Load())
	}
	if f.Metrics.FlushErrorTotal.Load() != 0 {
		t.Errorf("FlushErrorTotal = %d, want 0", f.Metrics.FlushErrorTotal.Load())
	}
}

func TestFlusher_MissKeySkipped(t *testing.T) {
	keys := []svc_contracts.UserPlatformQuotaKey{
		{UserID: 1, Platform: "anthropic"},
		{UserID: 2, Platform: "openai"},
	}
	cache := &mockQuotaDirtyCache{
		popSequence: [][]svc_contracts.UserPlatformQuotaKey{keys},
		getEntries: []*svc_contracts.UserPlatformQuotaCacheEntry{
			makeEntry(1.0, 2.0, 3.0),
			nil, // MISS
		},
	}
	writer := &mockQuotaSnapshotWriter{}
	f := newTestFlusher(cache, writer)

	f.InternalFlush()

	if len(writer.receivedSnaps) != 1 {
		t.Fatalf("expected 1 snap, got %d", len(writer.receivedSnaps))
	}
	if writer.receivedSnaps[0].UserID != 1 {
		t.Errorf("expected snap for UserID=1, got %d", writer.receivedSnaps[0].UserID)
	}
	if len(cache.readdCalled) != 0 {
		t.Errorf("Readd should NOT be called on MISS, got %d calls", len(cache.readdCalled))
	}
	if f.Metrics.FlushSuccessTotal.Load() != 1 {
		t.Errorf("FlushSuccessTotal = %d, want 1", f.Metrics.FlushSuccessTotal.Load())
	}
}

func TestFlusher_UpsertFailReadds(t *testing.T) {
	keys := []svc_contracts.UserPlatformQuotaKey{
		{UserID: 1, Platform: "anthropic"},
		{UserID: 2, Platform: "openai"},
	}
	cache := &mockQuotaDirtyCache{
		popSequence: [][]svc_contracts.UserPlatformQuotaKey{keys},
		getEntries: []*svc_contracts.UserPlatformQuotaCacheEntry{
			makeEntry(1.0, 2.0, 3.0),
			makeEntry(4.0, 5.0, 6.0),
		},
	}
	writeErr := errors.New("db connection timeout")
	writer := &mockQuotaSnapshotWriter{returnErr: writeErr}
	f := newTestFlusher(cache, writer)

	f.InternalFlush()

	if f.Metrics.FlushErrorTotal.Load() != 1 {
		t.Errorf("FlushErrorTotal = %d, want 1", f.Metrics.FlushErrorTotal.Load())
	}
	if len(cache.readdCalled) == 0 {
		t.Fatal("Readd should be called after write error")
	}
	totalReadd := 0
	for _, rk := range cache.readdCalled {
		totalReadd += len(rk)
	}
	if totalReadd != len(keys) {
		t.Errorf("DirtyReaddTotal (from Readd calls) = %d, want %d", totalReadd, len(keys))
	}
	if f.Metrics.DirtyReaddTotal.Load() != int64(len(keys)) {
		t.Errorf("DirtyReaddTotal metric = %d, want %d", f.Metrics.DirtyReaddTotal.Load(), len(keys))
	}
	if f.Metrics.FlushSuccessTotal.Load() != 0 {
		t.Errorf("FlushSuccessTotal = %d, want 0", f.Metrics.FlushSuccessTotal.Load())
	}
}

func TestFlusher_FKViolationDropsNoReadd(t *testing.T) {
	keys := []svc_contracts.UserPlatformQuotaKey{
		{UserID: 999, Platform: "anthropic"},
	}
	cache := &mockQuotaDirtyCache{
		popSequence: [][]svc_contracts.UserPlatformQuotaKey{keys},
		getEntries: []*svc_contracts.UserPlatformQuotaCacheEntry{
			makeEntry(1.0, 2.0, 3.0),
		},
	}
	writer := &mockQuotaSnapshotWriter{returnErr: svc_contracts.ErrUserPlatformQuotaFKViolation}
	f := newTestFlusher(cache, writer)

	f.InternalFlush()

	if f.Metrics.FlushFKViolationTotal.Load() != 1 {
		t.Errorf("FlushFKViolationTotal = %d, want 1", f.Metrics.FlushFKViolationTotal.Load())
	}
	if f.Metrics.FlushErrorTotal.Load() != 1 {
		t.Errorf("FlushErrorTotal = %d, want 1", f.Metrics.FlushErrorTotal.Load())
	}
	if len(cache.readdCalled) != 0 {
		t.Errorf("Readd should NOT be called for FK violation (drop), got %d calls", len(cache.readdCalled))
	}
	if f.Metrics.DirtyReaddTotal.Load() != 0 {
		t.Errorf("DirtyReaddTotal = %d, want 0 (FK violation drops)", f.Metrics.DirtyReaddTotal.Load())
	}
}

func TestFlusher_NilSafe(t *testing.T) {
	var f *svc_contracts.UserPlatformQuotaUsageFlusher
	// 下面两行不应 panic
	f.InternalFlush()
	f.Stop()
}

func TestFlusher_StopPreventsFlush(t *testing.T) {
	keys := []svc_contracts.UserPlatformQuotaKey{
		{UserID: 1, Platform: "anthropic"},
	}
	cache := &mockQuotaDirtyCache{
		popSequence: [][]svc_contracts.UserPlatformQuotaKey{keys},
		getEntries: []*svc_contracts.UserPlatformQuotaCacheEntry{
			makeEntry(1.0, 2.0, 3.0),
		},
	}
	writer := &mockQuotaSnapshotWriter{}
	f := newTestFlusher(cache, writer)

	// 标记为已停止
	f.Stopped.Store(true)

	// tick 应该直接返回，不触发 flush
	f.Tick()

	if len(writer.receivedSnaps) != 0 {
		t.Errorf("expected 0 snaps after stop, got %d", len(writer.receivedSnaps))
	}
	if cache.popCallIdx != 0 {
		t.Errorf("Pop should not be called after stop, popCallIdx = %d", cache.popCallIdx)
	}
}

func TestScenario_ZeroPercentCompany(t *testing.T) {
	cache := &mockQuotaDirtyCache{
		// popSequence 为空 → Pop 超出序列 → 始终返回 nil（空集）
		popSequence: [][]svc_contracts.UserPlatformQuotaKey{},
	}
	writer := &mockQuotaSnapshotWriter{}
	f := newTestFlusher(cache, writer)

	f.InternalFlush()

	if len(writer.receivedSnaps) != 0 {
		t.Errorf("0%% company: expected 0 snaps, got %d", len(writer.receivedSnaps))
	}
	if f.Metrics.FlushBatchSizeTotal.Load() != 0 {
		t.Errorf("0%% company: FlushBatchSizeTotal = %d, want 0", f.Metrics.FlushBatchSizeTotal.Load())
	}
	if f.Metrics.FlushSuccessTotal.Load() != 0 {
		t.Errorf("0%% company: FlushSuccessTotal = %d, want 0 (empty-set early return)", f.Metrics.FlushSuccessTotal.Load())
	}
	if f.Metrics.FlushErrorTotal.Load() != 0 {
		t.Errorf("0%% company: FlushErrorTotal = %d, want 0", f.Metrics.FlushErrorTotal.Load())
	}
	if len(cache.readdCalled) != 0 {
		t.Errorf("0%% company: Readd should never be called, got %d calls", len(cache.readdCalled))
	}
}

func TestNewUserPlatformQuotaUsageFlusher_IntervalFallback(t *testing.T) {
	cases := []struct {
		name   string
		inMs   int
		wantDu time.Duration
	}{
		{"零值回退 2s", 0, 2 * time.Second},
		{"负数回退 2s", -100, 2 * time.Second},
		{"正常 2000ms 保留", 2000, 2 * time.Second},
		{"正常 500ms 保留", 500, 500 * time.Millisecond},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Database.UserPlatformQuotaFlushIntervalMs = tc.inMs
			f := svc_identity.NewUserPlatformQuotaUsageFlusher(cfg, nil, nil, nil)
			if f.Interval != tc.wantDu {
				t.Fatalf("interval = %v, want %v", f.Interval, tc.wantDu)
			}
		})
	}
}

func TestNewUserPlatformQuotaUsageFlusher_EnabledField(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		cfg := &config.Config{}
		cfg.Database.UserPlatformQuotaFlusherEnabled = enabled
		cfg.Database.UserPlatformQuotaFlushIntervalMs = 500
		f := svc_identity.NewUserPlatformQuotaUsageFlusher(cfg, nil, nil, nil)
		if f.InternalEnabled != enabled {
			t.Errorf("enabled = %v, want %v", f.InternalEnabled, enabled)
		}
	}
}

func TestFlusher_ReaddFailCounts(t *testing.T) {
	keys := []svc_contracts.UserPlatformQuotaKey{
		{UserID: 10, Platform: "anthropic"},
		{UserID: 11, Platform: "openai"},
	}

	t.Run("Readd 失败计 DirtyLostTotal", func(t *testing.T) {
		cache := &mockQuotaDirtyCache{
			popSequence: [][]svc_contracts.UserPlatformQuotaKey{keys},
			getErr:      errors.New("redis timeout"),            // 触发 BatchGet 失败路径
			readdErr:    errors.New("redis connection refused"), // Readd 也失败
		}
		f := newTestFlusher(cache, &mockQuotaSnapshotWriter{})

		f.InternalFlush()

		if f.Metrics.DirtyLostTotal.Load() != int64(len(keys)) {
			t.Errorf("DirtyLostTotal = %d, want %d", f.Metrics.DirtyLostTotal.Load(), len(keys))
		}
		if f.Metrics.DirtyReaddTotal.Load() != 0 {
			t.Errorf("DirtyReaddTotal = %d, want 0 (Readd 失败不应计入)", f.Metrics.DirtyReaddTotal.Load())
		}
	})

	t.Run("Readd 成功计 DirtyReaddTotal", func(t *testing.T) {
		cache := &mockQuotaDirtyCache{
			popSequence: [][]svc_contracts.UserPlatformQuotaKey{keys},
			getErr:      errors.New("redis timeout"), // 触发 BatchGet 失败路径
			readdErr:    nil,                         // Readd 成功
		}
		f := newTestFlusher(cache, &mockQuotaSnapshotWriter{})

		f.InternalFlush()

		if f.Metrics.DirtyReaddTotal.Load() != int64(len(keys)) {
			t.Errorf("DirtyReaddTotal = %d, want %d", f.Metrics.DirtyReaddTotal.Load(), len(keys))
		}
		if f.Metrics.DirtyLostTotal.Load() != 0 {
			t.Errorf("DirtyLostTotal = %d, want 0 (Readd 成功不应计 lost)", f.Metrics.DirtyLostTotal.Load())
		}
	})
}

func TestNewUserPlatformQuotaUsageFlusher_ClampsBatchSize(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want int
	}{
		{"超上限被 clamp", 7000, svc_identity.MaxFlushBatchSize},
		{"恰好上限保留", svc_identity.MaxFlushBatchSize, svc_identity.MaxFlushBatchSize},
		{"零回退默认", 0, svc_identity.DefaultFlushBatchSize},
		{"负数回退默认", -5, svc_identity.DefaultFlushBatchSize},
		{"正常值保留", 500, 500},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Database.UserPlatformQuotaFlushBatchSize = tc.in
			f := svc_identity.NewUserPlatformQuotaUsageFlusher(cfg, nil, nil, nil)
			if f.BatchSize != tc.want {
				t.Fatalf("batchSize = %d, want %d", f.BatchSize, tc.want)
			}
		})
	}
}

func TestScenario_NinetyPercentCompany(t *testing.T) {
	keys := []svc_contracts.UserPlatformQuotaKey{
		{UserID: 101, Platform: "anthropic"},
		{UserID: 102, Platform: "anthropic"},
		{UserID: 103, Platform: "openai"},
		{UserID: 104, Platform: "openai"},
		{UserID: 105, Platform: "anthropic"},
	}
	entries := []*svc_contracts.UserPlatformQuotaCacheEntry{
		makeEntry(1.1, 2.2, 3.3),
		makeEntry(4.4, 5.5, 6.6),
		makeEntry(7.7, 8.8, 9.9),
		makeEntry(0.5, 1.0, 1.5),
		makeEntry(10.0, 20.0, 30.0),
	}
	cache := &mockQuotaDirtyCache{
		// 第 1 次 Pop 返回 5 keys，之后返回空集（防止 flush 无限循环）
		popSequence: [][]svc_contracts.UserPlatformQuotaKey{keys},
		getEntries:  entries,
	}
	writer := &mockQuotaSnapshotWriter{}
	f := newTestFlusher(cache, writer)

	f.InternalFlush()

	// 应收到 5 条 snapshot
	if len(writer.receivedSnaps) != 5 {
		t.Fatalf("90%% company: expected 5 snaps, got %d", len(writer.receivedSnaps))
	}

	// 验证绝对值语义：第 1 条 snap 的各窗口 usage 应等于 entries[0] 的值
	snap0 := writer.receivedSnaps[0]
	entry0 := entries[0]
	if snap0.DailyUsageUSD != entry0.DailyUsageUSD {
		t.Errorf("snap[0].DailyUsageUSD = %v, want %v", snap0.DailyUsageUSD, entry0.DailyUsageUSD)
	}
	if snap0.WeeklyUsageUSD != entry0.WeeklyUsageUSD {
		t.Errorf("snap[0].WeeklyUsageUSD = %v, want %v", snap0.WeeklyUsageUSD, entry0.WeeklyUsageUSD)
	}
	if snap0.MonthlyUsageUSD != entry0.MonthlyUsageUSD {
		t.Errorf("snap[0].MonthlyUsageUSD = %v, want %v", snap0.MonthlyUsageUSD, entry0.MonthlyUsageUSD)
	}

	// FlushBatchSizeTotal 应为 5（本批 keys 数量）
	if f.Metrics.FlushBatchSizeTotal.Load() != 5 {
		t.Errorf("90%% company: FlushBatchSizeTotal = %d, want 5", f.Metrics.FlushBatchSizeTotal.Load())
	}
	// FlushSuccessTotal 应为 1（1 个批次写成功）
	if f.Metrics.FlushSuccessTotal.Load() != 1 {
		t.Errorf("90%% company: FlushSuccessTotal = %d, want 1", f.Metrics.FlushSuccessTotal.Load())
	}
	// 无错误、无 Readd
	if f.Metrics.FlushErrorTotal.Load() != 0 {
		t.Errorf("90%% company: FlushErrorTotal = %d, want 0", f.Metrics.FlushErrorTotal.Load())
	}
	if f.Metrics.DirtyReaddTotal.Load() != 0 {
		t.Errorf("90%% company: DirtyReaddTotal = %d, want 0", f.Metrics.DirtyReaddTotal.Load())
	}
	if len(cache.readdCalled) != 0 {
		t.Errorf("90%% company: Readd should not be called, got %d calls", len(cache.readdCalled))
	}
}
