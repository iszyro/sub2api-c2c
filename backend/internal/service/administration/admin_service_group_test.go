//go:build unit

package administration_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	http "net/http"
	testing "testing"
)

func ptrString[T ~string](v T) *string {
	s := string(v)
	return &s
}

// groupRepoStubForAdmin 用于测试 AdminService 的 GroupRepository Stub
type groupRepoStubForAdmin struct {
	created  *svc_contracts.Group // 记录 Create 调用的参数
	updated  *svc_contracts.Group // 记录 Update 调用的参数
	getByID  *svc_contracts.Group // GetByID 返回值
	getErr   error                // GetByID 返回的错误
	createID int64

	getByIDByID map[int64]*svc_contracts.Group

	deleteAccountGroupsByGroupIDFn func(groupID int64) (int64, error)
	bindAccountsToGroupFn          func(groupID int64, accountIDs []int64) error
	getAccountIDsByGroupIDsFn      func(groupIDs []int64) ([]int64, error)

	listWithFiltersCalls       int
	listWithFiltersParams      pagination.PaginationParams
	listWithFiltersPlatform    string
	listWithFiltersStatus      string
	listWithFiltersSearch      string
	listWithFiltersIsExclusive *bool
	listWithFiltersGroups      []svc_contracts.Group
	listWithFiltersResult      *pagination.PaginationResult
	listWithFiltersErr         error
}

func (s *groupRepoStubForAdmin) Create(_ context.Context, g *svc_contracts.Group) error {
	if s.createID > 0 {
		g.ID = s.createID
	}
	s.created = g
	return nil
}

func (s *groupRepoStubForAdmin) Update(_ context.Context, g *svc_contracts.Group) error {
	s.updated = g
	return nil
}

func (s *groupRepoStubForAdmin) GetByID(_ context.Context, id int64) (*svc_contracts.Group, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.getByIDByID != nil {
		if group, ok := s.getByIDByID[id]; ok {
			return group, nil
		}
		return nil, svc_contracts.ErrGroupNotFound
	}
	return s.getByID, nil
}

func (s *groupRepoStubForAdmin) GetByIDLite(_ context.Context, id int64) (*svc_contracts.Group, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.getByIDByID != nil {
		if group, ok := s.getByIDByID[id]; ok {
			return group, nil
		}
		return nil, svc_contracts.ErrGroupNotFound
	}
	return s.getByID, nil
}

func (s *groupRepoStubForAdmin) Delete(_ context.Context, _ int64) error {
	panic("unexpected Delete call")
}

func (s *groupRepoStubForAdmin) DeleteCascade(_ context.Context, _ int64) ([]int64, error) {
	panic("unexpected DeleteCascade call")
}

func (s *groupRepoStubForAdmin) DeleteCascadeIfEmpty(_ context.Context, _ int64) ([]int64, error) {
	panic("unexpected DeleteCascadeIfEmpty call")
}

func (s *groupRepoStubForAdmin) List(_ context.Context, _ pagination.PaginationParams) ([]svc_contracts.Group, *pagination.PaginationResult, error) {
	panic("unexpected List call")
}

func (s *groupRepoStubForAdmin) ListWithFilters(_ context.Context, params pagination.PaginationParams, platform, status, search string, isExclusive *bool) ([]svc_contracts.Group, *pagination.PaginationResult, error) {
	s.listWithFiltersCalls++
	s.listWithFiltersParams = params
	s.listWithFiltersPlatform = platform
	s.listWithFiltersStatus = status
	s.listWithFiltersSearch = search
	s.listWithFiltersIsExclusive = isExclusive

	if s.listWithFiltersErr != nil {
		return nil, nil, s.listWithFiltersErr
	}

	result := s.listWithFiltersResult
	if result == nil {
		result = &pagination.PaginationResult{
			Total:    int64(len(s.listWithFiltersGroups)),
			Page:     params.Page,
			PageSize: params.PageSize,
		}
	}

	return s.listWithFiltersGroups, result, nil
}

func (s *groupRepoStubForAdmin) ListBindableWithFilters(ctx context.Context, params pagination.PaginationParams, platform, status, search string, isExclusive *bool) ([]svc_contracts.Group, *pagination.PaginationResult, error) {
	return s.ListWithFilters(ctx, params, platform, status, search, isExclusive)
}

func TestAdminServiceSimpleModeValidatesRequestedGroupIDsDirectly(t *testing.T) {
	groups := make(map[int64]*svc_contracts.Group, 1002)
	for id := int64(1); id <= 1001; id++ {
		groups[id] = &svc_contracts.Group{ID: id, Platform: svc_contracts.PlatformAnthropic}
	}
	groups[1002] = &svc_contracts.Group{ID: 1002, Platform: svc_contracts.PlatformComposite}
	svc := &svc_administration.AdminServiceImpl{Cfg: &config.Config{RunMode: config.RunModeSimple}, InternalGroupRepo: &groupRepoStubForAdmin{getByIDByID: groups}}

	require.Error(t, svc.ValidateAccountGroupBindings(context.Background(), []int64{1, 1002}))
	require.ErrorIs(t, svc.ValidateAccountGroupBindings(context.Background(), []int64{1, 2000}), svc_contracts.ErrGroupNotFound)
	require.NoError(t, svc.ValidateAccountGroupBindings(context.Background(), []int64{1, 1001}))
}

func TestAdminServiceSimpleModeRejectsDirectCompositeGroupAccess(t *testing.T) {
	repo := &groupRepoStubForAdmin{getByID: &svc_contracts.Group{ID: 9, Platform: svc_contracts.PlatformComposite}}
	svc := &svc_administration.AdminServiceImpl{Cfg: &config.Config{RunMode: config.RunModeSimple}, InternalGroupRepo: repo, EmptyGroupDeleteRepo: repo}

	_, err := svc.GetGroup(context.Background(), 9)
	require.Error(t, err)
	_, err = svc.UpdateGroup(context.Background(), 9, &svc_contracts.UpdateGroupInput{})
	require.Error(t, err)
	require.Nil(t, repo.updated)
	require.Error(t, svc.DeleteGroupIfEmpty(context.Background(), 9))
}

func TestAdminServiceSimpleModeRejectsAccountListCompositeFilter(t *testing.T) {
	repo := &groupRepoStubForAdmin{getByID: &svc_contracts.Group{ID: 9, Platform: svc_contracts.PlatformComposite}}
	svc := &svc_administration.AdminServiceImpl{Cfg: &config.Config{RunMode: config.RunModeSimple}, InternalGroupRepo: repo}
	_, _, err := svc.ListAccounts(context.Background(), 1, 20, "", "", "", "", 9, "", "", "")
	require.Error(t, err)
}

func TestAdminServiceSimpleModeRejectsAdvancedGroupOperationsDirectly(t *testing.T) {
	svc := &svc_administration.AdminServiceImpl{Cfg: &config.Config{RunMode: config.RunModeSimple}}
	tests := []struct {
		name string
		call func() error
	}{
		{"duplicate", func() error { _, err := svc.DuplicateGroup(context.Background(), 1, "admin:1", "key"); return err }},
		{"recover duplicate", func() error {
			_, err := svc.RecoverDuplicateGroup(context.Background(), 1, "admin:1", "key")
			return err
		}},
		{"list composite routes", func() error { _, err := svc.ListCompositeRoutes(context.Background(), 1); return err }},
		{"create composite route", func() error {
			_, err := svc.CreateCompositeRoute(context.Background(), 1, svc_contracts.CompositeRouteInput{})
			return err
		}},
		{"update composite route", func() error {
			_, err := svc.UpdateCompositeRoute(context.Background(), 1, 2, svc_contracts.CompositeRouteInput{})
			return err
		}},
		{"delete composite route", func() error { return svc.DeleteCompositeRoute(context.Background(), 1, 2) }},
		{"preview composite route", func() error {
			_, err := svc.PreviewCompositeRoute(context.Background(), 1, svc_contracts.CompositeRoutePreviewRequest{})
			return err
		}},
		{"get multipliers", func() error { _, err := svc.GetGroupRateMultipliers(context.Background(), 1); return err }},
		{"clear multipliers", func() error { return svc.ClearGroupRateMultipliers(context.Background(), 1) }},
		{"set multipliers", func() error { return svc.BatchSetGroupRateMultipliers(context.Background(), 1, nil) }},
		{"clear rpm overrides", func() error { return svc.ClearGroupRPMOverrides(context.Background(), 1) }},
		{"set rpm overrides", func() error { return svc.BatchSetGroupRPMOverrides(context.Background(), 1, nil) }},
		{"sort", func() error { return svc.UpdateGroupSortOrders(context.Background(), nil) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			require.Error(t, err)
			require.Equal(t, "SIMPLE_MODE_OPERATION_UNSUPPORTED", infraerrors.Reason(err))
		})
	}
}

func TestAdminServiceSimpleModeRejectsCompositeCreateAndConversionDirectly(t *testing.T) {
	svc := &svc_administration.AdminServiceImpl{Cfg: &config.Config{RunMode: config.RunModeSimple}}
	_, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{Platform: svc_contracts.PlatformComposite, RateMultiplier: 1})
	require.Error(t, err)

	repo := &groupRepoStubForAdmin{getByID: &svc_contracts.Group{ID: 1, Platform: svc_contracts.PlatformAnthropic}}
	svc.InternalGroupRepo = repo
	_, err = svc.UpdateGroup(context.Background(), 1, &svc_contracts.UpdateGroupInput{Platform: svc_contracts.PlatformComposite})
	require.Error(t, err)
	require.Nil(t, repo.updated)
}

func TestAdminServiceSimpleModeNormalizesAllUnsupportedCreateFieldsDirectly(t *testing.T) {
	one := 1.0
	fallbackID := int64(44)
	input := &svc_contracts.CreateGroupInput{
		Name: "simple", Description: "allowed", Platform: svc_contracts.PlatformAnthropic,
		RateMultiplier: 9, IsExclusive: true, SubscriptionType: svc_administration.SubscriptionTypeSubscription,
		DailyLimitUSD: &one, LongContextPricingEnabled: true,
		ModelPricing:    []svc_contracts.ChannelModelPricing{{Models: []string{"claude"}}},
		PeakRateEnabled: true, PeakStart: "00:00", PeakEnd: "01:00", PeakRateMultiplier: &one,
		ImageRateIndependent: true, ImageRateMultiplier: &one, VideoRateIndependent: true, VideoRateMultiplier: &one,
		ImagePrice1K: &one, VideoPrice720P: &one, WebSearchPricePerCall: &one, SearchPricePer1k: &one,
		AudioRealtimePricePerMin: &one, ClaudeCodeOnly: true, FallbackGroupID: &fallbackID,
		ModelRouting: map[string][]int64{"claude": {1}}, ModelRoutingEnabled: true,
		AllowMessagesDispatch: true, AllowLive: true, ForceOpenAIFast: true, RequireOAuthOnly: true,
		RPMLimit: 99, MaxReasoningEffort: "high", ProfitControlEnabled: true, ProfitMinMargin: &one,
		CopyAccountsFromGroupIDs: []int64{2},
	}
	repo := &groupRepoStubForAdmin{}
	svc := &svc_administration.AdminServiceImpl{Cfg: &config.Config{RunMode: config.RunModeSimple}, InternalGroupRepo: repo}

	created, err := svc.CreateGroup(context.Background(), input)
	require.NoError(t, err)
	require.Same(t, repo.created, created)
	require.Equal(t, svc_contracts.CreateGroupInput{
		Name: "simple", Description: "allowed", Platform: svc_contracts.PlatformAnthropic,
		RateMultiplier: 1, SubscriptionType: svc_administration.SubscriptionTypeStandard,
	}, *input)
	require.Equal(t, 1.0, created.RateMultiplier)
	require.Equal(t, svc_administration.SubscriptionTypeStandard, created.SubscriptionType)
	require.False(t, created.IsExclusive)
	require.Nil(t, created.FallbackGroupID)
	require.Empty(t, created.ModelPricing)
	require.Zero(t, created.RPMLimit)
}

