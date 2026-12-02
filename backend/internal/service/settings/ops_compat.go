package settings

import (
	time "time"

	ops "github.com/Wei-Shaw/sub2api/internal/service/ops"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func ParseOpsQueryMode(raw string) svc_contracts.OpsQueryMode { return ops.ParseOpsQueryMode(raw) }

func defaultOpsAdvancedSettings() *svc_contracts.OpsAdvancedSettings {
	return ops.DefaultOpsAdvancedSettings()
}

func normalizeOpsAdvancedSettings(cfg *svc_contracts.OpsAdvancedSettings) {
	ops.NormalizeOpsAdvancedSettings(cfg)
}

func minTime(a, b time.Time) time.Time { return ops.MinTime(a, b) }
