//go:build unit

package gateway_test

import (
	context "context"
	errors "errors"
	ctxkey "github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

// mockAccountRepoForGemini Gemini 测试用的 mock
type mockAccountRepoForGemini struct {
	accounts           []svc_contracts.Account
	accountsByID       map[int64]*svc_contracts.Account
	listByGroupFunc    func(ctx context.Context, groupID int64, platforms []string) ([]svc_contracts.Account, error)
	listByPlatformFunc func(ctx context.Context, platforms []string) ([]svc_contracts.Account, error)
}

func (m *mockAccountRepoForGemini) GetByID(ctx context.Context, id int64) (*svc_contracts.Account, error) {
	if acc, ok := m.accountsByID[id]; ok {
		return acc, nil
	}
	return nil, errors.New("account not found")
}

func (m *mockAccountRepoForGemini) GetByIDs(ctx context.Context, ids []int64) ([]*svc_contracts.Account, error) {
	var result []*svc_contracts.Account
	for _, id := range ids {
		if acc, ok := m.accountsByID[id]; ok {
			result = append(result, acc)
		}
	}
	return result, nil
}

func (m *mockAccountRepoForGemini) ExistsByID(ctx context.Context, id int64) (bool, error) {
	if m.accountsByID == nil {
		return false, nil
	}
	_, ok := m.accountsByID[id]
	return ok, nil
}

func (m *mockAccountRepoForGemini) ListSchedulableByPlatform(ctx context.Context, platform string) ([]svc_contracts.Account, error) {
	var result []svc_contracts.Account
	for _, acc := range m.accounts {
		if acc.Platform == platform && acc.IsSchedulable() {
			result = append(result, acc)
		}
	}
	return result, nil
}

func (m *mockAccountRepoForGemini) ListSchedulableByGroupIDAndPlatform(ctx context.Context, groupID int64, platform string) ([]svc_contracts.Account, error) {
	// 测试时不区分 groupID，直接按 platform 过滤
	return m.ListSchedulableByPlatform(ctx, platform)
}

// Stub methods to implement AccountRepository interface
func (m *mockAccountRepoForGemini) Create(ctx context.Context, account *svc_contracts.Account) error {
	return nil
}

func (m *mockAccountRepoForGemini) GetByCRSAccountID(ctx context.Context, crsAccountID string) (*svc_contracts.Account, error) {
	return nil, nil
}

func (m *mockAccountRepoForGemini) FindByExtraField(ctx context.Context, key string, value any) ([]svc_contracts.Account, error) {
	return nil, nil
}

func (m *mockAccountRepoForGemini) ListCRSAccountIDs(ctx context.Context) (map[string]int64, error) {
	return nil, nil
}

func (m *mockAccountRepoForGemini) Update(ctx context.Context, account *svc_contracts.Account) error {
	return nil
}

func (m *mockAccountRepoForGemini) Delete(ctx context.Context, id int64) error { return nil }

func (m *mockAccountRepoForGemini) List(ctx context.Context, params pagination.PaginationParams) ([]svc_contracts.Account, *pagination.PaginationResult, error) {
	return nil, nil, nil
}

func (m *mockAccountRepoForGemini) ListWithFilters(ctx context.Context, params pagination.PaginationParams, platform, accountType, status, search string, groupID int64, privacyMode string) ([]svc_contracts.Account, *pagination.PaginationResult, error) {
	return nil, nil, nil
}

func (m *mockAccountRepoForGemini) ListAllWithFilters(ctx context.Context, platform, accountType, status, search string, groupID int64, privacyMode string) ([]svc_contracts.Account, error) {
	return nil, nil
}

func (m *mockAccountRepoForGemini) ListByGroup(ctx context.Context, groupID int64) ([]svc_contracts.Account, error) {
	return nil, nil
}

func (m *mockAccountRepoForGemini) ListActive(ctx context.Context) ([]svc_contracts.Account, error) {
	return nil, nil
}

func (m *mockAccountRepoForGemini) ListByPlatform(ctx context.Context, platform string) ([]svc_contracts.Account, error) {
	return nil, nil
}

func (m *mockAccountRepoForGemini) UpdateLastUsed(ctx context.Context, id int64) error { return nil }

func (m *mockAccountRepoForGemini) BatchUpdateLastUsed(ctx context.Context, updates map[int64]time.Time) error {
	return nil
}

func (m *mockAccountRepoForGemini) SetError(ctx context.Context, id int64, errorMsg string) error {
	return nil
}

func (m *mockAccountRepoForGemini) ClearError(ctx context.Context, id int64) error {
	return nil
}

func (m *mockAccountRepoForGemini) SetSchedulable(ctx context.Context, id int64, schedulable bool) error {
	return nil
}

func (m *mockAccountRepoForGemini) AutoPauseExpiredAccounts(ctx context.Context, now time.Time) (int64, error) {
	return 0, nil
}

func (m *mockAccountRepoForGemini) BindGroups(ctx context.Context, accountID int64, groupIDs []int64) error {
	return nil
}

func (m *mockAccountRepoForGemini) ListSchedulable(ctx context.Context) ([]svc_contracts.Account, error) {
	return nil, nil
}

func (m *mockAccountRepoForGemini) ListSchedulableByGroupID(ctx context.Context, groupID int64) ([]svc_contracts.Account, error) {
	return nil, nil
}

func (m *mockAccountRepoForGemini) ListSchedulableByPlatforms(ctx context.Context, platforms []string) ([]svc_contracts.Account, error) {
	if m.listByPlatformFunc != nil {
		return m.listByPlatformFunc(ctx, platforms)
	}
	var result []svc_contracts.Account
	platformSet := make(map[string]bool)
	for _, p := range platforms {
		platformSet[p] = true
	}
	for _, acc := range m.accounts {
		if platformSet[acc.Platform] && acc.IsSchedulable() {
			result = append(result, acc)
		}
	}
	return result, nil
}

func (m *mockAccountRepoForGemini) ListSchedulableByGroupIDAndPlatforms(ctx context.Context, groupID int64, platforms []string) ([]svc_contracts.Account, error) {
	if m.listByGroupFunc != nil {
		return m.listByGroupFunc(ctx, groupID, platforms)
	}
	return m.ListSchedulableByPlatforms(ctx, platforms)
}

func (m *mockAccountRepoForGemini) ListSchedulableUngroupedByPlatform(ctx context.Context, platform string) ([]svc_contracts.Account, error) {
	return m.ListSchedulableByPlatform(ctx, platform)
}

func (m *mockAccountRepoForGemini) ListSchedulableUngroupedByPlatforms(ctx context.Context, platforms []string) ([]svc_contracts.Account, error) {
	return m.ListSchedulableByPlatforms(ctx, platforms)
}

func (m *mockAccountRepoForGemini) ListModelAvailabilityCandidates(ctx context.Context, _ *int64, platforms []string, _ bool) ([]svc_contracts.Account, error) {
	return m.ListSchedulableByPlatforms(ctx, platforms)
}

func (m *mockAccountRepoForGemini) SetRateLimited(ctx context.Context, id int64, resetAt time.Time) error {
	return nil
}

func (m *mockAccountRepoForGemini) SetModelRateLimit(ctx context.Context, id int64, scope string, resetAt time.Time, reason ...string) error {
	return nil
}

func (m *mockAccountRepoForGemini) SetOverloaded(ctx context.Context, id int64, until time.Time) error {
	return nil
}

func (m *mockAccountRepoForGemini) SetTempUnschedulable(ctx context.Context, id int64, until time.Time, reason string) error {
	return nil
}

func (m *mockAccountRepoForGemini) ClearTempUnschedulable(ctx context.Context, id int64) error {
	return nil
}

func (m *mockAccountRepoForGemini) ClearRateLimit(ctx context.Context, id int64) error { return nil }

func (m *mockAccountRepoForGemini) ClearAntigravityQuotaScopes(ctx context.Context, id int64) error {
	return nil
}

func (m *mockAccountRepoForGemini) ClearModelRateLimits(ctx context.Context, id int64) error {
	return nil
}

func (m *mockAccountRepoForGemini) UpdateSessionWindow(ctx context.Context, id int64, start, end *time.Time, status string) error {
	return nil
}

func (m *mockAccountRepoForGemini) UpdateSessionWindowEnd(ctx context.Context, id int64, end time.Time) error {
	return nil
}

func (m *mockAccountRepoForGemini) UpdateExtra(ctx context.Context, id int64, updates map[string]any) error {
	return nil
}

func (m *mockAccountRepoForGemini) BulkUpdate(ctx context.Context, ids []int64, updates svc_contracts.AccountBulkUpdate) (int64, error) {
	return 0, nil
}

func (m *mockAccountRepoForGemini) IncrementQuotaUsed(ctx context.Context, id int64, amount float64) error {
	return nil
}

func (m *mockAccountRepoForGemini) ResetQuotaUsedAndClearRateLimitCooldown(ctx context.Context, id int64) error {
	return nil
}

func (m *mockAccountRepoForGemini) RevertProxyFallback(ctx context.Context, accountID int64) error {
	return nil
}

func (m *mockAccountRepoForGemini) ListShadowsByParent(ctx context.Context, parentID int64) ([]*svc_contracts.Account, error) {
	return nil, nil
}

// Verify interface implementation
var _ svc_contracts.AccountRepository = (*mockAccountRepoForGemini)(nil)

// mockGroupRepoForGemini Gemini 测试用的 group repo mock
type mockGroupRepoForGemini struct {
	groups           map[int64]*svc_contracts.Group
	getByIDCalls     int
	getByIDLiteCalls int
}

func (m *mockGroupRepoForGemini) GetByID(ctx context.Context, id int64) (*svc_contracts.Group, error) {
	m.getByIDCalls++
	if g, ok := m.groups[id]; ok {
		return g, nil
	}
	return nil, errors.New("group not found")
}

func (m *mockGroupRepoForGemini) GetByIDLite(ctx context.Context, id int64) (*svc_contracts.Group, error) {
	m.getByIDLiteCalls++
	if g, ok := m.groups[id]; ok {
		return g, nil
	}
	return nil, errors.New("group not found")
}

// Stub methods to implement GroupRepository interface
func (m *mockGroupRepoForGemini) Create(ctx context.Context, group *svc_contracts.Group) error {
	return nil
}

func (m *mockGroupRepoForGemini) Update(ctx context.Context, group *svc_contracts.Group) error {
	return nil
}

func (m *mockGroupRepoForGemini) Delete(ctx context.Context, id int64) error { return nil }

func (m *mockGroupRepoForGemini) DeleteCascade(ctx context.Context, id int64) ([]int64, error) {
	return nil, nil
}

func (m *mockGroupRepoForGemini) List(ctx context.Context, params pagination.PaginationParams) ([]svc_contracts.Group, *pagination.PaginationResult, error) {
	return nil, nil, nil
}

func (m *mockGroupRepoForGemini) ListWithFilters(ctx context.Context, params pagination.PaginationParams, platform, status, search string, isExclusive *bool) ([]svc_contracts.Group, *pagination.PaginationResult, error) {
	return nil, nil, nil
}

func (m *mockGroupRepoForGemini) ListActive(ctx context.Context) ([]svc_contracts.Group, error) {
	return nil, nil
}

func (m *mockGroupRepoForGemini) ListActiveByPlatform(ctx context.Context, platform string) ([]svc_contracts.Group, error) {
	return nil, nil
}

func (m *mockGroupRepoForGemini) ExistsByName(ctx context.Context, name string) (bool, error) {
	return false, nil
}

func (m *mockGroupRepoForGemini) GetAccountCount(ctx context.Context, groupID int64) (int64, int64, error) {
	return 0, 0, nil
}

func (m *mockGroupRepoForGemini) DeleteAccountGroupsByGroupID(ctx context.Context, groupID int64) (int64, error) {
	return 0, nil
}

func (m *mockGroupRepoForGemini) BindAccountsToGroup(ctx context.Context, groupID int64, accountIDs []int64) error {
	return nil
}

func (m *mockGroupRepoForGemini) GetAccountIDsByGroupIDs(ctx context.Context, groupIDs []int64) ([]int64, error) {
	return nil, nil
}

func (m *mockGroupRepoForGemini) UpdateSortOrders(ctx context.Context, updates []svc_contracts.GroupSortOrderUpdate) error {
	return nil
}

var _ svc_contracts.GroupRepository = (*mockGroupRepoForGemini)(nil)

// mockGatewayCacheForGemini Gemini 测试用的 cache mock
type mockGatewayCacheForGemini struct {
	sessionBindings map[string]int64
	deletedSessions map[string]int
}

func (m *mockGatewayCacheForGemini) GetSessionAccountID(ctx context.Context, groupID int64, sessionHash string) (int64, error) {
	if id, ok := m.sessionBindings[sessionHash]; ok {
		return id, nil
	}
	return 0, errors.New("not found")
}

func (m *mockGatewayCacheForGemini) SetSessionAccountID(ctx context.Context, groupID int64, sessionHash string, accountID int64, ttl time.Duration) error {
	if m.sessionBindings == nil {
		m.sessionBindings = make(map[string]int64)
	}
	m.sessionBindings[sessionHash] = accountID
	return nil
}

func (m *mockGatewayCacheForGemini) RefreshSessionTTL(ctx context.Context, groupID int64, sessionHash string, ttl time.Duration) error {
	return nil
}

func (m *mockGatewayCacheForGemini) DeleteSessionAccountID(ctx context.Context, groupID int64, sessionHash string) error {
	if m.sessionBindings == nil {
		return nil
	}
	if m.deletedSessions == nil {
		m.deletedSessions = make(map[string]int)
	}
	m.deletedSessions[sessionHash]++
	delete(m.sessionBindings, sessionHash)
	return nil
}

func (m *mockGatewayCacheForGemini) SetGrokVideoPendingBilling(_ context.Context, _ string, _ []byte, _ time.Duration) error {
	return nil
}

func (m *mockGatewayCacheForGemini) GetGrokVideoPendingBilling(_ context.Context, _ string) ([]byte, error) {
	return nil, nil
}

func (m *mockGatewayCacheForGemini) ClaimGrokVideoBilled(_ context.Context, _ string, _ time.Duration) (bool, error) {
	return true, nil
}

func (m *mockGatewayCacheForGemini) ReleaseGrokVideoBilled(_ context.Context, _ string) error {
	return nil
}

func (m *mockGatewayCacheForGemini) SetReasoningContent(_ context.Context, _ string, _ string, _ time.Duration) error {
	return nil
}

func (m *mockGatewayCacheForGemini) GetReasoningContent(_ context.Context, _ string) (string, error) {
	return "", svc_gateway.ErrReasoningContentNotFound
}

// TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_GeminiPlatform 测试 Gemini 单平台选择
func TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_GeminiPlatform(t *testing.T) {
	ctx := context.Background()

	repo := &mockAccountRepoForGemini{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformGemini, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},
			{ID: 2, Platform: svc_contracts.PlatformGemini, Priority: 2, Status: svc_contracts.StatusActive, Schedulable: true},
			{ID: 3, Platform: svc_contracts.PlatformAntigravity, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true}, // 应被隔离
		},
		accountsByID: map[int64]*svc_contracts.Account{},
	}
	for i := range repo.accounts {
		repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
	}

	cache := &mockGatewayCacheForGemini{}
	groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	// 无分组时使用 gemini 平台
	acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gemini-2.5-flash", nil)
	require.NoError(t, err)
	require.NotNil(t, acc)
	require.Equal(t, int64(1), acc.ID, "应选择优先级最高的 gemini 账户")
	require.Equal(t, svc_contracts.PlatformGemini, acc.Platform, "无分组时应只返回 gemini 平台账户")
}

