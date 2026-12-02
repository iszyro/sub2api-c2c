package repository

import (
	"context"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	dbgroup "github.com/Wei-Shaw/sub2api/ent/group"
	"time"

	"github.com/Wei-Shaw/sub2api/ent/account"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *accountRepository) ListOwnedResources(ctx context.Context, userID int64) ([]service.Account, error) {
	rows, err := r.client.Account.Query().Where(account.OwnerUserIDEQ(userID), account.DeletedAtIsNil()).
		Order(account.ByID()).All(ctx)
	if err != nil {
		return nil, err
	}
	return r.accountsToService(ctx, rows)
}

func (r *accountRepository) UpdateOwnedResourceState(ctx context.Context, userID, id int64, state string) error {
	q := r.client.Account.Update().Where(account.IDEQ(id), account.OwnerUserIDEQ(userID), account.DeletedAtIsNil())
	switch state {
	case "active":
		q = q.Where(account.StatusNEQ("revoked")).SetStatus(service.StatusActive).SetSchedulable(true)
	case "paused":
		q = q.Where(account.StatusNEQ("revoked")).SetStatus(service.StatusActive).SetSchedulable(false)
	case "revoked":
		q = q.SetStatus("revoked").SetSchedulable(false).SetCredentials(map[string]any{})
	case "deleted":
		q = q.SetStatus("revoked").SetSchedulable(false).SetCredentials(map[string]any{}).SetDeletedAt(time.Now())
	default:
		return service.ErrResourceInvalid
	}
	n, err := q.Save(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return service.ErrResourceNotFound
	}
	// Private requests read live state and bypass shared scheduler caches.
	return nil
}

func (r *accountRepository) AssignOwnedResourceGroup(ctx context.Context, userID, accountID, groupID int64) error {
	a, err := r.GetByID(ctx, accountID)
	if err != nil || a == nil || a.OwnerUserID == nil || *a.OwnerUserID != userID {
		return service.ErrResourceNotFound
	}
	return r.BindGroups(ctx, accountID, []int64{groupID})
}

// Membership validation is also used by administrator/bulk paths, so a private
// account cannot accidentally enter a platform pool through another endpoint.
func validateAccountGroupOwnership(ctx context.Context, client *dbent.Client, a *service.Account, ids []int64) error {
	if len(ids) == 0 {
		if a.OwnerUserID != nil {
			return service.ErrResourceInvalid
		}
		return nil
	}
	groups, err := client.Group.Query().Where(dbgroup.IDIn(ids...), dbgroup.DeletedAtIsNil()).All(ctx)
	if err != nil {
		return err
	}
	found := make(map[int64]bool, len(groups))
	for _, g := range groups {
		found[g.ID] = true
		if (a.OwnerUserID == nil) != (g.OwnerUserID == nil) {
			return service.ErrGroupNotAllowed
		}
		if a.OwnerUserID != nil && (*a.OwnerUserID != *g.OwnerUserID || a.Platform != g.Platform) {
			return service.ErrGroupNotAllowed
		}
	}
	for _, id := range ids {
		if !found[id] {
			return service.ErrGroupNotFound
		}
	}
	return nil
}
