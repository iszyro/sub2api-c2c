// Compatibility facade for the extracted credentials domain.
package service

import (
	context "context"

	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_credentials "github.com/Wei-Shaw/sub2api/internal/service/credentials"

	time "time"
)

const BackgroundSkipAsSkipped = svc_credentials.BackgroundSkipAsSkipped

const BackgroundSkipAsSuccess = svc_credentials.BackgroundSkipAsSuccess

const GrokOAuthReconcileActionBlock = svc_credentials.GrokOAuthReconcileActionBlock

const GrokOAuthReconcileActionRefresh = svc_credentials.GrokOAuthReconcileActionRefresh

const GrokOAuthReconcileOutcomeApplied = svc_credentials.GrokOAuthReconcileOutcomeApplied

const GrokOAuthReconcileOutcomeFailed = svc_credentials.GrokOAuthReconcileOutcomeFailed

const GrokOAuthReconcileOutcomePartial = svc_credentials.GrokOAuthReconcileOutcomePartial

const GrokOAuthReconcileOutcomePlanned = svc_credentials.GrokOAuthReconcileOutcomePlanned

const GrokOAuthReconcileOutcomeSkipped = svc_credentials.GrokOAuthReconcileOutcomeSkipped

const GrokOAuthReconcileReasonCredentialRejected = svc_credentials.GrokOAuthReconcileReasonCredentialRejected

const GrokOAuthReconcileReasonInvalidExpiry = svc_credentials.GrokOAuthReconcileReasonInvalidExpiry

const GrokOAuthReconcileReasonMissingAccessToken = svc_credentials.GrokOAuthReconcileReasonMissingAccessToken

const GrokOAuthReconcileReasonMissingExpiry = svc_credentials.GrokOAuthReconcileReasonMissingExpiry

const GrokOAuthReconcileReasonMissingRefreshToken = svc_credentials.GrokOAuthReconcileReasonMissingRefreshToken

const GrokOAuthReconcileReasonNearExpiry = svc_credentials.GrokOAuthReconcileReasonNearExpiry

const ProviderLockHeldUseExistingToken = svc_credentials.ProviderLockHeldUseExistingToken

const ProviderLockHeldWaitForCache = svc_credentials.ProviderLockHeldWaitForCache

const ProviderRefreshErrorReturn = svc_credentials.ProviderRefreshErrorReturn

const ProviderRefreshErrorUseExistingToken = svc_credentials.ProviderRefreshErrorUseExistingToken

func AntigravityProviderRefreshPolicy() svc_credentials.ProviderRefreshPolicy {
	return svc_credentials.AntigravityProviderRefreshPolicy()
}

func AntigravityTokenCacheKey(account *svc_contracts.Account) string {
	return svc_credentials.AntigravityTokenCacheKey(account)
}

func BuildClaudeAccountCredentials(tokenInfo *svc_credentials.TokenInfo) map[string]any {
	return svc_credentials.BuildClaudeAccountCredentials(tokenInfo)
}

func CheckTokenVersion(ctx context.Context, account *svc_contracts.Account, repo svc_contracts.AccountRepository) (latestAccount *svc_contracts.Account, isStale bool) {
	return svc_credentials.CheckTokenVersion(ctx, account, repo)
}

func ClaudeProviderRefreshPolicy() svc_credentials.ProviderRefreshPolicy {
	return svc_credentials.ClaudeProviderRefreshPolicy()
}

func ClaudeTokenCacheKey(account *svc_contracts.Account) string {
	return svc_credentials.ClaudeTokenCacheKey(account)
}

func DefaultBackgroundRefreshPolicy() svc_credentials.BackgroundRefreshPolicy {
	return svc_credentials.DefaultBackgroundRefreshPolicy()
}

func GeminiProviderRefreshPolicy() svc_credentials.ProviderRefreshPolicy {
	return svc_credentials.GeminiProviderRefreshPolicy()
}

func GeminiTokenCacheKey(account *svc_contracts.Account) string {
	return svc_credentials.GeminiTokenCacheKey(account)
}

func GrokProviderRefreshPolicy() svc_credentials.ProviderRefreshPolicy {
	return svc_credentials.GrokProviderRefreshPolicy()
}

