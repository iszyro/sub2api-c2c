package service

import (
	context "context"
	sql "database/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	payment "github.com/Wei-Shaw/sub2api/internal/payment"
	antigravity "github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	claude "github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	logger "github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	xai "github.com/Wei-Shaw/sub2api/internal/pkg/xai"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_accountusage "github.com/Wei-Shaw/sub2api/internal/service/accountusage"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_batchmedia "github.com/Wei-Shaw/sub2api/internal/service/batchmedia"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_credentials "github.com/Wei-Shaw/sub2api/internal/service/credentials"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	svc_integrations "github.com/Wei-Shaw/sub2api/internal/service/integrations"
	svc_moderation "github.com/Wei-Shaw/sub2api/internal/service/moderation"
	ops "github.com/Wei-Shaw/sub2api/internal/service/ops"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	svc_payments "github.com/Wei-Shaw/sub2api/internal/service/payments"
	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	svc_storage "github.com/Wei-Shaw/sub2api/internal/service/storage"
	wire "github.com/google/wire"
	redis "github.com/redis/go-redis/v9"
	zap "go.uber.org/zap"
	os "os"
	time "time"
)

func ProvideGrokOAuthService(proxyRepo svc_contracts.ProxyRepository, oauthClient svc_gateway.GrokOAuthClient, cfg *config.Config, redisClient *redis.Client) *svc_contracts.GrokOAuthService {
	svc := svc_gateway.NewGrokOAuthService(proxyRepo, oauthClient, cfg)
	// wire.go is depguard-exempt for redis; construct the Redis session store here.
	if redisClient != nil {
		svc = svc.WithSessionStore(xai.NewRedisSessionStore(redisClient))
	}
	return svc
}

// BuildInfo contains build information
type BuildInfo struct {
	Version   string
	BuildType string
}

// ProvidePricingService creates and initializes PricingService
func ProvidePricingService(cfg *config.Config, remoteClient svc_orchestration.PricingRemoteClient) (*svc_contracts.PricingService, error) {
	svc := svc_orchestration.NewPricingService(cfg, remoteClient)
	if err := svc.Initialize(); err != nil {
		// Pricing service initialization failure should not block startup, use fallback prices
		println("[Service] Warning: Pricing service initialization failed:", err.Error())
	}
	return svc, nil
}

// ProvideUpdateService creates UpdateService with BuildInfo
func ProvideUpdateService(cache svc_orchestration.UpdateCache, githubClient svc_contracts.GitHubReleaseClient, buildInfo BuildInfo) *svc_orchestration.UpdateService {
	return svc_orchestration.NewUpdateService(cache, githubClient, buildInfo.Version, buildInfo.BuildType)
}

// ProvideEmailQueueService creates EmailQueueService with default worker count
func ProvideEmailQueueService(emailService *svc_contracts.EmailService) *svc_contracts.EmailQueueService {
	return svc_orchestration.NewEmailQueueService(emailService, 3)
}

// ProvideAuthService wires the optional captcha providers into AuthService while
// keeping NewAuthService's public constructor compatible with existing tests.
func ProvideAuthService(
	entClient *dbent.Client,
	userRepo svc_contracts.UserRepository,
	redeemRepo svc_contracts.RedeemCodeRepository,
	refreshTokenCache svc_identity.RefreshTokenCache,
	cfg *config.Config,
	settingService *svc_settings.SettingService,
	emailService *svc_contracts.EmailService,
	turnstileService *svc_identity.TurnstileService,
	tencentCaptchaService *svc_identity.TencentCaptchaService,
	aliyunCaptchaService *svc_identity.AliyunCaptchaService,
	emailQueueService *svc_contracts.EmailQueueService,
	promoService *svc_entitlement.PromoService,
	defaultSubAssigner svc_contracts.DefaultSubscriptionAssigner,
	affiliateService *svc_entitlement.AffiliateService,
	userPlatformQuotaRepo svc_contracts.UserPlatformQuotaRepository,
	mcpOAuthService *svc_integrations.MCPOAuthService,
) *svc_identity.AuthService {
	svc := svc_identity.NewAuthService(
		entClient,
		userRepo,
		redeemRepo,
		refreshTokenCache,
		cfg,
		settingService,
		emailService,
		turnstileService,
		emailQueueService,
		promoService,
		defaultSubAssigner,
		affiliateService,
		userPlatformQuotaRepo,
	)
	svc.SetTencentCaptchaService(tencentCaptchaService)
	svc.SetAliyunCaptchaService(aliyunCaptchaService)
	if mcpOAuthService != nil {
		svc.SetMCPGrantRevoker(mcpOAuthService)
	}
	return svc
}

// ProvideOAuthRefreshAPI creates OAuthRefreshAPI with the default lock TTL.
func ProvideOAuthRefreshAPI(accountRepo svc_contracts.AccountRepository, tokenCache svc_contracts.GeminiTokenCache) *svc_credentials.OAuthRefreshAPI {
	return svc_credentials.NewOAuthRefreshAPI(accountRepo, tokenCache)
}

func ProvideBatchImageModelPricingResolver(resolver *svc_contracts.ModelPricingResolver) *svc_batchmedia.BatchImageModelPricingResolver {
	return &svc_batchmedia.BatchImageModelPricingResolver{Resolver: resolver}
}

func ProvideBatchImageCleanupService(repo svc_batchmedia.BatchImageRepository, accountRepo svc_contracts.AccountRepository, cfg *config.Config) *svc_batchmedia.BatchImageCleanupService {
	svc := svc_batchmedia.NewBatchImageCleanupService(repo, accountRepo, cfg)
	svc.Start()
	return svc
}

// ProvideOpenAIOAuthService creates OpenAIOAuthService with privacy/account enrichment support.
func ProvideOpenAIOAuthService(
	proxyRepo svc_contracts.ProxyRepository,
	oauthClient svc_gateway.OpenAIOAuthClient,
	privacyClientFactory svc_contracts.PrivacyClientFactory,
) *svc_contracts.OpenAIOAuthService {
	svc := svc_gateway.NewOpenAIOAuthService(proxyRepo, oauthClient)
	svc.SetPrivacyClientFactory(privacyClientFactory)
	return svc
}

// ProvideTokenRefreshService creates and starts TokenRefreshService
func ProvideTokenRefreshService(
	accountRepo svc_contracts.AccountRepository,
	oauthService *svc_contracts.OAuthService,
	openaiOAuthService *svc_contracts.OpenAIOAuthService,
	geminiOAuthService *svc_contracts.GeminiOAuthService,
	antigravityOAuthService *svc_contracts.AntigravityOAuthService,
	grokOAuthService *svc_contracts.GrokOAuthService,
	cacheInvalidator svc_contracts.TokenCacheInvalidator,
	schedulerCache svc_contracts.SchedulerCache,
	cfg *config.Config,
	tempUnschedCache svc_contracts.TempUnschedCache,
	privacyClientFactory svc_contracts.PrivacyClientFactory,
	proxyRepo svc_contracts.ProxyRepository,
	refreshAPI *svc_credentials.OAuthRefreshAPI,
	runtimeBlocker svc_contracts.AccountRuntimeBlocker,
) *svc_credentials.TokenRefreshService {
	svc := svc_credentials.NewTokenRefreshService(accountRepo, oauthService, openaiOAuthService, geminiOAuthService, antigravityOAuthService, cacheInvalidator, schedulerCache, cfg, tempUnschedCache, grokOAuthService)
	// 注入 OpenAI privacy opt-out 依赖
	svc.SetPrivacyDeps(privacyClientFactory, proxyRepo)
	// 注入统一 OAuth 刷新 API（消除 TokenRefreshService 与 TokenProvider 之间的竞争条件）
	svc.SetRefreshAPI(refreshAPI)
	// 调用侧显式注入后台刷新策略，避免策略漂移
	svc.SetRefreshPolicy(svc_credentials.DefaultBackgroundRefreshPolicy())
	svc.SetAccountRuntimeBlocker(runtimeBlocker)
	svc.Start()
	return svc
}

