package identity

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	logger "github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	time "time"
)

// maxFlushBatchSize 限制单批行数,必须 ≤ repository.BatchSnapshotUsage 的 batchRows(6000),
// 以保证单次 flush 的 snapshots 仅生成一条 UPSERT(单事务原子)。两处需手动保持一致。
const MaxFlushBatchSize = 6000

// defaultFlushBatchSize 是配置 flush_batch_size 非法(≤0)时的回退值。
const DefaultFlushBatchSize = 1000

// NewUserPlatformQuotaUsageFlusher 创建 UserPlatformQuotaUsageFlusher。
// cache(BillingCache) 隐式满足 quotaDirtyCache；quotaRepo(UserPlatformQuotaRepository) 隐式满足 quotaSnapshotWriter。
func NewUserPlatformQuotaUsageFlusher(cfg *config.Config, cache svc_contracts.BillingCache, quotaRepo svc_contracts.UserPlatformQuotaRepository, tw *svc_contracts.TimingWheelService) *svc_contracts.UserPlatformQuotaUsageFlusher {
	batchSize := cfg.Database.UserPlatformQuotaFlushBatchSize
	if batchSize <= 0 {
		batchSize = DefaultFlushBatchSize
	}
	if batchSize > MaxFlushBatchSize {
		logger.LegacyPrintf("quota_flusher",
			"[QuotaFlusher] flush_batch_size %d 超过上限 %d,已 clamp(避免 BatchSnapshotUsage 多子批非原子)",
			cfg.Database.UserPlatformQuotaFlushBatchSize, MaxFlushBatchSize)
		batchSize = MaxFlushBatchSize
	}
	interval := time.Duration(cfg.Database.UserPlatformQuotaFlushIntervalMs) * time.Millisecond
	if interval <= 0 {
		logger.LegacyPrintf("quota_flusher", "[QuotaFlusher] flush_interval_ms %d 非法,回退 2000ms", cfg.Database.UserPlatformQuotaFlushIntervalMs)
		interval = 2 * time.Second
	}
	return &svc_contracts.UserPlatformQuotaUsageFlusher{
		Cache:           cache,
		QuotaRepo:       quotaRepo,
		TimingWheel:     tw,
		InternalEnabled: cfg.Database.UserPlatformQuotaFlusherEnabled,
		Interval:        interval,
		BatchSize:       batchSize,
		FlushTimeout:    3 * time.Second,
		Metrics:         &svc_contracts.FlusherMetrics{},
	}
}
