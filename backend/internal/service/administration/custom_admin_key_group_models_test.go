//go:build unit

package administration_test

import (
	context "context"
	errors "errors"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	strings "strings"
	testing "testing"
)

type scopedGroupModelsRepo struct {
	svc_contracts.GroupRepository
	config svc_contracts.GroupModelAllowlist
	writes int
	err    error
}

func (r *scopedGroupModelsRepo) ScopedAdminUpdateGroupModels(_ context.Context, id int64, cfg svc_contracts.GroupModelAllowlist) (*svc_contracts.Group, error) {
	r.writes++
	r.config = cfg
	return &svc_contracts.Group{ID: id, ModelAllowlist: cfg}, r.err
}

func TestScopedAdminGroupModelsNormalizeAndInvalidateOnlyOnSuccess(t *testing.T) {
	repo := &scopedGroupModelsRepo{}
	cache := &authCacheInvalidatorStub{}
	s := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo, AuthCacheInvalidator: cache}
	cfg := svc_contracts.GroupModelAllowlist{Enabled: true, Models: []string{" second ", "first", "second"}}
	g, err := s.ScopedAdminUpdateGroupModels(context.Background(), 2, cfg)
	require.NoError(t, err)
	require.Equal(t, []string{"second", "first"}, g.ModelAllowlist.Models)
	require.Equal(t, []int64{2}, cache.groupIDs)
	repo.err = errors.New("提交失败")
	_, err = s.ScopedAdminUpdateGroupModels(context.Background(), 3, cfg)
	require.Error(t, err)
	require.Equal(t, []int64{2}, cache.groupIDs, "仓储失败不得提前清理缓存")
	writes := repo.writes
	_, err = s.ScopedAdminUpdateGroupModels(context.Background(), 2, svc_contracts.GroupModelAllowlist{Enabled: true})
	require.Error(t, err, "上游禁止启用空白名单，不能变成仅展示配置")
	for _, models := range [][]string{{""}, {"   "}, {strings.Repeat("x", 513)}, make([]string, 1025)} {
		_, err = s.ScopedAdminUpdateGroupModels(context.Background(), 2, svc_contracts.GroupModelAllowlist{Models: models})
		require.Error(t, err)
	}
	require.Equal(t, writes, repo.writes, "无效模型必须在写库前拒绝")
}
