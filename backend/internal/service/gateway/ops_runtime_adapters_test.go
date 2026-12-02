//go:build unit

package gateway_test

import (
	context "context"
	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

type opsAccountsFallbackStub struct {
	svc_contracts.AccountRepository
	pages    [][]svc_contracts.Account
	calls    []pagination.PaginationParams
	platform string
	groupID  int64
}

func (r *opsAccountsFallbackStub) ListWithFilters(_ context.Context, page pagination.PaginationParams, platform, accountType, status, search string, groupID int64, privacy string) ([]svc_contracts.Account, *pagination.PaginationResult, error) {
	r.calls = append(r.calls, page)
	r.platform, r.groupID = platform, groupID
	if page.Page > len(r.pages) {
		return nil, nil, nil
	}
	return r.pages[page.Page-1], nil, nil
}

type opsAccountsProjectionStub struct {
	*opsAccountsFallbackStub
	accounts []svc_contracts.Account
	calls    int
}

func (r *opsAccountsProjectionStub) ListOpsAccountsForStats(_ context.Context, platform string, groupID *int64) ([]svc_contracts.Account, error) {
	r.calls++
	r.platform = platform
	if groupID != nil {
		r.groupID = *groupID
	}
	return r.accounts, nil
}

func TestOpsRuntimeAdaptersPreserveProjectionAndAvailability(t *testing.T) {
	now := time.Now().Add(time.Hour)
	groupID := int64(8)
	factor := 7
	accounts := []svc_contracts.Account{
		{ID: 1, Name: "ready", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 2, LoadFactor: &factor, Groups: []*svc_contracts.Group{nil, {ID: 8, Name: "main", Platform: svc_contracts.PlatformOpenAI}}},
		{ID: 2, Name: "limited", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive, Schedulable: true, RateLimitResetAt: &now, Groups: []*svc_contracts.Group{{ID: 8, Name: "main", Platform: svc_contracts.PlatformOpenAI}}},
		{ID: 3, Name: "failed", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusError, Schedulable: true, ErrorMessage: "expired", RateLimitResetAt: &now, OverloadUntil: &now, Groups: []*svc_contracts.Group{{ID: 8, Name: "main", Platform: svc_contracts.PlatformOpenAI}}},
	}
	repo := &opsAccountsProjectionStub{opsAccountsFallbackStub: &opsAccountsFallbackStub{}, accounts: accounts}
	svc := svc_gateway.NewOpsService(nil, nil, nil, repo, nil, nil, nil, nil, nil, nil, nil)
	platforms, groups, result, _, err := svc.GetAccountAvailabilityStats(context.Background(), svc_contracts.PlatformOpenAI, &groupID)
	require.NoError(t, err)
	require.Equal(t, 1, repo.calls)
	require.Empty(t, repo.opsAccountsFallbackStub.calls)
	require.Equal(t, groupID, repo.groupID)
	require.Equal(t, svc_contracts.PlatformOpenAI, repo.platform)
	require.Equal(t, int64(3), platforms[svc_contracts.PlatformOpenAI].TotalAccounts)
	require.Equal(t, int64(1), groups[groupID].AvailableCount)
	require.True(t, result[1].IsAvailable)
	require.True(t, result[2].IsRateLimited)
	require.True(t, result[3].HasError)
	require.False(t, result[3].IsRateLimited)
	require.False(t, result[3].IsOverloaded)
	require.Equal(t, "expired", result[3].ErrorMessage)
	view := svc_gateway.OpsAccountView(&accounts[0])
	require.Equal(t, 7, view.EffectiveLoadFactor())
	require.Nil(t, view.Groups[0])
	require.Equal(t, "main", view.Groups[1].Name)
}

func TestOpsRuntimeAdaptersPreserveAccountPaginationFallback(t *testing.T) {
	first := make([]svc_contracts.Account, 100)
	for i := range first {
		first[i] = svc_contracts.Account{ID: int64(i + 1), Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive, Schedulable: true}
	}
	repo := &opsAccountsFallbackStub{pages: [][]svc_contracts.Account{first, {{ID: 101, Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive, Schedulable: true}}}}
	svc := svc_gateway.NewOpsService(nil, nil, nil, repo, nil, nil, nil, nil, nil, nil, nil)
	_, _, accounts, _, err := svc.GetConcurrencyStats(context.Background(), svc_contracts.PlatformOpenAI, nil)
	require.NoError(t, err)
	require.Len(t, accounts, 101)
	require.Len(t, repo.calls, 2)
	require.Equal(t, 1, repo.calls[0].Page)
	require.Equal(t, 2, repo.calls[1].Page)
	require.Equal(t, 100, repo.calls[1].PageSize)
}

type opsUsersStub struct {
	svc_contracts.UserRepository
	status string
}

func (r *opsUsersStub) ListWithFilters(_ context.Context, _ pagination.PaginationParams, filters svc_contracts.UserListFilters) ([]svc_contracts.User, *pagination.PaginationResult, error) {
	r.status = filters.Status
	return []svc_contracts.User{{ID: 9, Email: "ops@example.com", Username: "ops", Concurrency: 4}}, nil, nil
}

func TestOpsRuntimeAdaptersPreserveUserFieldsAndNilSources(t *testing.T) {
	ctx := context.Background()
	repo := &opsUsersStub{}
	svc := svc_gateway.NewOpsService(nil, nil, nil, nil, repo, nil, nil, nil, nil, nil, nil)
	users, _, err := svc.GetUserConcurrencyStats(ctx)
	require.NoError(t, err)
	require.Empty(t, users)
	require.Equal(t, svc_contracts.StatusActive, repo.status)
	view := svc_contracts.OpsUserView(&svc_contracts.User{ID: 9, Email: "ops@example.com", Username: "ops", Concurrency: 4})
	require.Equal(t, "ops@example.com", view.Email)
	require.Equal(t, 4, view.Concurrency)
	require.Nil(t, svc_gateway.OpsAccountView(nil))
	require.Nil(t, svc_contracts.OpsUserView(nil))
	require.Nil(t, svc_gateway.OpsAccounts(nil))
	empty := svc_gateway.NewOpsService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	_, _, accounts, _, err := empty.GetAccountAvailabilityStats(ctx, "", nil)
	require.NoError(t, err)
	require.Empty(t, accounts)
	require.Equal(t, svc_orchestration.OpsAuthCacheInvalidationHealth{}, empty.GetAuthCacheInvalidationHealth(ctx))
}