func TestAdminServiceSimpleModeNormalizesAllUnsupportedUpdateFieldsDirectly(t *testing.T) {
	one := 1.0
	truth := true
	status := "inactive"
	description := "allowed"
	fallbackID := int64(44)
	pricing := []svc_contracts.ChannelModelPricing{{Models: []string{"claude"}}}
	input := &svc_contracts.UpdateGroupInput{
		Name: "renamed", Description: &description, Platform: svc_contracts.PlatformOpenAI, Status: status,
		RateMultiplier: &one, IsExclusive: &truth, SubscriptionType: svc_administration.SubscriptionTypeSubscription,
		DailyLimitUSD: &one, LongContextPricingEnabled: &truth, ModelPricing: &pricing,
		PeakRateEnabled: &truth, PeakRateMultiplier: &one, ImageRateIndependent: &truth,
		ImageRateMultiplier: &one, VideoRateIndependent: &truth, VideoRateMultiplier: &one,
		ImagePrice1K: &one, VideoPrice720P: &one, WebSearchPricePerCall: &one, SearchPricePer1k: &one,
		AudioRealtimePricePerMin: &one, ClaudeCodeOnly: &truth, FallbackGroupID: &fallbackID,
		ModelRouting: map[string][]int64{"claude": {1}}, ModelRoutingEnabled: &truth,
		AllowMessagesDispatch: &truth, AllowLive: &truth, ForceOpenAIFast: &truth, RequireOAuthOnly: &truth,
		RPMLimit: new(int), MaxReasoningEffort: ptrString("high"), ProfitControlEnabled: &truth,
		ProfitMinMargin: &one, CopyAccountsFromGroupIDs: []int64{2},
	}
	existing := &svc_contracts.Group{ID: 1, Name: "old", Description: "old description", Platform: svc_contracts.PlatformAnthropic, Status: svc_contracts.StatusActive, RateMultiplier: 3, RPMLimit: 8, FallbackGroupID: &fallbackID}
	repo := &groupRepoStubForAdmin{getByID: existing}
	svc := &svc_administration.AdminServiceImpl{Cfg: &config.Config{RunMode: config.RunModeSimple}, InternalGroupRepo: repo}

	updated, err := svc.UpdateGroup(context.Background(), 1, input)
	require.NoError(t, err)
	require.Equal(t, svc_contracts.UpdateGroupInput{Name: "renamed", Description: &description}, *input)
	require.Equal(t, "renamed", updated.Name)
	require.Equal(t, description, updated.Description)
	require.Equal(t, svc_contracts.PlatformAnthropic, updated.Platform)
	require.Equal(t, svc_contracts.StatusActive, updated.Status)
	require.Equal(t, 3.0, updated.RateMultiplier)
	require.Equal(t, 8, updated.RPMLimit)
	require.Equal(t, &fallbackID, updated.FallbackGroupID)
}

func TestAdminServiceSimpleModeListUsesRepositoryFilteredTotal(t *testing.T) {
	repo := &groupRepoStubForAdmin{
		listWithFiltersGroups: []svc_contracts.Group{{ID: 2, Platform: svc_contracts.PlatformAnthropic}},
		listWithFiltersResult: &pagination.PaginationResult{Total: 11, Page: 2, PageSize: 1},
	}
	svc := &svc_administration.AdminServiceImpl{Cfg: &config.Config{RunMode: config.RunModeSimple}, InternalGroupRepo: repo}
	groups, total, err := svc.ListGroups(context.Background(), 2, 1, "", "", "", nil, "id", "asc")
	require.NoError(t, err)
	require.Len(t, groups, 1)
	require.EqualValues(t, 11, total)
}

func (s *groupRepoStubForAdmin) ListActive(_ context.Context) ([]svc_contracts.Group, error) {
	panic("unexpected ListActive call")
}

func (s *groupRepoStubForAdmin) ListActiveByPlatform(_ context.Context, _ string) ([]svc_contracts.Group, error) {
	panic("unexpected ListActiveByPlatform call")
}

func (s *groupRepoStubForAdmin) ExistsByName(_ context.Context, _ string) (bool, error) {
	panic("unexpected ExistsByName call")
}

func (s *groupRepoStubForAdmin) GetAccountCount(_ context.Context, _ int64) (int64, int64, error) {
	panic("unexpected GetAccountCount call")
}

func (s *groupRepoStubForAdmin) DeleteAccountGroupsByGroupID(_ context.Context, groupID int64) (int64, error) {
	if s.deleteAccountGroupsByGroupIDFn != nil {
		return s.deleteAccountGroupsByGroupIDFn(groupID)
	}
	panic("unexpected DeleteAccountGroupsByGroupID call")
}

func (s *groupRepoStubForAdmin) BindAccountsToGroup(_ context.Context, groupID int64, accountIDs []int64) error {
	if s.bindAccountsToGroupFn != nil {
		return s.bindAccountsToGroupFn(groupID, accountIDs)
	}
	panic("unexpected BindAccountsToGroup call")
}

func (s *groupRepoStubForAdmin) GetAccountIDsByGroupIDs(_ context.Context, groupIDs []int64) ([]int64, error) {
	if s.getAccountIDsByGroupIDsFn != nil {
		return s.getAccountIDsByGroupIDsFn(groupIDs)
	}
	panic("unexpected GetAccountIDsByGroupIDs call")
}

func (s *groupRepoStubForAdmin) UpdateSortOrders(_ context.Context, _ []svc_contracts.GroupSortOrderUpdate) error {
	return nil
}

func TestAdminService_CreateGroup_RejectsTimePricing(t *testing.T) {
	repo := &groupRepoStubForAdmin{createID: 51}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:           "time-pricing-group",
		Platform:       svc_contracts.PlatformOpenAI,
		RateMultiplier: 1,
		ModelPricing: []svc_contracts.ChannelModelPricing{{
			Platform:    svc_contracts.PlatformOpenAI,
			Models:      []string{"gpt-5"},
			BillingMode: svc_contracts.BillingModeToken,
			TimePricing: validTimePricingForTest(),
		}},
	})

	require.Error(t, err)
	appErr := infraerrors.FromError(err)
	require.Equal(t, int32(http.StatusBadRequest), appErr.Code)
	require.Equal(t, "GROUP_MODEL_TIME_PRICING_UNSUPPORTED", appErr.Reason)
	require.Nil(t, repo.created)
}

func TestAdminService_UpdateGroup_RejectsTimePricing(t *testing.T) {
	existing := &svc_contracts.Group{ID: 1, Name: "existing", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive}
	repo := &groupRepoStubForAdmin{getByID: existing}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}
	pricing := []svc_contracts.ChannelModelPricing{{
		Platform:    svc_contracts.PlatformOpenAI,
		Models:      []string{"gpt-5"},
		BillingMode: svc_contracts.BillingModeToken,
		TimePricing: validTimePricingForTest(),
	}}

	_, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{ModelPricing: &pricing})

	require.Error(t, err)
	appErr := infraerrors.FromError(err)
	require.Equal(t, int32(http.StatusBadRequest), appErr.Code)
	require.Equal(t, "GROUP_MODEL_TIME_PRICING_UNSUPPORTED", appErr.Reason)
	require.Nil(t, repo.updated)
}

func TestNormalizeGroupModelPricing_NormalizesEmptyTimePricing(t *testing.T) {
	pricing, err := svc_administration.NormalizeGroupModelPricing(svc_contracts.PlatformOpenAI, []svc_contracts.ChannelModelPricing{{
		Models:      []string{"gpt-5"},
		BillingMode: svc_contracts.BillingModeToken,
		TimePricing: &svc_orchestration.ChannelTimePricing{Timezone: "Asia/Shanghai"},
	}})

	require.NoError(t, err)
	require.Len(t, pricing, 1)
	require.Nil(t, pricing[0].TimePricing)
}

type compositeRouteRepoStubForAdmin struct {
	routes    []svc_contracts.CompositeModelRoute
	created   *svc_contracts.CompositeModelRoute
	updated   *svc_contracts.CompositeModelRoute
	deleted   []int64
	nextID    int64
	listErr   error
	createErr error
	updateErr error
	deleteErr error
}

func (s *compositeRouteRepoStubForAdmin) ListByGroup(_ context.Context, groupID int64, includeDisabled bool) ([]svc_contracts.CompositeModelRoute, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	routes := make([]svc_contracts.CompositeModelRoute, 0, len(s.routes))
	for _, route := range s.routes {
		if route.GroupID != groupID {
			continue
		}
		if !includeDisabled && !route.Enabled {
			continue
		}
		routes = append(routes, route)
	}
	return routes, nil
}

func (s *compositeRouteRepoStubForAdmin) Create(_ context.Context, route *svc_contracts.CompositeModelRoute) error {
	if s.createErr != nil {
		return s.createErr
	}
	if s.nextID > 0 {
		route.ID = s.nextID
	}
	cloned := *route
	s.created = &cloned
	s.routes = append(s.routes, cloned)
	return nil
}

func (s *compositeRouteRepoStubForAdmin) Update(_ context.Context, route *svc_contracts.CompositeModelRoute) error {
	if s.updateErr != nil {
		return s.updateErr
	}
	cloned := *route
	s.updated = &cloned
	for i := range s.routes {
		if s.routes[i].ID == route.ID {
			s.routes[i] = cloned
			return nil
		}
	}
	s.routes = append(s.routes, cloned)
	return nil
}

func (s *compositeRouteRepoStubForAdmin) Delete(_ context.Context, id int64) error {
	if s.deleteErr != nil {
		return s.deleteErr
	}
	s.deleted = append(s.deleted, id)
	return nil
}

func (s *compositeRouteRepoStubForAdmin) DeleteByGroup(_ context.Context, groupID int64) error {
	next := s.routes[:0]
	for _, route := range s.routes {
		if route.GroupID != groupID {
			next = append(next, route)
		}
	}
	s.routes = next
	return nil
}

