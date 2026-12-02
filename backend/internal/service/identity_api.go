// Compatibility facade for the extracted identity domain.
package service

import (
	context "context"

	dbent "github.com/Wei-Shaw/sub2api/ent"

	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"

	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"

	redis "github.com/redis/go-redis/v9"

	_ "image/gif"

	_ "image/png"
)

const AttributeTypeDate = svc_identity.AttributeTypeDate

const AttributeTypeEmail = svc_identity.AttributeTypeEmail

const AttributeTypeMultiSelect = svc_identity.AttributeTypeMultiSelect

const AttributeTypeNumber = svc_identity.AttributeTypeNumber

const AttributeTypeSelect = svc_identity.AttributeTypeSelect

const AttributeTypeText = svc_identity.AttributeTypeText

const AttributeTypeTextarea = svc_identity.AttributeTypeTextarea

const AttributeTypeURL = svc_identity.AttributeTypeURL

const DingTalkConnectSyntheticEmailDomain = svc_identity.DingTalkConnectSyntheticEmailDomain

const LinuxDoConnectSyntheticEmailDomain = svc_identity.LinuxDoConnectSyntheticEmailDomain

const MaxAPIKeyCredentialBytes = svc_identity.MaxAPIKeyCredentialBytes

const NotificationEmailEventNotificationEmailVerifyCode = svc_identity.NotificationEmailEventNotificationEmailVerifyCode

const OIDCConnectSyntheticEmailDomain = svc_identity.OIDCConnectSyntheticEmailDomain

const PrivateResourceCredentialsKey = svc_identity.PrivateResourceCredentialsKey

const PrivateResourceStoredCredentialsKey = svc_identity.PrivateResourceStoredCredentialsKey

const StatusAPIKeyActive = svc_identity.StatusAPIKeyActive

const StatusAPIKeyDisabled = svc_identity.StatusAPIKeyDisabled

const StatusAPIKeyExpired = svc_identity.StatusAPIKeyExpired

const StatusAPIKeyQuotaExhausted = svc_identity.StatusAPIKeyQuotaExhausted

const StepUpGrantTTL = svc_identity.StepUpGrantTTL

const WeChatConnectSyntheticEmailDomain = svc_identity.WeChatConnectSyntheticEmailDomain

func DecodePrivateResourceCredentials(encryptor svc_contracts.SecretEncryptor, stored map[string]any) (map[string]any, error) {
	return svc_identity.DecodePrivateResourceCredentials(encryptor, stored)
}

func EncodePrivateResourceCredentials(encryptor svc_contracts.SecretEncryptor, credentials map[string]any) (map[string]any, error) {
	return svc_identity.EncodePrivateResourceCredentials(encryptor, credentials)
}

func IsRealUserMessage(parsed *svc_contracts.ParsedRequest) bool {
	return svc_identity.IsRealUserMessage(parsed)
}

func IsRegistrationEmailSuffixAllowed(email string, whitelist []string) bool {
	return svc_identity.IsRegistrationEmailSuffixAllowed(email, whitelist)
}

func IsRegistrationEmailSuffixLimited(email string, whitelist []string) bool {
	return svc_identity.IsRegistrationEmailSuffixLimited(email, whitelist)
}

func MarshalExpectedAccountCredentials(credentials map[string]any) ([]byte, error) {
	return svc_identity.MarshalExpectedAccountCredentials(credentials)
}

func MaskEmail(email string) string { return svc_identity.MaskEmail(email) }

func NewAPIKeyService(
	apiKeyRepo svc_contracts.APIKeyRepository,
	userRepo svc_contracts.UserRepository,
	groupRepo svc_contracts.GroupRepository,
	userSubRepo svc_contracts.UserSubscriptionRepository,
	userGroupRateRepo svc_contracts.UserGroupRateRepository,
	cache svc_identity.APIKeyCache,
	cfg *config.Config,
) *svc_identity.APIKeyService {
	return svc_identity.NewAPIKeyService(apiKeyRepo, userRepo, groupRepo, userSubRepo, userGroupRateRepo, cache, cfg)
}

func NewAliyunCaptchaService(settingService *svc_settings.SettingService, verifier svc_identity.AliyunCaptchaVerifier) *svc_identity.AliyunCaptchaService {
	return svc_identity.NewAliyunCaptchaService(settingService, verifier)
}

