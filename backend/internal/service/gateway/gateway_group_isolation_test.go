//go:build unit

package gateway_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestIsAccountInGroup(t *testing.T) {
	svc := &svc_gateway.GatewayService{}
	groupID100 := int64(100)
	groupID200 := int64(200)

	tests := []struct {
		name     string
		account  *svc_contracts.Account
		groupID  *int64
		expected bool
	}{
		// groupID == nil（无分组 API Key）
		{
			"nil_groupID_ungrouped_account_nil_groups",
			&svc_contracts.Account{ID: 1, AccountGroups: nil},
			nil, true,
		},
		{
			"nil_groupID_ungrouped_account_empty_slice",
			&svc_contracts.Account{ID: 2, AccountGroups: []svc_administration.AccountGroup{}},
			nil, true,
		},
		{
			"nil_groupID_grouped_account_single",
			&svc_contracts.Account{ID: 3, AccountGroups: []svc_administration.AccountGroup{{GroupID: 100}}},
			nil, false,
		},
		{
			"nil_groupID_grouped_account_multiple",
			&svc_contracts.Account{ID: 4, AccountGroups: []svc_administration.AccountGroup{{GroupID: 100}, {GroupID: 200}}},
			nil, false,
		},
		// groupID != nil（有分组 API Key）
		{
			"with_groupID_account_in_group",
			&svc_contracts.Account{ID: 5, AccountGroups: []svc_administration.AccountGroup{{GroupID: 100}}},
			&groupID100, true,
		},
		{
			"with_groupID_account_not_in_group",
			&svc_contracts.Account{ID: 6, AccountGroups: []svc_administration.AccountGroup{{GroupID: 200}}},
			&groupID100, false,
		},
		{
			"with_groupID_ungrouped_account",
			&svc_contracts.Account{ID: 7, AccountGroups: nil},
			&groupID100, false,
		},
		{
			"with_groupID_multi_group_account_match_one",
			&svc_contracts.Account{ID: 8, AccountGroups: []svc_administration.AccountGroup{{GroupID: 100}, {GroupID: 200}}},
			&groupID200, true,
		},
		{
			"with_groupID_multi_group_account_no_match",
			&svc_contracts.Account{ID: 9, AccountGroups: []svc_administration.AccountGroup{{GroupID: 300}, {GroupID: 400}}},
			&groupID100, false,
		},
		// 防御性边界
		{
			"nil_account_nil_groupID",
			nil,
			nil, false,
		},
		{
			"nil_account_with_groupID",
			nil,
			&groupID100, false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := svc.IsAccountInGroup(tt.account, tt.groupID)
			require.Equal(t, tt.expected, got, "isAccountInGroup 结果不符预期")
		})
	}
}

// groupAwareMockAccountRepo 嵌入 mockAccountRepoForPlatform，覆写分组隔离相关方法。
// allAccounts 存储所有账号，分组查询方法按 AccountGroups 字段进行真实过滤。
type groupAwareMockAccountRepo struct {
	*mockAccountRepoForPlatform
	allAccounts []svc_contracts.Account
}

// ListSchedulableUngroupedByPlatform 仅返回未分组账号（AccountGroups 为空）
func (m *groupAwareMockAccountRepo) ListSchedulableUngroupedByPlatform(ctx context.Context, platform string) ([]svc_contracts.Account, error) {
	var result []svc_contracts.Account
	for _, acc := range m.allAccounts {
		if acc.Platform == platform && acc.IsSchedulable() && len(acc.AccountGroups) == 0 {
			result = append(result, acc)
		}
	}
	return result, nil
}

// ListSchedulableUngroupedByPlatforms 仅返回未分组账号（多平台版本）
func (m *groupAwareMockAccountRepo) ListSchedulableUngroupedByPlatforms(ctx context.Context, platforms []string) ([]svc_contracts.Account, error) {
	platformSet := make(map[string]bool, len(platforms))
	for _, p := range platforms {
		platformSet[p] = true
	}
	var result []svc_contracts.Account
	for _, acc := range m.allAccounts {
		if platformSet[acc.Platform] && acc.IsSchedulable() && len(acc.AccountGroups) == 0 {
			result = append(result, acc)
		}
	}
	return result, nil
}

// ListSchedulableByGroupIDAndPlatform 返回属于指定分组的账号
func (m *groupAwareMockAccountRepo) ListSchedulableByGroupIDAndPlatform(ctx context.Context, groupID int64, platform string) ([]svc_contracts.Account, error) {
	var result []svc_contracts.Account
	for _, acc := range m.allAccounts {
		if acc.Platform == platform && acc.IsSchedulable() && accountBelongsToGroup(acc, groupID) {
			result = append(result, acc)
		}
	}
	return result, nil
}