func GrokTokenCacheKey(account *svc_contracts.Account) string {
	return svc_credentials.GrokTokenCacheKey(account)
}

func MergeCredentials(oldCreds, newCreds map[string]any) map[string]any {
	return svc_credentials.MergeCredentials(oldCreds, newCreds)
}

func NewAntigravityTokenProvider(
	accountRepo svc_contracts.AccountRepository,
	tokenCache svc_credentials.AntigravityTokenCache,
	antigravityOAuthService *svc_contracts.AntigravityOAuthService,
) *svc_credentials.AntigravityTokenProvider {
	return svc_credentials.NewAntigravityTokenProvider(accountRepo, tokenCache, antigravityOAuthService)
}

func NewAntigravityTokenRefresher(antigravityOAuthService *svc_contracts.AntigravityOAuthService) *svc_credentials.AntigravityTokenRefresher {
	return svc_credentials.NewAntigravityTokenRefresher(antigravityOAuthService)
}

func NewClaudeTokenProvider(
	accountRepo svc_contracts.AccountRepository,
	tokenCache svc_credentials.ClaudeTokenCache,
	oauthService *svc_contracts.OAuthService,
) *svc_credentials.ClaudeTokenProvider {
	return svc_credentials.NewClaudeTokenProvider(accountRepo, tokenCache, oauthService)
}

func NewClaudeTokenRefresher(oauthService *svc_contracts.OAuthService) *svc_credentials.ClaudeTokenRefresher {
	return svc_credentials.NewClaudeTokenRefresher(oauthService)
}

func NewCompositeTokenCacheInvalidator(cache svc_contracts.GeminiTokenCache) *svc_credentials.CompositeTokenCacheInvalidator {
	return svc_credentials.NewCompositeTokenCacheInvalidator(cache)
}

func NewGeminiTokenProvider(
	accountRepo svc_contracts.AccountRepository,
	tokenCache svc_contracts.GeminiTokenCache,
	geminiOAuthService *svc_contracts.GeminiOAuthService,
) *svc_credentials.GeminiTokenProvider {
	return svc_credentials.NewGeminiTokenProvider(accountRepo, tokenCache, geminiOAuthService)
}

func NewGeminiTokenRefresher(geminiOAuthService *svc_contracts.GeminiOAuthService) *svc_credentials.GeminiTokenRefresher {
	return svc_credentials.NewGeminiTokenRefresher(geminiOAuthService)
}

func NewGrokTokenProvider(
	accountRepo svc_contracts.AccountRepository,
	tokenCache svc_credentials.GrokTokenCache,
) *svc_credentials.GrokTokenProvider {
	return svc_credentials.NewGrokTokenProvider(accountRepo, tokenCache)
}

func NewGrokTokenRefresher(grokOAuthService svc_credentials.GrokOAuthTokenService) *svc_credentials.GrokTokenRefresher {
	return svc_credentials.NewGrokTokenRefresher(grokOAuthService)
}

func NewOAuthRefreshAPI(accountRepo svc_contracts.AccountRepository, tokenCache svc_contracts.GeminiTokenCache, lockTTL ...time.Duration) *svc_credentials.OAuthRefreshAPI {
	return svc_credentials.NewOAuthRefreshAPI(accountRepo, tokenCache, lockTTL...)
}

func NewOpenAITokenProvider(
	accountRepo svc_contracts.AccountRepository,
	tokenCache svc_credentials.OpenAITokenCache,
	openAIOAuthService *svc_contracts.OpenAIOAuthService,
) *svc_credentials.OpenAITokenProvider {
	return svc_credentials.NewOpenAITokenProvider(accountRepo, tokenCache, openAIOAuthService)
}

func NewOpenAITokenRefresher(openaiOAuthService *svc_contracts.OpenAIOAuthService, accountRepo svc_contracts.AccountRepository) *svc_credentials.OpenAITokenRefresher {
	return svc_credentials.NewOpenAITokenRefresher(openaiOAuthService, accountRepo)
}