func TestGeminiMessagesCompatService_GroupResolution_ReusesContextGroup(t *testing.T) {
	ctx := context.Background()
	groupID := int64(7)
	group := &svc_contracts.Group{
		ID:       groupID,
		Platform: svc_contracts.PlatformGemini,
		Status:   svc_contracts.StatusActive,
		Hydrated: true,
	}
	ctx = context.WithValue(ctx, ctxkey.Group, group)

	repo := &mockAccountRepoForGemini{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformGemini, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},
		},
		accountsByID: map[int64]*svc_contracts.Account{},
	}
	for i := range repo.accounts {
		repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
	}

	cache := &mockGatewayCacheForGemini{}
	groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	acc, err := svc.SelectAccountForModelWithExclusions(ctx, &groupID, "", "gemini-2.5-flash", nil)
	require.NoError(t, err)
	require.NotNil(t, acc)
	require.Equal(t, 0, groupRepo.getByIDCalls)
	require.Equal(t, 0, groupRepo.getByIDLiteCalls)
}

func TestGeminiMessagesCompatService_GroupResolution_UsesLiteFetch(t *testing.T) {
	ctx := context.Background()
	groupID := int64(7)

	repo := &mockAccountRepoForGemini{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformGemini, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},
		},
		accountsByID: map[int64]*svc_contracts.Account{},
	}
	for i := range repo.accounts {
		repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
	}

	cache := &mockGatewayCacheForGemini{}
	groupRepo := &mockGroupRepoForGemini{
		groups: map[int64]*svc_contracts.Group{
			groupID: {ID: groupID, Platform: svc_contracts.PlatformGemini},
		},
	}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	acc, err := svc.SelectAccountForModelWithExclusions(ctx, &groupID, "", "gemini-2.5-flash", nil)
	require.NoError(t, err)
	require.NotNil(t, acc)
	require.Equal(t, 0, groupRepo.getByIDCalls)
	require.Equal(t, 1, groupRepo.getByIDLiteCalls)
}

// TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_AntigravityGroup 测试 antigravity 分组
func TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_AntigravityGroup(t *testing.T) {
	ctx := context.Background()

	repo := &mockAccountRepoForGemini{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformGemini, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},      // 应被隔离
			{ID: 2, Platform: svc_contracts.PlatformAntigravity, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true}, // 应被选择
		},
		accountsByID: map[int64]*svc_contracts.Account{},
	}
	for i := range repo.accounts {
		repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
	}

	cache := &mockGatewayCacheForGemini{}
	groupRepo := &mockGroupRepoForGemini{
		groups: map[int64]*svc_contracts.Group{
			1: {ID: 1, Platform: svc_contracts.PlatformAntigravity},
		},
	}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	groupID := int64(1)
	acc, err := svc.SelectAccountForModelWithExclusions(ctx, &groupID, "", "gemini-2.5-flash", nil)
	require.NoError(t, err)
	require.NotNil(t, acc)
	require.Equal(t, int64(2), acc.ID)
	require.Equal(t, svc_contracts.PlatformAntigravity, acc.Platform, "antigravity 分组应只返回 antigravity 账户")
}

// TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_OAuthPreferred 测试 OAuth 优先
func TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_OAuthPreferred(t *testing.T) {
	ctx := context.Background()

	repo := &mockAccountRepoForGemini{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeAPIKey, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true, LastUsedAt: nil},
			{ID: 2, Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeOAuth, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true, LastUsedAt: nil},
		},
		accountsByID: map[int64]*svc_contracts.Account{},
	}
	for i := range repo.accounts {
		repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
	}

	cache := &mockGatewayCacheForGemini{}
	groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gemini-2.5-flash", nil)
	require.NoError(t, err)
	require.NotNil(t, acc)
	require.Equal(t, int64(2), acc.ID, "同优先级且都未使用时，应优先选择 OAuth 账户")
	require.Equal(t, svc_contracts.AccountTypeOAuth, acc.Type)
}

// TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_NoAvailableAccounts 测试无可用账户
func TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_NoAvailableAccounts(t *testing.T) {
	ctx := context.Background()

	repo := &mockAccountRepoForGemini{
		accounts:     []svc_contracts.Account{},
		accountsByID: map[int64]*svc_contracts.Account{},
	}

	cache := &mockGatewayCacheForGemini{}
	groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gemini-2.5-flash", nil)
	require.Error(t, err)
	require.Nil(t, acc)
	require.Contains(t, err.Error(), "no available")
}

// TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_StickySession 测试粘性会话
func TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_StickySession(t *testing.T) {
	ctx := context.Background()

	t.Run("粘性会话命中-同平台", func(t *testing.T) {
		repo := &mockAccountRepoForGemini{
			accounts: []svc_contracts.Account{
				{ID: 1, Platform: svc_contracts.PlatformGemini, Priority: 2, Status: svc_contracts.StatusActive, Schedulable: true},
				{ID: 2, Platform: svc_contracts.PlatformGemini, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},
			},
			accountsByID: map[int64]*svc_contracts.Account{},
		}
		for i := range repo.accounts {
			repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
		}

		// 注意：缓存键使用 "gemini:" 前缀
		cache := &mockGatewayCacheForGemini{
			sessionBindings: map[string]int64{"gemini:session-123": 1},
		}
		groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

		svc := &svc_gateway.GeminiMessagesCompatService{
			InternalAccountRepo: repo,
			InternalGroupRepo:   groupRepo,
			Cache:               cache,
		}

		acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "session-123", "gemini-2.5-flash", nil)
		require.NoError(t, err)
		require.NotNil(t, acc)
		require.Equal(t, int64(1), acc.ID, "应返回粘性会话绑定的账户")
	})

	t.Run("粘性会话平台不匹配-降级选择", func(t *testing.T) {
		repo := &mockAccountRepoForGemini{
			accounts: []svc_contracts.Account{
				{ID: 1, Platform: svc_contracts.PlatformAntigravity, Priority: 2, Status: svc_contracts.StatusActive, Schedulable: true}, // 粘性会话绑定
				{ID: 2, Platform: svc_contracts.PlatformGemini, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},
			},
			accountsByID: map[int64]*svc_contracts.Account{},
		}
		for i := range repo.accounts {
			repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
		}

		cache := &mockGatewayCacheForGemini{
			sessionBindings: map[string]int64{"gemini:session-123": 1}, // 绑定 antigravity 账户
		}
		groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

		svc := &svc_gateway.GeminiMessagesCompatService{
			InternalAccountRepo: repo,
			InternalGroupRepo:   groupRepo,
			Cache:               cache,
		}

		// 无分组时使用 gemini 平台，粘性会话绑定的 antigravity 账户平台不匹配
		acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "session-123", "gemini-2.5-flash", nil)
		require.NoError(t, err)
		require.NotNil(t, acc)
		require.Equal(t, int64(2), acc.ID, "粘性会话账户平台不匹配，应降级选择 gemini 账户")
		require.Equal(t, svc_contracts.PlatformGemini, acc.Platform)
	})

	t.Run("粘性会话不命中无前缀缓存键", func(t *testing.T) {
		repo := &mockAccountRepoForGemini{
			accounts: []svc_contracts.Account{
				{ID: 1, Platform: svc_contracts.PlatformGemini, Priority: 2, Status: svc_contracts.StatusActive, Schedulable: true},
				{ID: 2, Platform: svc_contracts.PlatformGemini, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},
			},
			accountsByID: map[int64]*svc_contracts.Account{},
		}
		for i := range repo.accounts {
			repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
		}

		// 缓存键没有 "gemini:" 前缀，不应命中
		cache := &mockGatewayCacheForGemini{
			sessionBindings: map[string]int64{"session-123": 1},
		}
		groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

		svc := &svc_gateway.GeminiMessagesCompatService{
			InternalAccountRepo: repo,
			InternalGroupRepo:   groupRepo,
			Cache:               cache,
		}

		acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "session-123", "gemini-2.5-flash", nil)
		require.NoError(t, err)
		require.NotNil(t, acc)
		// 粘性会话未命中，按优先级选择
		require.Equal(t, int64(2), acc.ID, "粘性会话未命中，应按优先级选择")
	})

	t.Run("粘性会话不可调度-清理并回退选择", func(t *testing.T) {
		repo := &mockAccountRepoForGemini{
			accounts: []svc_contracts.Account{
				{ID: 1, Platform: svc_contracts.PlatformGemini, Priority: 2, Status: svc_contracts.StatusDisabled, Schedulable: true},
				{ID: 2, Platform: svc_contracts.PlatformGemini, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},
			},
			accountsByID: map[int64]*svc_contracts.Account{},
		}
		for i := range repo.accounts {
			repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
		}

		cache := &mockGatewayCacheForGemini{
			sessionBindings: map[string]int64{"gemini:session-123": 1},
		}
		groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

		svc := &svc_gateway.GeminiMessagesCompatService{
			InternalAccountRepo: repo,
			InternalGroupRepo:   groupRepo,
			Cache:               cache,
		}

		acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "session-123", "gemini-2.5-flash", nil)
		require.NoError(t, err)
		require.NotNil(t, acc)
		require.Equal(t, int64(2), acc.ID)
		require.Equal(t, 1, cache.deletedSessions["gemini:session-123"])
		require.Equal(t, int64(2), cache.sessionBindings["gemini:session-123"])
	})
}

func TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_ForcePlatformFallback(t *testing.T) {
	ctx := context.Background()
	groupID := int64(9)
	ctx = context.WithValue(ctx, ctxkey.ForcePlatform, svc_contracts.PlatformAntigravity)

	repo := &mockAccountRepoForGemini{
		listByGroupFunc: func(ctx context.Context, groupID int64, platforms []string) ([]svc_contracts.Account, error) {
			return nil, nil
		},
		listByPlatformFunc: func(ctx context.Context, platforms []string) ([]svc_contracts.Account, error) {
			return []svc_contracts.Account{
				{ID: 1, Platform: svc_contracts.PlatformAntigravity, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},
			}, nil
		},
		accountsByID: map[int64]*svc_contracts.Account{
			1: {ID: 1, Platform: svc_contracts.PlatformAntigravity, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},
		},
	}

	cache := &mockGatewayCacheForGemini{}
	groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	acc, err := svc.SelectAccountForModelWithExclusions(ctx, &groupID, "", "gemini-2.5-flash", nil)
	require.NoError(t, err)
	require.NotNil(t, acc)
	require.Equal(t, int64(1), acc.ID)
}

func TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_NoModelSupport(t *testing.T) {
	ctx := context.Background()

	repo := &mockAccountRepoForGemini{
		accounts: []svc_contracts.Account{
			{
				ID:          1,
				Platform:    svc_contracts.PlatformGemini,
				Priority:    1,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Credentials: map[string]any{"model_mapping": map[string]any{"gemini-1.0-pro": "gemini-1.0-pro"}},
			},
		},
		accountsByID: map[int64]*svc_contracts.Account{},
	}
	for i := range repo.accounts {
		repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
	}

	cache := &mockGatewayCacheForGemini{}
	groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gemini-2.5-flash", nil)
	require.Error(t, err)
	require.Nil(t, acc)
	require.Contains(t, err.Error(), "supporting model")
}

func TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_StickyMixedScheduling(t *testing.T) {
	ctx := context.Background()
	repo := &mockAccountRepoForGemini{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformAntigravity, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true, Extra: map[string]any{"mixed_scheduling": true}},
			{ID: 2, Platform: svc_contracts.PlatformGemini, Priority: 2, Status: svc_contracts.StatusActive, Schedulable: true},
		},
		accountsByID: map[int64]*svc_contracts.Account{},
	}
	for i := range repo.accounts {
		repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
	}

	cache := &mockGatewayCacheForGemini{
		sessionBindings: map[string]int64{"gemini:session-999": 1},
	}
	groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "session-999", "gemini-2.5-flash", nil)
	require.NoError(t, err)
	require.NotNil(t, acc)
	require.Equal(t, int64(1), acc.ID)
}

func TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_SkipDisabledMixedScheduling(t *testing.T) {
	ctx := context.Background()
	repo := &mockAccountRepoForGemini{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformAntigravity, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},
			{ID: 2, Platform: svc_contracts.PlatformGemini, Priority: 2, Status: svc_contracts.StatusActive, Schedulable: true},
		},
		accountsByID: map[int64]*svc_contracts.Account{},
	}
	for i := range repo.accounts {
		repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
	}

	cache := &mockGatewayCacheForGemini{}
	groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gemini-2.5-flash", nil)
	require.NoError(t, err)
	require.NotNil(t, acc)
	require.Equal(t, int64(2), acc.ID)
}

func TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_ExcludedAccount(t *testing.T) {
	ctx := context.Background()
	repo := &mockAccountRepoForGemini{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformGemini, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},
			{ID: 2, Platform: svc_contracts.PlatformGemini, Priority: 2, Status: svc_contracts.StatusActive, Schedulable: true},
		},
		accountsByID: map[int64]*svc_contracts.Account{},
	}
	for i := range repo.accounts {
		repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
	}

	cache := &mockGatewayCacheForGemini{}
	groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	excluded := map[int64]struct{}{1: {}}
	acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gemini-2.5-flash", excluded)
	require.NoError(t, err)
	require.NotNil(t, acc)
	require.Equal(t, int64(2), acc.ID)
}

func TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_ListError(t *testing.T) {
	ctx := context.Background()
	repo := &mockAccountRepoForGemini{
		listByPlatformFunc: func(ctx context.Context, platforms []string) ([]svc_contracts.Account, error) {
			return nil, errors.New("query failed")
		},
	}

	cache := &mockGatewayCacheForGemini{}
	groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gemini-2.5-flash", nil)
	require.Error(t, err)
	require.Nil(t, acc)
	require.Contains(t, err.Error(), "query accounts failed")
}

func TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_PreferOAuth(t *testing.T) {
	ctx := context.Background()
	repo := &mockAccountRepoForGemini{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformGemini, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true, Type: svc_contracts.AccountTypeAPIKey},
			{ID: 2, Platform: svc_contracts.PlatformGemini, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true, Type: svc_contracts.AccountTypeOAuth},
		},
		accountsByID: map[int64]*svc_contracts.Account{},
	}
	for i := range repo.accounts {
		repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
	}

	cache := &mockGatewayCacheForGemini{}
	groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gemini-2.5-pro", nil)
	require.NoError(t, err)
	require.NotNil(t, acc)
	require.Equal(t, int64(2), acc.ID)
}

