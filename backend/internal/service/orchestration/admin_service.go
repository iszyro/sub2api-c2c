package orchestration

import (
	context "context"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
)

// AdminService interface defines admin management operations
type AdminService interface {
	// User management
	ListUsers(ctx context.Context, page, pageSize int, filters svc_contracts.UserListFilters, sortBy, sortOrder string) ([]svc_contracts.User, int64, error)
	GetUser(ctx context.Context, id int64) (*svc_contracts.User, error)
	GetUserIncludeDeleted(ctx context.Context, id int64) (*svc_contracts.User, error)
	CreateUser(ctx context.Context, input *svc_contracts.CreateUserInput) (*svc_contracts.User, error)
	UpdateUser(ctx context.Context, id int64, input *svc_contracts.UpdateUserInput) (*svc_contracts.User, error)
	DeleteUser(ctx context.Context, id int64) error
	UpdateUserBalance(ctx context.Context, userID int64, balance float64, operation string, notes string) (*svc_contracts.User, error)
	BatchUpdateConcurrency(ctx context.Context, userIDs []int64, value int, mode string) (int, error)
	BatchUpdateLimits(ctx context.Context, userIDs []int64, concurrency, rpmLimit *int) (int, error)
	// FindActiveUsersByBlacklistedEmails 按收件箱身份查找命中给定邮箱的未禁用普通用户。
	FindActiveUsersByBlacklistedEmails(ctx context.Context, emails []string) ([]svc_contracts.User, error)
	// BatchDisableUsers 批量禁用普通用户，返回实际禁用的人数。
	BatchDisableUsers(ctx context.Context, userIDs []int64) (int, error)
	GetUserAPIKeys(ctx context.Context, userID int64, page, pageSize int, sortBy, sortOrder string) ([]svc_contracts.APIKey, int64, error)
	GetUserUsageStats(ctx context.Context, userID int64, period string) (any, error)
	GetUserRPMStatus(ctx context.Context, userID int64) (*svc_contracts.UserRPMStatus, error)
	// GetUserBalanceHistory returns paginated balance/concurrency change records for a user.
	// codeType is optional - pass empty string to return all types.
	// Also returns totalRecharged (sum of all positive balance top-ups).
	GetUserBalanceHistory(ctx context.Context, userID int64, page, pageSize int, codeType string) ([]svc_contracts.RedeemCode, int64, float64, error)
	BindUserAuthIdentity(ctx context.Context, userID int64, input svc_contracts.AdminBindAuthIdentityInput) (*svc_contracts.AdminBoundAuthIdentity, error)

	// Group management
	ListGroups(ctx context.Context, page, pageSize int, platform, status, search string, isExclusive *bool, sortBy, sortOrder string) ([]svc_contracts.Group, int64, error)
	GetAllGroups(ctx context.Context) ([]svc_contracts.Group, error)
	GetAllGroupsByPlatform(ctx context.Context, platform string) ([]svc_contracts.Group, error)
	// GetAllGroupsIncludingInactive returns all groups regardless of status (active + disabled),
	// ordered by sort_order then id. Used by the API Key group filter dropdown.
	GetAllGroupsIncludingInactive(ctx context.Context) ([]svc_contracts.Group, error)
	GetGroup(ctx context.Context, id int64) (*svc_contracts.Group, error)
	GetGroupModelsListCandidates(ctx context.Context, id int64, platform string) ([]string, error)
	CreateGroup(ctx context.Context, input *svc_contracts.CreateGroupInput) (*svc_contracts.Group, error)
	// DuplicateGroup creates an inactive independent copy of a group's configuration
	// and account bindings while preserving each binding's priority.
	DuplicateGroup(ctx context.Context, id int64, actorScope, operationKey string) (*svc_contracts.Group, error)
	// RecoverDuplicateGroup returns a previously committed copy for an ambiguous retry.
	// It never creates a group.
	RecoverDuplicateGroup(ctx context.Context, id int64, actorScope, operationKey string) (*svc_contracts.Group, error)
	UpdateGroup(ctx context.Context, id int64, input *svc_contracts.UpdateGroupInput) (*svc_contracts.Group, error)
	DeleteGroup(ctx context.Context, id int64) error
	DeleteGroupIfEmpty(ctx context.Context, id int64) error
	ListCompositeRoutes(ctx context.Context, groupID int64) ([]svc_contracts.CompositeModelRoute, error)
	CreateCompositeRoute(ctx context.Context, groupID int64, input svc_contracts.CompositeRouteInput) (*svc_contracts.CompositeModelRoute, error)
	UpdateCompositeRoute(ctx context.Context, groupID, routeID int64, input svc_contracts.CompositeRouteInput) (*svc_contracts.CompositeModelRoute, error)
	DeleteCompositeRoute(ctx context.Context, groupID, routeID int64) error
	PreviewCompositeRoute(ctx context.Context, groupID int64, input svc_contracts.CompositeRoutePreviewRequest) (*svc_contracts.CompositeRouteDecision, error)
	GetGroupAPIKeys(ctx context.Context, groupID int64, page, pageSize int) ([]svc_contracts.APIKey, int64, error)
	GetGroupRateMultipliers(ctx context.Context, groupID int64) ([]svc_contracts.UserGroupRateEntry, error)
	ClearGroupRateMultipliers(ctx context.Context, groupID int64) error
	BatchSetGroupRateMultipliers(ctx context.Context, groupID int64, entries []svc_contracts.GroupRateMultiplierInput) error
	ClearGroupRPMOverrides(ctx context.Context, groupID int64) error
	BatchSetGroupRPMOverrides(ctx context.Context, groupID int64, entries []svc_contracts.GroupRPMOverrideInput) error
	UpdateGroupSortOrders(ctx context.Context, updates []svc_contracts.GroupSortOrderUpdate) error

	// API Key management (admin)
	AdminUpdateAPIKeyGroupID(ctx context.Context, keyID int64, groupID *int64) (*svc_contracts.AdminUpdateAPIKeyGroupIDResult, error)
	AdminResetAPIKeyRateLimitUsage(ctx context.Context, keyID int64) (*svc_contracts.APIKey, error)

	// ReplaceUserGroup 替换用户的专属分组：授予新分组权限、迁移 Key、移除旧分组权限
	ReplaceUserGroup(ctx context.Context, userID, oldGroupID, newGroupID int64) (*svc_contracts.ReplaceUserGroupResult, error)

	// Account management
	ListAccounts(ctx context.Context, page, pageSize int, platform, accountType, status, search string, groupID int64, privacyMode string, sortBy, sortOrder string) ([]svc_contracts.Account, int64, error)
	// ListAccountsForSchedulerScoreFilter 返回符合过滤条件的全部账号（不分页），
	// 作为账号列表页计算 OpenAI 调度分数的过滤范围池。
	ListAccountsForSchedulerScoreFilter(ctx context.Context, platform, accountType, status, search string, groupID int64, privacyMode string) ([]svc_contracts.Account, error)
	// ListOpenAISchedulableAccountsForSchedulerScore 返回指定分组（nil 为未分组）内
	// 可调度的 OpenAI 账号，用于按组计算调度分数。
	ListOpenAISchedulableAccountsForSchedulerScore(ctx context.Context, groupID *int64) ([]svc_contracts.Account, error)
	GetAccount(ctx context.Context, id int64) (*svc_contracts.Account, error)
	GetAccountsByIDs(ctx context.Context, ids []int64) ([]*svc_contracts.Account, error)
	CreateAccount(ctx context.Context, input *svc_contracts.CreateAccountInput) (*svc_contracts.Account, error)
	ValidateAccountGroupBindings(ctx context.Context, groupIDs []int64) error
	// DuplicateAccount creates an independent account from an existing account's configuration.
	// First-class runtime columns are intentionally reset by the normal account creation path.
	DuplicateAccount(ctx context.Context, id int64, actorScope, operationKey string) (*svc_contracts.Account, error)
	// RecoverDuplicateAccount returns a previously committed duplicate for an ambiguous retry.
	// It never creates an account.
	RecoverDuplicateAccount(ctx context.Context, id int64, actorScope, operationKey string) (*svc_contracts.Account, error)
	UpdateAccount(ctx context.Context, id int64, input *svc_contracts.UpdateAccountInput) (*svc_contracts.Account, error)
	// UpdateAccountExtra 仅对 Extra 做 JSONB 增量合并（key 级覆盖），不会影响其它字段或运行态键。
	// 用于刷新流程持久化 account_uuid / org_uuid 等少量键，避免被全量快照覆盖。
	UpdateAccountExtra(ctx context.Context, id int64, updates map[string]any) error
	DeleteAccount(ctx context.Context, id int64) error
	RefreshAccountCredentials(ctx context.Context, id int64) (*svc_contracts.Account, error)
	ClearAccountError(ctx context.Context, id int64) (*svc_contracts.Account, error)
	SetAccountError(ctx context.Context, id int64, errorMsg string) error
	// EnsureOpenAIPrivacy 检查 OpenAI OAuth 账号 privacy_mode，未设置则尝试关闭训练数据共享并持久化。
	EnsureOpenAIPrivacy(ctx context.Context, account *svc_contracts.Account) string
	// EnsureAntigravityPrivacy 检查 Antigravity OAuth 账号 privacy_mode，未设置则调用 setUserSettings 并持久化。
	EnsureAntigravityPrivacy(ctx context.Context, account *svc_contracts.Account) string
	// ForceOpenAIPrivacy 强制重新设置 OpenAI OAuth 账号隐私，无论当前状态。
	ForceOpenAIPrivacy(ctx context.Context, account *svc_contracts.Account) string
	// ForceAntigravityPrivacy 强制重新设置 Antigravity OAuth 账号隐私，无论当前状态。
	ForceAntigravityPrivacy(ctx context.Context, account *svc_contracts.Account) string
	SetAccountSchedulable(ctx context.Context, id int64, schedulable bool) (*svc_contracts.Account, error)
	BulkUpdateAccounts(ctx context.Context, input *svc_contracts.BulkUpdateAccountsInput) (*svc_contracts.BulkUpdateAccountsResult, error)
	CheckMixedChannelRisk(ctx context.Context, currentAccountID int64, currentAccountPlatform string, groupIDs []int64) error
	// RevertAccountProxyFallback 将账号的 proxy_id 切回 proxy_fallback_origin_id，并清空 origin 字段。
	// 若账号不存在返回 ErrAccountNotFound；若账号存在但不在 fallback 状态，返回 ErrAccountNotInFallback。
	RevertAccountProxyFallback(ctx context.Context, id int64) error
	// CreateShadow 为指定 OpenAI OAuth 母账号创建 spark 维度影子账号（一母一影）。
	// 影子账号不持凭据（Credentials 恒为空），透传母账号凭据；继承母账号的 ProxyID。
	CreateShadow(ctx context.Context, parentID int64, opts svc_contracts.ShadowOptions) (*svc_contracts.Account, error)

	// Proxy management
	ListProxies(ctx context.Context, page, pageSize int, protocol, status, search string, sortBy, sortOrder string) ([]svc_contracts.Proxy, int64, error)
	ListProxiesWithAccountCount(ctx context.Context, page, pageSize int, protocol, status, search string, sortBy, sortOrder string) ([]svc_contracts.ProxyWithAccountCount, int64, error)
	GetAllProxies(ctx context.Context) ([]svc_contracts.Proxy, error)
	GetAllProxiesWithAccountCount(ctx context.Context) ([]svc_contracts.ProxyWithAccountCount, error)
	GetProxy(ctx context.Context, id int64) (*svc_contracts.Proxy, error)
	GetProxiesByIDs(ctx context.Context, ids []int64) ([]svc_contracts.Proxy, error)
	CreateProxy(ctx context.Context, input *svc_contracts.CreateProxyInput) (*svc_contracts.Proxy, error)
	UpdateProxy(ctx context.Context, id int64, input *svc_contracts.UpdateProxyInput) (*svc_contracts.Proxy, error)
	DeleteProxy(ctx context.Context, id int64) error
	BatchDeleteProxies(ctx context.Context, ids []int64) (*svc_contracts.ProxyBatchDeleteResult, error)
	GetProxyAccounts(ctx context.Context, proxyID int64) ([]svc_contracts.ProxyAccountSummary, error)
	CheckProxyExists(ctx context.Context, host string, port int, username, password string) (bool, error)
	TestProxy(ctx context.Context, id int64) (*svc_contracts.ProxyTestResult, error)
	CheckProxyQuality(ctx context.Context, id int64) (*svc_contracts.ProxyQualityCheckResult, error)

	// Redeem code management
	ListRedeemCodes(ctx context.Context, page, pageSize int, codeType, status, search string, sortBy, sortOrder string) ([]svc_contracts.RedeemCode, int64, error)
	GetRedeemCode(ctx context.Context, id int64) (*svc_contracts.RedeemCode, error)
	GenerateRedeemCodes(ctx context.Context, input *svc_contracts.GenerateRedeemCodesInput) ([]svc_contracts.RedeemCode, error)
	DeleteRedeemCode(ctx context.Context, id int64) error
	BatchDeleteRedeemCodes(ctx context.Context, ids []int64) (int64, error)
	ExpireRedeemCode(ctx context.Context, id int64) (*svc_contracts.RedeemCode, error)
	ResetAccountQuota(ctx context.Context, id int64) error
}

