package scheduler

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service/account"
)

type Account = account.Account
type AccountRepository = account.AccountRepository
type Group = account.Group
type GroupRepository = account.GroupRepository

var ErrAccountNotFound = account.ErrAccountNotFound
var ErrGroupNotFound = account.ErrGroupNotFound
var ErrResourceUnavailable = account.ErrResourceUnavailable

const (
	PlatformAnthropic   = domain.PlatformAnthropic
	PlatformGemini      = domain.PlatformGemini
	PlatformAntigravity = domain.PlatformAntigravity
)

func isConcreteRequestPlatform(p string) bool { return account.IsConcreteRequestPlatform(p) }
func PrivateResourceCandidates(ctx context.Context, p []string) ([]Account, bool) {
	return account.PrivateResourceCandidates(ctx, p)
}
func publicResourceAccounts(a []Account) []Account      { return account.PublicResourceAccounts(a) }
func IsPrivateResourceRequest(ctx context.Context) bool { return account.IsPrivateResourceRequest(ctx) }
func AccountAllowedInResourceScope(ctx context.Context, a *Account) bool {
	return account.AccountAllowedInResourceScope(ctx, a)
}
