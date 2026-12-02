package orchestration

import (
	context "context"
	sql "database/sql"
	joblock "github.com/Wei-Shaw/sub2api/internal/service/joblock"
)

func tryAcquireDBAdvisoryLock(ctx context.Context, db *sql.DB, lockID int64) (func(), bool) {
	return joblock.TryAcquireDBAdvisoryLock(ctx, db, lockID)
}