func TestGeminiMessagesCompatService_SelectAccountForModelWithExclusions_PreferLeastRecentlyUsed(t *testing.T) {
	ctx := context.Background()
	oldTime := time.Now().Add(-2 * time.Hour)
	newTime := time.Now().Add(-1 * time.Hour)
	repo := &mockAccountRepoForGemini{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformGemini, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true, LastUsedAt: &newTime},
			{ID: 2, Platform: svc_contracts.PlatformGemini, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true, LastUsedAt: &oldTime},
		},
		accountsByID: map[int64]*svc_contracts.Account{},
	}
	for i := range repo.accounts {
		repo.accountsByID[repo.accounts[i].ID] = &repo.accounts[i]
	}

	cache := &mockGatewayCacheForGemini{}
	groupRepo := &mockGroupRepoForGemini{groups: map[int64]*svc_contracts.Group{}}

	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo: repo,
		InternalGroupRepo:   groupRepo,
		Cache:               cache,
	}

	acc, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gemini-2.5-pro", nil)
	require.NoError(t, err)
	require.NotNil(t, acc)
	require.Equal(t, int64(2), acc.ID)
}

// TestGeminiPlatformRouting_DocumentRouteDecision 测试平台路由决策逻辑
func TestGeminiPlatformRouting_DocumentRouteDecision(t *testing.T) {
	tests := []struct {
		name            string
		platform        string
		expectedService string // "gemini" 表示 ForwardNative, "antigravity" 表示 ForwardGemini
	}{
		{
			name:            "Gemini平台走ForwardNative",
			platform:        svc_contracts.PlatformGemini,
			expectedService: "gemini",
		},
		{
			name:            "Antigravity平台走ForwardGemini",
			platform:        svc_contracts.PlatformAntigravity,
			expectedService: "antigravity",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account := &svc_contracts.Account{Platform: tt.platform}

			// 模拟 Handler 层的路由逻辑
			var serviceName string
			if account.Platform == svc_contracts.PlatformAntigravity {
				serviceName = "antigravity"
			} else {
				serviceName = "gemini"
			}

			require.Equal(t, tt.expectedService, serviceName,
				"平台 %s 应该路由到 %s 服务", tt.platform, tt.expectedService)
		})
	}
}

func TestGeminiMessagesCompatService_isModelSupportedByAccount(t *testing.T) {
	svc := &svc_gateway.GeminiMessagesCompatService{}

	tests := []struct {
		name     string
		account  *svc_contracts.Account
		model    string
		expected bool
	}{
		{
			name:     "Antigravity平台-支持gemini模型",
			account:  &svc_contracts.Account{Platform: svc_contracts.PlatformAntigravity},
			model:    "gemini-2.5-flash",
			expected: true,
		},
		{
			name:     "Antigravity平台-支持claude模型",
			account:  &svc_contracts.Account{Platform: svc_contracts.PlatformAntigravity},
			model:    "claude-sonnet-4-5",
			expected: true,
		},
		{
			name:     "Antigravity平台-不支持gpt模型",
			account:  &svc_contracts.Account{Platform: svc_contracts.PlatformAntigravity},
			model:    "gpt-4",
			expected: false,
		},
		{
			name:     "Antigravity平台-空模型允许",
			account:  &svc_contracts.Account{Platform: svc_contracts.PlatformAntigravity},
			model:    "",
			expected: true,
		},
		{
			name: "Antigravity平台-自定义映射-支持自定义模型",
			account: &svc_contracts.Account{
				Platform: svc_contracts.PlatformAntigravity,
				Credentials: map[string]any{
					"model_mapping": map[string]any{
						"my-custom-model": "upstream-model",
						"gpt-4o":          "some-model",
					},
				},
			},
			model:    "my-custom-model",
			expected: true,
		},
		{
			name: "Antigravity平台-自定义映射-不在映射中的模型不支持",
			account: &svc_contracts.Account{
				Platform: svc_contracts.PlatformAntigravity,
				Credentials: map[string]any{
					"model_mapping": map[string]any{
						"my-custom-model": "upstream-model",
					},
				},
			},
			model:    "claude-sonnet-4-5",
			expected: false,
		},
		{
			name:     "Gemini平台-无映射配置-支持所有模型",
			account:  &svc_contracts.Account{Platform: svc_contracts.PlatformGemini},
			model:    "gemini-2.5-flash",
			expected: true,
		},
		{
			name: "Gemini平台-有映射配置-只支持配置的模型",
			account: &svc_contracts.Account{
				Platform:    svc_contracts.PlatformGemini,
				Credentials: map[string]any{"model_mapping": map[string]any{"gemini-2.5-pro": "x"}},
			},
			model:    "gemini-2.5-flash",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := svc.IsModelSupportedByAccount(tt.account, tt.model)
			require.Equal(t, tt.expected, got)
		})
	}
}
