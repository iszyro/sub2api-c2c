package administration_test

import (
	context "context"

	time "time"

	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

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
