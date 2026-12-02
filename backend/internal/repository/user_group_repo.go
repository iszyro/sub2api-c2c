package repository

import (
	"context"
	"github.com/Wei-Shaw/sub2api/ent/group"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
	contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	"time"
)

func (r *groupRepository) ListOwnedGroups(ctx context.Context, userID int64) ([]service.Group, error) {
	rows, err := r.client.Group.Query().Where(group.OwnerUserIDEQ(userID), group.DeletedAtIsNil()).Order(group.ByID()).All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]service.Group, 0, len(rows))
	for _, row := range rows {
		out = append(out, *groupEntityToService(row))
	}
	return out, nil
}
func (r *groupRepository) GetOwnedGroupCounts(ctx context.Context, userID int64) (map[int64]contracts.ResourceGroupCounts, error) {
	rows, err := r.sql.QueryContext(ctx, `SELECT g.id,
 (SELECT COUNT(*) FROM account_groups ag JOIN accounts a ON a.id=ag.account_id WHERE ag.group_id=g.id AND a.deleted_at IS NULL),
 (SELECT COUNT(*) FROM api_keys k WHERE k.group_id=g.id AND k.deleted_at IS NULL)
 FROM groups g WHERE g.owner_user_id=$1 AND g.deleted_at IS NULL`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int64]contracts.ResourceGroupCounts)
	for rows.Next() {
		var id int64
		var counts contracts.ResourceGroupCounts
		if err := rows.Scan(&id, &counts.AccountCount, &counts.KeyCount); err != nil {
			return nil, err
		}
		out[id] = counts
	}
	return out, rows.Err()
}
func (r *groupRepository) DeleteOwnedGroupIfUnused(ctx context.Context, userID, groupID int64) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	client := tx.Client()
	rows, err := client.QueryContext(ctx, `SELECT id FROM groups WHERE id=$1 AND owner_user_id=$2 AND deleted_at IS NULL FOR UPDATE`, groupID, userID)
	if err != nil {
		return err
	}
	found := rows.Next()
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if found {
		var lockedID int64
		if err := rows.Scan(&lockedID); err != nil {
			_ = rows.Close()
			return err
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if !found {
		return service.ErrResourceNotFound
	}
	var used bool
	if err := scanSingleRow(ctx, client, `SELECT EXISTS(SELECT 1 FROM account_groups ag JOIN accounts a ON a.id=ag.account_id WHERE ag.group_id=$1 AND a.deleted_at IS NULL)
 OR EXISTS(SELECT 1 FROM api_keys k WHERE k.group_id=$1 AND k.deleted_at IS NULL)`, []any{groupID}, &used); err != nil {
		return err
	}
	if used {
		return infraerrors.Conflict("GROUP_IN_USE", "Move or remove the accounts and API keys in this group before deleting it")
	}
	if _, err := client.Group.Update().Where(group.IDEQ(groupID), group.OwnerUserIDEQ(userID), group.DeletedAtIsNil()).SetDeletedAt(time.Now()).Save(ctx); err != nil {
		return err
	}
	if err := enqueueSchedulerOutbox(ctx, client, service.SchedulerOutboxEventGroupChanged, nil, &groupID, nil); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *groupRepository) UpdateOwnedGroup(ctx context.Context, userID, groupID int64, name string, rate *float64) (*service.Group, error) {
	update := r.client.Group.Update().Where(group.IDEQ(groupID), group.OwnerUserIDEQ(userID), group.DeletedAtIsNil()).SetName(name)
	if rate != nil {
		update.SetRateMultiplier(*rate)
	}
	n, err := update.Save(ctx)
	if err != nil {
		return nil, translatePersistenceError(err, service.ErrGroupNotFound, service.ErrGroupExists)
	}
	if n == 0 {
		return nil, service.ErrResourceNotFound
	}
	return r.GetByID(ctx, groupID)
}