func TestAdminService_ListGroups_PassesSortParams(t *testing.T) {
	repo := &groupRepoStubForAdmin{
		listWithFiltersGroups: []svc_contracts.Group{{ID: 1, Name: "g1"}},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, _, err := svc.ListGroups(context.Background(), 3, 25, svc_contracts.PlatformOpenAI, svc_contracts.StatusActive, "needle", nil, "account_count", "ASC")
	require.NoError(t, err)
	require.Equal(t, pagination.PaginationParams{
		Page:      3,
		PageSize:  25,
		SortBy:    "account_count",
		SortOrder: "ASC",
	}, repo.listWithFiltersParams)
}

// TestAdminService_CreateGroup_WithImagePricing 测试创建分组时 ImagePrice 字段正确传递
func TestAdminService_CreateGroup_WithImagePricing(t *testing.T) {
	repo := &groupRepoStubForAdmin{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	price1K := 0.10
	price2K := 0.15
	price4K := 0.30

	input := &svc_contracts.CreateGroupInput{
		Name:           "test-group",
		Description:    "Test group",
		Platform:       svc_contracts.PlatformAntigravity,
		RateMultiplier: 1.0,
		ImagePrice1K:   &price1K,
		ImagePrice2K:   &price2K,
		ImagePrice4K:   &price4K,
	}

	group, err := svc.CreateGroup(context.Background(), input)
	require.NoError(t, err)
	require.NotNil(t, group)

	// 验证 repo 收到了正确的字段
	require.NotNil(t, repo.created)
	require.NotNil(t, repo.created.ImagePrice1K)
	require.NotNil(t, repo.created.ImagePrice2K)
	require.NotNil(t, repo.created.ImagePrice4K)
	require.InDelta(t, 0.10, *repo.created.ImagePrice1K, 0.0001)
	require.InDelta(t, 0.15, *repo.created.ImagePrice2K, 0.0001)
	require.InDelta(t, 0.30, *repo.created.ImagePrice4K, 0.0001)
}

func TestAdminService_CreateGroup_WithVideoPricing(t *testing.T) {
	repo := &groupRepoStubForAdmin{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	price480P := 0.08
	price720P := 0.12
	price1080P := 0.18
	videoMultiplier := 0.75

	input := &svc_contracts.CreateGroupInput{
		Name:                 "grok-video",
		Description:          "Grok video group",
		Platform:             svc_contracts.PlatformGrok,
		RateMultiplier:       1.0,
		VideoRateIndependent: true,
		VideoRateMultiplier:  &videoMultiplier,
		VideoPrice480P:       &price480P,
		VideoPrice720P:       &price720P,
		VideoPrice1080P:      &price1080P,
	}

	group, err := svc.CreateGroup(context.Background(), input)
	require.NoError(t, err)
	require.NotNil(t, group)

	require.NotNil(t, repo.created)
	require.True(t, repo.created.VideoRateIndependent)
	require.InDelta(t, 0.75, repo.created.VideoRateMultiplier, 1e-12)
	require.NotNil(t, repo.created.VideoPrice480P)
	require.NotNil(t, repo.created.VideoPrice720P)
	require.NotNil(t, repo.created.VideoPrice1080P)
	require.InDelta(t, 0.08, *repo.created.VideoPrice480P, 0.0001)
	require.InDelta(t, 0.12, *repo.created.VideoPrice720P, 0.0001)
	require.InDelta(t, 0.18, *repo.created.VideoPrice1080P, 0.0001)
}

// TestAdminService_CreateGroup_NilImagePricing 测试 ImagePrice 为 nil 时正常创建
func TestAdminService_CreateGroup_NilImagePricing(t *testing.T) {
	repo := &groupRepoStubForAdmin{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	input := &svc_contracts.CreateGroupInput{
		Name:           "test-group",
		Description:    "Test group",
		Platform:       svc_contracts.PlatformAntigravity,
		RateMultiplier: 1.0,
		// ImagePrice 字段全部为 nil
	}

	group, err := svc.CreateGroup(context.Background(), input)
	require.NoError(t, err)
	require.NotNil(t, group)

	// 验证 ImagePrice 字段为 nil
	require.NotNil(t, repo.created)
	require.Nil(t, repo.created.ImagePrice1K)
	require.Nil(t, repo.created.ImagePrice2K)
	require.Nil(t, repo.created.ImagePrice4K)
}

func TestAdminService_CreateGroup_DefaultsGrokMediaGenerationEnabled(t *testing.T) {
	repo := &groupRepoStubForAdmin{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:           "grok-media",
		Description:    "Grok media group",
		Platform:       svc_contracts.PlatformGrok,
		RateMultiplier: 1.0,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.created)
	require.True(t, repo.created.AllowImageGeneration)
	require.True(t, group.AllowImageGeneration)
}

func TestAdminService_CreateGroup_DefaultsGeminiFamilyImageGenerationEnabled(t *testing.T) {
	for _, platform := range []string{svc_contracts.PlatformGemini, svc_contracts.PlatformAntigravity} {
		t.Run(platform, func(t *testing.T) {
			repo := &groupRepoStubForAdmin{}
			svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

			group, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
				Name:           platform + "-images",
				Description:    "Gemini family group",
				Platform:       platform,
				RateMultiplier: 1.0,
			})
			require.NoError(t, err)
			require.NotNil(t, group)
			require.NotNil(t, repo.created)
			require.True(t, repo.created.AllowImageGeneration)
			require.True(t, group.AllowImageGeneration)
			require.False(t, repo.created.AllowBatchImageGeneration)
		})
	}
}

func TestAdminService_CreateGroup_PreservesImageGenerationDisabledWithoutPlatformDefault(t *testing.T) {
	for _, platform := range []string{svc_contracts.PlatformAnthropic, svc_contracts.PlatformComposite} {
		t.Run(platform, func(t *testing.T) {
			repo := &groupRepoStubForAdmin{}
			svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

			group, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
				Name:           platform + "-text",
				Description:    "Group without image default",
				Platform:       platform,
				RateMultiplier: 1.0,
			})
			require.NoError(t, err)
			require.NotNil(t, group)
			require.NotNil(t, repo.created)
			require.False(t, repo.created.AllowImageGeneration)
			require.False(t, group.AllowImageGeneration)
		})
	}
}

func TestAdminService_CreateGroup_DisablesBatchImageForNonGeminiPlatform(t *testing.T) {
	repo := &groupRepoStubForAdmin{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:                      "openai-image",
		Description:               "OpenAI image group",
		Platform:                  svc_contracts.PlatformOpenAI,
		RateMultiplier:            1.0,
		AllowImageGeneration:      true,
		AllowBatchImageGeneration: true,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.created)
	require.True(t, repo.created.AllowImageGeneration)
	require.False(t, repo.created.AllowBatchImageGeneration)
	require.False(t, group.AllowBatchImageGeneration)
}

// TestAdminService_UpdateGroup_WithImagePricing 测试更新分组时 ImagePrice 字段正确更新
func TestAdminService_UpdateGroup_WithImagePricing(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID:       1,
		Name:     "existing-group",
		Platform: svc_contracts.PlatformAntigravity,
		Status:   svc_contracts.StatusActive,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	price1K := 0.12
	price2K := 0.18
	price4K := 0.36

	input := &svc_contracts.UpdateGroupInput{
		ImagePrice1K: &price1K,
		ImagePrice2K: &price2K,
		ImagePrice4K: &price4K,
	}

	group, err := svc.UpdateGroup(context.Background(), 1, input)
	require.NoError(t, err)
	require.NotNil(t, group)

	// 验证 repo 收到了更新后的字段
	require.NotNil(t, repo.updated)
	require.NotNil(t, repo.updated.ImagePrice1K)
	require.NotNil(t, repo.updated.ImagePrice2K)
	require.NotNil(t, repo.updated.ImagePrice4K)
	require.InDelta(t, 0.12, *repo.updated.ImagePrice1K, 0.0001)
	require.InDelta(t, 0.18, *repo.updated.ImagePrice2K, 0.0001)
	require.InDelta(t, 0.36, *repo.updated.ImagePrice4K, 0.0001)
}

func TestAdminService_UpdateGroup_WithVideoPricing(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID:       1,
		Name:     "existing-grok",
		Platform: svc_contracts.PlatformGrok,
		Status:   svc_contracts.StatusActive,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	price480P := 0.09
	price720P := 0.13
	price1080P := 0.19
	videoMultiplier := 0.6
	independent := true

	input := &svc_contracts.UpdateGroupInput{
		VideoRateIndependent: &independent,
		VideoRateMultiplier:  &videoMultiplier,
		VideoPrice480P:       &price480P,
		VideoPrice720P:       &price720P,
		VideoPrice1080P:      &price1080P,
	}

	group, err := svc.UpdateGroup(context.Background(), 1, input)
	require.NoError(t, err)
	require.NotNil(t, group)

	require.NotNil(t, repo.updated)
	require.True(t, repo.updated.VideoRateIndependent)
	require.InDelta(t, 0.6, repo.updated.VideoRateMultiplier, 1e-12)
	require.InDelta(t, 0.09, *repo.updated.VideoPrice480P, 0.0001)
	require.InDelta(t, 0.13, *repo.updated.VideoPrice720P, 0.0001)
	require.InDelta(t, 0.19, *repo.updated.VideoPrice1080P, 0.0001)
}