func NewAuthCacheInvalidationWorker(repo svc_identity.AuthCacheInvalidationOutboxRepository, cache svc_identity.APIKeyCache, local ...*svc_identity.APIKeyService) *svc_identity.AuthCacheInvalidationWorker {
	return svc_identity.NewAuthCacheInvalidationWorker(repo, cache, local...)
}

func NewAuthPendingIdentityService(entClient *dbent.Client) *svc_identity.AuthPendingIdentityService {
	return svc_identity.NewAuthPendingIdentityService(entClient)
}

func NewAuthService(
	entClient *dbent.Client,
	userRepo svc_contracts.UserRepository,
	redeemRepo svc_contracts.RedeemCodeRepository,
	refreshTokenCache svc_identity.RefreshTokenCache,
	cfg *config.Config,
	settingService *svc_settings.SettingService,
	emailService *svc_contracts.EmailService,
	turnstileService *svc_identity.TurnstileService,
	emailQueueService *svc_contracts.EmailQueueService,
	promoService *svc_entitlement.PromoService,
	defaultSubAssigner svc_contracts.DefaultSubscriptionAssigner,
	affiliateService *svc_entitlement.AffiliateService,
	userPlatformQuotaRepo svc_contracts.UserPlatformQuotaRepository,
) *svc_identity.AuthService {
	return svc_identity.NewAuthService(entClient, userRepo, redeemRepo, refreshTokenCache, cfg, settingService, emailService, turnstileService, emailQueueService, promoService, defaultSubAssigner, affiliateService, userPlatformQuotaRepo)
}

func NewOpsScheduledReportService(opsService *svc_contracts.OpsService, userService *svc_identity.UserService, emailService *svc_contracts.EmailService, redisClient *redis.Client, cfg *config.Config) *svc_identity.OpsScheduledReportService {
	return svc_identity.NewOpsScheduledReportService(opsService, userService, emailService, redisClient, cfg)
}

func NewPasskeyService(
	cfg *config.Config,
	repo svc_identity.PasskeyRepository,
	sessions svc_identity.PasskeySessionStore,
	userRepo svc_contracts.UserRepository,
) (*svc_identity.PasskeyService, error) {
	return svc_identity.NewPasskeyService(cfg, repo, sessions, userRepo)
}

func NewResourceService(accounts svc_contracts.AccountRepository, encryptor svc_contracts.SecretEncryptor, cfg *config.Config) *svc_identity.ResourceService {
	return svc_identity.NewResourceService(accounts, encryptor, cfg)
}

func NewTencentCaptchaService(settingService *svc_settings.SettingService, verifier svc_identity.TencentCaptchaVerifier) *svc_identity.TencentCaptchaService {
	return svc_identity.NewTencentCaptchaService(settingService, verifier)
}

func NewTotpService(
	userRepo svc_contracts.UserRepository,
	encryptor svc_contracts.SecretEncryptor,
	cache svc_identity.TotpCache,
	settingService *svc_settings.SettingService,
	emailService *svc_contracts.EmailService,
	emailQueueService *svc_contracts.EmailQueueService,
) *svc_identity.TotpService {
	return svc_identity.NewTotpService(userRepo, encryptor, cache, settingService, emailService, emailQueueService)
}

func NewTurnstileService(settingService *svc_settings.SettingService, verifier svc_identity.TurnstileVerifier) *svc_identity.TurnstileService {
	return svc_identity.NewTurnstileService(settingService, verifier)
}

func NewUserAttributeService(
	defRepo svc_identity.UserAttributeDefinitionRepository,
	valueRepo svc_identity.UserAttributeValueRepository,
) *svc_identity.UserAttributeService {
	return svc_identity.NewUserAttributeService(defRepo, valueRepo)
}

func NewUserMessageQueueService(cache svc_identity.UserMsgQueueCache, rpmCache svc_contracts.RPMCache, cfg *config.UserMessageQueueConfig) *svc_identity.UserMessageQueueService {
	return svc_identity.NewUserMessageQueueService(cache, rpmCache, cfg)
}

