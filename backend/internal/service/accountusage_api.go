// Compatibility facade for the extracted accountusage domain.
package service

import (
	context "context"

	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_accountusage "github.com/Wei-Shaw/sub2api/internal/service/accountusage"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_credentials "github.com/Wei-Shaw/sub2api/internal/service/credentials"

	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
)

const GeminiTierGoogleOneUnknown = svc_accountusage.GeminiTierGoogleOneUnknown

const OpenAIAutoResetStatusAvailable = svc_accountusage.OpenAIAutoResetStatusAvailable

const OpenAIAutoResetStatusChecking = svc_accountusage.OpenAIAutoResetStatusChecking

const OpenAIAutoResetStatusFailed = svc_accountusage.OpenAIAutoResetStatusFailed

const OpenAIAutoResetStatusNoCredit = svc_accountusage.OpenAIAutoResetStatusNoCredit

const OpenAIAutoResetStatusResetting = svc_accountusage.OpenAIAutoResetStatusResetting

const OpenAIAutoResetStatusSuccess = svc_accountusage.OpenAIAutoResetStatusSuccess

const OpenAIEndpointCapabilityGrokMediaGeneration = svc_accountusage.OpenAIEndpointCapabilityGrokMediaGeneration

const OpenAIQuotaResetWarningAccountRecoveryFailed = svc_accountusage.OpenAIQuotaResetWarningAccountRecoveryFailed

const OpenAIQuotaResetWarningAccountRefreshFailed = svc_accountusage.OpenAIQuotaResetWarningAccountRefreshFailed

const OpenAIQuotaResetWarningCacheRefreshFailed = svc_accountusage.OpenAIQuotaResetWarningCacheRefreshFailed

func NewAccountUsageService(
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
) *svc_accountusage.AccountUsageService {
	return svc_accountusage.NewAccountUsageService(accountRepo, usageLogRepo, usageFetcher, geminiQuotaService, antigravityQuotaFetcher, grokQuotaFetcher, grokQuotaService, openAIQuotaService, cache, identityCache, tlsFPProfileService)
}

func NewChannelMonitorQuotaFetcher(usage *svc_accountusage.AccountUsageService, quota *svc_contracts.CNProviderQuotaService, balance *svc_contracts.CNProviderBalanceService, accounts svc_contracts.AccountRepository, cfg *config.Config) *svc_accountusage.ChannelMonitorQuotaFetcher {
	return svc_accountusage.NewChannelMonitorQuotaFetcher(usage, quota, balance, accounts, cfg)
}

func NewGeminiQuotaService(cfg *config.Config, settingRepo svc_contracts.SettingRepository) *svc_accountusage.GeminiQuotaService {
	return svc_accountusage.NewGeminiQuotaService(cfg, settingRepo)
}

func NewGrokQuotaService(
	accountRepo svc_contracts.AccountRepository,
	proxyRepo svc_contracts.ProxyRepository,
	tokenProvider *svc_credentials.GrokTokenProvider,
	httpUpstream svc_contracts.HTTPUpstream,
	cfg *config.Config,
	usageLogRepos ...svc_contracts.UsageLogRepository,
) *svc_accountusage.GrokQuotaService {
	return svc_accountusage.NewGrokQuotaService(accountRepo, proxyRepo, tokenProvider, httpUpstream, cfg, usageLogRepos...)
}

func NewOpenAIQuotaAutoResetService(
	accountRepo svc_contracts.AccountRepository,
	quota svc_accountusage.OpenAIAutoResetQuota,
	recoverer svc_accountusage.OpenAIAutoResetRecovery,
	idempotency *svc_contracts.IdempotencyCoordinator,
	audit *svc_reporting.AuditLogService,
	settings *svc_settings.SettingService,
	leaderLock svc_contracts.LeaderLockCache,
) *svc_accountusage.OpenAIQuotaAutoResetService {
	return svc_accountusage.NewOpenAIQuotaAutoResetService(accountRepo, quota, recoverer, idempotency, audit, settings, leaderLock)
}

func NewOpenAIQuotaService(
	accountRepo svc_contracts.AccountRepository,
	proxyRepo svc_contracts.ProxyRepository,
	tokenProvider *svc_credentials.OpenAITokenProvider,
	privacyClientFactory svc_contracts.PrivacyClientFactory,
	referralClient svc_accountusage.OpenAIReferralClient,
) *svc_accountusage.OpenAIQuotaService {
	return svc_accountusage.NewOpenAIQuotaService(accountRepo, proxyRepo, tokenProvider, privacyClientFactory, referralClient)
}

