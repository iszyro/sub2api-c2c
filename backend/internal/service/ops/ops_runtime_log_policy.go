package ops

import (
	"errors"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

func DefaultOpsRuntimeLogConfig(cfg *config.Config) *OpsRuntimeLogConfig {
	requestRetentionDays := 90
	if cfg != nil {
		requestRetentionDays = cfg.DashboardAgg.Retention.UsageLogsDays
		if !cfg.DashboardAgg.Enabled {
			requestRetentionDays = 0
		}
	}
	out := &OpsRuntimeLogConfig{
		Level:                "info",
		PersistAccessLogs:    false,
		EnableSampling:       false,
		SamplingInitial:      100,
		SamplingNext:         100,
		Caller:               true,
		StacktraceLevel:      "error",
		RetentionDays:        30,
		RequestRetentionDays: &requestRetentionDays,
	}
	if cfg == nil {
		return out
	}
	out.Level = strings.ToLower(strings.TrimSpace(cfg.Log.Level))
	out.EnableSampling = cfg.Log.Sampling.Enabled
	out.SamplingInitial = cfg.Log.Sampling.Initial
	out.SamplingNext = cfg.Log.Sampling.Thereafter
	out.Caller = cfg.Log.Caller
	out.StacktraceLevel = strings.ToLower(strings.TrimSpace(cfg.Log.StacktraceLevel))
	if cfg.Ops.Cleanup.SystemLogRetentionDays > 0 {
		out.RetentionDays = cfg.Ops.Cleanup.SystemLogRetentionDays
	}
	return out
}

func NormalizeOpsRuntimeLogConfig(cfg *OpsRuntimeLogConfig, defaults *OpsRuntimeLogConfig) {
	if cfg == nil || defaults == nil {
		return
	}
	cfg.Level = strings.ToLower(strings.TrimSpace(cfg.Level))
	if cfg.Level == "" {
		cfg.Level = defaults.Level
	}
	cfg.StacktraceLevel = strings.ToLower(strings.TrimSpace(cfg.StacktraceLevel))
	if cfg.StacktraceLevel == "" {
		cfg.StacktraceLevel = defaults.StacktraceLevel
	}
	if cfg.SamplingInitial <= 0 {
		cfg.SamplingInitial = defaults.SamplingInitial
	}
	if cfg.SamplingNext <= 0 {
		cfg.SamplingNext = defaults.SamplingNext
	}
	if cfg.RetentionDays <= 0 {
		cfg.RetentionDays = defaults.RetentionDays
	}
	if cfg.RequestRetentionDays == nil && defaults.RequestRetentionDays != nil {
		days := *defaults.RequestRetentionDays
		cfg.RequestRetentionDays = &days
	}
}

func ValidateOpsRuntimeLogConfig(cfg *OpsRuntimeLogConfig) error {
	if cfg == nil {
		return errors.New("invalid config")
	}
	switch strings.ToLower(strings.TrimSpace(cfg.Level)) {
	case "debug", "info", "warn", "error":
	default:
		return errors.New("level must be one of: debug/info/warn/error")
	}
	switch strings.ToLower(strings.TrimSpace(cfg.StacktraceLevel)) {
	case "none", "error", "fatal":
	default:
		return errors.New("stacktrace_level must be one of: none/error/fatal")
	}
	if cfg.SamplingInitial <= 0 {
		return errors.New("sampling_initial must be positive")
	}
	if cfg.SamplingNext <= 0 {
		return errors.New("sampling_thereafter must be positive")
	}
	if cfg.RetentionDays < 1 || cfg.RetentionDays > 3650 {
		return errors.New("retention_days must be between 1 and 3650")
	}
	if cfg.RequestRetentionDays != nil && (*cfg.RequestRetentionDays < 0 || *cfg.RequestRetentionDays > 3650) {
		return errors.New("request_retention_days must be between 0 and 3650")
	}
	return nil
}
