//go:build unit

package gateway_test

import (
	context "context"
	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
)

// stubGroupRepoForAvailable 是 ListAvailable 测试用的 GroupRepository stub，
// 仅实现 ListActive；其他方法对本测试无关，返回零值即可。
// listActiveErr 非 nil 时，ListActive 返回该错误用于错误传播测试。
// listActiveCalls 记录调用次数，用于断言「失败短路时不再访问 groupRepo」等行为。
type stubGroupRepoForAvailable struct {
	activeGroups    []svc_contracts.Group
	listActiveErr   error
	listActiveCalls int
}

func (s *stubGroupRepoForAvailable) ListActive(ctx context.Context) ([]svc_contracts.Group, error) {
	s.listActiveCalls++
	if s.listActiveErr != nil {
		return nil, s.listActiveErr
	}
	return s.activeGroups, nil
}

func (s *stubGroupRepoForAvailable) Create(ctx context.Context, group *svc_contracts.Group) error {
	return nil
}

func (s *stubGroupRepoForAvailable) GetByID(ctx context.Context, id int64) (*svc_contracts.Group, error) {
	return nil, nil
}

func (s *stubGroupRepoForAvailable) GetByIDLite(ctx context.Context, id int64) (*svc_contracts.Group, error) {
	return nil, nil
}

func (s *stubGroupRepoForAvailable) Update(ctx context.Context, group *svc_contracts.Group) error {
	return nil
}

func (s *stubGroupRepoForAvailable) Delete(ctx context.Context, id int64) error { return nil }

func (s *stubGroupRepoForAvailable) DeleteCascade(ctx context.Context, id int64) ([]int64, error) {
	return nil, nil
}

func (s *stubGroupRepoForAvailable) List(ctx context.Context, params pagination.PaginationParams) ([]svc_contracts.Group, *pagination.PaginationResult, error) {
	return nil, nil, nil
}

func (s *stubGroupRepoForAvailable) ListWithFilters(ctx context.Context, params pagination.PaginationParams, platform, status, search string, isExclusive *bool) ([]svc_contracts.Group, *pagination.PaginationResult, error) {
	return nil, nil, nil
}

func (s *stubGroupRepoForAvailable) ListActiveByPlatform(ctx context.Context, platform string) ([]svc_contracts.Group, error) {
	return nil, nil
}

func (s *stubGroupRepoForAvailable) ExistsByName(ctx context.Context, name string) (bool, error) {
	return false, nil
}

func (s *stubGroupRepoForAvailable) GetAccountCount(ctx context.Context, groupID int64) (int64, int64, error) {
	return 0, 0, nil
}

func (s *stubGroupRepoForAvailable) DeleteAccountGroupsByGroupID(ctx context.Context, groupID int64) (int64, error) {
	return 0, nil
}

func (s *stubGroupRepoForAvailable) GetAccountIDsByGroupIDs(ctx context.Context, groupIDs []int64) ([]int64, error) {
	return nil, nil
}

func (s *stubGroupRepoForAvailable) BindAccountsToGroup(ctx context.Context, groupID int64, accountIDs []int64) error {
	return nil
}

func (s *stubGroupRepoForAvailable) UpdateSortOrders(ctx context.Context, updates []svc_contracts.GroupSortOrderUpdate) error {
	return nil
}

// newAvailableChannelService 构造一个 ChannelService，channelRepo.ListAll 返回给定 channels，
// groupRepo 由参数决定。传入空 stub 表示「活跃分组列表为空」。
func newAvailableChannelService(channels []svc_gateway.Channel, groupRepo svc_contracts.GroupRepository) *svc_contracts.ChannelService {
	repo := &mockChannelRepository{
		listAllFn: func(ctx context.Context) ([]svc_gateway.Channel, error) { return channels, nil },
	}
	return svc_orchestration.NewChannelService(repo, groupRepo, nil, nil, nil)
}