func NewTokenRefreshService(
	accountRepo svc_contracts.AccountRepository,
	oauthService *svc_contracts.OAuthService,
	openaiOAuthService *svc_contracts.OpenAIOAuthService,
	geminiOAuthService *svc_contracts.GeminiOAuthService,
	antigravityOAuthService *svc_contracts.AntigravityOAuthService,
	cacheInvalidator svc_contracts.TokenCacheInvalidator,
	schedulerCache svc_contracts.SchedulerCache,
	cfg *config.Config,
	tempUnschedCache svc_contracts.TempUnschedCache,
	grokOAuthServices ...*svc_contracts.GrokOAuthService,
) *svc_credentials.TokenRefreshService {
	return svc_credentials.NewTokenRefreshService(accountRepo, oauthService, openaiOAuthService, geminiOAuthService, antigravityOAuthService, cacheInvalidator, schedulerCache, cfg, tempUnschedCache, grokOAuthServices...)
}

func OpenAIProviderRefreshPolicy() svc_credentials.ProviderRefreshPolicy {
	return svc_credentials.OpenAIProviderRefreshPolicy()
}

func OpenAITokenCacheKey(account *svc_contracts.Account) string {
	return svc_credentials.OpenAITokenCacheKey(account)
}

type AntigravityTokenCache = svc_credentials.AntigravityTokenCache

type AntigravityTokenProvider = svc_credentials.AntigravityTokenProvider

type AntigravityTokenRefresher = svc_credentials.AntigravityTokenRefresher

type BackgroundRefreshPolicy = svc_credentials.BackgroundRefreshPolicy

type BackgroundSkipAction = svc_credentials.BackgroundSkipAction

type ClaudeTokenCache = svc_credentials.ClaudeTokenCache

type ClaudeTokenProvider = svc_credentials.ClaudeTokenProvider

type ClaudeTokenRefresher = svc_credentials.ClaudeTokenRefresher

type CompositeTokenCacheInvalidator = svc_credentials.CompositeTokenCacheInvalidator

type GeminiTokenProvider = svc_credentials.GeminiTokenProvider

type GeminiTokenRefresher = svc_credentials.GeminiTokenRefresher

type GrokOAuthConditionalErrorRepository = svc_credentials.GrokOAuthConditionalErrorRepository

type GrokOAuthRefreshMutationRepository = svc_credentials.GrokOAuthRefreshMutationRepository

type GrokOAuthRefreshSuccessRepository = svc_credentials.GrokOAuthRefreshSuccessRepository

type GrokOAuthTokenService = svc_credentials.GrokOAuthTokenService

type GrokTokenCache = svc_credentials.GrokTokenCache

type GrokTokenProvider = svc_credentials.GrokTokenProvider

type GrokTokenRefresher = svc_credentials.GrokTokenRefresher

type OAuthRefreshAPI = svc_credentials.OAuthRefreshAPI

type OAuthRefreshCandidatePager = svc_credentials.OAuthRefreshCandidatePager

type OAuthRefreshExecutor = svc_credentials.OAuthRefreshExecutor

type OAuthRefreshPageOptions = svc_credentials.OAuthRefreshPageOptions

type OAuthRefreshResult = svc_credentials.OAuthRefreshResult

type OpenAITokenCache = svc_credentials.OpenAITokenCache

type OpenAITokenProvider = svc_credentials.OpenAITokenProvider

type OpenAITokenRefresher = svc_credentials.OpenAITokenRefresher

type OpenAITokenRuntimeMetrics = svc_credentials.OpenAITokenRuntimeMetrics

type ProviderLockHeldAction = svc_credentials.ProviderLockHeldAction

type ProviderRefreshErrorAction = svc_credentials.ProviderRefreshErrorAction

type ProviderRefreshPolicy = svc_credentials.ProviderRefreshPolicy

type TokenInfo = svc_credentials.TokenInfo

type TokenRefreshService = svc_credentials.TokenRefreshService

type TokenRefresher = svc_credentials.TokenRefresher

var ErrGrokOAuthReconcileCursor = svc_credentials.ErrGrokOAuthReconcileCursor

var ErrGrokOAuthReconcileLimit = svc_credentials.ErrGrokOAuthReconcileLimit

var ErrGrokOAuthReconcileMode = svc_credentials.ErrGrokOAuthReconcileMode

var ErrGrokOAuthReconcileWindow = svc_credentials.ErrGrokOAuthReconcileWindow