// ProvideClaudeTokenProvider creates ClaudeTokenProvider with OAuthRefreshAPI injection
func ProvideClaudeTokenProvider(
	accountRepo svc_contracts.AccountRepository,
	tokenCache svc_contracts.GeminiTokenCache,
	oauthService *svc_contracts.OAuthService,
	refreshAPI *svc_credentials.OAuthRefreshAPI,
) *svc_credentials.ClaudeTokenProvider {
	p := svc_credentials.NewClaudeTokenProvider(accountRepo, tokenCache, oauthService)
	executor := svc_credentials.NewClaudeTokenRefresher(oauthService)
	p.SetRefreshAPI(refreshAPI, executor)
	p.SetRefreshPolicy(svc_credentials.ClaudeProviderRefreshPolicy())
	return p
}

// ProvideOpenAITokenProvider creates OpenAITokenProvider with OAuthRefreshAPI injection
func ProvideOpenAITokenProvider(
	accountRepo svc_contracts.AccountRepository,
	tokenCache svc_contracts.GeminiTokenCache,
	openaiOAuthService *svc_contracts.OpenAIOAuthService,
	refreshAPI *svc_credentials.OAuthRefreshAPI,
) *svc_credentials.OpenAITokenProvider {
	p := svc_credentials.NewOpenAITokenProvider(accountRepo, tokenCache, openaiOAuthService)
	executor := svc_credentials.NewOpenAITokenRefresher(openaiOAuthService, accountRepo)
	p.SetRefreshAPI(refreshAPI, executor)
	p.SetRefreshPolicy(svc_credentials.OpenAIProviderRefreshPolicy())
	return p
}

// ProvidePluginManager preserves account-directory wiring when regenerating Wire.
func ProvidePluginManager(repo svc_integrations.PluginRepository, encryptor svc_contracts.SecretEncryptor, cfg *config.Config, hostInfo svc_integrations.PluginHostInfo, kvStore svc_integrations.PluginKVStore, gateway *svc_gateway.OpenAIGatewayService) *svc_integrations.PluginManager {
	manager := svc_integrations.NewPluginManager(repo, encryptor, cfg, hostInfo, kvStore)
	manager.SetAccountDirectory(gateway)
	return manager
}

// ProvideOpenAIQuotaService wires the OpenAI quota query/reset service.
// It depends on the OpenAI token provider for refreshed access tokens and the
// privacy client factory for the impersonated upstream HTTP client.
func ProvideOpenAIQuotaService(
	accountRepo svc_contracts.AccountRepository,
	proxyRepo svc_contracts.ProxyRepository,
	tokenProvider *svc_credentials.OpenAITokenProvider,
	privacyClientFactory svc_contracts.PrivacyClientFactory,
	referralClient svc_accountusage.OpenAIReferralClient,
	openAIGatewayService *svc_gateway.OpenAIGatewayService,
) *svc_accountusage.OpenAIQuotaService {
	service := svc_accountusage.NewOpenAIQuotaService(accountRepo, proxyRepo, tokenProvider, privacyClientFactory, referralClient)
	service.AgentIdentityWS = openAIGatewayService
	return service
}

// ProvideOpenAIQuotaAutoResetService 启动账号级自动用卡队列与补偿扫描。
func ProvideOpenAIQuotaAutoResetService(
	accountRepo svc_contracts.AccountRepository,
	quotaService *svc_accountusage.OpenAIQuotaService,
	rateLimitService *svc_gateway.RateLimitService,
	idempotency *svc_contracts.IdempotencyCoordinator,
	audit *svc_reporting.AuditLogService,
	settingService *svc_settings.SettingService,
	leaderLock svc_contracts.LeaderLockCache,
) *svc_accountusage.OpenAIQuotaAutoResetService {
	service := svc_accountusage.NewOpenAIQuotaAutoResetService(
		accountRepo,
		quotaService,
		rateLimitService,
		idempotency,
		audit,
		settingService,
		leaderLock,
	)
	service.Start()
	return service
}

func ProvideAccountUsageService(
	accountRepo svc_contracts.AccountRepository,
	usageLogRepo svc_contracts.UsageLogRepository,
	usageFetcher svc_accountusage.ClaudeUsageFetcher,
	geminiQuotaService *svc_accountusage.GeminiQuotaService,
	antigravityQuotaFetcher *svc_contracts.AntigravityQuotaFetcher,
	grokQuotaFetcher *svc_contracts.GrokQuotaFetcher,
	grokQuotaService *svc_accountusage.GrokQuotaService,
	openAIQuotaService *svc_accountusage.OpenAIQuotaService,
	cache *svc_accountusage.UsageCache,
	identityCache svc_contracts.IdentityCache,
	tlsFPProfileService *svc_contracts.TLSFingerprintProfileService,
	openAIGatewayService *svc_gateway.OpenAIGatewayService,
) *svc_accountusage.AccountUsageService {
	service := svc_accountusage.NewAccountUsageService(
		accountRepo,
		usageLogRepo,
		usageFetcher,
		geminiQuotaService,
		antigravityQuotaFetcher,
		grokQuotaFetcher,
		grokQuotaService,
		openAIQuotaService,
		cache,
		identityCache,
		tlsFPProfileService,
	)
	service.AgentIdentityWS = openAIGatewayService
	return service
}

func ProvideAccountTestService(
	accountRepo svc_contracts.AccountRepository,
	geminiTokenProvider *svc_credentials.GeminiTokenProvider,
	claudeTokenProvider *svc_credentials.ClaudeTokenProvider,
	grokTokenProvider *svc_credentials.GrokTokenProvider,
	antigravityGatewayService *svc_gateway.AntigravityGatewayService,
	httpUpstream svc_contracts.HTTPUpstream,
	cfg *config.Config,
	tlsFPProfileService *svc_contracts.TLSFingerprintProfileService,
	openAIGatewayService *svc_gateway.OpenAIGatewayService,
	settingService *svc_settings.SettingService,
	pluginManager *svc_integrations.PluginManager,
) *svc_accounttest.AccountTestService {
	service := svc_accounttest.NewAccountTestService(
		accountRepo,
		geminiTokenProvider,
		claudeTokenProvider,
		grokTokenProvider,
		antigravityGatewayService,
		httpUpstream,
		cfg,
		tlsFPProfileService,
	)
	service.AgentIdentityWS = openAIGatewayService
	service.SetOpenAIGatewayService(openAIGatewayService)
	service.SetSettingService(settingService)
	service.SetPluginManager(pluginManager)
	return service
}

func ProvideGrokQuotaService(
	accountRepo svc_contracts.AccountRepository,
	proxyRepo svc_contracts.ProxyRepository,
	tokenProvider *svc_credentials.GrokTokenProvider,
	httpUpstream svc_contracts.HTTPUpstream,
	cfg *config.Config,
	usageLogRepo svc_contracts.UsageLogRepository,
	settingService *svc_settings.SettingService,
) *svc_accountusage.GrokQuotaService {
	service := svc_accountusage.NewGrokQuotaService(accountRepo, proxyRepo, tokenProvider, httpUpstream, cfg, usageLogRepo)
	service.SetSettingService(settingService)
	return service
}