// TestAdminService_UpdateGroup_PartialImagePricing 测试仅更新部分 ImagePrice 字段
func TestAdminService_UpdateGroup_PartialImagePricing(t *testing.T) {
	oldPrice2K := 0.15
	existingGroup := &svc_contracts.Group{
		ID:           1,
		Name:         "existing-group",
		Platform:     svc_contracts.PlatformAntigravity,
		Status:       svc_contracts.StatusActive,
		ImagePrice2K: &oldPrice2K, // 已有 2K 价格
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	// 只更新 1K 价格
	price1K := 0.10
	input := &svc_contracts.UpdateGroupInput{
		ImagePrice1K: &price1K,
		// ImagePrice2K 和 ImagePrice4K 为 nil，不更新
	}

	group, err := svc.UpdateGroup(context.Background(), 1, input)
	require.NoError(t, err)
	require.NotNil(t, group)

	// 验证：1K 被更新，2K 保持原值，4K 仍为 nil
	require.NotNil(t, repo.updated)
	require.NotNil(t, repo.updated.ImagePrice1K)
	require.InDelta(t, 0.10, *repo.updated.ImagePrice1K, 0.0001)
	require.NotNil(t, repo.updated.ImagePrice2K)
	require.InDelta(t, 0.15, *repo.updated.ImagePrice2K, 0.0001) // 原值保持
	require.Nil(t, repo.updated.ImagePrice4K)
}

func TestAdminService_UpdateGroup_PreservesImageGenerationControlsWhenOmitted(t *testing.T) {
	imageMultiplier := 0.5
	existingGroup := &svc_contracts.Group{
		ID:                   1,
		Name:                 "existing-group",
		Platform:             svc_contracts.PlatformOpenAI,
		Status:               svc_contracts.StatusActive,
		AllowImageGeneration: true,
		ImageRateIndependent: true,
		ImageRateMultiplier:  imageMultiplier,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	updatedDesc := "updated"
	group, err := svc.UpdateGroup(context.Background(), 1, &svc_contracts.UpdateGroupInput{
		Description: &updatedDesc,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.updated)
	require.True(t, repo.updated.AllowImageGeneration)
	require.True(t, repo.updated.ImageRateIndependent)
	require.InDelta(t, 0.5, repo.updated.ImageRateMultiplier, 1e-12)
}

func TestAdminService_UpdateGroup_LimitFieldsPartialUpdate(t *testing.T) {
	daily, weekly, monthly := 10.0, 20.0, 30.0
	existingGroup := &svc_contracts.Group{
		ID:              1,
		Name:            "existing-group",
		Platform:        svc_contracts.PlatformOpenAI,
		Status:          svc_contracts.StatusActive,
		DailyLimitUSD:   &daily,
		WeeklyLimitUSD:  &weekly,
		MonthlyLimitUSD: &monthly,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	t.Run("non-quota update preserves all limits", func(t *testing.T) {
		description := "updated"
		group, err := svc.UpdateGroup(context.Background(), existingGroup.ID, &svc_contracts.UpdateGroupInput{Description: &description})
		require.NoError(t, err)
		require.Equal(t, 10.0, *group.DailyLimitUSD)
		require.Equal(t, 20.0, *group.WeeklyLimitUSD)
		require.Equal(t, 30.0, *group.MonthlyLimitUSD)
	})

	t.Run("explicit changes and unlimited clear only touched limits", func(t *testing.T) {
		newDaily, unlimited := 15.0, -1.0
		group, err := svc.UpdateGroup(context.Background(), existingGroup.ID, &svc_contracts.UpdateGroupInput{
			DailyLimitUSD:  &newDaily,
			WeeklyLimitUSD: &unlimited,
		})
		require.NoError(t, err)
		require.Equal(t, 15.0, *group.DailyLimitUSD)
		require.Nil(t, group.WeeklyLimitUSD)
		require.Equal(t, 30.0, *group.MonthlyLimitUSD)
	})
}

func TestAdminService_UpdateGroup_DisablesBatchImageWhenImageGenerationDisabled(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID:                        1,
		Name:                      "existing-gemini",
		Platform:                  svc_contracts.PlatformGemini,
		Status:                    svc_contracts.StatusActive,
		AllowImageGeneration:      true,
		AllowBatchImageGeneration: true,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}
	disabled := false

	group, err := svc.UpdateGroup(context.Background(), 1, &svc_contracts.UpdateGroupInput{
		AllowImageGeneration: &disabled,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.updated)
	require.False(t, repo.updated.AllowImageGeneration)
	require.False(t, repo.updated.AllowBatchImageGeneration)
	require.False(t, group.AllowBatchImageGeneration)
}

func TestAdminService_UpdateGroup_DisablesBatchImageWhenPlatformChangesFromGemini(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID:                        1,
		Name:                      "existing-gemini",
		Platform:                  svc_contracts.PlatformGemini,
		Status:                    svc_contracts.StatusActive,
		AllowImageGeneration:      true,
		AllowBatchImageGeneration: true,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.UpdateGroup(context.Background(), 1, &svc_contracts.UpdateGroupInput{
		Platform: svc_contracts.PlatformOpenAI,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.updated)
	require.Equal(t, svc_contracts.PlatformOpenAI, repo.updated.Platform)
	require.False(t, repo.updated.AllowBatchImageGeneration)
	require.False(t, group.AllowBatchImageGeneration)
}

func TestAdminService_UpdateGroup_ClearsDescriptionWhenEmptyString(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID:          1,
		Name:        "existing-group",
		Description: "Auto-created default group",
		Platform:    svc_contracts.PlatformOpenAI,
		Status:      svc_contracts.StatusActive,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	empty := ""
	_, err := svc.UpdateGroup(context.Background(), 1, &svc_contracts.UpdateGroupInput{
		Description: &empty,
	})
	require.NoError(t, err)
	require.NotNil(t, repo.updated)
	require.Equal(t, "", repo.updated.Description, "empty string should clear description")
}

func TestAdminService_UpdateGroup_PreservesDescriptionWhenNil(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID:          1,
		Name:        "existing-group",
		Description: "keep me",
		Platform:    svc_contracts.PlatformOpenAI,
		Status:      svc_contracts.StatusActive,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.UpdateGroup(context.Background(), 1, &svc_contracts.UpdateGroupInput{
		Description: nil,
	})
	require.NoError(t, err)
	require.NotNil(t, repo.updated)
	require.Equal(t, "keep me", repo.updated.Description, "nil should preserve existing description")
}

func TestAdminService_UpdateGroup_RejectsNegativeImageRateMultiplier(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID:                  1,
		Name:                "existing-group",
		Platform:            svc_contracts.PlatformOpenAI,
		Status:              svc_contracts.StatusActive,
		ImageRateMultiplier: 1,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}
	negative := -0.1

	_, err := svc.UpdateGroup(context.Background(), 1, &svc_contracts.UpdateGroupInput{
		ImageRateMultiplier: &negative,
	})
	require.Error(t, err)
	require.Nil(t, repo.updated)
}

func TestAdminService_CreateGroup_BatchImagePricingSettings(t *testing.T) {
	repo := &groupRepoStubForAdmin{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}
	discount := 0.8
	hold := 0.9

	group, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:                         "batch-image-pricing",
		Platform:                     svc_contracts.PlatformGemini,
		RateMultiplier:               1,
		BatchImageDiscountMultiplier: &discount,
		BatchImageHoldMultiplier:     &hold,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.created)
	require.InDelta(t, 0.8, repo.created.BatchImageDiscountMultiplier, 1e-12)
	require.InDelta(t, 0.9, repo.created.BatchImageHoldMultiplier, 1e-12)
}

func TestAdminService_CreateGroup_RejectsHoldBelowDiscount(t *testing.T) {
	repo := &groupRepoStubForAdmin{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}
	discount := 0.8
	hold := 0.6

	// hold < discount 时，成功率足够高的批量任务实际成本会超过冻结额，
	// 结算永远失败，必须在配置入口拒绝。
	_, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:                         "batch-image-pricing-invalid",
		Platform:                     svc_contracts.PlatformGemini,
		RateMultiplier:               1,
		BatchImageDiscountMultiplier: &discount,
		BatchImageHoldMultiplier:     &hold,
	})
	require.Error(t, err)
	require.Nil(t, repo.created)
}

func TestAdminService_GroupBatchImagePricingValidation(t *testing.T) {
	tests := []struct {
		name  string
		input *svc_contracts.CreateGroupInput
	}{
		{
			name: "negative_discount",
			input: func() *svc_contracts.CreateGroupInput {
				v := -0.1
				return &svc_contracts.CreateGroupInput{Name: "bad-discount", RateMultiplier: 1, BatchImageDiscountMultiplier: &v}
			}(),
		},
		{
			name: "negative_hold",
			input: func() *svc_contracts.CreateGroupInput {
				v := -0.1
				return &svc_contracts.CreateGroupInput{Name: "bad-hold", RateMultiplier: 1, BatchImageHoldMultiplier: &v}
			}(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &groupRepoStubForAdmin{}
			svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

			_, err := svc.CreateGroup(context.Background(), tt.input)
			require.Error(t, err)
			require.Nil(t, repo.created)
		})
	}
}

func TestAdminService_UpdateGroup_RejectsNegativeVideoRateMultiplier(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID:                  1,
		Name:                "existing-group",
		Platform:            svc_contracts.PlatformGrok,
		Status:              svc_contracts.StatusActive,
		VideoRateMultiplier: 1,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}
	negative := -0.1

	_, err := svc.UpdateGroup(context.Background(), 1, &svc_contracts.UpdateGroupInput{
		VideoRateMultiplier: &negative,
	})
	require.Error(t, err)
	require.Nil(t, repo.updated)
}

func TestAdminService_UpdateGroup_InvalidatesAuthCacheOnRPMLimitChange(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID:       1,
		Name:     "existing-group",
		Platform: svc_contracts.PlatformAnthropic,
		Status:   svc_contracts.StatusActive,
		RPMLimit: 10,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	invalidator := &authCacheInvalidatorStub{}
	svc := &svc_administration.AdminServiceImpl{
		InternalGroupRepo:    repo,
		AuthCacheInvalidator: invalidator,
	}

	rpmLimit := 60
	group, err := svc.UpdateGroup(context.Background(), 1, &svc_contracts.UpdateGroupInput{
		RPMLimit: &rpmLimit,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.Equal(t, 60, repo.updated.RPMLimit)
	require.Equal(t, []int64{1}, invalidator.groupIDs, "分组 RPMLimit 写入 auth snapshot，变更后必须失效 API Key 认证缓存")
}

func TestAdminService_UpdateGroup_ReasoningEffortMappingsTriState(t *testing.T) {
	tests := []struct {
		name  string
		input *svc_contracts.UpdateGroupInput
		want  []svc_contracts.ReasoningEffortMapping
	}{
		{
			name:  "nil preserves existing mappings",
			input: &svc_contracts.UpdateGroupInput{},
			want:  []svc_contracts.ReasoningEffortMapping{{From: "max", To: "xhigh"}},
		},
		{
			name: "empty array clears mappings",
			input: func() *svc_contracts.UpdateGroupInput {
				empty := []svc_contracts.ReasoningEffortMapping{}
				return &svc_contracts.UpdateGroupInput{ReasoningEffortMappings: &empty}
			}(),
			want: []svc_contracts.ReasoningEffortMapping{},
		},
		{
			name: "non empty array replaces and canonicalizes mappings",
			input: func() *svc_contracts.UpdateGroupInput {
				replacement := []svc_contracts.ReasoningEffortMapping{{From: " X-HIGH ", To: " high "}}
				return &svc_contracts.UpdateGroupInput{ReasoningEffortMappings: &replacement}
			}(),
			want: []svc_contracts.ReasoningEffortMapping{{From: "xhigh", To: "high"}},
		},
		{
			name: "model scoped mappings are canonicalized independently",
			input: func() *svc_contracts.UpdateGroupInput {
				replacement := []svc_contracts.ReasoningEffortMapping{
					{From: " MAX ", To: " low ", MatchType: "PREFIX", Model: " gpt "},
					{From: "max", To: "medium", Model: "gpt-5.4"},
				}
				return &svc_contracts.UpdateGroupInput{ReasoningEffortMappings: &replacement}
			}(),
			want: []svc_contracts.ReasoningEffortMapping{
				{From: "max", To: "low", MatchType: "prefix", Model: "gpt"},
				{From: "max", To: "medium", MatchType: "exact", Model: "gpt-5.4"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			existing := &svc_contracts.Group{
				ID:                      1,
				Name:                    "openai-group",
				Platform:                svc_contracts.PlatformOpenAI,
				Status:                  svc_contracts.StatusActive,
				ReasoningEffortMappings: []svc_contracts.ReasoningEffortMapping{{From: "max", To: "xhigh"}},
			}
			repo := &groupRepoStubForAdmin{getByID: existing}
			svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

			_, err := svc.UpdateGroup(context.Background(), existing.ID, tt.input)

			require.NoError(t, err)
			require.Equal(t, tt.want, repo.updated.ReasoningEffortMappings)
		})
	}
}

func TestAdminService_UpdateGroup_RejectsInvalidReasoningEffortMappings(t *testing.T) {
	existing := &svc_contracts.Group{
		ID:               1,
		Name:             "openai",
		Platform:         svc_contracts.PlatformOpenAI,
		SubscriptionType: svc_administration.SubscriptionTypeStandard,
		RateMultiplier:   1,
		Status:           svc_contracts.StatusActive,
	}
	repo := &groupRepoStubForInvalidRequestFallback{groups: map[int64]*svc_contracts.Group{existing.ID: existing}}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}
	invalid := []svc_contracts.ReasoningEffortMapping{
		{From: "max", To: "xhigh"},
		{From: " MAX ", To: "high"},
	}

	_, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
		ReasoningEffortMappings: &invalid,
	})

	require.Error(t, err)
	require.Contains(t, err.Error(), "duplicate reasoning effort mapping source")
	require.Nil(t, repo.updated)
}

func TestAdminService_UpdateGroup_ClearsReasoningPolicyForUnsupportedPlatform(t *testing.T) {
	existing := &svc_contracts.Group{
		ID:                          1,
		Name:                        "openai-group",
		Platform:                    svc_contracts.PlatformOpenAI,
		Status:                      svc_contracts.StatusActive,
		MaxReasoningEffort:          "medium",
		MaxReasoningEffortOverLimit: svc_contracts.ReasoningEffortOverLimitDeny,
		ReasoningEffortMappings:     []svc_contracts.ReasoningEffortMapping{{From: "max", To: "xhigh"}},
	}
	repo := &groupRepoStubForAdmin{getByID: existing}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{Platform: svc_contracts.PlatformGemini})

	require.NoError(t, err)
	require.Empty(t, repo.updated.MaxReasoningEffort)
	require.Equal(t, svc_contracts.ReasoningEffortOverLimitDowngrade, repo.updated.MaxReasoningEffortOverLimit)
	require.Empty(t, repo.updated.ReasoningEffortMappings)
}

func TestAdminService_CreateGroup_InvalidPeakRateReturnsBadRequest(t *testing.T) {
	repo := &groupRepoStubForAdmin{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:             "subscription-group",
		RateMultiplier:   1,
		Platform:         svc_contracts.PlatformOpenAI,
		SubscriptionType: svc_administration.SubscriptionTypeSubscription,
		PeakRateEnabled:  true,
		PeakStart:        "20:00",
		PeakEnd:          "08:30",
	})

	require.ErrorContains(t, err, "peak_end")
	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	require.Equal(t, "INVALID_PEAK_RATE_CONFIG", infraerrors.Reason(err))
	require.Nil(t, repo.created)
}