// NewAdminService creates a new AdminService
func NewAdminService(
	cfg *config.Config,
	userRepo svc_contracts.UserRepository,
	groupRepo AdminGroupRepository,
	accountRepo AdminAccountRepository,
	proxyRepo svc_contracts.ProxyRepository,
	apiKeyRepo svc_contracts.APIKeyRepository,
	redeemCodeRepo svc_contracts.RedeemCodeRepository,
	userGroupRateRepo svc_contracts.UserGroupRateRepository,
	userRPMCache svc_contracts.UserRPMCache,
	billingCacheService *svc_entitlement.BillingCacheService,
	proxyProber svc_contracts.ProxyExitInfoProber,
	proxyLatencyCache svc_contracts.ProxyLatencyCache,
	authCacheInvalidator svc_contracts.APIKeyAuthCacheInvalidator,
	entClient *dbent.Client,
	settingService *svc_settings.SettingService,
	defaultSubAssigner svc_contracts.DefaultSubscriptionAssigner,
	userSubRepo svc_contracts.UserSubscriptionRepository,
	privacyClientFactory svc_contracts.PrivacyClientFactory,
	runtimeBlocker svc_contracts.AccountRuntimeBlocker,
	affiliateService *svc_entitlement.AffiliateService,
	compositeRouteRepo svc_contracts.CompositeModelRouteRepository,
	compositeResolver *svc_contracts.CompositeRouteResolver,
	channelCacheInvalidator svc_contracts.ChannelCacheInvalidator,
) AdminService {
	return &svc_administration.AdminServiceImpl{
		Cfg:                          cfg,
		UserRepo:                     userRepo,
		InternalGroupRepo:            groupRepo,
		GroupDuplicateRepo:           groupRepo,
		EmptyGroupDeleteRepo:         groupRepo,
		InternalAccountRepo:          accountRepo,
		AccountDuplicateRepo:         accountRepo,
		AccountBillingRepo:           accountRepo,
		ProxyRepo:                    proxyRepo,
		ApiKeyRepo:                   apiKeyRepo,
		RedeemCodeRepo:               redeemCodeRepo,
		InternalUserGroupRateRepo:    userGroupRateRepo,
		InternalUserRPMCache:         userRPMCache,
		InternalBillingCacheService:  billingCacheService,
		ProxyProber:                  proxyProber,
		InternalProxyLatencyCache:    proxyLatencyCache,
		AuthCacheInvalidator:         authCacheInvalidator,
		InternalEntClient:            entClient,
		InternalSettingService:       settingService,
		DefaultSubAssigner:           defaultSubAssigner,
		UserSubRepo:                  userSubRepo,
		InternalPrivacyClientFactory: privacyClientFactory,
		RuntimeBlocker:               runtimeBlocker,
		InternalAffiliateService:     affiliateService,
		CompositeRouteRepo:           compositeRouteRepo,
		CompositeResolver:            compositeResolver,

		InternalChannelCacheInvalidator: channelCacheInvalidator,
	}
}