// ProvideCNProviderQuotaService 构造国产供应商 Coding Plan 额度探测服务。
func ProvideCNProviderQuotaService(
	accountRepo svc_contracts.AccountRepository,
	proxyRepo svc_contracts.ProxyRepository,
	httpUpstream svc_contracts.HTTPUpstream,
	cfg *config.Config,
) *svc_contracts.CNProviderQuotaService {
	return svc_orchestration.NewCNProviderQuotaService(accountRepo, proxyRepo, httpUpstream, cfg)
}

// ProvideCNProviderBalanceService 构造国产供应商余额探测服务。
func ProvideCNProviderBalanceService(
	accountRepo svc_contracts.AccountRepository,
	proxyRepo svc_contracts.ProxyRepository,
	httpUpstream svc_contracts.HTTPUpstream,
	cfg *config.Config,
) *svc_contracts.CNProviderBalanceService {
	return svc_orchestration.NewCNProviderBalanceService(accountRepo, proxyRepo, httpUpstream, cfg)
}

// ProvideCNProviderBalanceCheckService 构造并启动周期余额/额度检测任务。
// payg 账号探余额（低余额停调）；coding plan 账号探 5h/weekly 滚动窗口
// （落 extra 快照供调度阈值评估自动停调）。
// 间隔取自 gateway.cn_providers.balance_check_interval_minutes；<=0 或关闭时不启动。
func ProvideCNProviderBalanceCheckService(
	accountRepo svc_contracts.AccountRepository,
	balanceService *svc_contracts.CNProviderBalanceService,
	quotaService *svc_contracts.CNProviderQuotaService,
	cfg *config.Config,
) *svc_orchestration.CNProviderBalanceCheckService {
	minutes := 10
	if cfg != nil && cfg.Gateway.CNProviders.BalanceCheckIntervalMinutes > 0 {
		minutes = cfg.Gateway.CNProviders.BalanceCheckIntervalMinutes
	}
	svc := svc_orchestration.NewCNProviderBalanceCheckService(accountRepo, balanceService, quotaService, cfg, time.Duration(minutes)*time.Minute)
	svc.Start()
	return svc
}

// ProvideGeminiTokenProvider creates GeminiTokenProvider with OAuthRefreshAPI injection
func ProvideGeminiTokenProvider(
	accountRepo svc_contracts.AccountRepository,
	tokenCache svc_contracts.GeminiTokenCache,
	geminiOAuthService *svc_contracts.GeminiOAuthService,
	refreshAPI *svc_credentials.OAuthRefreshAPI,
) *svc_credentials.GeminiTokenProvider {
	p := svc_credentials.NewGeminiTokenProvider(accountRepo, tokenCache, geminiOAuthService)
	executor := svc_credentials.NewGeminiTokenRefresher(geminiOAuthService)
	p.SetRefreshAPI(refreshAPI, executor)
	p.SetRefreshPolicy(svc_credentials.GeminiProviderRefreshPolicy())
	return p
}

// ProvideAntigravityTokenProvider creates AntigravityTokenProvider with OAuthRefreshAPI injection
func ProvideAntigravityTokenProvider(
	accountRepo svc_contracts.AccountRepository,
	tokenCache svc_contracts.GeminiTokenCache,
	antigravityOAuthService *svc_contracts.AntigravityOAuthService,
	refreshAPI *svc_credentials.OAuthRefreshAPI,
	tempUnschedCache svc_contracts.TempUnschedCache,
) *svc_credentials.AntigravityTokenProvider {
	p := svc_credentials.NewAntigravityTokenProvider(accountRepo, tokenCache, antigravityOAuthService)
	executor := svc_credentials.NewAntigravityTokenRefresher(antigravityOAuthService)
	p.SetRefreshAPI(refreshAPI, executor)
	p.SetRefreshPolicy(svc_credentials.AntigravityProviderRefreshPolicy())
	p.SetTempUnschedCache(tempUnschedCache)
	return p
}

// ProvideGrokTokenProvider creates GrokTokenProvider with OAuthRefreshAPI injection.
func ProvideGrokTokenProvider(
	accountRepo svc_contracts.AccountRepository,
	tokenCache svc_contracts.GeminiTokenCache,
	grokOAuthService *svc_contracts.GrokOAuthService,
	refreshAPI *svc_credentials.OAuthRefreshAPI,
	tempUnschedCache svc_contracts.TempUnschedCache,
) *svc_credentials.GrokTokenProvider {
	p := svc_credentials.NewGrokTokenProvider(accountRepo, tokenCache)
	executor := svc_credentials.NewGrokTokenRefresher(grokOAuthService)
	p.SetRefreshAPI(refreshAPI, executor)
	p.SetRefreshPolicy(svc_credentials.GrokProviderRefreshPolicy())
	p.SetTempUnschedCache(tempUnschedCache)
	return p
}

// ProvideDashboardAggregationService 创建并启动仪表盘聚合服务
func ProvideDashboardAggregationService(repo svc_reporting.DashboardAggregationRepository, timingWheel *svc_contracts.TimingWheelService, lockCache svc_contracts.LeaderLockCache, db *sql.DB, cfg *config.Config, settingRepo svc_contracts.SettingRepository) *svc_reporting.DashboardAggregationService {
	svc := svc_reporting.NewDashboardAggregationService(repo, timingWheel, cfg)
	svc.SettingRepo = settingRepo
	svc.SetLeaderLock(lockCache, db)
	svc.Start()
	return svc
}

// ProvideUsageCleanupService 创建并启动使用记录清理任务服务
func ProvideUsageCleanupService(repo svc_reporting.UsageCleanupRepository, timingWheel *svc_contracts.TimingWheelService, dashboardAgg *svc_reporting.DashboardAggregationService, cfg *config.Config) *svc_reporting.UsageCleanupService {
	svc := svc_reporting.NewUsageCleanupService(repo, timingWheel, dashboardAgg, cfg)
	svc.Start()
	return svc
}

// ProvideAccountExpiryService creates and starts AccountExpiryService.
func ProvideAccountExpiryService(accountRepo svc_contracts.AccountRepository) *svc_orchestration.AccountExpiryService {
	svc := svc_orchestration.NewAccountExpiryService(accountRepo, time.Minute)
	svc.Start()
	return svc
}

// ProvideOpenAICodexVersionSyncService creates and starts OpenAICodexVersionSyncService.
// 出站 Codex 身份的版本号靠它跟随官方发布，无需为了跟版本而发新版本；面板可关闭。
func ProvideOpenAICodexVersionSyncService(
	settingRepo svc_contracts.SettingRepository,
	settingService *svc_settings.SettingService,
	githubClient svc_contracts.GitHubReleaseClient,
) *svc_settings.OpenAICodexVersionSyncService {
	svc := svc_settings.NewOpenAICodexVersionSyncService(settingRepo, settingService, githubClient, svc_settings.OpenAICodexVersionSyncInterval)
	svc.Start()
	return svc
}

