//go:build unit

package administration_test

import (
	context "context"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	http "net/http"
	testing "testing"
)

func TestAdminService_CreateGroup_RejectsEmptyEnabledModelAllowlist(t *testing.T) {
	repo := &groupRepoStubForAdmin{createID: 51}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:           "allowlist-empty-group",
		Platform:       svc_contracts.PlatformOpenAI,
		RateMultiplier: 1,
		ModelAllowlist: svc_contracts.GroupModelAllowlist{Enabled: true},
	})

	require.Error(t, err)
	appErr := infraerrors.FromError(err)
	require.Equal(t, int32(http.StatusBadRequest), appErr.Code)
	require.Equal(t, "INVALID_MODEL_ALLOWLIST", appErr.Reason)
	require.Nil(t, repo.created, "拒绝时不得落库")
}

func TestAdminService_CreateGroup_AcceptsInteriorAllowlistWildcard(t *testing.T) {
	repo := &groupRepoStubForAdmin{createID: 51}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:           "allowlist-wildcard-group",
		Platform:       svc_contracts.PlatformOpenAI,
		RateMultiplier: 1,
		ModelAllowlist: svc_contracts.GroupModelAllowlist{Enabled: true, Models: []string{"gpt-*-5.4"}},
	})

	require.NoError(t, err)
	require.NotNil(t, repo.created)
	require.Equal(t, []string{"gpt-*-5.4"}, repo.created.ModelAllowlist.Models)
}

func TestAdminService_CreateGroup_NormalizesModelAllowlist(t *testing.T) {
	repo := &groupRepoStubForAdmin{createID: 52}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:           "allowlist-normalized-group",
		Platform:       svc_contracts.PlatformOpenAI,
		RateMultiplier: 1,
		ModelAllowlist: svc_contracts.GroupModelAllowlist{
			Enabled: true,
			Models:  []string{" gpt-5.4 ", "GPT-5.4", "claude-*", "  "},
		},
	})

	require.NoError(t, err)
	require.NotNil(t, repo.created)
	require.True(t, repo.created.ModelAllowlist.Enabled)
	require.Equal(t, []string{"gpt-5.4", "claude-*"}, repo.created.ModelAllowlist.Models)
}

func TestAdminService_UpdateGroup_RejectsEmptyEnabledModelAllowlist(t *testing.T) {
	existing := &svc_contracts.Group{ID: 1, Name: "existing", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive}
	repo := &groupRepoStubForAdmin{getByID: existing}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
		ModelAllowlist: &svc_contracts.GroupModelAllowlist{Enabled: true},
	})

	require.Error(t, err)
	appErr := infraerrors.FromError(err)
	require.Equal(t, int32(http.StatusBadRequest), appErr.Code)
	require.Equal(t, "INVALID_MODEL_ALLOWLIST", appErr.Reason)
	require.Nil(t, repo.updated, "拒绝时不得落库")
}

func TestAdminService_UpdateGroup_AcceptsInteriorAllowlistWildcard(t *testing.T) {
	existing := &svc_contracts.Group{ID: 1, Name: "existing", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive}
	repo := &groupRepoStubForAdmin{getByID: existing}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
		ModelAllowlist: &svc_contracts.GroupModelAllowlist{Enabled: true, Models: []string{"foo-*bar"}},
	})

	require.NoError(t, err)
	require.NotNil(t, repo.updated)
	require.Equal(t, []string{"foo-*bar"}, repo.updated.ModelAllowlist.Models)
}

func TestAdminService_UpdateGroup_NormalizesAndResetsModelAllowlist(t *testing.T) {
	existing := &svc_contracts.Group{
		ID: 1, Name: "existing", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive,
		ModelAllowlist: svc_contracts.GroupModelAllowlist{Enabled: true, Models: []string{"gpt-5.4"}},
	}
	repo := &groupRepoStubForAdmin{getByID: existing}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	// 归一化：按小写去重保序（保留首次出现的原始拼写）。
	updated := svc_contracts.GroupModelAllowlist{Enabled: true, Models: []string{" GPT-5.4 ", "claude-*"}}
	_, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{ModelAllowlist: &updated})
	require.NoError(t, err)
	require.NotNil(t, repo.updated)
	require.Equal(t, []string{"GPT-5.4", "claude-*"}, repo.updated.ModelAllowlist.Models)

	// 关闭且清空条目也应被接受（关闭白名单）。
	repo.updated = nil
	disabled := svc_contracts.GroupModelAllowlist{Enabled: false}
	_, err = svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{ModelAllowlist: &disabled})
	require.NoError(t, err)
	require.NotNil(t, repo.updated)
	require.False(t, repo.updated.ModelAllowlist.Enabled)
	require.Empty(t, repo.updated.ModelAllowlist.Models)
}