func TestAdminService_UpdateGroup_PeakRateValidation(t *testing.T) {
	tests := []struct {
		name    string
		input   svc_contracts.UpdateGroupInput
		wantErr bool
	}{
		{"cross-day window", svc_contracts.UpdateGroupInput{PeakStart: ptrString("20:00"), PeakEnd: ptrString("08:30")}, true},
		{"partial update invalidates window", svc_contracts.UpdateGroupInput{PeakEnd: ptrString("08:30")}, true},
		{"partial update keeps valid window", svc_contracts.UpdateGroupInput{PeakEnd: ptrString("19:00")}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &groupRepoStubForAdmin{getByID: &svc_contracts.Group{
				ID:                 1,
				Name:               "subscription-group",
				Platform:           svc_contracts.PlatformOpenAI,
				Status:             svc_contracts.StatusActive,
				SubscriptionType:   svc_administration.SubscriptionTypeSubscription,
				PeakRateEnabled:    true,
				PeakStart:          "14:00",
				PeakEnd:            "18:00",
				PeakRateMultiplier: 3,
			}}
			svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

			_, err := svc.UpdateGroup(context.Background(), 1, &tt.input)

			if tt.wantErr {
				require.ErrorContains(t, err, "peak_end")
				require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
				require.Equal(t, "INVALID_PEAK_RATE_CONFIG", infraerrors.Reason(err))
				require.Nil(t, repo.updated)
			} else {
				require.NoError(t, err)
				require.NotNil(t, repo.updated)
				require.Equal(t, "19:00", repo.updated.PeakEnd)
			}
		})
	}
}

func TestAdminService_UpdateGroup_ClearsPeakRateWhenChangingToStandard(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID:                 1,
		Name:               "existing-group",
		Platform:           svc_contracts.PlatformOpenAI,
		Status:             svc_contracts.StatusActive,
		SubscriptionType:   svc_administration.SubscriptionTypeSubscription,
		PeakRateEnabled:    true,
		PeakStart:          "14:00",
		PeakEnd:            "18:00",
		PeakRateMultiplier: 3,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.UpdateGroup(context.Background(), 1, &svc_contracts.UpdateGroupInput{
		SubscriptionType: svc_administration.SubscriptionTypeStandard,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.updated)
	require.Equal(t, svc_administration.SubscriptionTypeStandard, repo.updated.SubscriptionType)
	require.False(t, repo.updated.PeakRateEnabled)
	require.Equal(t, "", repo.updated.PeakStart)
	require.Equal(t, "", repo.updated.PeakEnd)
	require.Equal(t, 1.0, repo.updated.PeakRateMultiplier)
}

func TestAdminService_CreateGroup_NormalizesMessagesDispatchModelConfig(t *testing.T) {
	repo := &groupRepoStubForAdmin{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:           "dispatch-group",
		Description:    "dispatch config",
		Platform:       svc_contracts.PlatformOpenAI,
		RateMultiplier: 1.0,
		MessagesDispatchModelConfig: svc_contracts.OpenAIMessagesDispatchModelConfig{
			OpusMappedModel:   " gpt-5.4-high ",
			SonnetMappedModel: " gpt-5.3-codex ",
			HaikuMappedModel:  " gpt-5.4-mini-medium ",
			ExactModelMappings: map[string]string{
				" claude-sonnet-4-5-20250929 ": " gpt-5.2-high ",
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.created)
	require.Equal(t, svc_contracts.OpenAIMessagesDispatchModelConfig{
		OpusMappedModel:   "gpt-5.4",
		SonnetMappedModel: "gpt-5.3-codex",
		HaikuMappedModel:  "gpt-5.4-mini",
		ExactModelMappings: map[string]string{
			"claude-sonnet-4-5-20250929": "gpt-5.2",
		},
	}, repo.created.MessagesDispatchModelConfig)
}

func TestAdminService_UpdateGroup_NormalizesMessagesDispatchModelConfig(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID:       1,
		Name:     "existing-group",
		Platform: svc_contracts.PlatformOpenAI,
		Status:   svc_contracts.StatusActive,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.UpdateGroup(context.Background(), 1, &svc_contracts.UpdateGroupInput{
		MessagesDispatchModelConfig: &svc_contracts.OpenAIMessagesDispatchModelConfig{
			SonnetMappedModel: " gpt-5.4-medium ",
			ExactModelMappings: map[string]string{
				" claude-haiku-4-5-20251001 ": " gpt-5.4-mini-high ",
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.updated)
	require.Equal(t, svc_contracts.OpenAIMessagesDispatchModelConfig{
		SonnetMappedModel: "gpt-5.4",
		ExactModelMappings: map[string]string{
			"claude-haiku-4-5-20251001": "gpt-5.4-mini",
		},
	}, repo.updated.MessagesDispatchModelConfig)
}

func TestAdminService_CreateGroup_ClearsMessagesDispatchFieldsForNonOpenAIPlatform(t *testing.T) {
	repo := &groupRepoStubForAdmin{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:                  "anthropic-group",
		Description:           "non-openai",
		Platform:              svc_contracts.PlatformAnthropic,
		RateMultiplier:        1.0,
		AllowMessagesDispatch: true,
		AllowLive:             true,
		DefaultMappedModel:    "gpt-5.4",
		MessagesDispatchModelConfig: svc_contracts.OpenAIMessagesDispatchModelConfig{
			OpusMappedModel: "gpt-5.4",
		},
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.created)
	require.False(t, repo.created.AllowMessagesDispatch)
	require.False(t, repo.created.AllowLive)
	require.Empty(t, repo.created.DefaultMappedModel)
	require.Equal(t, svc_contracts.OpenAIMessagesDispatchModelConfig{}, repo.created.MessagesDispatchModelConfig)
}

func TestAdminService_CreateCompositeGroupPreservesLive(t *testing.T) {
	repo := &groupRepoStubForAdmin{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:           "composite-group",
		Platform:       svc_contracts.PlatformComposite,
		RateMultiplier: 1.0,
		AllowLive:      true,
	})

	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.created)
	require.True(t, repo.created.AllowLive)
}

func TestAdminService_CreateGroup_NormalizesForceOpenAIFastByPlatform(t *testing.T) {
	for _, tt := range []struct {
		name     string
		platform string
		want     bool
	}{
		{name: "openai", platform: svc_contracts.PlatformOpenAI, want: true},
		{name: "composite", platform: svc_contracts.PlatformComposite, want: true},
		{name: "anthropic", platform: svc_contracts.PlatformAnthropic, want: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &groupRepoStubForAdmin{}
			svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

			group, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
				Name: "fast-" + tt.name, Platform: tt.platform, RateMultiplier: 1, ForceOpenAIFast: true, FreeOpenAIFast: true,
			})

			require.NoError(t, err)
			require.NotNil(t, group)
			require.Equal(t, tt.want, repo.created.ForceOpenAIFast)
			require.Equal(t, tt.want, repo.created.FreeOpenAIFast)
		})
	}
}

func TestAdminService_UpdateGroup_ClearsForceOpenAIFastWhenPlatformChanges(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID: 1, Name: "existing-fast", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive, ForceOpenAIFast: true, FreeOpenAIFast: true,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.UpdateGroup(context.Background(), existingGroup.ID, &svc_contracts.UpdateGroupInput{
		Platform: svc_contracts.PlatformAnthropic,
	})

	require.NoError(t, err)
	require.NotNil(t, group)
	require.False(t, repo.updated.ForceOpenAIFast)
	require.False(t, repo.updated.FreeOpenAIFast)
}

func TestAdminService_UpdateGroup_ForceOpenAIFastInvalidatesAuthCache(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID: 1, Name: "existing-fast", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	invalidator := &authCacheInvalidatorStub{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo, AuthCacheInvalidator: invalidator}
	enabled := true

	group, err := svc.UpdateGroup(context.Background(), existingGroup.ID, &svc_contracts.UpdateGroupInput{
		ForceOpenAIFast: &enabled,
		FreeOpenAIFast:  &enabled,
	})

	require.NoError(t, err)
	require.NotNil(t, group)
	require.True(t, repo.updated.ForceOpenAIFast)
	require.True(t, repo.updated.FreeOpenAIFast)
	require.Equal(t, []int64{existingGroup.ID}, invalidator.groupIDs)
}

func TestAdminService_UpdateCompositeGroupPreservesLive(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID:       1,
		Name:     "composite-group",
		Platform: svc_contracts.PlatformComposite,
		Status:   svc_contracts.StatusActive,
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}
	allowLive := true

	group, err := svc.UpdateGroup(context.Background(), existingGroup.ID, &svc_contracts.UpdateGroupInput{
		AllowLive: &allowLive,
	})

	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.updated)
	require.True(t, repo.updated.AllowLive)
}

