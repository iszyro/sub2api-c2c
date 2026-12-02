package identity_test

import (
	"context"
	"github.com/Wei-Shaw/sub2api/internal/config"
	c "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	g "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	i "github.com/Wei-Shaw/sub2api/internal/service/identity"
	"github.com/stretchr/testify/require"
	"math"
	"testing"
)

type resourceTestGroups struct {
	c.GroupRepository
	groups []c.Group
}

func (r *resourceTestGroups) ListActive(context.Context) ([]c.Group, error) { return r.groups, nil }
func (r *resourceTestGroups) GetByID(_ context.Context, id int64) (*c.Group, error) {
	for j := range r.groups {
		if r.groups[j].ID == id {
			return &r.groups[j], nil
		}
	}
	return nil, c.ErrGroupNotFound
}
func (r *resourceTestGroups) Create(_ context.Context, group *c.Group) error {
	group.ID = int64(len(r.groups) + 11)
	r.groups = append(r.groups, *group)
	return nil
}
func newResourceServiceForTest(repo c.AccountRepository, crypt c.SecretEncryptor, cfg *config.Config) *i.ResourceService {
	svc := i.NewResourceService(repo, crypt, cfg)
	owner := int64(7)
	svc.SetGroupRepository(&resourceTestGroups{groups: []c.Group{{ID: 11, OwnerUserID: &owner, Platform: c.PlatformOpenAI, Status: c.StatusActive, RateMultiplier: 0}}})
	return svc
}
func (r *privateResourceTestRepo) CreateWithAccountGroups(ctx context.Context, a *c.Account, groups []c.AccountGroup) error {
	a.GroupIDs = nil
	for _, group := range groups {
		a.GroupIDs = append(a.GroupIDs, group.GroupID)
	}
	return r.Create(ctx, a)
}
func (r *privateResourceTestRepo) ListOwnedResources(_ context.Context, userID int64) ([]c.Account, error) {
	if r.account == nil {
		return []c.Account{}, nil
	}
	return []c.Account{*r.account}, nil
}

