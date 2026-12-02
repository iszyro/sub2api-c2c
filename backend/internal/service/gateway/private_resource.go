package gateway

import (
	context "context"

	accountdomain "github.com/Wei-Shaw/sub2api/internal/service/account"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func ResourceScopeFromContext(ctx context.Context) (svc_contracts.ResourceScope, bool) {
	return accountdomain.ResourceScopeFromContext(ctx)
}

func IsPrivateResourceRequest(ctx context.Context) bool {
	return accountdomain.IsPrivateResourceRequest(ctx)
}

func AccountAllowedInResourceScope(ctx context.Context, a *svc_contracts.Account) bool {
	return accountdomain.AccountAllowedInResourceScope(ctx, a)
}

// RevalidatePrivateResource checks live state just before forwarding. Ciphertext
// from the database is never copied into the upstream Authorization header.
func RevalidatePrivateResource(ctx context.Context, repo svc_contracts.AccountRepository, account *svc_contracts.Account) error {
	if testing, _ := ctx.Value(svc_contracts.ResourceProbeContextKey{}).(bool); testing {
		return nil
	}
	if !AccountAllowedInResourceScope(ctx, account) {
		return svc_contracts.ErrResourceUnavailable
	}
	if account.OwnerUserID == nil {
		return nil
	}
	latest, err := repo.GetByID(ctx, account.ID)
	if err != nil || !AccountAllowedInResourceScope(ctx, latest) || !latest.IsSchedulable() {
		return svc_contracts.ErrResourceUnavailable
	}
	return nil
}
