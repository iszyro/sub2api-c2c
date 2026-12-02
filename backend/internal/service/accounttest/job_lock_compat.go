package accounttest

import (
	context "context"
	sql "database/sql"
	joblock "github.com/Wei-Shaw/sub2api/internal/service/joblock"
)

func hashAdvisoryLockID(key string) int64 { return joblock.HashAdvisoryLockID(key) }

func tryAcquireDBAdvisoryLockWithError(ctx context.Context, db *sql.DB, lockID int64) (func(), bool, error) {
	return joblock.TryAcquireDBAdvisoryLockWithError(ctx, db, lockID)
}