func TestUserGroupScopeKeepsRealGroupAndRevalidatesMembership(t *testing.T) {
	owner, gid := int64(7), int64(11)
	a := &c.Account{ID: 42, OwnerUserID: &owner, Platform: c.PlatformOpenAI, Status: c.StatusActive, Schedulable: true, GroupIDs: []int64{gid}, Credentials: map[string]any{i.PrivateResourceCipherKey: "cipher:test-key"}}
	repo := &privateResourceTestRepo{account: a}
	svc := newResourceServiceForTest(repo, privateResourceTestEncryptor{}, &config.Config{})
	keys := &i.APIKeyService{Resources: svc}
	group := &c.Group{ID: gid, OwnerUserID: &owner, Platform: a.Platform}
	key := &c.APIKey{UserID: owner, GroupID: &gid, Group: group}
	ctx, err := keys.PrepareResourceScope(context.Background(), key)
	require.NoError(t, err)
	require.Equal(t, gid, *key.GroupID)
	require.Equal(t, gid, key.Group.ID)
	require.Equal(t, 0.0, key.Group.RateMultiplier)
	accounts, private := i.PrivateResourceCandidates(ctx, []string{a.Platform})
	require.True(t, private)
	require.Len(t, accounts, 1)
	require.Equal(t, "test-key", accounts[0].Credentials["api_key"])
	require.NotContains(t, repo.account.Credentials, "api_key")
	_, err = keys.PrepareResourceScope(context.Background(), &c.APIKey{UserID: 8, GroupID: &gid, Group: group})
	require.Error(t, err)
	repo.account.GroupIDs = []int64{99}
	require.ErrorIs(t, g.RevalidatePrivateResource(ctx, repo, &accounts[0]), c.ErrResourceUnavailable)
	ctx, err = keys.PrepareResourceScope(context.Background(), key)
	require.NoError(t, err)
	accounts, private = i.PrivateResourceCandidates(ctx, []string{a.Platform})
	require.True(t, private)
	require.Empty(t, accounts)
}
func TestUserGroupCandidatesRotateOnlyWithinOwnedGroup(t *testing.T) {
	owner, other := int64(7), int64(8)
	accounts := []c.Account{
		{ID: 1, OwnerUserID: &owner, Platform: c.PlatformOpenAI, GroupIDs: []int64{11}, Status: c.StatusActive, Schedulable: true},
		{ID: 2, OwnerUserID: &owner, Platform: c.PlatformOpenAI, GroupIDs: []int64{11}, Status: c.StatusActive, Schedulable: true},
		{ID: 3, OwnerUserID: &other, Platform: c.PlatformOpenAI, GroupIDs: []int64{11}, Status: c.StatusActive, Schedulable: true},
		{ID: 4, Platform: c.PlatformOpenAI, GroupIDs: []int64{11}, Status: c.StatusActive, Schedulable: true},
		{ID: 5, OwnerUserID: &owner, Platform: c.PlatformOpenAI, GroupIDs: []int64{99}, Status: c.StatusActive, Schedulable: true},
	}
	ctx := i.WithResourceScope(context.Background(), c.ResourceScope{UserID: owner, GroupID: 11, Platform: c.PlatformOpenAI, Accounts: accounts})
	members, private := i.PrivateResourceCandidates(ctx, []string{c.PlatformOpenAI})
	require.True(t, private)
	require.Len(t, members, 2)
	wrong, _ := i.PrivateResourceCandidates(ctx, []string{c.PlatformGemini})
	require.Empty(t, wrong)
	require.False(t, g.AccountAllowedInResourceScope(context.Background(), &accounts[0]))
}
func TestUserGroupSnapshotPreservesOwnershipAndGroupBinding(t *testing.T) {
	owner, gid := int64(7), int64(11)
	svc := &i.APIKeyService{}
	key := &c.APIKey{ID: 3, UserID: owner, GroupID: &gid, User: &c.User{ID: owner}, Group: &c.Group{ID: gid, OwnerUserID: &owner, Platform: c.PlatformOpenAI, RateMultiplier: 0}}
	snapshot := svc.SnapshotFromAPIKey(context.Background(), key)
	restored := svc.SnapshotToAPIKey("test-key", snapshot)
	require.Equal(t, &gid, restored.GroupID)
	require.Equal(t, &owner, restored.Group.OwnerUserID)
	require.Equal(t, 0.0, restored.Group.RateMultiplier)
}
func TestUserCannotBindSomeoneElsesOrPlatformGroup(t *testing.T) {
	owner, other := int64(7), int64(8)
	repo := &privateResourceTestRepo{account: &c.Account{ID: 42, OwnerUserID: &owner, Platform: c.PlatformOpenAI}}
	svc := newResourceServiceForTest(repo, privateResourceTestEncryptor{}, &config.Config{})
	svc.SetGroupRepository(&resourceTestGroups{groups: []c.Group{{ID: 12, OwnerUserID: &other, Platform: c.PlatformOpenAI, Status: c.StatusActive}, {ID: 13, Platform: c.PlatformOpenAI, Status: c.StatusActive}}})
	require.Error(t, svc.AssignGroup(context.Background(), owner, 42, 12))
	require.Error(t, svc.AssignGroup(context.Background(), owner, 42, 13))
}

func (r *privateResourceTestRepo) UpdateOwnedResourceState(_ context.Context, userID, id int64, state string) error {
	if r.account == nil || r.account.ID != id || r.account.OwnerUserID == nil || *r.account.OwnerUserID != userID {
		return c.ErrResourceNotFound
	}
	switch state {
	case "active":
		r.account.Status = c.StatusActive
		r.account.Schedulable = true
	case "paused":
		r.account.Schedulable = false
	case "revoked", "deleted":
		r.account.Status = "revoked"
		r.account.Schedulable = false
		r.account.Credentials = map[string]any{}
	}
	return nil
}