// ProvideClaudeCodeVersionSyncService creates and starts ClaudeCodeVersionSyncService.
// 出站 Claude Code 身份的版本号靠它跟随官方发布，无需为了跟版本而发新版本；面板可关闭。
func ProvideClaudeCodeVersionSyncService(
	settingRepo svc_contracts.SettingRepository,
	settingService *svc_settings.SettingService,
	githubClient svc_contracts.GitHubReleaseClient,
) *svc_settings.ClaudeCodeVersionSyncService {
	svc := svc_settings.NewClaudeCodeVersionSyncService(settingRepo, settingService, githubClient, svc_settings.ClaudeCodeVersionSyncInterval)
	svc.Start()
	return svc
}

// ProvideProxyExpiryService creates and starts ProxyExpiryService.
func ProvideProxyExpiryService(proxyRepo svc_contracts.ProxyRepository) *svc_orchestration.ProxyExpiryService {
	svc := svc_orchestration.NewProxyExpiryService(proxyRepo, time.Minute)
	svc.Start()
	return svc
}

// ProvideSubscriptionExpiryService creates and starts SubscriptionExpiryService.
func ProvideSubscriptionExpiryService(userSubRepo svc_contracts.UserSubscriptionRepository, settingRepo svc_contracts.SettingRepository, notificationEmailService *svc_contracts.NotificationEmailService, lockCache svc_contracts.LeaderLockCache, db *sql.DB) *svc_entitlement.SubscriptionExpiryService {
	svc := svc_entitlement.NewSubscriptionExpiryService(userSubRepo, time.Minute)
	svc.SetSettingRepository(settingRepo)
	svc.SetNotificationEmailService(notificationEmailService)
	svc.SetLeaderLock(lockCache, db)
	svc.Start()
	return svc
}

// ProvideTimingWheelService creates and starts TimingWheelService
func ProvideTimingWheelService() (*svc_contracts.TimingWheelService, error) {
	svc, err := svc_orchestration.NewTimingWheelService()
	if err != nil {
		return nil, err
	}
	svc.Start()
	return svc, nil
}

// ProvideDeferredService creates and starts DeferredService
func ProvideDeferredService(accountRepo svc_contracts.AccountRepository, timingWheel *svc_contracts.TimingWheelService) *svc_contracts.DeferredService {
	svc := svc_orchestration.NewDeferredService(accountRepo, timingWheel, 10*time.Second)
	svc.Start()
	return svc
}

// ProvideConcurrencyService creates ConcurrencyService and starts slot cleanup worker.
func ProvideConcurrencyService(cache svc_contracts.ConcurrencyCache, accountRepo svc_contracts.AccountRepository, cfg *config.Config) *svc_contracts.ConcurrencyService {
	svc := svc_orchestration.NewConcurrencyService(cache)
	if err := svc.CleanupStaleProcessSlots(context.Background()); err != nil {
		logger.LegacyPrintf("service.concurrency", "Warning: startup cleanup stale process slots failed: %v", err)
	}
	if cfg != nil {
		svc.SetAccountLoadBatchCacheTTL(time.Duration(cfg.Gateway.Scheduling.LoadBatchCacheTTLMS) * time.Millisecond)
		svc.StartSlotCleanupWorker(accountRepo, cfg.Gateway.Scheduling.SlotCleanupInterval)
	}
	return svc
}

// ProvideUserMessageQueueService 创建用户消息串行队列服务并启动清理 worker
func ProvideUserMessageQueueService(cache svc_identity.UserMsgQueueCache, rpmCache svc_contracts.RPMCache, cfg *config.Config) *svc_identity.UserMessageQueueService {
	svc := svc_identity.NewUserMessageQueueService(cache, rpmCache, &cfg.Gateway.UserMessageQueue)
	if cfg.Gateway.UserMessageQueue.CleanupIntervalSeconds > 0 {
		svc.StartCleanupWorker(time.Duration(cfg.Gateway.UserMessageQueue.CleanupIntervalSeconds) * time.Second)
	}
	return svc
}

// ProvideSchedulerSnapshotService creates and starts SchedulerSnapshotService.
func ProvideSchedulerSnapshotService(
	cache svc_contracts.SchedulerCache,
	outboxRepo svc_orchestration.SchedulerOutboxRepository,
	accountRepo svc_contracts.AccountRepository,
	groupRepo svc_contracts.GroupRepository,
	cfg *config.Config,
) *svc_contracts.SchedulerSnapshotService {
	svc := svc_orchestration.NewSchedulerSnapshotService(cache, outboxRepo, accountRepo, groupRepo, cfg)
	svc.Start()
	return svc
}

// ProvideRateLimitService creates RateLimitService with optional dependencies.
func ProvideRateLimitService(
	accountRepo svc_contracts.AccountRepository,
	usageRepo svc_contracts.UsageLogRepository,
	cfg *config.Config,
	geminiQuotaService *svc_accountusage.GeminiQuotaService,
	tempUnschedCache svc_contracts.TempUnschedCache,
	timeoutCounterCache svc_gateway.TimeoutCounterCache,
	openAI403CounterCache svc_gateway.OpenAI403CounterCache,
	settingService *svc_settings.SettingService,
	tokenCacheInvalidator svc_contracts.TokenCacheInvalidator,
	ollamaCloudUsage *svc_settings.OllamaCloudUsageService,
) *svc_gateway.RateLimitService {
	svc := svc_gateway.NewRateLimitService(accountRepo, usageRepo, cfg, geminiQuotaService, tempUnschedCache)
	if healthCache, ok := tempUnschedCache.(svc_gateway.OpenAIAPIKeyHealthCache); ok {
		svc.SetOpenAIAPIKeyHealthCache(healthCache)
	}
	svc.SetTimeoutCounterCache(timeoutCounterCache)
	svc.SetOpenAI403CounterCache(openAI403CounterCache)
	svc.SetSettingService(settingService)
	svc.SetTokenCacheInvalidator(tokenCacheInvalidator)
	svc.SetOllamaCloudUsageProbeScheduler(ollamaCloudUsage)
	return svc
}

// ProvideOpsMetricsCollector creates and starts OpsMetricsCollector.
func ProvideOpsMetricsCollector(
	opsRepo svc_contracts.OpsRepository,
	settingRepo svc_contracts.SettingRepository,
	accountRepo svc_contracts.AccountRepository,
	concurrencyService *svc_contracts.ConcurrencyService,
	db *sql.DB,
	redisClient *redis.Client,
	cfg *config.Config,
) *svc_orchestration.OpsMetricsCollector {
	collector := svc_orchestration.NewOpsMetricsCollector(opsRepo, settingRepo, accountRepo, concurrencyService, db, redisClient, cfg)
	collector.Start()
	return collector
}

// ProvideOpsAggregationService creates and starts OpsAggregationService (hourly/daily pre-aggregation).
func ProvideOpsAggregationService(
	opsRepo svc_contracts.OpsRepository,
	settingRepo svc_contracts.SettingRepository,
	db *sql.DB,
	redisClient *redis.Client,
	cfg *config.Config,
) *svc_orchestration.OpsAggregationService {
	svc := svc_orchestration.NewOpsAggregationService(opsRepo, settingRepo, db, redisClient, cfg)
	svc.Start()
	return svc
}

// ProvideOpsAlertEvaluatorService creates and starts OpsAlertEvaluatorService.
func ProvideOpsAlertEvaluatorService(
	opsService *svc_contracts.OpsService,
	opsRepo svc_contracts.OpsRepository,
	emailService *svc_contracts.EmailService,
	redisClient *redis.Client,
	cfg *config.Config,
	proxyRepo svc_contracts.ProxyRepository,
) *svc_orchestration.OpsAlertEvaluatorService {
	svc := svc_orchestration.NewOpsAlertEvaluatorService(opsService, opsRepo, emailService, redisClient, cfg, proxyRepo)
	svc.Start()
	return svc
}

