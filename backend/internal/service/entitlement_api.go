// Compatibility facade for the extracted entitlement domain.
package service

import (
	context "context"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"

	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"

	_ "image/gif"

	_ "image/png"

	time "time"
)

const AffiliateCodeMaxLength = svc_entitlement.AffiliateCodeMaxLength

const AffiliateCodeMinLength = svc_entitlement.AffiliateCodeMinLength

const MaxBulkSubscriptionActions = svc_entitlement.MaxBulkSubscriptionActions

const NotificationEmailEventAccountQuotaAlert = svc_entitlement.NotificationEmailEventAccountQuotaAlert

const NotificationEmailEventBalanceLow = svc_entitlement.NotificationEmailEventBalanceLow

const NotificationEmailEventSubscriptionExpiryReminder = svc_entitlement.NotificationEmailEventSubscriptionExpiryReminder

const PromoCodeStatusActive = svc_entitlement.PromoCodeStatusActive

const PromoCodeStatusDisabled = svc_entitlement.PromoCodeStatusDisabled

const UserPlatformQuotaCacheSchemaV1 = svc_entitlement.UserPlatformQuotaCacheSchemaV1

func ContextSkipRedeemAffiliate(ctx context.Context) context.Context {
	return svc_entitlement.ContextSkipRedeemAffiliate(ctx)
}

func EstimateInflightReservationCost(billing *svc_contracts.BillingService, cfg config.InflightReservationConfig, model string, bodyBytes, maxTokens int, rateMultiplier float64) (float64, bool) {
	return svc_entitlement.EstimateInflightReservationCost(billing, cfg, model, bodyBytes, maxTokens, rateMultiplier)
}

func InflightReservationFromContext(ctx context.Context) *svc_entitlement.InflightReservation {
	return svc_entitlement.InflightReservationFromContext(ctx)
}

func NewAffiliateService(repo svc_entitlement.AffiliateRepository, settingService *svc_settings.SettingService, authCacheInvalidator svc_contracts.APIKeyAuthCacheInvalidator, billingCacheService *svc_entitlement.BillingCacheService) *svc_entitlement.AffiliateService {
	return svc_entitlement.NewAffiliateService(repo, settingService, authCacheInvalidator, billingCacheService)
}

func NewBalanceNotifyService(emailService *svc_contracts.EmailService, settingRepo svc_contracts.SettingRepository, accountRepo svc_entitlement.AccountQuotaReader) *svc_entitlement.BalanceNotifyService {
	return svc_entitlement.NewBalanceNotifyService(emailService, settingRepo, accountRepo)
}

func NewBillingCacheService(
	cache svc_contracts.BillingCache,
	userRepo svc_contracts.UserRepository,
	subRepo svc_contracts.UserSubscriptionRepository,
	apiKeyRepo svc_contracts.APIKeyRepository,
	userRPMCache svc_contracts.UserRPMCache,
	userGroupRateRepo svc_contracts.UserGroupRateRepository,
	cfg *config.Config,
	userPlatformQuotaRepo svc_contracts.UserPlatformQuotaRepository,
) *svc_entitlement.BillingCacheService {
	return svc_entitlement.NewBillingCacheService(cache, userRepo, subRepo, apiKeyRepo, userRPMCache, userGroupRateRepo, cfg, userPlatformQuotaRepo)
}

func NewPromoService(
	promoRepo svc_entitlement.PromoCodeRepository,
	userRepo svc_contracts.UserRepository,
	billingCacheService *svc_entitlement.BillingCacheService,
	entClient *dbent.Client,
	authCacheInvalidator svc_contracts.APIKeyAuthCacheInvalidator,
) *svc_entitlement.PromoService {
	return svc_entitlement.NewPromoService(promoRepo, userRepo, billingCacheService, entClient, authCacheInvalidator)
}