func NewUserPlatformQuotaUsageFlusher(cfg *config.Config, cache svc_contracts.BillingCache, quotaRepo svc_contracts.UserPlatformQuotaRepository, tw *svc_contracts.TimingWheelService) *svc_contracts.UserPlatformQuotaUsageFlusher {
	return svc_identity.NewUserPlatformQuotaUsageFlusher(cfg, cache, quotaRepo, tw)
}

func NewUserService(userRepo svc_contracts.UserRepository, settingRepo svc_contracts.SettingRepository, authCacheInvalidator svc_contracts.APIKeyAuthCacheInvalidator, billingCache svc_contracts.BillingCache) *svc_identity.UserService {
	return svc_identity.NewUserService(userRepo, settingRepo, authCacheInvalidator, billingCache)
}

func NormalizeRegistrationEmailDomain(domain string) string {
	return svc_identity.NormalizeRegistrationEmailDomain(domain)
}

func NotifyAuthCacheSubscriptionReady(ctx context.Context) {
	svc_identity.NotifyAuthCacheSubscriptionReady(ctx)
}

func PrivateResourceCandidates(ctx context.Context, platforms []string) ([]svc_contracts.Account, bool) {
	return svc_identity.PrivateResourceCandidates(ctx, platforms)
}

func ProvideAuthCacheInvalidationWorker(repo svc_identity.AuthCacheInvalidationOutboxRepository, cache svc_identity.APIKeyCache, apiKeyService *svc_identity.APIKeyService) *svc_identity.AuthCacheInvalidationWorker {
	return svc_identity.ProvideAuthCacheInvalidationWorker(repo, cache, apiKeyService)
}

func RegistrationEmailDomain(email string) string { return svc_identity.RegistrationEmailDomain(email) }

func RegistrationEmailSuffix(email string) string { return svc_identity.RegistrationEmailSuffix(email) }

func ResourcePlatforms() []svc_identity.ResourcePlatform { return svc_identity.ResourcePlatforms() }

func SessionBindingFromContext(ctx context.Context) *svc_contracts.SessionBinding {
	return svc_identity.SessionBindingFromContext(ctx)
}

func ValidateUserAvatar(raw string) error { return svc_identity.ValidateUserAvatar(raw) }

func WithResolvedTargetPlatform(ctx context.Context, platform string) context.Context {
	return svc_identity.WithResolvedTargetPlatform(ctx, platform)
}

func WithResourceScope(ctx context.Context, scope svc_contracts.ResourceScope) context.Context {
	return svc_identity.WithResourceScope(ctx, scope)
}

type APIKeyAuthCacheEntry = svc_identity.APIKeyAuthCacheEntry

type APIKeyAuthGroupSnapshot = svc_identity.APIKeyAuthGroupSnapshot

type APIKeyAuthLookupMetrics = svc_identity.APIKeyAuthLookupMetrics

type APIKeyAuthSnapshot = svc_identity.APIKeyAuthSnapshot

type APIKeyAuthUserSnapshot = svc_identity.APIKeyAuthUserSnapshot

type APIKeyCache = svc_identity.APIKeyCache

type APIKeyQuotaUsageState = svc_identity.APIKeyQuotaUsageState

type APIKeyService = svc_identity.APIKeyService

type AliyunCaptchaAPIError = svc_identity.AliyunCaptchaAPIError

type AliyunCaptchaCredentials = svc_identity.AliyunCaptchaCredentials

type AliyunCaptchaService = svc_identity.AliyunCaptchaService

type AliyunCaptchaVerifier = svc_identity.AliyunCaptchaVerifier

type AliyunCaptchaVerifyResult = svc_identity.AliyunCaptchaVerifyResult

type AuthCacheInvalidationEvent = svc_identity.AuthCacheInvalidationEvent

type AuthCacheInvalidationHealth = svc_identity.AuthCacheInvalidationHealth

type AuthCacheInvalidationOutboxRepository = svc_identity.AuthCacheInvalidationOutboxRepository

type AuthCacheInvalidationOutboxStats = svc_identity.AuthCacheInvalidationOutboxStats

type AuthCacheInvalidationSubscriberHealth = svc_identity.AuthCacheInvalidationSubscriberHealth

type AuthCacheInvalidationWorker = svc_identity.AuthCacheInvalidationWorker

type AuthPendingIdentityService = svc_identity.AuthPendingIdentityService

type AuthService = svc_identity.AuthService

type CaptchaProof = svc_identity.CaptchaProof