// ProvideOpsCleanupService creates and starts OpsCleanupService (cron scheduled).
// channelMonitorSvc 让维护任务（聚合 + 历史/聚合软删）跟随 ops 清理 cron 一起跑，
// 共享 leader lock + heartbeat。
// settingRepo 让 cleanup service 自己读 ops_advanced_settings.data_retention 覆盖 cfg；
// opsService 用来反向注入 cleanup hook，以便 UI 改清理设置时能 Reload cron。
func ProvideOpsCleanupService(
	opsRepo svc_contracts.OpsRepository,
	db *sql.DB,
	redisClient *redis.Client,
	cfg *config.Config,
	channelMonitorSvc *svc_contracts.ChannelMonitorService,
	settingRepo svc_contracts.SettingRepository,
	opsService *svc_contracts.OpsService,
) *svc_orchestration.OpsCleanupService {
	svc := svc_orchestration.NewOpsCleanupService(opsRepo, db, redisClient, cfg, channelMonitorSvc, settingRepo)
	svc.Start()
	if opsService != nil {
		opsService.SetCleanupReloader(svc)
	}
	return svc
}

func ProvideOpsSystemLogSink(opsRepo svc_contracts.OpsRepository) *svc_contracts.OpsSystemLogSink {
	sink := svc_orchestration.NewOpsSystemLogSink(opsRepo)
	sink.Start()
	logger.SetSink(sink)
	return sink
}

// ProvideAuditLogService 创建操作审计日志服务并启动异步写入与保留期清理协程。
// 停止逻辑挂在 cmd/server 的 provideCleanup。
func ProvideAuditLogService(repo svc_reporting.AuditLogRepository, settingService *svc_settings.SettingService) *svc_reporting.AuditLogService {
	svc := svc_reporting.NewAuditLogService(repo, settingService)
	svc.Start()
	return svc
}

func buildIdempotencyConfig(cfg *config.Config) svc_orchestration.IdempotencyConfig {
	idempotencyCfg := svc_orchestration.DefaultIdempotencyConfig()
	if cfg != nil {
		if cfg.Idempotency.DefaultTTLSeconds > 0 {
			idempotencyCfg.DefaultTTL = time.Duration(cfg.Idempotency.DefaultTTLSeconds) * time.Second
		}
		if cfg.Idempotency.SystemOperationTTLSeconds > 0 {
			idempotencyCfg.SystemOperationTTL = time.Duration(cfg.Idempotency.SystemOperationTTLSeconds) * time.Second
		}
		if cfg.Idempotency.ProcessingTimeoutSeconds > 0 {
			idempotencyCfg.ProcessingTimeout = time.Duration(cfg.Idempotency.ProcessingTimeoutSeconds) * time.Second
		}
		if cfg.Idempotency.FailedRetryBackoffSeconds > 0 {
			idempotencyCfg.FailedRetryBackoff = time.Duration(cfg.Idempotency.FailedRetryBackoffSeconds) * time.Second
		}
		if cfg.Idempotency.MaxStoredResponseLen > 0 {
			idempotencyCfg.MaxStoredResponseLen = cfg.Idempotency.MaxStoredResponseLen
		}
		idempotencyCfg.ObserveOnly = cfg.Idempotency.ObserveOnly
	}
	return idempotencyCfg
}

func ProvideIdempotencyCoordinator(repo svc_orchestration.IdempotencyRepository, cfg *config.Config) *svc_contracts.IdempotencyCoordinator {
	coordinator := svc_orchestration.NewIdempotencyCoordinator(repo, buildIdempotencyConfig(cfg))
	svc_orchestration.SetDefaultIdempotencyCoordinator(coordinator)
	return coordinator
}

func ProvideSystemOperationLockService(repo svc_orchestration.IdempotencyRepository, cfg *config.Config) *svc_orchestration.SystemOperationLockService {
	return svc_orchestration.NewSystemOperationLockService(repo, buildIdempotencyConfig(cfg))
}

func ProvideIdempotencyCleanupService(repo svc_orchestration.IdempotencyRepository, cfg *config.Config) *svc_orchestration.IdempotencyCleanupService {
	svc := svc_orchestration.NewIdempotencyCleanupService(repo, cfg)
	svc.Start()
	return svc
}

// ProvideGeminiCachedContentService creates GeminiCachedContentService and starts its mutation recovery loop.
func ProvideGeminiCachedContentService(repo svc_gateway.GeminiCachedContentRepository, compat *svc_gateway.GeminiMessagesCompatService, cfg *config.Config) *svc_gateway.GeminiCachedContentService {
	svc := svc_gateway.NewGeminiCachedContentService(repo, compat, cfg)
	svc.Start()
	return svc
}

// ProvideScheduledTestService creates ScheduledTestService.
func ProvideScheduledTestService(
	planRepo svc_accounttest.ScheduledTestPlanRepository,
	resultRepo svc_accounttest.ScheduledTestResultRepository,
) *svc_accounttest.ScheduledTestService {
	return svc_accounttest.NewScheduledTestService(planRepo, resultRepo)
}

// ProvideScheduledTestRunnerService creates and starts ScheduledTestRunnerService.
func ProvideScheduledTestRunnerService(
	planRepo svc_accounttest.ScheduledTestPlanRepository,
	scheduledSvc *svc_accounttest.ScheduledTestService,
	accountTestSvc *svc_accounttest.AccountTestService,
	rateLimitSvc *svc_gateway.RateLimitService,
	cfg *config.Config,
) *svc_accounttest.ScheduledTestRunnerService {
	svc := svc_accounttest.NewScheduledTestRunnerService(planRepo, scheduledSvc, accountTestSvc, rateLimitSvc, cfg)
	svc.Start()
	return svc
}

// ProvideOpsScheduledReportService creates and starts OpsScheduledReportService.
func ProvideOpsScheduledReportService(
	opsService *svc_contracts.OpsService,
	userService *svc_identity.UserService,
	emailService *svc_contracts.EmailService,
	redisClient *redis.Client,
	cfg *config.Config,
) *svc_identity.OpsScheduledReportService {
	svc := svc_identity.NewOpsScheduledReportService(opsService, userService, emailService, redisClient, cfg)
	svc.Start()
	return svc
}

// ProvideAPIKeyAuthCacheInvalidator 提供 API Key 认证缓存失效能力
func ProvideAPIKeyAuthCacheInvalidator(apiKeyService *svc_identity.APIKeyService) svc_contracts.APIKeyAuthCacheInvalidator {
	// Start Pub/Sub subscriber for L1 cache invalidation across instances
	apiKeyService.StartAuthCacheInvalidationSubscriber(context.Background())
	return apiKeyService
}