func NewUsageCache() *svc_accountusage.UsageCache { return svc_accountusage.NewUsageCache() }

func NotifyOpenAIAutoResetCredit(accountID int64) {
	svc_accountusage.NotifyOpenAIAutoResetCredit(accountID)
}

func ResolveOpenAIAutoResetCreditConfig(account *svc_contracts.Account) svc_accountusage.OpenAIAutoResetCreditConfig {
	return svc_accountusage.ResolveOpenAIAutoResetCreditConfig(account)
}

func RunOpenAIQuotaResetPostProcess(
	ctx context.Context,
	accountID int64,
	quota svc_accountusage.OpenAIQuotaResetWorkflowQuota,
	recoverer svc_accountusage.OpenAIQuotaResetWorkflowRecoverer,
	loadAccount func(context.Context, int64) (*svc_contracts.Account, error),
) svc_accountusage.OpenAIQuotaResetPostProcessResult {
	return svc_accountusage.RunOpenAIQuotaResetPostProcess(ctx, accountID, quota, recoverer, loadAccount)
}

func WithScopedAdminAccountOperation(ctx context.Context, action string) context.Context {
	return svc_accountusage.WithScopedAdminAccountOperation(ctx, action)
}

type AccountUsageService = svc_accountusage.AccountUsageService

type ChannelMonitorQuotaFetcher = svc_accountusage.ChannelMonitorQuotaFetcher

type ClaudeUsageFetchOptions = svc_accountusage.ClaudeUsageFetchOptions

type ClaudeUsageFetcher = svc_accountusage.ClaudeUsageFetcher

type ClaudeUsageResponse = svc_accountusage.ClaudeUsageResponse

type ClaudeUsageWindow = svc_accountusage.ClaudeUsageWindow

type GeminiQuotaService = svc_accountusage.GeminiQuotaService

type GrokQuotaProbeResult = svc_accountusage.GrokQuotaProbeResult

type GrokQuotaResetResult = svc_accountusage.GrokQuotaResetResult

type GrokQuotaService = svc_accountusage.GrokQuotaService

type OpenAIAdditionalRateLimit = svc_accountusage.OpenAIAdditionalRateLimit

type OpenAIAutoResetCreditConfig = svc_accountusage.OpenAIAutoResetCreditConfig

type OpenAIAutoResetCreditState = svc_accountusage.OpenAIAutoResetCreditState

type OpenAICredits = svc_accountusage.OpenAICredits

type OpenAIQuotaAutoResetService = svc_accountusage.OpenAIQuotaAutoResetService

type OpenAIQuotaResetCredit = svc_accountusage.OpenAIQuotaResetCredit

type OpenAIQuotaResetPostProcessResult = svc_accountusage.OpenAIQuotaResetPostProcessResult

type OpenAIQuotaResetResult = svc_accountusage.OpenAIQuotaResetResult

type OpenAIQuotaService = svc_accountusage.OpenAIQuotaService

type OpenAIQuotaUsage = svc_accountusage.OpenAIQuotaUsage

type OpenAIRateLimit = svc_accountusage.OpenAIRateLimit

type OpenAIRateLimitResetCreditDetail = svc_accountusage.OpenAIRateLimitResetCreditDetail

type OpenAIRateLimitResetCredits = svc_accountusage.OpenAIRateLimitResetCredits

type OpenAIRateLimitWindow = svc_accountusage.OpenAIRateLimitWindow

type OpenAIReferralCall = svc_accountusage.OpenAIReferralCall

type OpenAIReferralClient = svc_accountusage.OpenAIReferralClient

type OpenAIReferralEligibility = svc_accountusage.OpenAIReferralEligibility

type OpenAIReferralGrant = svc_accountusage.OpenAIReferralGrant

type OpenAIReferralSendRequest = svc_accountusage.OpenAIReferralSendRequest

type OpenAIReferralSendResult = svc_accountusage.OpenAIReferralSendResult

type QuotaFetcher = svc_accountusage.QuotaFetcher

type UsageCache = svc_accountusage.UsageCache

type WindowStats = svc_accountusage.WindowStats

var ErrIdempotencyInProgress = svc_accountusage.ErrIdempotencyInProgress

var ErrIdempotencyRetryBackoff = svc_accountusage.ErrIdempotencyRetryBackoff

var ErrSparkShadowResetNotSupported = svc_accountusage.ErrSparkShadowResetNotSupported