// ListSchedulableByGroupIDAndPlatforms 返回属于指定分组的账号（多平台版本）
func (m *groupAwareMockAccountRepo) ListSchedulableByGroupIDAndPlatforms(ctx context.Context, groupID int64, platforms []string) ([]svc_contracts.Account, error) {
	platformSet := make(map[string]bool, len(platforms))
	for _, p := range platforms {
		platformSet[p] = true
	}
	var result []svc_contracts.Account
	for _, acc := range m.allAccounts {
		if platformSet[acc.Platform] && acc.IsSchedulable() && accountBelongsToGroup(acc, groupID) {
			result = append(result, acc)
		}
	}
	return result, nil
}

// accountBelongsToGroup 检查账号是否属于指定分组
func accountBelongsToGroup(acc svc_contracts.Account, groupID int64) bool {
	for _, ag := range acc.AccountGroups {
		if ag.GroupID == groupID {
			return true
		}
	}
	return false
}

// Verify interface implementation
var _ svc_contracts.AccountRepository = (*groupAwareMockAccountRepo)(nil)

// newGroupAwareMockRepo 创建分组感知的 mock repo
func newGroupAwareMockRepo(accounts []svc_contracts.Account) *groupAwareMockAccountRepo {
	byID := make(map[int64]*svc_contracts.Account, len(accounts))
	for i := range accounts {
		byID[accounts[i].ID] = &accounts[i]
	}
	return &groupAwareMockAccountRepo{
		mockAccountRepoForPlatform: &mockAccountRepoForPlatform{
			accounts:     accounts,
			accountsByID: byID,
		},
		allAccounts: accounts,
	}
}

func TestGroupIsolation_UngroupedKey_ShouldNotScheduleGroupedAccounts(t *testing.T) {
	// 场景：无分组 API Key（groupID=nil），池中只有已分组账号 → 应返回错误
	ctx := context.Background()

	accounts := []svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformOpenAI, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true,
			AccountGroups: []svc_administration.AccountGroup{{GroupID: 100}}},
		{ID: 2, Platform: svc_contracts.PlatformOpenAI, Priority: 2, Status: svc_contracts.StatusActive, Schedulable: true,
			AccountGroups: []svc_administration.AccountGroup{{GroupID: 200}}},
	}
	repo := newGroupAwareMockRepo(accounts)
	cache := &mockGatewayCacheForPlatform{}

	svc := &svc_gateway.GatewayService{
		InternalAccountRepo: repo,
		Cache:               cache,
		Cfg:                 testConfig(),
	}

	acc, err := svc.SelectAccountForModelWithPlatform(ctx, nil, "", "", nil, svc_contracts.PlatformOpenAI)
	require.Error(t, err, "无分组 Key 不应调度到已分组账号")
	require.Nil(t, acc)
}

func TestGroupIsolation_GroupedKey_ShouldNotScheduleUngroupedAccounts(t *testing.T) {
	// 场景：有分组 API Key（groupID=100），池中只有未分组账号 → 应返回错误
	ctx := context.Background()
	groupID := int64(100)

	accounts := []svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformOpenAI, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true,
			AccountGroups: nil},
		{ID: 2, Platform: svc_contracts.PlatformOpenAI, Priority: 2, Status: svc_contracts.StatusActive, Schedulable: true,
			AccountGroups: []svc_administration.AccountGroup{}},
	}
	repo := newGroupAwareMockRepo(accounts)
	cache := &mockGatewayCacheForPlatform{}

	svc := &svc_gateway.GatewayService{
		InternalAccountRepo: repo,
		Cache:               cache,
		Cfg:                 testConfig(),
	}

	acc, err := svc.SelectAccountForModelWithPlatform(ctx, &groupID, "", "", nil, svc_contracts.PlatformOpenAI)
	require.Error(t, err, "有分组 Key 不应调度到未分组账号")
	require.Nil(t, acc)
}

func TestGroupIsolation_UngroupedKey_ShouldOnlyScheduleUngroupedAccounts(t *testing.T) {
	// 场景：无分组 API Key（groupID=nil），池中有未分组和已分组账号 → 应只选中未分组的
	ctx := context.Background()

	accounts := []svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformOpenAI, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true,
			AccountGroups: []svc_administration.AccountGroup{{GroupID: 100}}}, // 已分组，不应被选中
		{ID: 2, Platform: svc_contracts.PlatformOpenAI, Priority: 2, Status: svc_contracts.StatusActive, Schedulable: true,
			AccountGroups: nil}, // 未分组，应被选中
		{ID: 3, Platform: svc_contracts.PlatformOpenAI, Priority: 3, Status: svc_contracts.StatusActive, Schedulable: true,
			AccountGroups: []svc_administration.AccountGroup{{GroupID: 200}}}, // 已分组，不应被选中
	}
	repo := newGroupAwareMockRepo(accounts)
	cache := &mockGatewayCacheForPlatform{}

	svc := &svc_gateway.GatewayService{
		InternalAccountRepo: repo,
		Cache:               cache,
		Cfg:                 testConfig(),
	}

	acc, err := svc.SelectAccountForModelWithPlatform(ctx, nil, "", "", nil, svc_contracts.PlatformOpenAI)
	require.NoError(t, err, "应成功调度未分组账号")
	require.NotNil(t, acc)
	require.Equal(t, int64(2), acc.ID, "应选中未分组的账号 ID=2")
}

