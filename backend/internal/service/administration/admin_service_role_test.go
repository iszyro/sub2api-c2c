//go:build unit

package administration_test

import (
	context "context"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	http "net/http"
	testing "testing"
)

func TestAdminService_CreateUser_WithAdminRole(t *testing.T) {
	repo := &userRepoStub{nextID: 30}
	svc := &svc_administration.AdminServiceImpl{UserRepo: repo}

	user, err := svc.CreateUser(context.Background(), &svc_contracts.CreateUserInput{
		Email:    "admin@test.com",
		Password: "strong-pass",
		Role:     svc_contracts.RoleAdmin,
	})
	require.NoError(t, err)
	require.Equal(t, svc_contracts.RoleAdmin, user.Role)
}

func TestAdminService_CreateUser_DefaultsToUserRole(t *testing.T) {
	repo := &userRepoStub{nextID: 31}
	svc := &svc_administration.AdminServiceImpl{UserRepo: repo}

	user, err := svc.CreateUser(context.Background(), &svc_contracts.CreateUserInput{
		Email:    "plain@test.com",
		Password: "strong-pass",
	})
	require.NoError(t, err)
	require.Equal(t, svc_contracts.RoleUser, user.Role)
}

func TestAdminService_CreateUser_InvalidRoleRejected(t *testing.T) {
	repo := &userRepoStub{nextID: 32}
	svc := &svc_administration.AdminServiceImpl{UserRepo: repo}

	_, err := svc.CreateUser(context.Background(), &svc_contracts.CreateUserInput{
		Email:    "bad@test.com",
		Password: "strong-pass",
		Role:     "superuser",
	})
	require.Error(t, err)
	require.Empty(t, repo.created, "非法角色不应写入用户")
}

func TestAdminService_UpdateUser_PromoteToAdmin(t *testing.T) {
	base := &userRepoStub{user: &svc_contracts.User{ID: 42, Email: "u@example.com", Role: svc_contracts.RoleUser}}
	repo := &rpmUserRepoStub{userRepoStub: base}
	invalidator := &authCacheInvalidatorStub{}
	svc := &svc_administration.AdminServiceImpl{
		UserRepo:             repo,
		RedeemCodeRepo:       &redeemRepoStub{},
		AuthCacheInvalidator: invalidator,
	}

	updated, err := svc.UpdateUser(context.Background(), 42, &svc_contracts.UpdateUserInput{Role: svc_contracts.RoleAdmin})
	require.NoError(t, err)
	require.Equal(t, svc_contracts.RoleAdmin, updated.Role)
	require.Equal(t, []int64{42}, invalidator.userIDs, "角色变更应失效认证缓存")
}

func TestAdminService_UpdateUser_RoleOmittedKeepsExisting(t *testing.T) {
	base := &userRepoStub{user: &svc_contracts.User{ID: 42, Email: "u@example.com", Role: svc_contracts.RoleAdmin}}
	repo := &rpmUserRepoStub{userRepoStub: base}
	svc := &svc_administration.AdminServiceImpl{UserRepo: repo, RedeemCodeRepo: &redeemRepoStub{}}

	newName := "renamed"
	updated, err := svc.UpdateUser(context.Background(), 42, &svc_contracts.UpdateUserInput{Username: &newName})
	require.NoError(t, err)
	require.Equal(t, svc_contracts.RoleAdmin, updated.Role, "未提供 role 时不应改变现有角色")
}

func TestAdminService_UpdateUser_InvalidRoleRejected(t *testing.T) {
	base := &userRepoStub{user: &svc_contracts.User{ID: 42, Email: "u@example.com", Role: svc_contracts.RoleUser}}
	repo := &rpmUserRepoStub{userRepoStub: base}
	svc := &svc_administration.AdminServiceImpl{UserRepo: repo, RedeemCodeRepo: &redeemRepoStub{}}

	_, err := svc.UpdateUser(context.Background(), 42, &svc_contracts.UpdateUserInput{Role: "root"})
	require.Error(t, err)
	require.Nil(t, repo.lastUpdated, "非法角色不应触发持久化")
}

// roleGuardUserRepoStub 在 rpmUserRepoStub 之上提供可控的管理员计数，
// 用于测试"最后一个管理员不可降级"守卫。
type roleGuardUserRepoStub struct {
	*rpmUserRepoStub
	adminTotal int64
	listCalls  int
}