// ProvideImageStorageSettingService 构造异步生图对象存储的后台设置服务。
//
// config.yaml 里的 image_storage 作为回落：后台从未保存过设置时沿用它，
// 使升级前已通过配置文件开启该功能的部署不被打断。
func ProvideImageStorageSettingService(
	settingRepo svc_contracts.SettingRepository,
	encryptor svc_contracts.SecretEncryptor,
	backup *svc_contracts.BackupService,
	factory svc_storage.ImageStorageFactory,
	cfg *config.Config,
) *svc_storage.ImageStorageSettingService {
	if cfg.ImageStorage.Enabled && !cfg.ImageStorage.Active() {
		// 列出具体缺失的键。若这些键其实已在环境变量里设过，说明它们没被读进来，
		// 请确认 setDefaults 中已为其注册默认值（见 config.setEnvReachableDefaults）。
		logger.L().Warn("image_storage.enabled is true in config but object storage is not fully configured; configure it in the admin UI or complete the config file",
			zap.Strings("missing_keys", cfg.ImageStorage.MissingCredentialKeys()))
	}
	return svc_storage.NewImageStorageSettingService(settingRepo, encryptor, backup, factory, cfg.ImageStorage)
}

// ProvideImageTaskService 构造异步图片任务服务。
//
// 对象存储是异步图片任务的启用前提：仅当开关打开且凭证齐全时功能才可用，否则整体禁用
// （handler 返回 404，不创建任务、不写 Redis），从而避免大 base64 结果撑爆 Redis。
// 启用状态由 settings 服务在运行时解析，因此后台改开关后无需重启即可生效。
func ProvideImageTaskService(store svc_gateway.ImageTaskStore, settings *svc_storage.ImageStorageSettingService) *svc_gateway.ImageTaskService {
	return svc_gateway.NewImageTaskServiceWithResolver(store, settings.Resolver(), svc_gateway.DefaultImageTaskTTL, svc_gateway.DefaultImageTaskExecutionTimeout)
}

// ProvideBackupService creates and starts BackupService
func ProvideBackupService(
	settingRepo svc_contracts.SettingRepository,
	cfg *config.Config,
	encryptor svc_contracts.SecretEncryptor,
	storeFactory svc_orchestration.BackupObjectStoreFactory,
	dumper svc_orchestration.DBDumper,
	lockCache svc_contracts.LeaderLockCache,
	db *sql.DB,
) *svc_contracts.BackupService {
	svc := svc_orchestration.NewBackupService(settingRepo, cfg, encryptor, storeFactory, dumper)
	svc.SetLeaderLock(lockCache, db)
	svc.Start()
	return svc
}

// ProvideOpsService constructs OpsService and wires the SettingService-backed quota
// auto-pause cache sink. Mirrors the SetCleanupReloader pattern: OpsService doesn't
// hold a *SettingService reference, but wire injects a tiny callback so writes to
// ops_advanced_settings immediately propagate into the scheduler hot-path cache.
func ProvideOpsService(
	opsRepo svc_contracts.OpsRepository,
	settingRepo svc_contracts.SettingRepository,
	cfg *config.Config,
	accountRepo svc_contracts.AccountRepository,
	userRepo svc_contracts.UserRepository,
	concurrencyService *svc_contracts.ConcurrencyService,
	gatewayService *svc_gateway.GatewayService,
	openAIGatewayService *svc_gateway.OpenAIGatewayService,
	geminiCompatService *svc_gateway.GeminiMessagesCompatService,
	antigravityGatewayService *svc_gateway.AntigravityGatewayService,
	systemLogSink *svc_contracts.OpsSystemLogSink,
	settingService *svc_settings.SettingService,
	authCacheInvalidationWorker *svc_identity.AuthCacheInvalidationWorker,
	apiKeyService *svc_identity.APIKeyService,
) *svc_contracts.OpsService {
	svc := svc_gateway.NewOpsService(
		opsRepo,
		settingRepo,
		cfg,
		accountRepo,
		userRepo,
		concurrencyService,
		gatewayService,
		openAIGatewayService,
		geminiCompatService,
		antigravityGatewayService,
		systemLogSink,
	)
	if settingService != nil {
		svc.SetOpenAIQuotaAutoPauseSettingsSink(settingService.SetOpenAIQuotaAutoPauseSettings)
		// Optional warm-up so the first scheduled request after process start observes
		// a populated cache rather than zero defaults. Best-effort, sync-bounded.
		settingService.WarmOpenAIQuotaAutoPauseSettings(context.Background())
	}
	var outbox ops.AuthInvalidationHealthSource
	if authCacheInvalidationWorker != nil {
		outbox = authCacheInvalidationWorker
	}
	var keys ops.APIKeyHealthSource
	if apiKeyService != nil {
		keys = apiKeyService
	}
	svc.SetAuthCacheHealthSources(outbox, keys)
	svc.StartRuntimeSettingsRefresh(context.Background())
	return svc
}

// ProvideOpsIngressRejectAggregator starts the bounded security aggregation
// runtime and attaches it to OpsService, which is the middleware recorder.
func ProvideOpsIngressRejectAggregator(opsRepo svc_contracts.OpsRepository, opsService *svc_contracts.OpsService) *svc_orchestration.OpsIngressRejectAggregator {
	repo, ok := opsRepo.(svc_orchestration.OpsIngressRejectRepository)
	if !ok {
		return nil
	}
	aggregator := svc_orchestration.NewOpsIngressRejectAggregator(repo)
	aggregator.Start()
	opsService.SetIngressRejectAggregator(aggregator)
	return aggregator
}

// ProvideSettingService wires SettingService with group reader and proxy repo.
func ProvideSettingService(scopedKeys svc_settings.ScopedAdminKeyRepository, settingRepo svc_contracts.SettingRepository, groupRepo svc_contracts.GroupRepository, proxyRepo svc_contracts.ProxyRepository, cfg *config.Config) *svc_settings.SettingService {
	svc := svc_settings.NewSettingService(settingRepo, cfg)
	svc.ScopedAdminKeyRepo = scopedKeys
	svc.SetDefaultSubscriptionGroupReader(groupRepo)
	svc.SetProxyRepository(proxyRepo)
	if err := svc.LoadForwardedClientIPSettings(context.Background()); err != nil {
		logger.LegacyPrintf("service.setting", "Warning: load forwarded client IP settings failed: %v", err)
	}
	if err := svc.MigrateOpenAIAllowClaudeCodeCodexPluginSetting(context.Background()); err != nil {
		logger.LegacyPrintf("service.setting", "Warning: migrate openai allow Claude Code Codex plugin setting failed: %v", err)
	}
	if err := svc.MigrateCodexBodyFingerprintToSignals(context.Background()); err != nil {
		logger.LegacyPrintf("service.setting", "Warning: migrate codex body fingerprint to signals failed: %v", err)
	}
	if err := svc.MigrateGrokDefaultTextModel(context.Background()); err != nil {
		logger.LegacyPrintf("service.setting", "Warning: migrate Grok default text model failed: %v", err)
	}
	antigravity.SetUserAgentVersionResolver(svc.GetAntigravityUserAgentVersion)
	// enforceCodexIdentityHeaders 是所有 Codex 出站路径共用的纯函数收口点，拿不到 ctx，
	// 故注入无参解析器；解析器内部自带 60s TTL 缓存，热路径不触库。
	svc_gateway.SetCodexCanonicalUserAgentResolver(func() string {
		return svc.GetOpenAICodexCanonicalUserAgent(context.Background())
	})
	// Claude CLI 伪装版本号同理：运行期解析（面板手动值 → 后台同步值 → 内置基线），
	// 解析器内部自带 60s TTL 缓存，热路径不触库。
	claude.SetCLIVersionResolver(func() string {
		return svc.GetClaudeCodeClientVersion(context.Background())
	})
	return svc
}