func TestAdminService_UpdateGroup_ClearsMessagesDispatchFieldsWhenPlatformChangesAwayFromOpenAI(t *testing.T) {
	existingGroup := &svc_contracts.Group{
		ID:                    1,
		Name:                  "existing-openai-group",
		Platform:              svc_contracts.PlatformOpenAI,
		Status:                svc_contracts.StatusActive,
		AllowMessagesDispatch: true,
		AllowLive:             true,
		DefaultMappedModel:    "gpt-5.4",
		MessagesDispatchModelConfig: svc_contracts.OpenAIMessagesDispatchModelConfig{
			SonnetMappedModel: "gpt-5.3-codex",
		},
	}
	repo := &groupRepoStubForAdmin{getByID: existingGroup}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.UpdateGroup(context.Background(), 1, &svc_contracts.UpdateGroupInput{
		Platform: svc_contracts.PlatformAnthropic,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.updated)
	require.Equal(t, svc_contracts.PlatformAnthropic, repo.updated.Platform)
	require.False(t, repo.updated.AllowMessagesDispatch)
	require.False(t, repo.updated.AllowLive)
	require.Empty(t, repo.updated.DefaultMappedModel)
	require.Equal(t, svc_contracts.OpenAIMessagesDispatchModelConfig{}, repo.updated.MessagesDispatchModelConfig)
}

func TestAdminService_ListGroups_WithSearch(t *testing.T) {
	// 测试：
	// 1. search 参数正常传递到 repository 层
	// 2. search 为空字符串时的行为
	// 3. search 与其他过滤条件组合使用

	t.Run("search 参数正常传递到 repository 层", func(t *testing.T) {
		repo := &groupRepoStubForAdmin{
			listWithFiltersGroups: []svc_contracts.Group{{ID: 1, Name: "alpha"}},
			listWithFiltersResult: &pagination.PaginationResult{Total: 1},
		}
		svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

		groups, total, err := svc.ListGroups(context.Background(), 1, 20, "", "", "alpha", nil, "", "")
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		require.Equal(t, []svc_contracts.Group{{ID: 1, Name: "alpha"}}, groups)

		require.Equal(t, 1, repo.listWithFiltersCalls)
		require.Equal(t, pagination.PaginationParams{Page: 1, PageSize: 20}, repo.listWithFiltersParams)
		require.Equal(t, "alpha", repo.listWithFiltersSearch)
		require.Nil(t, repo.listWithFiltersIsExclusive)
	})

	t.Run("search 为空字符串时传递空字符串", func(t *testing.T) {
		repo := &groupRepoStubForAdmin{
			listWithFiltersGroups: []svc_contracts.Group{},
			listWithFiltersResult: &pagination.PaginationResult{Total: 0},
		}
		svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

		groups, total, err := svc.ListGroups(context.Background(), 2, 10, "", "", "", nil, "", "")
		require.NoError(t, err)
		require.Empty(t, groups)
		require.Equal(t, int64(0), total)

		require.Equal(t, 1, repo.listWithFiltersCalls)
		require.Equal(t, pagination.PaginationParams{Page: 2, PageSize: 10}, repo.listWithFiltersParams)
		require.Equal(t, "", repo.listWithFiltersSearch)
		require.Nil(t, repo.listWithFiltersIsExclusive)
	})

	t.Run("search 与其他过滤条件组合使用", func(t *testing.T) {
		isExclusive := true
		repo := &groupRepoStubForAdmin{
			listWithFiltersGroups: []svc_contracts.Group{{ID: 2, Name: "beta"}},
			listWithFiltersResult: &pagination.PaginationResult{Total: 42},
		}
		svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

		groups, total, err := svc.ListGroups(context.Background(), 3, 50, svc_contracts.PlatformAntigravity, svc_contracts.StatusActive, "beta", &isExclusive, "", "")
		require.NoError(t, err)
		require.Equal(t, int64(42), total)
		require.Equal(t, []svc_contracts.Group{{ID: 2, Name: "beta"}}, groups)

		require.Equal(t, 1, repo.listWithFiltersCalls)
		require.Equal(t, pagination.PaginationParams{Page: 3, PageSize: 50}, repo.listWithFiltersParams)
		require.Equal(t, svc_contracts.PlatformAntigravity, repo.listWithFiltersPlatform)
		require.Equal(t, svc_contracts.StatusActive, repo.listWithFiltersStatus)
		require.Equal(t, "beta", repo.listWithFiltersSearch)
		require.NotNil(t, repo.listWithFiltersIsExclusive)
		require.True(t, *repo.listWithFiltersIsExclusive)
	})
}

func TestAdminService_ValidateFallbackGroup_DetectsCycle(t *testing.T) {
	groupID := int64(1)
	fallbackID := int64(2)
	repo := &groupRepoStubForFallbackCycle{
		groups: map[int64]*svc_contracts.Group{
			groupID: {
				ID:              groupID,
				FallbackGroupID: &fallbackID,
			},
			fallbackID: {
				ID:              fallbackID,
				FallbackGroupID: &groupID,
			},
		},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	err := svc.ValidateFallbackGroup(context.Background(), groupID, fallbackID)
	require.Error(t, err)
	require.Contains(t, err.Error(), "fallback group cycle")
}

type groupRepoStubForFallbackCycle struct {
	groups map[int64]*svc_contracts.Group
}

func (s *groupRepoStubForFallbackCycle) Create(_ context.Context, _ *svc_contracts.Group) error {
	panic("unexpected Create call")
}

func (s *groupRepoStubForFallbackCycle) Update(_ context.Context, _ *svc_contracts.Group) error {
	panic("unexpected Update call")
}

func (s *groupRepoStubForFallbackCycle) GetByID(ctx context.Context, id int64) (*svc_contracts.Group, error) {
	return s.GetByIDLite(ctx, id)
}

func (s *groupRepoStubForFallbackCycle) GetByIDLite(_ context.Context, id int64) (*svc_contracts.Group, error) {
	if g, ok := s.groups[id]; ok {
		return g, nil
	}
	return nil, svc_contracts.ErrGroupNotFound
}

func (s *groupRepoStubForFallbackCycle) Delete(_ context.Context, _ int64) error {
	panic("unexpected Delete call")
}

func (s *groupRepoStubForFallbackCycle) DeleteCascade(_ context.Context, _ int64) ([]int64, error) {
	panic("unexpected DeleteCascade call")
}

func (s *groupRepoStubForFallbackCycle) List(_ context.Context, _ pagination.PaginationParams) ([]svc_contracts.Group, *pagination.PaginationResult, error) {
	panic("unexpected List call")
}

func (s *groupRepoStubForFallbackCycle) ListWithFilters(_ context.Context, _ pagination.PaginationParams, _, _, _ string, _ *bool) ([]svc_contracts.Group, *pagination.PaginationResult, error) {
	panic("unexpected ListWithFilters call")
}

func (s *groupRepoStubForFallbackCycle) ListActive(_ context.Context) ([]svc_contracts.Group, error) {
	panic("unexpected ListActive call")
}

func (s *groupRepoStubForFallbackCycle) ListActiveByPlatform(_ context.Context, _ string) ([]svc_contracts.Group, error) {
	panic("unexpected ListActiveByPlatform call")
}

func (s *groupRepoStubForFallbackCycle) ExistsByName(_ context.Context, _ string) (bool, error) {
	panic("unexpected ExistsByName call")
}

func (s *groupRepoStubForFallbackCycle) GetAccountCount(_ context.Context, _ int64) (int64, int64, error) {
	panic("unexpected GetAccountCount call")
}

func (s *groupRepoStubForFallbackCycle) DeleteAccountGroupsByGroupID(_ context.Context, _ int64) (int64, error) {
	panic("unexpected DeleteAccountGroupsByGroupID call")
}

func (s *groupRepoStubForFallbackCycle) BindAccountsToGroup(_ context.Context, _ int64, _ []int64) error {
	panic("unexpected BindAccountsToGroup call")
}

func (s *groupRepoStubForFallbackCycle) GetAccountIDsByGroupIDs(_ context.Context, _ []int64) ([]int64, error) {
	panic("unexpected GetAccountIDsByGroupIDs call")
}

func (s *groupRepoStubForFallbackCycle) UpdateSortOrders(_ context.Context, _ []svc_contracts.GroupSortOrderUpdate) error {
	return nil
}

type groupRepoStubForInvalidRequestFallback struct {
	groups  map[int64]*svc_contracts.Group
	created *svc_contracts.Group
	updated *svc_contracts.Group
}

func (s *groupRepoStubForInvalidRequestFallback) Create(_ context.Context, g *svc_contracts.Group) error {
	s.created = g
	return nil
}

func (s *groupRepoStubForInvalidRequestFallback) Update(_ context.Context, g *svc_contracts.Group) error {
	s.updated = g
	return nil
}

func (s *groupRepoStubForInvalidRequestFallback) GetByID(ctx context.Context, id int64) (*svc_contracts.Group, error) {
	return s.GetByIDLite(ctx, id)
}

func (s *groupRepoStubForInvalidRequestFallback) GetByIDLite(_ context.Context, id int64) (*svc_contracts.Group, error) {
	if g, ok := s.groups[id]; ok {
		return g, nil
	}
	return nil, svc_contracts.ErrGroupNotFound
}

func (s *groupRepoStubForInvalidRequestFallback) Delete(_ context.Context, _ int64) error {
	panic("unexpected Delete call")
}

func (s *groupRepoStubForInvalidRequestFallback) DeleteCascade(_ context.Context, _ int64) ([]int64, error) {
	panic("unexpected DeleteCascade call")
}

func (s *groupRepoStubForInvalidRequestFallback) List(_ context.Context, _ pagination.PaginationParams) ([]svc_contracts.Group, *pagination.PaginationResult, error) {
	panic("unexpected List call")
}

func (s *groupRepoStubForInvalidRequestFallback) ListWithFilters(_ context.Context, _ pagination.PaginationParams, _, _, _ string, _ *bool) ([]svc_contracts.Group, *pagination.PaginationResult, error) {
	panic("unexpected ListWithFilters call")
}

func (s *groupRepoStubForInvalidRequestFallback) ListActive(_ context.Context) ([]svc_contracts.Group, error) {
	panic("unexpected ListActive call")
}

func (s *groupRepoStubForInvalidRequestFallback) ListActiveByPlatform(_ context.Context, _ string) ([]svc_contracts.Group, error) {
	panic("unexpected ListActiveByPlatform call")
}

func (s *groupRepoStubForInvalidRequestFallback) ExistsByName(_ context.Context, _ string) (bool, error) {
	panic("unexpected ExistsByName call")
}

func (s *groupRepoStubForInvalidRequestFallback) GetAccountCount(_ context.Context, _ int64) (int64, int64, error) {
	panic("unexpected GetAccountCount call")
}

func (s *groupRepoStubForInvalidRequestFallback) DeleteAccountGroupsByGroupID(_ context.Context, _ int64) (int64, error) {
	panic("unexpected DeleteAccountGroupsByGroupID call")
}

func (s *groupRepoStubForInvalidRequestFallback) GetAccountIDsByGroupIDs(_ context.Context, _ []int64) ([]int64, error) {
	panic("unexpected GetAccountIDsByGroupIDs call")
}

func (s *groupRepoStubForInvalidRequestFallback) BindAccountsToGroup(_ context.Context, _ int64, _ []int64) error {
	panic("unexpected BindAccountsToGroup call")
}

func (s *groupRepoStubForInvalidRequestFallback) UpdateSortOrders(_ context.Context, _ []svc_contracts.GroupSortOrderUpdate) error {
	return nil
}

func TestAdminService_CreateGroup_InvalidRequestFallbackRejectsUnsupportedPlatform(t *testing.T) {
	fallbackID := int64(10)
	repo := &groupRepoStubForInvalidRequestFallback{
		groups: map[int64]*svc_contracts.Group{
			fallbackID: {ID: fallbackID, Platform: svc_contracts.PlatformAnthropic, SubscriptionType: svc_administration.SubscriptionTypeStandard},
		},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:                            "g1",
		Platform:                        svc_contracts.PlatformOpenAI,
		RateMultiplier:                  1.0,
		SubscriptionType:                svc_administration.SubscriptionTypeStandard,
		FallbackGroupIDOnInvalidRequest: &fallbackID,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid request fallback only supported for anthropic or antigravity groups")
	require.Nil(t, repo.created)
}

func TestAdminService_CreateGroup_InvalidRequestFallbackRejectsSubscription(t *testing.T) {
	fallbackID := int64(10)
	repo := &groupRepoStubForInvalidRequestFallback{
		groups: map[int64]*svc_contracts.Group{
			fallbackID: {ID: fallbackID, Platform: svc_contracts.PlatformAnthropic, SubscriptionType: svc_administration.SubscriptionTypeStandard},
		},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:                            "g1",
		Platform:                        svc_contracts.PlatformAnthropic,
		RateMultiplier:                  1.0,
		SubscriptionType:                svc_administration.SubscriptionTypeSubscription,
		FallbackGroupIDOnInvalidRequest: &fallbackID,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "subscription groups cannot set invalid request fallback")
	require.Nil(t, repo.created)
}

func TestAdminService_CreateGroup_InvalidRequestFallbackRejectsFallbackGroup(t *testing.T) {
	tests := []struct {
		name        string
		fallback    *svc_contracts.Group
		wantMessage string
	}{
		{
			name:        "openai_target",
			fallback:    &svc_contracts.Group{ID: 10, Platform: svc_contracts.PlatformOpenAI, SubscriptionType: svc_administration.SubscriptionTypeStandard},
			wantMessage: "fallback group must be anthropic platform",
		},
		{
			name:        "antigravity_target",
			fallback:    &svc_contracts.Group{ID: 10, Platform: svc_contracts.PlatformAntigravity, SubscriptionType: svc_administration.SubscriptionTypeStandard},
			wantMessage: "fallback group must be anthropic platform",
		},
		{
			name:        "subscription_group",
			fallback:    &svc_contracts.Group{ID: 10, Platform: svc_contracts.PlatformAnthropic, SubscriptionType: svc_administration.SubscriptionTypeSubscription},
			wantMessage: "fallback group cannot be subscription type",
		},
		{
			name: "nested_fallback",
			fallback: &svc_contracts.Group{
				ID:                              10,
				Platform:                        svc_contracts.PlatformAnthropic,
				SubscriptionType:                svc_administration.SubscriptionTypeStandard,
				FallbackGroupIDOnInvalidRequest: func() *int64 { v := int64(99); return &v }(),
			},
			wantMessage: "fallback group cannot have invalid request fallback configured",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fallbackID := tc.fallback.ID
			repo := &groupRepoStubForInvalidRequestFallback{
				groups: map[int64]*svc_contracts.Group{
					fallbackID: tc.fallback,
				},
			}
			svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

			_, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
				Name:                            "g1",
				Platform:                        svc_contracts.PlatformAnthropic,
				RateMultiplier:                  1.0,
				SubscriptionType:                svc_administration.SubscriptionTypeStandard,
				FallbackGroupIDOnInvalidRequest: &fallbackID,
			})
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.wantMessage)
			require.Nil(t, repo.created)
		})
	}
}

