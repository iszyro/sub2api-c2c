package contracts

import (
	context "context"
	sql "database/sql"
	joblock "github.com/Wei-Shaw/sub2api/internal/service/joblock"
	time "time"
)

type LeaderLockCache = joblock.LeaderLockCache

func TryAcquireSingletonLeaderLock(ctx context.Context, cache LeaderLockCache, db *sql.DB, key, owner string, ttl time.Duration) (func(), bool) {
	return joblock.TryAcquireSingletonLeaderLock(ctx, cache, db, key, owner, ttl)
}
