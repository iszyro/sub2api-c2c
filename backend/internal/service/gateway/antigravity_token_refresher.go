package gateway

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	time "time"
)

func antigravityForceTokenRefreshExtra(reason string) map[string]any {
	return map[string]any{
		svc_contracts.AntigravityForceTokenRefreshExtraKey:       true,
		svc_contracts.AntigravityForceTokenRefreshReasonExtraKey: reason,
		svc_contracts.AntigravityForceTokenRefreshAtExtraKey:     time.Now().UTC().Format(time.RFC3339),
	}
}