func TestAdminService_CreateGroup_InvalidRequestFallbackNotFound(t *testing.T) {
	fallbackID := int64(10)
	repo := &groupRepoStubForInvalidRequestFallback{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:                            "g1",
		Platform:                        svc_contracts.PlatformAnthropic,
		RateMultiplier:                  1.0,
		SubscriptionType:                svc_administration.SubscriptionTypeStandard,
		FallbackGroupIDOnInvalidRequest: &fallbackID,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "fallback group not found")
	require.Nil(t, repo.created)
}

func TestAdminService_CreateGroup_InvalidRequestFallbackAllowsAntigravity(t *testing.T) {
	fallbackID := int64(10)
	repo := &groupRepoStubForInvalidRequestFallback{
		groups: map[int64]*svc_contracts.Group{
			fallbackID: {ID: fallbackID, Platform: svc_contracts.PlatformAnthropic, SubscriptionType: svc_administration.SubscriptionTypeStandard},
		},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:                            "g1",
		Platform:                        svc_contracts.PlatformAntigravity,
		RateMultiplier:                  1.0,
		SubscriptionType:                svc_administration.SubscriptionTypeStandard,
		FallbackGroupIDOnInvalidRequest: &fallbackID,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.created)
	require.Equal(t, fallbackID, *repo.created.FallbackGroupIDOnInvalidRequest)
}

func TestAdminService_CreateGroup_InvalidRequestFallbackClearsOnZero(t *testing.T) {
	zero := int64(0)
	repo := &groupRepoStubForInvalidRequestFallback{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name:                            "g1",
		Platform:                        svc_contracts.PlatformAnthropic,
		RateMultiplier:                  1.0,
		SubscriptionType:                svc_administration.SubscriptionTypeStandard,
		FallbackGroupIDOnInvalidRequest: &zero,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.created)
	require.Nil(t, repo.created.FallbackGroupIDOnInvalidRequest)
}

func TestAdminService_UpdateGroup_InvalidRequestFallbackPlatformMismatch(t *testing.T) {
	fallbackID := int64(10)
	existing := &svc_contracts.Group{
		ID:                              1,
		Name:                            "g1",
		Platform:                        svc_contracts.PlatformAnthropic,
		SubscriptionType:                svc_administration.SubscriptionTypeStandard,
		Status:                          svc_contracts.StatusActive,
		FallbackGroupIDOnInvalidRequest: &fallbackID,
	}
	repo := &groupRepoStubForInvalidRequestFallback{
		groups: map[int64]*svc_contracts.Group{
			existing.ID: existing,
			fallbackID:  {ID: fallbackID, Platform: svc_contracts.PlatformAnthropic, SubscriptionType: svc_administration.SubscriptionTypeStandard},
		},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
		Platform: svc_contracts.PlatformOpenAI,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid request fallback only supported for anthropic or antigravity groups")
	require.Nil(t, repo.updated)
}

func TestAdminService_UpdateGroup_InvalidRequestFallbackSubscriptionMismatch(t *testing.T) {
	fallbackID := int64(10)
	existing := &svc_contracts.Group{
		ID:                              1,
		Name:                            "g1",
		Platform:                        svc_contracts.PlatformAnthropic,
		SubscriptionType:                svc_administration.SubscriptionTypeStandard,
		Status:                          svc_contracts.StatusActive,
		FallbackGroupIDOnInvalidRequest: &fallbackID,
	}
	repo := &groupRepoStubForInvalidRequestFallback{
		groups: map[int64]*svc_contracts.Group{
			existing.ID: existing,
			fallbackID:  {ID: fallbackID, Platform: svc_contracts.PlatformAnthropic, SubscriptionType: svc_administration.SubscriptionTypeStandard},
		},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
		SubscriptionType: svc_administration.SubscriptionTypeSubscription,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "subscription groups cannot set invalid request fallback")
	require.Nil(t, repo.updated)
}

func TestAdminService_UpdateGroup_InvalidRequestFallbackClearsOnZero(t *testing.T) {
	fallbackID := int64(10)
	existing := &svc_contracts.Group{
		ID:                              1,
		Name:                            "g1",
		Platform:                        svc_contracts.PlatformAnthropic,
		SubscriptionType:                svc_administration.SubscriptionTypeStandard,
		Status:                          svc_contracts.StatusActive,
		FallbackGroupIDOnInvalidRequest: &fallbackID,
	}
	repo := &groupRepoStubForInvalidRequestFallback{
		groups: map[int64]*svc_contracts.Group{
			existing.ID: existing,
			fallbackID:  {ID: fallbackID, Platform: svc_contracts.PlatformAnthropic, SubscriptionType: svc_administration.SubscriptionTypeStandard},
		},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	clear := int64(0)
	group, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
		Platform:                        svc_contracts.PlatformOpenAI,
		FallbackGroupIDOnInvalidRequest: &clear,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.updated)
	require.Nil(t, repo.updated.FallbackGroupIDOnInvalidRequest)
}

func TestAdminService_UpdateGroup_InvalidRequestFallbackRejectsFallbackGroup(t *testing.T) {
	fallbackID := int64(10)
	existing := &svc_contracts.Group{
		ID:               1,
		Name:             "g1",
		Platform:         svc_contracts.PlatformAnthropic,
		SubscriptionType: svc_administration.SubscriptionTypeStandard,
		Status:           svc_contracts.StatusActive,
	}
	repo := &groupRepoStubForInvalidRequestFallback{
		groups: map[int64]*svc_contracts.Group{
			existing.ID: existing,
			fallbackID:  {ID: fallbackID, Platform: svc_contracts.PlatformAnthropic, SubscriptionType: svc_administration.SubscriptionTypeSubscription},
		},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
		FallbackGroupIDOnInvalidRequest: &fallbackID,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "fallback group cannot be subscription type")
	require.Nil(t, repo.updated)
}

func TestAdminService_UpdateGroup_InvalidRequestFallbackSetSuccess(t *testing.T) {
	fallbackID := int64(10)
	existing := &svc_contracts.Group{
		ID:               1,
		Name:             "g1",
		Platform:         svc_contracts.PlatformAnthropic,
		SubscriptionType: svc_administration.SubscriptionTypeStandard,
		Status:           svc_contracts.StatusActive,
	}
	repo := &groupRepoStubForInvalidRequestFallback{
		groups: map[int64]*svc_contracts.Group{
			existing.ID: existing,
			fallbackID:  {ID: fallbackID, Platform: svc_contracts.PlatformAnthropic, SubscriptionType: svc_administration.SubscriptionTypeStandard},
		},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
		FallbackGroupIDOnInvalidRequest: &fallbackID,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.updated)
	require.Equal(t, fallbackID, *repo.updated.FallbackGroupIDOnInvalidRequest)
}

func TestAdminService_UpdateGroup_InvalidRequestFallbackAllowsAntigravity(t *testing.T) {
	fallbackID := int64(10)
	existing := &svc_contracts.Group{
		ID:               1,
		Name:             "g1",
		Platform:         svc_contracts.PlatformAntigravity,
		SubscriptionType: svc_administration.SubscriptionTypeStandard,
		Status:           svc_contracts.StatusActive,
	}
	repo := &groupRepoStubForInvalidRequestFallback{
		groups: map[int64]*svc_contracts.Group{
			existing.ID: existing,
			fallbackID:  {ID: fallbackID, Platform: svc_contracts.PlatformAnthropic, SubscriptionType: svc_administration.SubscriptionTypeStandard},
		},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
		FallbackGroupIDOnInvalidRequest: &fallbackID,
	})
	require.NoError(t, err)
	require.NotNil(t, group)
	require.NotNil(t, repo.updated)
	require.Equal(t, fallbackID, *repo.updated.FallbackGroupIDOnInvalidRequest)
}

func TestAdminService_CreateCompositeRoute_RejectsNonCompositeGroup(t *testing.T) {
	groupRepo := &groupRepoStubForAdmin{
		getByID: &svc_contracts.Group{ID: 7, Platform: svc_contracts.PlatformOpenAI},
	}
	routeRepo := &compositeRouteRepoStubForAdmin{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: groupRepo, CompositeRouteRepo: routeRepo}

	_, err := svc.CreateCompositeRoute(context.Background(), 7, svc_contracts.CompositeRouteInput{
		PublicModel:    "router/gpt-5",
		TargetPlatform: svc_contracts.PlatformOpenAI,
		Enabled:        true,
	})

	require.Error(t, err)
	require.ErrorContains(t, err, "not a composite group")
	require.Nil(t, routeRepo.created)
}

func TestAdminService_CreateCompositeRoute_NormalizesAndPersists(t *testing.T) {
	groupRepo := &groupRepoStubForAdmin{
		getByID: &svc_contracts.Group{ID: 7, Platform: svc_contracts.PlatformComposite},
	}
	routeRepo := &compositeRouteRepoStubForAdmin{nextID: 99}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: groupRepo, CompositeRouteRepo: routeRepo}

	route, err := svc.CreateCompositeRoute(context.Background(), 7, svc_contracts.CompositeRouteInput{
		PublicModel:    " router/gpt- ",
		MatchType:      svc_gateway.CompositeRouteMatchPrefix,
		TargetPlatform: svc_contracts.PlatformOpenAI,
		Endpoint:       svc_gateway.CompositeRouteEndpointResponses,
		Enabled:        true,
		Notes:          " route note ",
	})

	require.NoError(t, err)
	require.NotNil(t, route)
	require.Equal(t, int64(99), route.ID)
	require.Equal(t, "router/gpt-", route.PublicModel)
	require.Equal(t, svc_gateway.CompositeRouteMatchPrefix, route.MatchType)
	require.Equal(t, svc_contracts.PlatformOpenAI, route.TargetPlatform)
	// prefix 路由留空 upstream_model 不再回填 public_model：留空表示透传原始请求模型。
	require.Equal(t, "", route.UpstreamModel)
	require.Equal(t, svc_gateway.CompositeRouteEndpointResponses, route.Endpoint)
	require.Equal(t, 100, route.Priority)
	require.True(t, route.Enabled)
	require.Equal(t, "route note", route.Notes)
	require.Equal(t, route, routeRepo.created)
}

// TestAdminService_CreateCompositeRoute_ExactEmptyUpstreamBackfillsPublicModel 锁定
// 保守行为：exact 路由留空 upstream_model 仍回填 public_model（持久化/展示契约不变）。
func TestAdminService_CreateCompositeRoute_ExactEmptyUpstreamBackfillsPublicModel(t *testing.T) {
	groupRepo := &groupRepoStubForAdmin{
		getByID: &svc_contracts.Group{ID: 7, Platform: svc_contracts.PlatformComposite},
	}
	routeRepo := &compositeRouteRepoStubForAdmin{nextID: 99}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: groupRepo, CompositeRouteRepo: routeRepo}

	route, err := svc.CreateCompositeRoute(context.Background(), 7, svc_contracts.CompositeRouteInput{
		PublicModel:    "openrouter/gpt-5",
		MatchType:      svc_orchestration.CompositeRouteMatchExact,
		TargetPlatform: svc_contracts.PlatformOpenAI,
		Endpoint:       svc_gateway.CompositeRouteEndpointResponses,
		Enabled:        true,
	})

	require.NoError(t, err)
	require.NotNil(t, route)
	require.Equal(t, svc_orchestration.CompositeRouteMatchExact, route.MatchType)
	require.Equal(t, "openrouter/gpt-5", route.UpstreamModel)
}

