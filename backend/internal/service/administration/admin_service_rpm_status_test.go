//go:build unit

package administration_test

import (
	context "context"
	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

type rpmStatusUserRepoStub struct {
	svc_contracts.UserRepository
	user *svc_contracts.User
}

func (s *rpmStatusUserRepoStub) GetByID(_ context.Context, _ int64) (*svc_contracts.User, error) {
	return s.user, nil
}

type rpmStatusAPIKeyRepoStub struct {
	svc_contracts.APIKeyRepository
	keys []svc_contracts.APIKey
}

func (s *rpmStatusAPIKeyRepoStub) ListByUserID(_ context.Context, _ int64, _ pagination.PaginationParams, _ svc_contracts.APIKeyListFilters) ([]svc_contracts.APIKey, *pagination.PaginationResult, error) {
	return s.keys, &pagination.PaginationResult{Total: int64(len(s.keys))}, nil
}

type rpmStatusGroupRepoStub struct {
	svc_contracts.GroupRepository
	groups map[int64]*svc_contracts.Group
}

func (s *rpmStatusGroupRepoStub) GetByIDLite(_ context.Context, id int64) (*svc_contracts.Group, error) {
	return s.groups[id], nil
}

type rpmStatusRateRepoStub struct {
	svc_contracts.UserGroupRateRepository
	overrides map[int64]*int
}

func (s *rpmStatusRateRepoStub) GetRPMOverrideByUserAndGroup(_ context.Context, _, groupID int64) (*int, error) {
	return s.overrides[groupID], nil
}

type rpmStatusCacheStub struct {
	svc_contracts.UserRPMCache
	userUsed  int
	groupUsed map[int64]int
}

func (s *rpmStatusCacheStub) IncrementUserGroupRPM(context.Context, int64, int64) (int, error) {
	return 0, nil
}

func (s *rpmStatusCacheStub) IncrementUserRPM(context.Context, int64) (int, error) {
	return 0, nil
}

func (s *rpmStatusCacheStub) GetUserGroupRPM(_ context.Context, _, groupID int64) (int, error) {
	return s.groupUsed[groupID], nil
}

func (s *rpmStatusCacheStub) GetUserRPM(context.Context, int64) (int, error) {
	return s.userUsed, nil
}

func TestAdminService_GetUserRPMStatus_AggregatesUserAndGroupLimits(t *testing.T) {
	groupOneID := int64(1)
	groupTwoID := int64(2)
	override := 7
	svc := &svc_administration.AdminServiceImpl{
		UserRepo: &rpmStatusUserRepoStub{user: &svc_contracts.User{
			ID:       42,
			RPMLimit: 20,
		}},
		ApiKeyRepo: &rpmStatusAPIKeyRepoStub{keys: []svc_contracts.APIKey{
			{ID: 100, UserID: 42, GroupID: &groupTwoID},
			{ID: 101, UserID: 42, GroupID: &groupOneID},
			{ID: 102, UserID: 42, GroupID: &groupTwoID},
			{ID: 103, UserID: 42},
		}},
		InternalGroupRepo: &rpmStatusGroupRepoStub{groups: map[int64]*svc_contracts.Group{
			groupOneID: {ID: groupOneID, Name: "group-one", RPMLimit: 10},
			groupTwoID: {ID: groupTwoID, Name: "group-two", RPMLimit: 60},
		}},
		InternalUserGroupRateRepo: &rpmStatusRateRepoStub{overrides: map[int64]*int{
			groupTwoID: &override,
		}},
		InternalUserRPMCache: &rpmStatusCacheStub{
			userUsed: 5,
			groupUsed: map[int64]int{
				groupOneID: 3,
				groupTwoID: 4,
			},
		},
	}

	status, err := svc.GetUserRPMStatus(context.Background(), 42)
	require.NoError(t, err)
	require.Equal(t, &svc_contracts.UserRPMStatus{
		UserRPMUsed:  5,
		UserRPMLimit: 20,
		PerGroup: []svc_contracts.UserGroupRPMStatus{
			{GroupID: groupOneID, GroupName: "group-one", Used: 3, Limit: 10, Source: "group"},
			{GroupID: groupTwoID, GroupName: "group-two", Used: 4, Limit: 7, Source: "override"},
		},
	}, status)
}
