package scheduler

import (
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service/account"
)

type Account = account.Account
type AccountRepository = account.AccountRepository
type Group = account.Group
type GroupRepository = account.GroupRepository

var ErrAccountNotFound = account.ErrAccountNotFound
var ErrGroupNotFound = account.ErrGroupNotFound

const (
	PlatformAnthropic   = domain.PlatformAnthropic
	PlatformGemini      = domain.PlatformGemini
	PlatformAntigravity = domain.PlatformAntigravity
)

func isConcreteRequestPlatform(p string) bool { return account.IsConcreteRequestPlatform(p) }
