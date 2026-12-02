package payments_test

import (
	context "context"
	strconv "strconv"

	time "time"

	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

type groupRepoNoop struct{}

func (groupRepoNoop) Create(context.Context, *svc_contracts.Group) error {
	panic("unexpected Create call")
}

func (groupRepoNoop) GetByID(context.Context, int64) (*svc_contracts.Group, error) {
	panic("unexpected GetByID call")
}

func (groupRepoNoop) GetByIDLite(context.Context, int64) (*svc_contracts.Group, error) {
	panic("unexpected GetByIDLite call")
}

func (groupRepoNoop) Update(context.Context, *svc_contracts.Group) error {
	panic("unexpected Update call")
}

func (groupRepoNoop) Delete(context.Context, int64) error { panic("unexpected Delete call") }

func (groupRepoNoop) DeleteCascade(context.Context, int64) ([]int64, error) {
	panic("unexpected DeleteCascade call")
}

func (groupRepoNoop) List(context.Context, pagination.PaginationParams) ([]svc_contracts.Group, *pagination.PaginationResult, error) {
	panic("unexpected List call")
}

func (groupRepoNoop) ListWithFilters(context.Context, pagination.PaginationParams, string, string, string, *bool) ([]svc_contracts.Group, *pagination.PaginationResult, error) {
	panic("unexpected ListWithFilters call")
}

func (groupRepoNoop) ListActive(context.Context) ([]svc_contracts.Group, error) {
	panic("unexpected ListActive call")
}

func (groupRepoNoop) ListActiveByPlatform(context.Context, string) ([]svc_contracts.Group, error) {
	panic("unexpected ListActiveByPlatform call")
}

func (groupRepoNoop) ExistsByName(context.Context, string) (bool, error) {
	panic("unexpected ExistsByName call")
}

func (groupRepoNoop) GetAccountCount(context.Context, int64) (int64, int64, error) {
	panic("unexpected GetAccountCount call")
}

func (groupRepoNoop) DeleteAccountGroupsByGroupID(context.Context, int64) (int64, error) {
	panic("unexpected DeleteAccountGroupsByGroupID call")
}

func (groupRepoNoop) GetAccountIDsByGroupIDs(context.Context, []int64) ([]int64, error) {
	panic("unexpected GetAccountIDsByGroupIDs call")
}

func (groupRepoNoop) BindAccountsToGroup(context.Context, int64, []int64) error {
	panic("unexpected BindAccountsToGroup call")
}

func (groupRepoNoop) UpdateSortOrders(context.Context, []svc_contracts.GroupSortOrderUpdate) error {
	panic("unexpected UpdateSortOrders call")
}

type subscriptionGroupRepoStub struct {
	groupRepoNoop
	group *svc_contracts.Group
}

func (s *subscriptionGroupRepoStub) GetByID(context.Context, int64) (*svc_contracts.Group, error) {
	return s.group, nil
}

type userSubRepoNoop struct{}

func (userSubRepoNoop) Create(context.Context, *svc_contracts.UserSubscription) error {
	panic("unexpected Create call")
}

func (userSubRepoNoop) GetByID(context.Context, int64) (*svc_contracts.UserSubscription, error) {
	panic("unexpected GetByID call")
}

func (userSubRepoNoop) GetByIDForUpdate(context.Context, int64) (*svc_contracts.UserSubscription, error) {
	panic("unexpected GetByIDForUpdate call")
}

func (userSubRepoNoop) GetByIDIncludeDeleted(context.Context, int64) (*svc_contracts.UserSubscription, error) {
	panic("unexpected GetByIDIncludeDeleted call")
}

func (userSubRepoNoop) GetByUserIDAndGroupID(context.Context, int64, int64) (*svc_contracts.UserSubscription, error) {
	panic("unexpected GetByUserIDAndGroupID call")
}

func (userSubRepoNoop) GetActiveByUserIDAndGroupID(context.Context, int64, int64) (*svc_contracts.UserSubscription, error) {
	panic("unexpected GetActiveByUserIDAndGroupID call")
}

func (userSubRepoNoop) Update(context.Context, *svc_contracts.UserSubscription) error {
	panic("unexpected Update call")
}

func (userSubRepoNoop) Delete(context.Context, int64) error { panic("unexpected Delete call") }

func (userSubRepoNoop) Restore(context.Context, int64, string) (*svc_contracts.UserSubscription, error) {
	panic("unexpected Restore call")
}

func (userSubRepoNoop) ListByUserID(context.Context, int64) ([]svc_contracts.UserSubscription, error) {
	panic("unexpected ListByUserID call")
}

func (userSubRepoNoop) ListActiveByUserID(context.Context, int64) ([]svc_contracts.UserSubscription, error) {
	panic("unexpected ListActiveByUserID call")
}

func (userSubRepoNoop) ListByGroupID(context.Context, int64, pagination.PaginationParams) ([]svc_contracts.UserSubscription, *pagination.PaginationResult, error) {
	panic("unexpected ListByGroupID call")
}

func (userSubRepoNoop) List(context.Context, pagination.PaginationParams, *int64, *int64, string, string, string, string) ([]svc_contracts.UserSubscription, *pagination.PaginationResult, error) {
	panic("unexpected List call")
}

func (userSubRepoNoop) ExistsByUserIDAndGroupID(context.Context, int64, int64) (bool, error) {
	panic("unexpected ExistsByUserIDAndGroupID call")
}

func (userSubRepoNoop) ExistsActiveByUserIDAndGroupID(context.Context, int64, int64) (bool, error) {
	panic("unexpected ExistsActiveByUserIDAndGroupID call")
}

func (userSubRepoNoop) ExtendExpiry(context.Context, int64, time.Time) error {
	panic("unexpected ExtendExpiry call")
}

func (userSubRepoNoop) UpdateStatus(context.Context, int64, string) error {
	panic("unexpected UpdateStatus call")
}

func (userSubRepoNoop) UpdateNotes(context.Context, int64, string) error {
	panic("unexpected UpdateNotes call")
}

func (userSubRepoNoop) ActivateWindows(context.Context, int64, time.Time, time.Time) error {
	panic("unexpected ActivateWindows call")
}

func (userSubRepoNoop) ResetUsageWindows(context.Context, int64, bool, bool, bool, time.Time, time.Time) error {
	panic("unexpected ResetUsageWindows call")
}

func (userSubRepoNoop) ResetDailyUsage(context.Context, int64, *time.Time, time.Time) error {
	panic("unexpected ResetDailyUsage call")
}

func (userSubRepoNoop) ResetWeeklyUsage(context.Context, int64, *time.Time, time.Time) error {
	panic("unexpected ResetWeeklyUsage call")
}

func (userSubRepoNoop) ResetMonthlyUsage(context.Context, int64, *time.Time, time.Time) error {
	panic("unexpected ResetMonthlyUsage call")
}

func (userSubRepoNoop) IncrementUsage(context.Context, int64, float64) error {
	panic("unexpected IncrementUsage call")
}

func (userSubRepoNoop) BatchUpdateExpiredStatus(context.Context) (int64, error) {
	panic("unexpected BatchUpdateExpiredStatus call")
}

type subscriptionUserSubRepoStub struct {
	userSubRepoNoop

	nextID      int64
	byID        map[int64]*svc_contracts.UserSubscription
	byUserGroup map[string]*svc_contracts.UserSubscription
	createCalls int
}

func newSubscriptionUserSubRepoStub() *subscriptionUserSubRepoStub {
	return &subscriptionUserSubRepoStub{
		nextID:      1,
		byID:        make(map[int64]*svc_contracts.UserSubscription),
		byUserGroup: make(map[string]*svc_contracts.UserSubscription),
	}
}

func (s *subscriptionUserSubRepoStub) key(userID, groupID int64) string {
	return strconvFormatInt(userID) + ":" + strconvFormatInt(groupID)
}

func (s *subscriptionUserSubRepoStub) seed(sub *svc_contracts.UserSubscription) {
	if sub == nil {
		return
	}
	cp := *sub
	if cp.ID == 0 {
		cp.ID = s.nextID
		s.nextID++
	}
	s.byID[cp.ID] = &cp
	s.byUserGroup[s.key(cp.UserID, cp.GroupID)] = &cp
}

func (s *subscriptionUserSubRepoStub) ExistsByUserIDAndGroupID(_ context.Context, userID, groupID int64) (bool, error) {
	_, ok := s.byUserGroup[s.key(userID, groupID)]
	return ok, nil
}

func (s *subscriptionUserSubRepoStub) GetByUserIDAndGroupID(_ context.Context, userID, groupID int64) (*svc_contracts.UserSubscription, error) {
	sub := s.byUserGroup[s.key(userID, groupID)]
	if sub == nil {
		return nil, svc_contracts.ErrSubscriptionNotFound
	}
	cp := *sub
	return &cp, nil
}

func (s *subscriptionUserSubRepoStub) Create(_ context.Context, sub *svc_contracts.UserSubscription) error {
	if sub == nil {
		return nil
	}
	s.createCalls++
	cp := *sub
	if cp.ID == 0 {
		cp.ID = s.nextID
		s.nextID++
	}
	sub.ID = cp.ID
	s.byID[cp.ID] = &cp
	s.byUserGroup[s.key(cp.UserID, cp.GroupID)] = &cp
	return nil
}

func (s *subscriptionUserSubRepoStub) GetByID(_ context.Context, id int64) (*svc_contracts.UserSubscription, error) {
	sub := s.byID[id]
	if sub == nil {
		return nil, svc_contracts.ErrSubscriptionNotFound
	}
	cp := *sub
	return &cp, nil
}

func (s *subscriptionUserSubRepoStub) GetByIDForUpdate(ctx context.Context, id int64) (*svc_contracts.UserSubscription, error) {
	return s.GetByID(ctx, id)
}

func (s *subscriptionUserSubRepoStub) Update(_ context.Context, sub *svc_contracts.UserSubscription) error {
	if sub == nil {
		return svc_contracts.ErrSubscriptionNilInput
	}
	existing := s.byID[sub.ID]
	if existing == nil {
		return svc_contracts.ErrSubscriptionNotFound
	}
	oldKey := s.key(existing.UserID, existing.GroupID)
	cp := *sub
	s.byID[cp.ID] = &cp
	if oldKey != s.key(cp.UserID, cp.GroupID) {
		delete(s.byUserGroup, oldKey)
	}
	s.byUserGroup[s.key(cp.UserID, cp.GroupID)] = &cp
	return nil
}

func strconvFormatInt(v int64) string {
	return strconv.FormatInt(v, 10)
}
