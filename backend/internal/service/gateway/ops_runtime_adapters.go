package gateway

import (
	context "context"

	config "github.com/Wei-Shaw/sub2api/internal/config"
	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	concurrency "github.com/Wei-Shaw/sub2api/internal/service/concurrency"
	ops "github.com/Wei-Shaw/sub2api/internal/service/ops"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// opsAccountView snapshots only fields required by monitoring.
func OpsAccountView(a *svc_contracts.Account) *ops.Account {
	if a == nil {
		return nil
	}
	view := &ops.Account{
		ID: a.ID, Name: a.Name, Platform: a.Platform, Status: a.Status, ErrorMessage: a.ErrorMessage,
		Concurrency: a.Concurrency, LoadCapacity: a.EffectiveLoadFactor(), Schedulable: a.Schedulable,
		TempUnschedulableUntil: a.TempUnschedulableUntil, RateLimitResetAt: a.RateLimitResetAt, OverloadUntil: a.OverloadUntil,
		ProxyID: a.ProxyID,
	}
	if a.Proxy != nil {
		view.Proxy = &ops.Proxy{ID: a.Proxy.ID, Name: a.Proxy.Name}
	}
	if a.Groups != nil {
		view.Groups = make([]*ops.Group, len(a.Groups))
		for i, g := range a.Groups {
			if g != nil {
				view.Groups[i] = &ops.Group{ID: g.ID, Name: g.Name, Platform: g.Platform}
			}
		}
	}
	return view
}

func opsAccountViews(accounts []svc_contracts.Account) []ops.Account {
	if accounts == nil {
		return nil
	}
	out := make([]ops.Account, len(accounts))
	for i := range accounts {
		out[i] = *OpsAccountView(&accounts[i])
	}
	return out
}

type OpsAccountRepositoryAdapter struct {
	repo svc_contracts.AccountRepository
}

func (a OpsAccountRepositoryAdapter) ListWithFilters(ctx context.Context, page pagination.PaginationParams, platform, accountType, status, search string, groupID int64, privacy string) ([]ops.Account, *pagination.PaginationResult, error) {
	accounts, result, err := a.repo.ListWithFilters(ctx, page, platform, accountType, status, search, groupID, privacy)
	return opsAccountViews(accounts), result, err
}

type OpsAccountStatsRepository interface {
	ListOpsAccountsForStats(context.Context, string, *int64) ([]svc_contracts.Account, error)
}

type OpsAccountStatsAdapter struct {
	OpsAccountRepositoryAdapter
	stats OpsAccountStatsRepository
}

func (a OpsAccountStatsAdapter) ListOpsAccountsForStats(ctx context.Context, platform string, groupID *int64) ([]ops.Account, error) {
	accounts, err := a.stats.ListOpsAccountsForStats(ctx, platform, groupID)
	return opsAccountViews(accounts), err
}

func OpsAccounts(repo svc_contracts.AccountRepository) ops.AccountRepository {
	if repo == nil {
		return nil
	}
	adapter := OpsAccountRepositoryAdapter{repo: repo}
	if stats, ok := repo.(OpsAccountStatsRepository); ok {
		return OpsAccountStatsAdapter{OpsAccountRepositoryAdapter: adapter, stats: stats}
	}
	return adapter
}

type OpsUserRepositoryAdapter struct{ repo svc_contracts.UserRepository }

func (a OpsUserRepositoryAdapter) ListWithFilters(ctx context.Context, page pagination.PaginationParams, filters ops.UserListFilters) ([]ops.User, *pagination.PaginationResult, error) {
	users, result, err := a.repo.ListWithFilters(ctx, page, svc_contracts.UserListFilters{Status: filters.Status})
	if users == nil {
		return nil, result, err
	}
	out := make([]ops.User, len(users))
	for i := range users {
		out[i] = *svc_contracts.OpsUserView(&users[i])
	}
	return out, result, err
}

func NewOpsService(opsRepo svc_contracts.OpsRepository, settingRepo svc_contracts.SettingRepository, cfg *config.Config, accountRepo svc_contracts.AccountRepository, userRepo svc_contracts.UserRepository, concurrencyService *svc_contracts.ConcurrencyService, gatewayService *GatewayService, openAIGatewayService *OpenAIGatewayService, geminiCompatService *GeminiMessagesCompatService, antigravityGatewayService *AntigravityGatewayService, systemLogSink *svc_contracts.OpsSystemLogSink) *svc_contracts.OpsService {
	var users ops.UserRepository
	if userRepo != nil {
		users = OpsUserRepositoryAdapter{repo: userRepo}
	}
	return ops.NewOpsService(opsRepo, settingRepo, cfg, OpsAccounts(accountRepo), users, (*concurrency.ConcurrencyService)(concurrencyService), systemLogSink)
}

// opsProxyAccountView supplies only the route attribution fields on error paths.
func opsProxyAccountView(a *svc_contracts.Account) *ops.Account {
	if a == nil {
		return nil
	}
	view := &ops.Account{ProxyID: a.ProxyID}
	if a.Proxy != nil {
		view.Proxy = &ops.Proxy{ID: a.Proxy.ID, Name: a.Proxy.Name}
	}
	return view
}