func TestGroupIsolation_GroupedKey_ShouldOnlyScheduleMatchingGroupAccounts(t *testing.T) {
	// 场景：有分组 API Key（groupID=100），池中有未分组和多个分组账号 → 应只选中分组 100 内的
	ctx := context.Background()
	groupID := int64(100)

	accounts := []svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformOpenAI, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true,
			AccountGroups: nil}, // 未分组，不应被选中
		{ID: 2, Platform: svc_contracts.PlatformOpenAI, Priority: 2, Status: svc_contracts.StatusActive, Schedulable: true,
			AccountGroups: []svc_administration.AccountGroup{{GroupID: 200}}}, // 属于分组 200，不应被选中
		{ID: 3, Platform: svc_contracts.PlatformOpenAI, Priority: 3, Status: svc_contracts.StatusActive, Schedulable: true,
			AccountGroups: []svc_administration.AccountGroup{{GroupID: 100}}}, // 属于分组 100，应被选中
	}
	repo := newGroupAwareMockRepo(accounts)
	cache := &mockGatewayCacheForPlatform{}

	svc := &svc_gateway.GatewayService{
		InternalAccountRepo: repo,
		Cache:               cache,
		Cfg:                 testConfig(),
	}

	acc, err := svc.SelectAccountForModelWithPlatform(ctx, &groupID, "", "", nil, svc_contracts.PlatformOpenAI)
	require.NoError(t, err, "应成功调度分组内账号")
	require.NotNil(t, acc)
	require.Equal(t, int64(3), acc.ID, "应选中分组 100 内的账号 ID=3")
}

func TestGroupIsolation_SimpleMode_SkipsGroupIsolation(t *testing.T) {
	// SimpleMode 应跳过分组隔离，使用 ListSchedulableByPlatform 返回所有账号。
	// 测试非 useMixed 路径（platform=openai，不会触发 mixed 调度逻辑）。
	ctx := context.Background()

	// 混合未分组和已分组账号，SimpleMode 下应全部可调度
	accounts := []svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformOpenAI, Priority: 2, Status: svc_contracts.StatusActive, Schedulable: true,
			AccountGroups: []svc_administration.AccountGroup{{GroupID: 100}}}, // 已分组
		{ID: 2, Platform: svc_contracts.PlatformOpenAI, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true,
			AccountGroups: nil}, // 未分组
	}

	// 使用基础 mock（ListSchedulableByPlatform 返回所有匹配平台的账号，不做分组过滤）
	byID := make(map[int64]*svc_contracts.Account, len(accounts))
	for i := range accounts {
		byID[accounts[i].ID] = &accounts[i]
	}
	repo := &mockAccountRepoForPlatform{
		accounts:     accounts,
		accountsByID: byID,
	}
	cache := &mockGatewayCacheForPlatform{}

	svc := &svc_gateway.GatewayService{
		InternalAccountRepo: repo,
		Cache:               cache,
		Cfg:                 &config.Config{RunMode: config.RunModeSimple},
	}

	// groupID=nil 时，SimpleMode 应使用 ListSchedulableByPlatform（不过滤分组）
	acc, err := svc.SelectAccountForModelWithPlatform(ctx, nil, "", "", nil, svc_contracts.PlatformOpenAI)
	require.NoError(t, err, "SimpleMode 应跳过分组隔离直接返回账号")
	require.NotNil(t, acc)
	// 应选择优先级最高的账号（Priority=1, ID=2），即使它未分组
	require.Equal(t, int64(2), acc.ID, "SimpleMode 应按优先级选择，不考虑分组")
}

func TestGroupIsolation_SimpleMode_GroupedAccountAlsoSchedulable(t *testing.T) {
	// SimpleMode + groupID=nil 时，已分组账号也应该可被调度
	ctx := context.Background()

	// 只有已分组账号，在 standard 模式下 groupID=nil 会报错，但 simple 模式应正常
	accounts := []svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformOpenAI, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true,
			AccountGroups: []svc_administration.AccountGroup{{GroupID: 100}}},
	}

	byID := make(map[int64]*svc_contracts.Account, len(accounts))
	for i := range accounts {
		byID[accounts[i].ID] = &accounts[i]
	}
	repo := &mockAccountRepoForPlatform{
		accounts:     accounts,
		accountsByID: byID,
	}
	cache := &mockGatewayCacheForPlatform{}

	svc := &svc_gateway.GatewayService{
		InternalAccountRepo: repo,
		Cache:               cache,
		Cfg:                 &config.Config{RunMode: config.RunModeSimple},
	}

	acc, err := svc.SelectAccountForModelWithPlatform(ctx, nil, "", "", nil, svc_contracts.PlatformOpenAI)
	require.NoError(t, err, "SimpleMode 下已分组账号也应可调度")
	require.NotNil(t, acc)
	require.Equal(t, int64(1), acc.ID, "SimpleMode 应能调度已分组账号")
}