func (r *resourceTestGroups) Update(_ context.Context, group *c.Group) error {
	for j := range r.groups {
		if r.groups[j].ID == group.ID {
			r.groups[j] = *group
			return nil
		}
	}
	return c.ErrGroupNotFound
}
func (r *resourceTestGroups) DeleteOwnedGroupIfUnused(_ context.Context, userID, groupID int64) error {
	for j := range r.groups {
		if r.groups[j].ID == groupID && r.groups[j].OwnerUserID != nil && *r.groups[j].OwnerUserID == userID {
			r.groups = append(r.groups[:j], r.groups[j+1:]...)
			return nil
		}
	}
	return c.ErrResourceNotFound
}
func TestUserOwnedGroupManagementRejectsPlatformAndForeignMutations(t *testing.T) {
	owner, other := int64(7), int64(8)
	repo := &resourceTestGroups{groups: []c.Group{{ID: 11, OwnerUserID: &owner, Name: "Mine", RateMultiplier: 0}, {ID: 12, OwnerUserID: &other, Name: "Other"}, {ID: 13, Name: "Platform", RateMultiplier: 2}}}
	svc := newResourceServiceForTest(&privateResourceTestRepo{}, privateResourceTestEncryptor{}, &config.Config{})
	svc.SetGroupRepository(repo)
	for _, id := range []int64{12, 13} {
		_, err := svc.RenameGroup(context.Background(), owner, id, "Changed")
		require.ErrorIs(t, err, c.ErrResourceNotFound)
		require.ErrorIs(t, svc.DeleteGroup(context.Background(), owner, id), c.ErrResourceNotFound)
	}
	renamed, err := svc.RenameGroup(context.Background(), owner, 11, " New name ")
	require.NoError(t, err)
	require.Equal(t, "New name", renamed.Name)
	require.Equal(t, 0.0, renamed.RateMultiplier)
	require.NoError(t, svc.DeleteGroup(context.Background(), owner, 11))
	require.Len(t, repo.groups, 2)
	require.Equal(t, "Other", repo.groups[0].Name)
	require.Equal(t, "Platform", repo.groups[1].Name)
}

type ownedGroupAuthInvalidator struct {
	c.APIKeyAuthCacheInvalidator
	ids []int64
}

func (i *ownedGroupAuthInvalidator) InvalidateAuthCacheByGroupID(_ context.Context, id int64) {
	i.ids = append(i.ids, id)
}
func TestUserOwnedGroupBillingMultiplier(t *testing.T) {
	ctx := context.Background()
	owner, other := int64(7), int64(8)
	repo := &resourceTestGroups{groups: []c.Group{{ID: 11, OwnerUserID: &owner, Name: "Mine", RateMultiplier: 0}, {ID: 12, OwnerUserID: &other}, {ID: 13, RateMultiplier: 2}}}
	svc := newResourceServiceForTest(&privateResourceTestRepo{}, privateResourceTestEncryptor{}, &config.Config{})
	svc.SetGroupRepository(repo)
	cache := &ownedGroupAuthInvalidator{}
	svc.SetGroupAuthCacheInvalidator(cache)
	rate := 1.25
	for _, id := range []int64{12, 13} {
		_, err := svc.UpdateGroup(ctx, owner, id, "No", &rate)
		require.ErrorIs(t, err, c.ErrResourceNotFound)
	}
	require.Empty(t, cache.ids)
	updated, err := svc.UpdateGroup(ctx, owner, 11, "Mine", &rate)
	require.NoError(t, err)
	require.Equal(t, rate, updated.RateMultiplier)
	require.False(t, updated.IsFreeUserOwned(owner))
	require.Equal(t, []int64{11}, cache.ids)
	_, err = svc.RenameGroup(ctx, owner, 11, "Renamed")
	require.NoError(t, err)
	require.Equal(t, rate, repo.groups[0].RateMultiplier)
	for _, invalid := range []float64{-1, math.NaN(), math.Inf(1)} {
		_, err = svc.UpdateGroup(ctx, owner, 11, "Invalid", &invalid)
		require.ErrorIs(t, err, c.ErrResourceInvalid)
		_, err = svc.CreateGroup(ctx, owner, "Invalid", "openai", invalid)
		require.ErrorIs(t, err, c.ErrResourceInvalid)
	}
	zero := 0.0
	updated, err = svc.UpdateGroup(ctx, owner, 11, "Free", &zero)
	require.NoError(t, err)
	require.True(t, updated.IsFreeUserOwned(owner))
	created, err := svc.CreateGroup(ctx, owner, "Paid", "openai", 0.5)
	require.NoError(t, err)
	require.Equal(t, 0.5, created.RateMultiplier)
}
