package contracts

import (
	ops "github.com/Wei-Shaw/sub2api/internal/service/ops"
)

func OpsUserView(u *User) *ops.User {
	if u == nil {
		return nil
	}
	return &ops.User{ID: u.ID, Email: u.Email, Username: u.Username, Concurrency: u.Concurrency}
}