func NewRedeemService(
	redeemRepo svc_contracts.RedeemCodeRepository,
	userRepo svc_contracts.UserRepository,
	subscriptionService *svc_entitlement.SubscriptionService,
	cache svc_entitlement.RedeemCache,
	billingCacheService *svc_entitlement.BillingCacheService,
	entClient *dbent.Client,
	authCacheInvalidator svc_contracts.APIKeyAuthCacheInvalidator,
	affiliateService *svc_entitlement.AffiliateService,
) *svc_entitlement.RedeemService {
	return svc_entitlement.NewRedeemService(redeemRepo, userRepo, subscriptionService, cache, billingCacheService, entClient, authCacheInvalidator, affiliateService)
}

func NewSubscriptionExpiryService(userSubRepo svc_contracts.UserSubscriptionRepository, interval time.Duration) *svc_entitlement.SubscriptionExpiryService {
	return svc_entitlement.NewSubscriptionExpiryService(userSubRepo, interval)
}

func NewSubscriptionMaintenanceQueue(workerCount, queueSize int) *svc_entitlement.SubscriptionMaintenanceQueue {
	return svc_entitlement.NewSubscriptionMaintenanceQueue(workerCount, queueSize)
}

func NewSubscriptionService(groupRepo svc_contracts.GroupRepository, userSubRepo svc_contracts.UserSubscriptionRepository, billingCacheService *svc_entitlement.BillingCacheService, entClient *dbent.Client, cfg *config.Config) *svc_entitlement.SubscriptionService {
	return svc_entitlement.NewSubscriptionService(groupRepo, userSubRepo, billingCacheService, entClient, cfg)
}

func WithInflightReservation(ctx context.Context, r *svc_entitlement.InflightReservation) context.Context {
	return svc_entitlement.WithInflightReservation(ctx, r)
}

type APIKeyRateLimitCacheData = svc_entitlement.APIKeyRateLimitCacheData

type AccountQuotaReader = svc_entitlement.AccountQuotaReader

type AccountQuotaState = svc_entitlement.AccountQuotaState

type AffiliateAdminEntry = svc_entitlement.AffiliateAdminEntry

type AffiliateAdminFilter = svc_entitlement.AffiliateAdminFilter

type AffiliateDetail = svc_entitlement.AffiliateDetail

type AffiliateInviteRecord = svc_entitlement.AffiliateInviteRecord

type AffiliateInvitee = svc_entitlement.AffiliateInvitee

type AffiliateRebateRecord = svc_entitlement.AffiliateRebateRecord

type AffiliateRecordFilter = svc_entitlement.AffiliateRecordFilter

type AffiliateRepository = svc_entitlement.AffiliateRepository

type AffiliateService = svc_entitlement.AffiliateService

type AffiliateSummary = svc_entitlement.AffiliateSummary

type AffiliateTransferRecord = svc_entitlement.AffiliateTransferRecord

type AffiliateUserOverview = svc_entitlement.AffiliateUserOverview

type AffiliateWithdrawResult = svc_entitlement.AffiliateWithdrawResult

type BalanceNotifyService = svc_entitlement.BalanceNotifyService

type BillingCacheService = svc_entitlement.BillingCacheService

type BulkAssignResult = svc_entitlement.BulkAssignResult

type BulkAssignSubscriptionInput = svc_entitlement.BulkAssignSubscriptionInput

type BulkSubscriptionActionInput = svc_entitlement.BulkSubscriptionActionInput

type BulkSubscriptionActionItemResult = svc_entitlement.BulkSubscriptionActionItemResult

type BulkSubscriptionActionResult = svc_entitlement.BulkSubscriptionActionResult

type CreatePromoCodeInput = svc_entitlement.CreatePromoCodeInput

type GenerateCodesRequest = svc_entitlement.GenerateCodesRequest

type InflightBalanceReservationCache = svc_entitlement.InflightBalanceReservationCache

type InflightBalanceReservationRenewer = svc_entitlement.InflightBalanceReservationRenewer

type InflightReservation = svc_entitlement.InflightReservation