// ProvideBillingCacheService wires BillingCacheService with its RPM dependencies.
func ProvideBillingCacheService(
	cache svc_contracts.BillingCache,
	userRepo svc_contracts.UserRepository,
	subRepo svc_contracts.UserSubscriptionRepository,
	apiKeyRepo svc_contracts.APIKeyRepository,
	rpmCache svc_contracts.UserRPMCache,
	rateRepo svc_contracts.UserGroupRateRepository,
	cfg *config.Config,
	userPlatformQuotaRepo svc_contracts.UserPlatformQuotaRepository,
) *svc_entitlement.BillingCacheService {
	return svc_entitlement.NewBillingCacheService(cache, userRepo, subRepo, apiKeyRepo, rpmCache, rateRepo, cfg, userPlatformQuotaRepo)
}

// ProvideAPIKeyService wires APIKeyService and connects rate-limit cache invalidation.
func ProvideAPIKeyService(
	apiKeyRepo svc_contracts.APIKeyRepository,
	userRepo svc_contracts.UserRepository,
	groupRepo svc_contracts.GroupRepository,
	userSubRepo svc_contracts.UserSubscriptionRepository,
	userGroupRateRepo svc_contracts.UserGroupRateRepository,
	cache svc_identity.APIKeyCache,
	cfg *config.Config,
	billingCacheService *svc_entitlement.BillingCacheService,
	concurrencyService *svc_contracts.ConcurrencyService,
	resources *svc_identity.ResourceService,
) *svc_identity.APIKeyService {
	svc := svc_identity.NewAPIKeyService(apiKeyRepo, userRepo, groupRepo, userSubRepo, userGroupRateRepo, cache, cfg)
	svc.SetRateLimitCacheInvalidator(billingCacheService)
	svc.SetConcurrencyService(concurrencyService)
	svc.Resources = resources
	return svc
}

// ProviderSet is the Wire provider set for all services
var ProviderSet = wire.NewSet(
	// Core services
	svc_identity.NewResourceService,
	ProvideAuthService,
	svc_identity.NewPasskeyService,
	svc_identity.NewUserService,
	svc_integrations.NewMCPOAuthService,
	ProvideAPIKeyService,
	ProvideAPIKeyAuthCacheInvalidator,
	svc_identity.ProvideAuthCacheInvalidationWorker,
	svc_orchestration.NewGroupService,
	svc_administration.NewCompositeRouteResolver,
	svc_orchestration.NewAccountService,
	svc_orchestration.NewProxyService,
	svc_entitlement.NewRedeemService,
	svc_entitlement.NewPromoService,
	svc_reporting.NewUsageService,
	svc_reporting.NewDashboardService,
	ProvidePricingService,
	svc_orchestration.NewBillingService,
	ProvideBillingCacheService,
	svc_reporting.NewAnnouncementService,
	svc_orchestration.NewAdminService,
	svc_gateway.NewGatewayService,
	svc_gateway.NewOpenAIGatewayService,
	ProvideImageStorageSettingService,
	ProvideImageTaskService,
	ProvideBatchImageModelPricingResolver,
	svc_batchmedia.NewBatchImagePublicService,
	svc_batchmedia.NewBatchImageDownloadService,
	ProvideBatchImageCleanupService,
	svc_batchmedia.ProvideBatchImageWorkerRuntime,
	wire.Bind(new(svc_contracts.AccountRuntimeBlocker), new(*svc_gateway.OpenAIGatewayService)),
	svc_gateway.NewOAuthService,
	ProvideClaudeResetCreditService,
	ProvideOpenAIOAuthService,
	ProvideGrokOAuthService,
	wire.Bind(new(svc_credentials.GrokOAuthTokenService), new(*svc_contracts.GrokOAuthService)),
	svc_gateway.NewGeminiOAuthService,
	ProvideGeminiCachedContentService,
	svc_accountusage.NewGeminiQuotaService,
	svc_credentials.NewCompositeTokenCacheInvalidator,
	wire.Bind(new(svc_contracts.TokenCacheInvalidator), new(*svc_credentials.CompositeTokenCacheInvalidator)),
	svc_gateway.NewAntigravityOAuthService,
	ProvideOAuthRefreshAPI,
	ProvideGeminiTokenProvider,
	svc_gateway.NewGeminiMessagesCompatService,
	ProvideAntigravityTokenProvider,
	ProvideGrokTokenProvider,
	ProvideOpenAITokenProvider,
	ProvideOpenAIQuotaService,
	ProvideOpenAIQuotaAutoResetService,
	ProvideGrokQuotaService,
	ProvideCNProviderQuotaService,
	ProvideCNProviderBalanceService,
	ProvideCNProviderBalanceCheckService,
	ProvideClaudeTokenProvider,
	svc_gateway.NewAntigravityGatewayService,
	ProvideRateLimitService,
	ProvideAccountUsageService,
	ProvideAccountTestService,
	svc_accounttest.ProvideUpstreamBillingProbeService,
	svc_settings.ProvideOllamaCloudUsageService,
	svc_settings.ProvideOpenCodeGoUsageService,
	ProvideSettingService,
	svc_reporting.NewDataManagementService,
	ProvideBackupService,
	ProvideOpsSystemLogSink,
	ProvideOpsService,
	ProvideOpsIngressRejectAggregator,
	ProvideAuditLogService,
	ProvideOpsMetricsCollector,
	ProvideOpsAggregationService,
	ProvideOpsAlertEvaluatorService,
	ProvideOpsCleanupService,
	ProvideOpsScheduledReportService,
	svc_orchestration.NewEmailService,
	svc_orchestration.NewNotificationEmailService,
	ProvideEmailQueueService,
	svc_identity.NewTurnstileService,
	svc_identity.NewTencentCaptchaService,
	svc_identity.NewAliyunCaptchaService,
	svc_entitlement.NewSubscriptionService,
	wire.Bind(new(svc_contracts.DefaultSubscriptionAssigner), new(*svc_entitlement.SubscriptionService)),
	ProvideConcurrencyService,
	ProvideUserMessageQueueService,
	svc_reporting.NewUsageRecordWorkerPool,
	ProvideSchedulerSnapshotService,
	svc_orchestration.NewIdentityService,
	svc_reporting.NewCRSSyncService,
	ProvideUpdateService,
	ProvideTokenRefreshService,
	wire.Bind(new(svc_gateway.GrokOAuthReconciler), new(*svc_credentials.TokenRefreshService)),
	ProvideAccountExpiryService,
	ProvideOpenAICodexVersionSyncService,
	ProvideClaudeCodeVersionSyncService,
	ProvideProxyExpiryService,
	ProvideSubscriptionExpiryService,
	ProvideTimingWheelService,
	ProvideDashboardAggregationService,
	ProvideUsageCleanupService,
	ProvideDeferredService,
	svc_gateway.NewAntigravityQuotaFetcher,
	svc_gateway.NewGrokQuotaFetcher,
	svc_identity.NewUserAttributeService,
	svc_accountusage.NewUsageCache,
	svc_identity.NewTotpService,
	svc_orchestration.NewErrorPassthroughService,
	svc_orchestration.NewTLSFingerprintProfileService,
	ProvidePluginManager,
	svc_gateway.NewDigestSessionStore,
	ProvideIdempotencyCoordinator,
	ProvideSystemOperationLockService,
	ProvideIdempotencyCleanupService,
	ProvideScheduledTestService,
	ProvideScheduledTestRunnerService,
	svc_orchestration.NewGroupCapacityService,
	svc_orchestration.NewChannelService,
	wire.Bind(new(svc_contracts.ChannelCacheInvalidator), new(*svc_contracts.ChannelService)),
	svc_gateway.NewModelPricingResolver,
	svc_reporting.NewModelPlazaService,
	svc_moderation.NewContentModerationService,
	svc_entitlement.NewAffiliateService,
	ProvidePaymentConfigService,
	ProvidePaymentService,
	ProvidePaymentOrderExpiryService,
	ProvideBalanceNotifyService,
	ProvideChannelMonitorService,
	ProvideChannelMonitorRunner,
	svc_accountusage.NewChannelMonitorQuotaFetcher,
	ProvideChannelMonitorV2Service,
	ProvideChannelMonitorV2Aggregator,
	svc_orchestration.NewChannelMonitorRequestTemplateService,
	ProvideUserPlatformQuotaUsageFlusher,
)

