//go:build unit

package identity_test

import (
	context "context"
	errors "errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

type visibilityUserRepo struct {
	svc_contracts.UserRepository
	user *svc_contracts.User
	err  error
}

func (r *visibilityUserRepo) GetByID(context.Context, int64) (*svc_contracts.User, error) {
	return r.user, r.err
}

type visibilitySubRepo struct {
	svc_contracts.UserSubscriptionRepository
	subscriptions []svc_contracts.UserSubscription
	err           error
	calls         int
}

func (r *visibilitySubRepo) ListActiveByUserID(_ context.Context, userID int64) ([]svc_contracts.UserSubscription, error) {
	r.calls++
	// Match the repository's active-status and expiry predicates.
	active := make([]svc_contracts.UserSubscription, 0)
	for _, sub := range r.subscriptions {
		if sub.UserID == userID && sub.IsActive() {
			active = append(active, sub)
		}
	}
	return active, r.err
}

type visibilityGroupRepo struct {
	svc_contracts.GroupRepository
	groups []svc_contracts.Group
}

func (r *visibilityGroupRepo) ListActive(context.Context) ([]svc_contracts.Group, error) {
	return r.groups, nil
}

func TestGetUserGroupVisibilityIncludesActiveSubscriptions(t *testing.T) {
	for _, restricted := range []bool{false, true} {
		t.Run(map[bool]string{false: "unrestricted", true: "restricted"}[restricted], func(t *testing.T) {
			now := time.Now()
			subs := &visibilitySubRepo{subscriptions: []svc_contracts.UserSubscription{
				{UserID: 1, GroupID: 42, Status: svc_contracts.SubscriptionStatusActive, ExpiresAt: now.Add(time.Hour)},
				{UserID: 1, GroupID: 43, Status: svc_contracts.SubscriptionStatusActive, ExpiresAt: now.Add(-time.Hour)},
				{UserID: 1, GroupID: 44, Status: "expired", ExpiresAt: now.Add(time.Hour)},
				{UserID: 2, GroupID: 45, Status: svc_contracts.SubscriptionStatusActive, ExpiresAt: now.Add(time.Hour)},
			}}
			svc := &svc_identity.APIKeyService{
				UserRepo:          &visibilityUserRepo{user: &svc_contracts.User{ID: 1, AllowedGroups: []int64{7}, RestrictPublicGroups: restricted}},
				UserSubRepo:       subs,
				InternalGroupRepo: &visibilityGroupRepo{groups: []svc_contracts.Group{{ID: 42, IsExclusive: true, SubscriptionType: "subscription"}}},
			}
			available, err := svc.GetAvailableGroups(context.Background(), 1)
			require.NoError(t, err)
			require.Len(t, available, 1)
			visible, restrict, err := svc.GetUserGroupVisibility(context.Background(), 1)
			require.NoError(t, err)
			require.Equal(t, restricted, restrict)
			require.Equal(t, map[int64]struct{}{7: {}, 42: {}}, visible)
			require.Contains(t, visible, available[0].ID, "a subscribed group that can be bound must be visible")
		})
	}
}

func TestGetUserGroupVisibilityEmptyAndErrors(t *testing.T) {
	failure := errors.New("repository unavailable")
	for _, tc := range []struct {
		name            string
		userErr, subErr error
	}{
		{name: "empty"}, {name: "user failure", userErr: failure}, {name: "subscription failure", subErr: failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			subs := &visibilitySubRepo{err: tc.subErr}
			svc := &svc_identity.APIKeyService{UserRepo: &visibilityUserRepo{user: &svc_contracts.User{ID: 1}, err: tc.userErr}, UserSubRepo: subs}
			got, _, err := svc.GetUserGroupVisibility(context.Background(), 1)
			if tc.userErr != nil || tc.subErr != nil {
				require.ErrorIs(t, err, failure)
				require.Nil(t, got, "repository failures must not become anonymous visibility")
			} else {
				require.NoError(t, err)
				require.NotNil(t, got, "an empty logged-in user must not become anonymous")
				require.Empty(t, got)
			}
			if tc.userErr != nil {
				require.Zero(t, subs.calls)
			}
		})
	}
}
