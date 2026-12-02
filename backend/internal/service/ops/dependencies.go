package ops

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/service/concurrency"
	"github.com/Wei-Shaw/sub2api/internal/service/settingstore"
)

// DailyMaintainer supplies monitor history maintenance after ops cleanup.
type DailyMaintainer interface{ RunDailyMaintenance(context.Context) error }

type SettingRepository = settingstore.SettingRepository
type AccountWithConcurrency = concurrency.AccountWithConcurrency
type ConcurrencyService = concurrency.ConcurrencyService

var ErrSettingNotFound = settingstore.ErrSettingNotFound

const (
	SettingKeyOpsMonitoringEnabled      = "ops_monitoring_enabled"
	SettingKeyOpsMetricsIntervalSeconds = "ops_metrics_interval_seconds"
	SettingKeyOpsAdvancedSettings       = "ops_advanced_settings"
	SettingKeyOpsRuntimeLogConfig       = "ops_runtime_log_config"
)
