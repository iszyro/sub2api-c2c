package contracts

import (
	adminaccess "github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
)

func ScopedAccountResource(a *Account) adminaccess.Account {
	return adminaccess.Account{ID: a.ID, GroupIDs: a.GroupIDs, Type: a.Type, Platform: a.Platform}
}
