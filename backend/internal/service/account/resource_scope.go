package account

import (
	"context"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var ErrResourceUnavailable = infraerrors.Forbidden("RESOURCE_UNAVAILABLE", "User group or account is paused, revoked, or unavailable")

type resourceScopeKey struct{}

// ResourceScope carries the live members of an authenticated user-owned group.
// Keys only identify the group; selection among its accounts remains the scheduler's job.
type ResourceScope struct {
	UserID   int64
	GroupID  int64
	Platform string
	Accounts []Account
}

func WithResourceScope(ctx context.Context, scope ResourceScope) context.Context {
	return context.WithValue(ctx, resourceScopeKey{}, scope)
}
func ResourceScopeFromContext(ctx context.Context) (ResourceScope, bool) {
	if ctx == nil {
		return ResourceScope{}, false
	}
	s, ok := ctx.Value(resourceScopeKey{}).(ResourceScope)
	return s, ok
}
func IsPrivateResourceRequest(ctx context.Context) bool {
	s, ok := ResourceScopeFromContext(ctx)
	return ok && s.GroupID > 0
}
func AccountAllowedInResourceScope(ctx context.Context, a *Account) bool {
	if a == nil {
		return false
	}
	s, _ := ResourceScopeFromContext(ctx)
	if s.GroupID > 0 {
		if a.OwnerUserID == nil || *a.OwnerUserID != s.UserID || a.Platform != s.Platform {
			return false
		}
		for _, id := range a.GroupIDs {
			if id == s.GroupID {
				return true
			}
		}
		return false
	}
	return a.OwnerUserID == nil
}
func PrivateResourceCandidates(ctx context.Context, platforms []string) ([]Account, bool) {
	s, ok := ResourceScopeFromContext(ctx)
	if !ok || s.GroupID <= 0 {
		return nil, false
	}
	out := make([]Account, 0, len(s.Accounts))
	for _, a := range s.Accounts {
		if !AccountAllowedInResourceScope(ctx, &a) || !a.IsSchedulable() {
			continue
		}
		matched := len(platforms) == 0
		for _, p := range platforms {
			if a.Platform == p {
				matched = true
				break
			}
		}
		if matched {
			out = append(out, a)
		}
	}
	return out, true
}
func PublicResourceAccounts(accounts []Account) []Account {
	out := make([]Account, 0, len(accounts))
	for _, a := range accounts {
		if a.OwnerUserID == nil {
			out = append(out, a)
		}
	}
	return out
}

// AllowsResourceModel keeps a member's own whitelist independent of group policy.
func (a *Account) AllowsResourceModel(model string) bool {
	if a == nil {
		return false
	}
	if a.OwnerUserID == nil {
		return true
	}
	raw, restricted := a.Extra["resource_allowed_models"]
	if !restricted {
		return true
	}
	models := []string{}
	switch values := raw.(type) {
	case []string:
		models = values
	case []any:
		for _, v := range values {
			if text, ok := v.(string); ok {
				models = append(models, text)
			}
		}
	}
	return (GroupModelAllowlist{Enabled: true, Models: models}).Allows(model)
}
