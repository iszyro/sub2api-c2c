package gateway

import (
	context "context"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// GrokOAuthReconciler is the narrow admin-facing reconciliation port.
type GrokOAuthReconciler interface {
	ReconcileGrokOAuth(ctx context.Context, input svc_contracts.GrokOAuthReconcileInput) (*svc_contracts.GrokOAuthReconcileResult, error)
}