// ProvideUserPlatformQuotaUsageFlusher 创建并启动 UserPlatformQuotaUsageFlusher。
func ProvideUserPlatformQuotaUsageFlusher(cfg *config.Config, cache svc_contracts.BillingCache, quotaRepo svc_contracts.UserPlatformQuotaRepository, tw *svc_contracts.TimingWheelService) *svc_contracts.UserPlatformQuotaUsageFlusher {
	svc := svc_identity.NewUserPlatformQuotaUsageFlusher(cfg, cache, quotaRepo, tw)
	svc.Start()
	return svc
}

// ProvidePaymentConfigService wraps NewPaymentConfigService to accept the named
// payment.EncryptionKey type instead of raw []byte, avoiding Wire ambiguity.
func ProvidePaymentConfigService(entClient *dbent.Client, settingRepo svc_contracts.SettingRepository, key payment.EncryptionKey) *svc_payments.PaymentConfigService {
	return svc_payments.NewPaymentConfigService(entClient, settingRepo, []byte(key))
}

// ProvideBalanceNotifyService creates BalanceNotifyService
func ProvideBalanceNotifyService(emailService *svc_contracts.EmailService, settingRepo svc_contracts.SettingRepository, accountRepo svc_contracts.AccountRepository, notificationEmailService *svc_contracts.NotificationEmailService) *svc_entitlement.BalanceNotifyService {
	svc := svc_entitlement.NewBalanceNotifyService(emailService, settingRepo, accountRepo)
	svc.SetNotificationEmailService(notificationEmailService)
	return svc
}

// ProvidePaymentService creates PaymentService and attaches notification email delivery.
func ProvidePaymentService(entClient *dbent.Client, registry *payment.Registry, loadBalancer payment.LoadBalancer, redeemService *svc_entitlement.RedeemService, subscriptionSvc *svc_entitlement.SubscriptionService, configService *svc_payments.PaymentConfigService, userRepo svc_contracts.UserRepository, groupRepo svc_contracts.GroupRepository, affiliateService *svc_entitlement.AffiliateService, notificationEmailService *svc_contracts.NotificationEmailService) *svc_payments.PaymentService {
	svc := svc_payments.NewPaymentService(entClient, registry, loadBalancer, redeemService, subscriptionSvc, configService, userRepo, groupRepo, affiliateService)
	svc.SetNotificationEmailService(notificationEmailService)
	return svc
}

// ProvidePaymentOrderExpiryService creates and starts PaymentOrderExpiryService.
func ProvidePaymentOrderExpiryService(paymentSvc *svc_payments.PaymentService, lockCache svc_contracts.LeaderLockCache, db *sql.DB) *svc_payments.PaymentOrderExpiryService {
	svc := svc_payments.NewPaymentOrderExpiryService(paymentSvc, 60*time.Second)
	svc.SetLeaderLock(lockCache, db)
	svc.Start()
	return svc
}

// ProvideChannelMonitorService 创建渠道监控服务（CRUD + RunCheck + 用户视图聚合）。
// 加密器复用 wire 中已注入的 SecretEncryptor（AES-256-GCM）。
// settingService gates RunCheck via channel_monitor_enabled + channel_monitor_mode.
func ProvideChannelMonitorService(
	repo svc_orchestration.ChannelMonitorRepository,
	encryptor svc_contracts.SecretEncryptor,
	settingService *svc_settings.SettingService,
) *svc_contracts.ChannelMonitorService {
	svc := svc_orchestration.NewChannelMonitorService(repo, encryptor)
	svc.SetRuntimeReader(settingService)
	return svc
}

// ProvideChannelMonitorRunner 创建并启动渠道监控调度器。
// 通过 SetScheduler 注入回 service 后再 Start，确保启动时加载所有 enabled monitor，
// 后续 CRUD 也能即时同步任务表。Runner.Stop 由 cleanup function 调用。
// settingService 用于 runner 每次 fire 读取功能开关。
// quotaFetcher（账号侧用量聚合）也在此注入：accountUsage/CN 服务在 wire 图中
// 晚于 channelMonitorService 构造，走 setter 注入避免调整既有构造顺序。
func ProvideChannelMonitorRunner(
	svc *svc_contracts.ChannelMonitorService,
	settingService *svc_settings.SettingService,
	quotaFetcher *svc_accountusage.ChannelMonitorQuotaFetcher,
) *svc_settings.ChannelMonitorRunner {
	r := svc_settings.NewChannelMonitorRunner(svc, settingService)
	if svc != nil {
		// Ensure runtime reader is set even if ProvideChannelMonitorService
		// was constructed without settings (tests / alternate providers).
		svc.SetRuntimeReader(settingService)
		svc.SetScheduler(r)
		svc.SetQuotaFetcher(quotaFetcher)
	}
	r.Start()
	return r
}

// ProvideChannelMonitorV2Service wires settings for user-facing privacy flags
// (e.g. hide RPM/TPM throughput).
func ProvideChannelMonitorV2Service(repo svc_orchestration.ChannelMonitorV2Repository, settingService *svc_settings.SettingService) *svc_orchestration.ChannelMonitorV2Service {
	svc := svc_orchestration.NewChannelMonitorV2Service(repo)
	svc.SetRuntimeReader(settingService)
	return svc
}

// ProvideChannelMonitorV2Aggregator starts the passive minute-rollup worker.
// Aggregation only runs when channel_monitor_enabled=true and mode=v2 (and V2 config enabled).
// Set CHANNEL_MONITOR_V2_DISABLE_AGGREGATOR=1 to skip Start (local demo with seeded facts).
func ProvideChannelMonitorV2Aggregator(repo svc_orchestration.ChannelMonitorV2Repository, db *sql.DB, settingService *svc_settings.SettingService) *svc_orchestration.ChannelMonitorV2Aggregator {
	aggregator := svc_orchestration.NewChannelMonitorV2Aggregator(repo, db, settingService)
	if os.Getenv("CHANNEL_MONITOR_V2_DISABLE_AGGREGATOR") == "1" {
		return aggregator
	}
	aggregator.Start()
	return aggregator
}

// ProvideClaudeResetCreditService wires the Claude reset query and, with the
// idempotency store and Redis leases, manual redemption.
func ProvideClaudeResetCreditService(accounts svc_contracts.AccountRepository, tokens *svc_credentials.ClaudeTokenProvider, proxies svc_contracts.ProxyRepository, settings *svc_settings.SettingService, idem *svc_contracts.IdempotencyCoordinator, locks svc_contracts.LeaderLockCache) *svc_settings.ClaudeResetCreditService {
	s := svc_orchestration.NewClaudeResetCreditService(accounts, tokens, proxies, settings)
	s.ConfigureRedemption(idem, locks)
	return s
}