type ChangePasswordRequest = svc_identity.ChangePasswordRequest

type CreateAPIKeyRequest = svc_identity.CreateAPIKeyRequest

type CreateAttributeDefinitionInput = svc_identity.CreateAttributeDefinitionInput

type CreatePendingAuthSessionInput = svc_identity.CreatePendingAuthSessionInput

type EmailOAuthIdentityInput = svc_identity.EmailOAuthIdentityInput

type InvalidAuthAbuseHealth = svc_identity.InvalidAuthAbuseHealth

type IssuePendingAuthCompletionCodeInput = svc_identity.IssuePendingAuthCompletionCodeInput

type IssuePendingAuthCompletionCodeResult = svc_identity.IssuePendingAuthCompletionCodeResult

type JWTClaims = svc_identity.JWTClaims

type MCPGrantRevoker = svc_identity.MCPGrantRevoker

type OpsScheduledReportService = svc_identity.OpsScheduledReportService

type PasskeyCredentialRecord = svc_identity.PasskeyCredentialRecord

type PasskeyCredentialSummary = svc_identity.PasskeyCredentialSummary

type PasskeyRepository = svc_identity.PasskeyRepository

type PasskeyService = svc_identity.PasskeyService

type PasskeySession = svc_identity.PasskeySession

type PasskeySessionStore = svc_identity.PasskeySessionStore

type PendingAuthIdentityKey = svc_identity.PendingAuthIdentityKey

type PendingIdentityAdoptionDecisionInput = svc_identity.PendingIdentityAdoptionDecisionInput

type PendingOAuthBindLoginSession = svc_identity.PendingOAuthBindLoginSession

type PrivateResourceOAuthRepository = svc_identity.PrivateResourceOAuthRepository

type PrivateResourceRepository = svc_identity.PrivateResourceRepository

type QueueLockResult = svc_identity.QueueLockResult

type RateLimitCacheInvalidator = svc_identity.RateLimitCacheInvalidator

type RefreshTokenCache = svc_identity.RefreshTokenCache

type RefreshTokenData = svc_identity.RefreshTokenData

type RegistrationEmailDomainRepository = svc_identity.RegistrationEmailDomainRepository

type ResourceCreateInput = svc_identity.ResourceCreateInput

type ResourcePlatform = svc_identity.ResourcePlatform

type ResourceService = svc_identity.ResourceService

type SendVerifyCodeResult = svc_identity.SendVerifyCodeResult

type StartUserIdentityBindingRequest = svc_identity.StartUserIdentityBindingRequest

type StartUserIdentityBindingResult = svc_identity.StartUserIdentityBindingResult

type TencentCaptchaCredentials = svc_identity.TencentCaptchaCredentials

type TencentCaptchaProof = svc_identity.TencentCaptchaProof

type TencentCaptchaService = svc_identity.TencentCaptchaService

type TencentCaptchaVerifier = svc_identity.TencentCaptchaVerifier

type TencentCaptchaVerifyResponse = svc_identity.TencentCaptchaVerifyResponse

type TokenPair = svc_identity.TokenPair

type TokenPairWithUser = svc_identity.TokenPairWithUser

type TotpCache = svc_identity.TotpCache

type TotpLoginSession = svc_identity.TotpLoginSession

type TotpService = svc_identity.TotpService

type TotpSetupResponse = svc_identity.TotpSetupResponse

type TotpSetupSession = svc_identity.TotpSetupSession

type TotpStatus = svc_identity.TotpStatus

type TurnstileService = svc_identity.TurnstileService

type TurnstileVerifier = svc_identity.TurnstileVerifier

type TurnstileVerifyResponse = svc_identity.TurnstileVerifyResponse

type UpdateAPIKeyRequest = svc_identity.UpdateAPIKeyRequest

type UpdateAttributeDefinitionInput = svc_identity.UpdateAttributeDefinitionInput

type UpdateProfileRequest = svc_identity.UpdateProfileRequest

type UpdateUserAttributeInput = svc_identity.UpdateUserAttributeInput

type UserAttributeDefinition = svc_identity.UserAttributeDefinition

type UserAttributeDefinitionRepository = svc_identity.UserAttributeDefinitionRepository

type UserAttributeOption = svc_identity.UserAttributeOption