func (s *roleGuardUserRepoStub) ListWithFilters(_ context.Context, _ pagination.PaginationParams, _ svc_contracts.UserListFilters) ([]svc_contracts.User, *pagination.PaginationResult, error) {
	s.listCalls++
	return nil, &pagination.PaginationResult{Total: s.adminTotal}, nil
}

func TestAdminService_UpdateUser_DemoteLastAdminRejected(t *testing.T) {
	base := &userRepoStub{user: &svc_contracts.User{ID: 42, Email: "a@example.com", Role: svc_contracts.RoleAdmin}}
	repo := &roleGuardUserRepoStub{rpmUserRepoStub: &rpmUserRepoStub{userRepoStub: base}, adminTotal: 1}
	svc := &svc_administration.AdminServiceImpl{UserRepo: repo, RedeemCodeRepo: &redeemRepoStub{}}

	_, err := svc.UpdateUser(context.Background(), 42, &svc_contracts.UpdateUserInput{Role: svc_contracts.RoleUser})
	require.Error(t, err)
	require.Contains(t, err.Error(), "last admin")
	require.Nil(t, repo.lastUpdated, "最后一个管理员不应被降级持久化")
	require.Equal(t, 1, repo.listCalls, "降级路径应触发管理员计数")
}

func TestAdminService_UpdateUser_DemoteAdminAllowedWhenOthersExist(t *testing.T) {
	base := &userRepoStub{user: &svc_contracts.User{ID: 42, Email: "a@example.com", Role: svc_contracts.RoleAdmin}}
	repo := &roleGuardUserRepoStub{rpmUserRepoStub: &rpmUserRepoStub{userRepoStub: base}, adminTotal: 2}
	invalidator := &authCacheInvalidatorStub{}
	svc := &svc_administration.AdminServiceImpl{
		UserRepo:             repo,
		RedeemCodeRepo:       &redeemRepoStub{},
		AuthCacheInvalidator: invalidator,
	}

	updated, err := svc.UpdateUser(context.Background(), 42, &svc_contracts.UpdateUserInput{Role: svc_contracts.RoleUser})
	require.NoError(t, err)
	require.Equal(t, svc_contracts.RoleUser, updated.Role)
	require.NotNil(t, repo.lastUpdated)
	require.Equal(t, svc_contracts.RoleUser, repo.lastUpdated.Role, "存在其他管理员时允许降级")
}

func TestAdminService_UpdateUser_PromoteDoesNotCountAdmins(t *testing.T) {
	base := &userRepoStub{user: &svc_contracts.User{ID: 42, Email: "u@example.com", Role: svc_contracts.RoleUser}}
	repo := &roleGuardUserRepoStub{rpmUserRepoStub: &rpmUserRepoStub{userRepoStub: base}, adminTotal: 1}
	svc := &svc_administration.AdminServiceImpl{
		UserRepo:             repo,
		RedeemCodeRepo:       &redeemRepoStub{},
		AuthCacheInvalidator: &authCacheInvalidatorStub{},
	}

	updated, err := svc.UpdateUser(context.Background(), 42, &svc_contracts.UpdateUserInput{Role: svc_contracts.RoleAdmin})
	require.NoError(t, err)
	require.Equal(t, svc_contracts.RoleAdmin, updated.Role)
	require.Equal(t, 0, repo.listCalls, "升级路径不应触发管理员计数")
}

func TestAdminService_UpdateUser_AdminGuardsAreClientErrors(t *testing.T) {
	base := &userRepoStub{user: &svc_contracts.User{ID: 42, Email: "a@example.com", Role: svc_contracts.RoleAdmin}}
	repo := &roleGuardUserRepoStub{rpmUserRepoStub: &rpmUserRepoStub{userRepoStub: base}, adminTotal: 1}
	svc := &svc_administration.AdminServiceImpl{UserRepo: repo, RedeemCodeRepo: &redeemRepoStub{}}

	_, err := svc.UpdateUser(context.Background(), 42, &svc_contracts.UpdateUserInput{Status: svc_contracts.StatusDisabled})
	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	require.Equal(t, "ADMIN_DISABLE_FORBIDDEN", infraerrors.Reason(err))

	_, err = svc.UpdateUser(context.Background(), 42, &svc_contracts.UpdateUserInput{Role: svc_contracts.RoleUser})
	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	require.Equal(t, "LAST_ADMIN_DEMOTE_FORBIDDEN", infraerrors.Reason(err))
	require.Nil(t, repo.lastUpdated)
}
