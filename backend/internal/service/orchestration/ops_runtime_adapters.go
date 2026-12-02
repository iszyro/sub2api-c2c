package orchestration

import (
	context "context"
	sql "database/sql"
	config "github.com/Wei-Shaw/sub2api/internal/config"

	concurrency "github.com/Wei-Shaw/sub2api/internal/service/concurrency"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	ops "github.com/Wei-Shaw/sub2api/internal/service/ops"
	redis "github.com/redis/go-redis/v9"
)

// opsAccountLoadAdapter preserves the projection fast path and legacy repository fallback.
type OpsAccountLoadAdapter struct {
	repo svc_contracts.AccountRepository
}

type OpsSchedulableAccountLoadRepository interface {
	ListSchedulableAccountLoads(context.Context) ([]svc_contracts.AccountWithConcurrency, error)
}

func (a OpsAccountLoadAdapter) ListSchedulableAccountLoads(ctx context.Context) ([]svc_contracts.AccountWithConcurrency, error) {
	if repo, ok := a.repo.(OpsSchedulableAccountLoadRepository); ok {
		return repo.ListSchedulableAccountLoads(ctx)
	}
	accounts, err := a.repo.ListSchedulable(ctx)
	if err != nil {
		return nil, err
	}
	loads := make([]svc_contracts.AccountWithConcurrency, 0, len(accounts))
	for _, account := range accounts {
		if account.ID <= 0 {
			continue
		}
		loads = append(loads, svc_contracts.AccountWithConcurrency{ID: account.ID, MaxConcurrency: account.EffectiveLoadFactor()})
	}
	return loads, nil
}

func NewOpsMetricsCollector(opsRepo svc_contracts.OpsRepository, settingRepo svc_contracts.SettingRepository, accountRepo svc_contracts.AccountRepository, concurrencyService *svc_contracts.ConcurrencyService, db *sql.DB, redisClient *redis.Client, cfg *config.Config) *OpsMetricsCollector {
	var loads ops.AccountLoadRepository
	if accountRepo != nil {
		loads = OpsAccountLoadAdapter{repo: accountRepo}
	}
	return ops.NewOpsMetricsCollector(opsRepo, settingRepo, loads, (*concurrency.ConcurrencyService)(concurrencyService), db, redisClient, cfg)
}

func NewOpsCleanupService(opsRepo svc_contracts.OpsRepository, db *sql.DB, redisClient *redis.Client, cfg *config.Config, channelMonitorSvc *svc_contracts.ChannelMonitorService, settingRepo svc_contracts.SettingRepository) *OpsCleanupService {
	var maintainer ops.DailyMaintainer
	if channelMonitorSvc != nil {
		maintainer = channelMonitorSvc
	}
	return ops.NewOpsCleanupService(opsRepo, db, redisClient, cfg, maintainer, settingRepo)
}

func NewOpsAlertEvaluatorService(opsService *svc_contracts.OpsService, opsRepo svc_contracts.OpsRepository, emailService *svc_contracts.EmailService, redisClient *redis.Client, cfg *config.Config, proxyRepo svc_contracts.ProxyRepository) *OpsAlertEvaluatorService {
	return ops.NewOpsAlertEvaluatorService(opsService, opsRepo, emailService, redisClient, cfg, proxyRepo)
}