type UserAttributeService = svc_identity.UserAttributeService

type UserAttributeType = svc_identity.UserAttributeType

type UserAttributeValidation = svc_identity.UserAttributeValidation

type UserAttributeValue = svc_identity.UserAttributeValue

type UserAttributeValueRepository = svc_identity.UserAttributeValueRepository

type UserIdentitySummary = svc_identity.UserIdentitySummary

type UserIdentitySummarySet = svc_identity.UserIdentitySummarySet

type UserMessageQueueService = svc_identity.UserMessageQueueService

type UserMsgQueueCache = svc_identity.UserMsgQueueCache

type UserService = svc_identity.UserService

type VerificationCodeData = svc_identity.VerificationCodeData

type VerificationMethod = svc_identity.VerificationMethod

var ErrAliyunCaptchaNotConfigured = svc_identity.ErrAliyunCaptchaNotConfigured

var ErrAliyunCaptchaVerificationFailed = svc_identity.ErrAliyunCaptchaVerificationFailed

var ErrAttributeDefinitionNotFound = svc_identity.ErrAttributeDefinitionNotFound

var ErrAttributeKeyExists = svc_identity.ErrAttributeKeyExists

var ErrAttributeValidationFailed = svc_identity.ErrAttributeValidationFailed

var ErrCaptchaInvalidCredentials = svc_identity.ErrCaptchaInvalidCredentials

var ErrEmailBlocked = svc_identity.ErrEmailBlocked

var ErrInvalidAttributeType = svc_identity.ErrInvalidAttributeType

var ErrInvalidResetToken = svc_identity.ErrInvalidResetToken

var ErrPasskeyExists = svc_identity.ErrPasskeyExists

var ErrPasskeyNotFound = svc_identity.ErrPasskeyNotFound

var ErrPasskeySession = svc_identity.ErrPasskeySession

var ErrPasskeyVerify = svc_identity.ErrPasskeyVerify

var ErrPasskeysDisabled = svc_identity.ErrPasskeysDisabled

var ErrPasswordRequired = svc_identity.ErrPasswordRequired

var ErrPendingAuthBrowserMismatch = svc_identity.ErrPendingAuthBrowserMismatch

var ErrPendingAuthCodeConsumed = svc_identity.ErrPendingAuthCodeConsumed

var ErrPendingAuthCodeExpired = svc_identity.ErrPendingAuthCodeExpired

var ErrPendingAuthCodeInvalid = svc_identity.ErrPendingAuthCodeInvalid

var ErrPendingAuthSessionConsumed = svc_identity.ErrPendingAuthSessionConsumed

var ErrPendingAuthSessionExpired = svc_identity.ErrPendingAuthSessionExpired

var ErrPendingAuthSessionNotFound = svc_identity.ErrPendingAuthSessionNotFound

var ErrRefreshTokenNotFound = svc_identity.ErrRefreshTokenNotFound

var ErrSessionBindingMismatch = svc_identity.ErrSessionBindingMismatch

var ErrTencentCaptchaNotConfigured = svc_identity.ErrTencentCaptchaNotConfigured

var ErrTencentCaptchaVerificationFailed = svc_identity.ErrTencentCaptchaVerificationFailed

var ErrTotpAlreadyEnabled = svc_identity.ErrTotpAlreadyEnabled

var ErrTotpInvalidCode = svc_identity.ErrTotpInvalidCode

var ErrTotpNotEnabled = svc_identity.ErrTotpNotEnabled

var ErrTotpNotSetup = svc_identity.ErrTotpNotSetup

var ErrTotpSetupExpired = svc_identity.ErrTotpSetupExpired

var ErrTotpTooManyAttempts = svc_identity.ErrTotpTooManyAttempts

var ErrTurnstileInvalidSecretKey = svc_identity.ErrTurnstileInvalidSecretKey

var ErrTurnstileNotConfigured = svc_identity.ErrTurnstileNotConfigured

var ErrTurnstileVerificationFailed = svc_identity.ErrTurnstileVerificationFailed

var ErrUserPlatformQuotaNotFound = svc_identity.ErrUserPlatformQuotaNotFound

var ErrVerifyCodeRequired = svc_identity.ErrVerifyCodeRequired

var ErrVerifyCodeTooFrequent = svc_identity.ErrVerifyCodeTooFrequent