func TestAdminService_UpdateAndDeleteCompositeRouteRequireRouteOwnership(t *testing.T) {
	groupRepo := &groupRepoStubForAdmin{
		getByID: &svc_contracts.Group{ID: 7, Platform: svc_contracts.PlatformComposite},
	}
	routeRepo := &compositeRouteRepoStubForAdmin{
		routes: []svc_contracts.CompositeModelRoute{
			{ID: 11, GroupID: 7, PublicModel: "router/gpt-5", TargetPlatform: svc_contracts.PlatformOpenAI, Enabled: true},
			{ID: 12, GroupID: 8, PublicModel: "router/other", TargetPlatform: svc_contracts.PlatformGemini, Enabled: true},
		},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: groupRepo, CompositeRouteRepo: routeRepo}

	updated, err := svc.UpdateCompositeRoute(context.Background(), 7, 11, svc_contracts.CompositeRouteInput{
		PublicModel:    "router/gpt-5",
		TargetPlatform: svc_contracts.PlatformGemini,
		UpstreamModel:  "gemini-2.5-pro",
		Endpoint:       svc_orchestration.CompositeRouteEndpointChatCompletions,
		Priority:       3,
		Enabled:        true,
	})
	require.NoError(t, err)
	require.Equal(t, int64(11), updated.ID)
	require.Equal(t, svc_contracts.PlatformGemini, updated.TargetPlatform)
	require.Equal(t, "gemini-2.5-pro", updated.UpstreamModel)
	require.Equal(t, updated, routeRepo.updated)

	err = svc.DeleteCompositeRoute(context.Background(), 7, 12)
	require.ErrorIs(t, err, svc_administration.ErrCompositeRouteNotFound)
	require.Empty(t, routeRepo.deleted)

	err = svc.DeleteCompositeRoute(context.Background(), 7, 11)
	require.NoError(t, err)
	require.Equal(t, []int64{11}, routeRepo.deleted)
}

func TestAdminService_PreviewCompositeRouteUsesExplicitRoutes(t *testing.T) {
	groupRepo := &groupRepoStubForAdmin{
		getByID: &svc_contracts.Group{ID: 7, Platform: svc_contracts.PlatformComposite},
	}
	routeRepo := &compositeRouteRepoStubForAdmin{
		routes: []svc_contracts.CompositeModelRoute{
			{
				ID:             11,
				GroupID:        7,
				PublicModel:    "openrouter/claude",
				MatchType:      svc_orchestration.CompositeRouteMatchExact,
				TargetPlatform: svc_contracts.PlatformAnthropic,
				UpstreamModel:  "claude-sonnet-4-6",
				Endpoint:       svc_orchestration.CompositeRouteEndpointMessages,
				Priority:       100,
				Enabled:        true,
			},
		},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: groupRepo, CompositeRouteRepo: routeRepo}

	decision, err := svc.PreviewCompositeRoute(context.Background(), 7, svc_contracts.CompositeRoutePreviewRequest{
		Model:    "openrouter/claude",
		Endpoint: svc_orchestration.CompositeRouteEndpointMessages,
	})

	require.NoError(t, err)
	require.NotNil(t, decision)
	require.True(t, decision.Matched)
	require.Equal(t, svc_orchestration.CompositeRouteSourceExplicit, decision.Source)
	require.Equal(t, svc_contracts.PlatformAnthropic, decision.TargetPlatform)
	require.Equal(t, "claude-sonnet-4-6", decision.UpstreamModel)
	require.NotNil(t, decision.Route)
	require.Equal(t, int64(11), decision.Route.ID)
}

// accountRepoStubForGroupCodexManifest 支撑固定账号 manifest 配置校验测试。
type accountRepoStubForGroupCodexManifest struct {
	svc_contracts.AccountRepository
	accounts []svc_contracts.Account
}

func (s *accountRepoStubForGroupCodexManifest) ListByGroup(_ context.Context, _ int64) ([]svc_contracts.Account, error) {
	return append([]svc_contracts.Account(nil), s.accounts...), nil
}

func openAIGroupCodexManifestAccounts(ids ...int64) []svc_contracts.Account {
	accounts := make([]svc_contracts.Account, 0, len(ids))
	for _, id := range ids {
		accounts = append(accounts, svc_contracts.Account{
			ID: id, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth,
			Status: svc_contracts.StatusActive, Schedulable: true,
		})
	}
	return accounts
}

func TestAdminService_UpdateGroup_CodexModelsManifestConfigValidation(t *testing.T) {
	t.Run("enabled with empty list rejected", func(t *testing.T) {
		existing := &svc_contracts.Group{ID: 1, Name: "g", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive}
		repo := &groupRepoStubForAdmin{getByID: existing}
		svc := &svc_administration.AdminServiceImpl{
			InternalGroupRepo:   repo,
			InternalAccountRepo: &accountRepoStubForGroupCodexManifest{},
		}

		_, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
			CodexModelsManifestConfig: &svc_contracts.GroupCodexModelsManifestConfig{Enabled: true},
		})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
		require.Equal(t, "INVALID_CODEX_MODELS_MANIFEST_CONFIG", infraerrors.Reason(err))
		require.Nil(t, repo.updated)
	})

	t.Run("non-member or non-openai account rejected", func(t *testing.T) {
		existing := &svc_contracts.Group{ID: 1, Name: "g", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive}
		repo := &groupRepoStubForAdmin{getByID: existing}
		anthropicMember := svc_contracts.Account{ID: 30, Platform: svc_contracts.PlatformAnthropic, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive}
		inactiveMember := svc_contracts.Account{ID: 40, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusDisabled}
		svc := &svc_administration.AdminServiceImpl{
			InternalGroupRepo:   repo,
			InternalAccountRepo: &accountRepoStubForGroupCodexManifest{accounts: append(openAIGroupCodexManifestAccounts(10, 20), anthropicMember, inactiveMember)},
		}

		_, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
			CodexModelsManifestConfig: &svc_contracts.GroupCodexModelsManifestConfig{
				Enabled:    true,
				AccountIDs: []int64{10, 30, 40, 99},
			},
		})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
		require.Equal(t, "INVALID_CODEX_MODELS_MANIFEST_CONFIG", infraerrors.Reason(err))
		require.Contains(t, err.Error(), "30")
		require.Contains(t, err.Error(), "40")
		require.Contains(t, err.Error(), "99")
		require.Nil(t, repo.updated)
	})

	t.Run("more than ten accounts rejected", func(t *testing.T) {
		existing := &svc_contracts.Group{ID: 1, Name: "g", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive}
		repo := &groupRepoStubForAdmin{getByID: existing}
		ids := make([]int64, 0, 11)
		for id := int64(1); id <= 11; id++ {
			ids = append(ids, id)
		}
		svc := &svc_administration.AdminServiceImpl{
			InternalGroupRepo:   repo,
			InternalAccountRepo: &accountRepoStubForGroupCodexManifest{accounts: openAIGroupCodexManifestAccounts(ids...)},
		}

		_, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
			CodexModelsManifestConfig: &svc_contracts.GroupCodexModelsManifestConfig{Enabled: true, AccountIDs: ids},
		})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
		require.Equal(t, "INVALID_CODEX_MODELS_MANIFEST_CONFIG", infraerrors.Reason(err))
		require.Nil(t, repo.updated)
	})

	t.Run("duplicate ids deduplicated preserving order", func(t *testing.T) {
		existing := &svc_contracts.Group{ID: 1, Name: "g", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive}
		repo := &groupRepoStubForAdmin{getByID: existing}
		svc := &svc_administration.AdminServiceImpl{
			InternalGroupRepo:   repo,
			InternalAccountRepo: &accountRepoStubForGroupCodexManifest{accounts: openAIGroupCodexManifestAccounts(1, 2, 3)},
		}

		group, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
			CodexModelsManifestConfig: &svc_contracts.GroupCodexModelsManifestConfig{
				Enabled:    true,
				AccountIDs: []int64{3, 1, 3, 2, 1},
			},
		})

		require.NoError(t, err)
		require.Equal(t, []int64{3, 1, 2}, repo.updated.CodexModelsManifestConfig.AccountIDs)
		require.True(t, group.CodexModelsManifestConfig.Enabled)
	})

	t.Run("valid config accepted", func(t *testing.T) {
		existing := &svc_contracts.Group{ID: 1, Name: "g", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive}
		repo := &groupRepoStubForAdmin{getByID: existing}
		svc := &svc_administration.AdminServiceImpl{
			InternalGroupRepo:   repo,
			InternalAccountRepo: &accountRepoStubForGroupCodexManifest{accounts: openAIGroupCodexManifestAccounts(10, 20)},
		}

		group, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
			CodexModelsManifestConfig: &svc_contracts.GroupCodexModelsManifestConfig{
				Enabled:             true,
				AccountIDs:          []int64{10, 20},
				FallbackToScheduler: true,
			},
		})

		require.NoError(t, err)
		require.True(t, group.CodexModelsManifestConfig.Enabled)
		require.Equal(t, []int64{10, 20}, repo.updated.CodexModelsManifestConfig.AccountIDs)
		require.True(t, repo.updated.CodexModelsManifestConfig.FallbackToScheduler)
	})
}

func TestAdminService_UpdateGroup_CodexModelsManifestConfigZeroedForNonOpenAIPlatform(t *testing.T) {
	existing := &svc_contracts.Group{ID: 1, Name: "g", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive}
	repo := &groupRepoStubForAdmin{getByID: existing}
	svc := &svc_administration.AdminServiceImpl{
		InternalGroupRepo:   repo,
		InternalAccountRepo: &accountRepoStubForGroupCodexManifest{},
	}

	group, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{
		Platform: svc_contracts.PlatformAnthropic,
		CodexModelsManifestConfig: &svc_contracts.GroupCodexModelsManifestConfig{
			Enabled:             true,
			AccountIDs:          []int64{1, 2},
			FallbackToScheduler: true,
		},
	})

	require.NoError(t, err)
	require.Equal(t, svc_contracts.GroupCodexModelsManifestConfig{}, repo.updated.CodexModelsManifestConfig)
	require.Equal(t, svc_contracts.GroupCodexModelsManifestConfig{}, group.CodexModelsManifestConfig)
}

func TestAdminService_UpdateGroup_CodexModelsManifestConfigUntouchedWhenOmitted(t *testing.T) {
	existing := &svc_contracts.Group{
		ID: 1, Name: "g", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive,
		CodexModelsManifestConfig: svc_contracts.GroupCodexModelsManifestConfig{
			Enabled:    true,
			AccountIDs: []int64{10},
		},
	}
	repo := &groupRepoStubForAdmin{getByID: existing}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.UpdateGroup(context.Background(), existing.ID, &svc_contracts.UpdateGroupInput{Name: "renamed"})

	require.NoError(t, err)
	require.Equal(t, existing.CodexModelsManifestConfig, repo.updated.CodexModelsManifestConfig)
}

func TestAdminService_CreateGroup_CodexModelsManifestConfigEnabledRejected(t *testing.T) {
	repo := &groupRepoStubForAdmin{createID: 61}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	_, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name: "codex-pinned", Platform: svc_contracts.PlatformOpenAI, RateMultiplier: 1,
		CodexModelsManifestConfig: svc_contracts.GroupCodexModelsManifestConfig{
			Enabled:    true,
			AccountIDs: []int64{1},
		},
	})

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	require.Equal(t, "INVALID_CODEX_MODELS_MANIFEST_CONFIG", infraerrors.Reason(err))
	require.Nil(t, repo.created)
}

func TestAdminService_CreateGroup_CodexModelsManifestConfigDisabledAccepted(t *testing.T) {
	repo := &groupRepoStubForAdmin{createID: 62}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	group, err := svc.CreateGroup(context.Background(), &svc_contracts.CreateGroupInput{
		Name: "codex-pinned-off", Platform: svc_contracts.PlatformOpenAI, RateMultiplier: 1,
		CodexModelsManifestConfig: svc_contracts.GroupCodexModelsManifestConfig{
			Enabled:    false,
			AccountIDs: []int64{1, 1, 2},
		},
	})

	require.NoError(t, err)
	require.Equal(t, []int64{1, 2}, group.CodexModelsManifestConfig.AccountIDs)
	require.False(t, repo.created.CodexModelsManifestConfig.Enabled)
}