type InflightScopeReservationCache = svc_entitlement.InflightScopeReservationCache

type PromoCode = svc_entitlement.PromoCode

type PromoCodeRepository = svc_entitlement.PromoCodeRepository

type PromoCodeUsage = svc_entitlement.PromoCodeUsage

type PromoService = svc_entitlement.PromoService

type RedeemCache = svc_entitlement.RedeemCache

type RedeemCodeBatchUpdateInput = svc_entitlement.RedeemCodeBatchUpdateInput

type RedeemCodeBatchUpdateResult = svc_entitlement.RedeemCodeBatchUpdateResult

type RedeemCodeResponse = svc_entitlement.RedeemCodeResponse

type RedeemService = svc_entitlement.RedeemService

type RedeemUserAdjustmentRepository = svc_entitlement.RedeemUserAdjustmentRepository

type SubscriptionCacheData = svc_entitlement.SubscriptionCacheData

type SubscriptionExpiryService = svc_entitlement.SubscriptionExpiryService

type SubscriptionMaintenanceQueue = svc_entitlement.SubscriptionMaintenanceQueue

type SubscriptionProgress = svc_entitlement.SubscriptionProgress

type SubscriptionService = svc_entitlement.SubscriptionService

type UpdatePromoCodeInput = svc_entitlement.UpdatePromoCodeInput

type UsageBillingApplyResult = svc_entitlement.UsageBillingApplyResult

type UsageBillingCommand = svc_entitlement.UsageBillingCommand

type UsageWindowProgress = svc_entitlement.UsageWindowProgress

var ErrAffiliateAlreadyBound = svc_entitlement.ErrAffiliateAlreadyBound

var ErrAffiliateCodeInvalid = svc_entitlement.ErrAffiliateCodeInvalid

var ErrAffiliateCodeTaken = svc_entitlement.ErrAffiliateCodeTaken

var ErrAffiliateProfileNotFound = svc_entitlement.ErrAffiliateProfileNotFound

var ErrAffiliateQuotaEmpty = svc_entitlement.ErrAffiliateQuotaEmpty

var ErrAffiliateQuotaInsufficient = svc_entitlement.ErrAffiliateQuotaInsufficient

var ErrAffiliateWithdrawAmountInvalid = svc_entitlement.ErrAffiliateWithdrawAmountInvalid

var ErrBillingServiceUnavailable = svc_entitlement.ErrBillingServiceUnavailable

var ErrEmailNotConfigured = svc_entitlement.ErrEmailNotConfigured

var ErrGroupRPMExceeded = svc_entitlement.ErrGroupRPMExceeded

var ErrPromoCodeAlreadyUsed = svc_entitlement.ErrPromoCodeAlreadyUsed

var ErrPromoCodeDisabled = svc_entitlement.ErrPromoCodeDisabled

var ErrPromoCodeExpired = svc_entitlement.ErrPromoCodeExpired

var ErrPromoCodeInvalid = svc_entitlement.ErrPromoCodeInvalid

var ErrPromoCodeMaxUsed = svc_entitlement.ErrPromoCodeMaxUsed

var ErrPromoCodeNotFound = svc_entitlement.ErrPromoCodeNotFound

var ErrSimpleModeKeyRateLimitBillingUnavailable = svc_entitlement.ErrSimpleModeKeyRateLimitBillingUnavailable

var ErrSubscriptionInvalid = svc_entitlement.ErrSubscriptionInvalid

var ErrUserPlatformDailyQuotaExhausted = svc_entitlement.ErrUserPlatformDailyQuotaExhausted

var ErrUserPlatformMonthlyQuotaExhausted = svc_entitlement.ErrUserPlatformMonthlyQuotaExhausted

var ErrUserPlatformWeeklyQuotaExhausted = svc_entitlement.ErrUserPlatformWeeklyQuotaExhausted

var ErrUserRPMExceeded = svc_entitlement.ErrUserRPMExceeded

var MaxExpiresAt = svc_entitlement.MaxExpiresAt
