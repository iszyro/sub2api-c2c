// Compatibility facade for the extracted payments domain.
package service

import (
	dbent "github.com/Wei-Shaw/sub2api/ent"

	payment "github.com/Wei-Shaw/sub2api/internal/payment"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"

	svc_payments "github.com/Wei-Shaw/sub2api/internal/service/payments"

	time "time"
)

const NotificationEmailEventBalanceRechargeSuccess = svc_payments.NotificationEmailEventBalanceRechargeSuccess

const NotificationEmailEventSubscriptionPurchaseSuccess = svc_payments.NotificationEmailEventSubscriptionPurchaseSuccess

const OrderStatusCancelled = svc_payments.OrderStatusCancelled

const OrderStatusCompleted = svc_payments.OrderStatusCompleted

const OrderStatusExpired = svc_payments.OrderStatusExpired

const OrderStatusFailed = svc_payments.OrderStatusFailed

const OrderStatusPaid = svc_payments.OrderStatusPaid

const OrderStatusPartiallyRefunded = svc_payments.OrderStatusPartiallyRefunded

const OrderStatusPending = svc_payments.OrderStatusPending

const OrderStatusRecharging = svc_payments.OrderStatusRecharging

const OrderStatusRefundFailed = svc_payments.OrderStatusRefundFailed

const OrderStatusRefundPending = svc_payments.OrderStatusRefundPending

const OrderStatusRefundRequested = svc_payments.OrderStatusRefundRequested

const OrderStatusRefunded = svc_payments.OrderStatusRefunded

const OrderStatusRefunding = svc_payments.OrderStatusRefunding

const PaymentSourceHostedRedirect = svc_payments.PaymentSourceHostedRedirect

const PaymentSourceWechatInAppResume = svc_payments.PaymentSourceWechatInAppResume

const RechargeBonusModeBonus = svc_payments.RechargeBonusModeBonus

const RechargeBonusModeDiscount = svc_payments.RechargeBonusModeDiscount

const SettingAlipayForceQRCode = svc_payments.SettingAlipayForceQRCode

const SettingAlipayMobilePrecreateDeepLink = svc_payments.SettingAlipayMobilePrecreateDeepLink

const SettingBalanceRechargeMult = svc_payments.SettingBalanceRechargeMult

const SettingCancelRateLimitMax = svc_payments.SettingCancelRateLimitMax

const SettingCancelRateLimitOn = svc_payments.SettingCancelRateLimitOn

const SettingCancelWindowMode = svc_payments.SettingCancelWindowMode

const SettingCancelWindowSize = svc_payments.SettingCancelWindowSize

const SettingCancelWindowUnit = svc_payments.SettingCancelWindowUnit

const SettingDailyRechargeLimit = svc_payments.SettingDailyRechargeLimit

const SettingEnabledPaymentTypes = svc_payments.SettingEnabledPaymentTypes

const SettingHelpImageURL = svc_payments.SettingHelpImageURL

const SettingHelpText = svc_payments.SettingHelpText

const SettingLoadBalanceStrategy = svc_payments.SettingLoadBalanceStrategy

const SettingMaxPendingOrders = svc_payments.SettingMaxPendingOrders

const SettingMaxRechargeAmount = svc_payments.SettingMaxRechargeAmount

const SettingMinRechargeAmount = svc_payments.SettingMinRechargeAmount

const SettingOrderTimeoutMinutes = svc_payments.SettingOrderTimeoutMinutes

const SettingProductNamePrefix = svc_payments.SettingProductNamePrefix

const SettingProductNameSuffix = svc_payments.SettingProductNameSuffix

const SettingRechargeBonusMode = svc_payments.SettingRechargeBonusMode

const SettingRechargeBonusNotice = svc_payments.SettingRechargeBonusNotice

const SettingRechargeBonusTiers = svc_payments.SettingRechargeBonusTiers

const SettingRechargeFeeRate = svc_payments.SettingRechargeFeeRate

const SettingSubscriptionUSDToCNYRate = svc_payments.SettingSubscriptionUSDToCNYRate

const VisibleMethodSourceEasyPayAlipay = svc_payments.VisibleMethodSourceEasyPayAlipay

const VisibleMethodSourceEasyPayWechat = svc_payments.VisibleMethodSourceEasyPayWechat

const VisibleMethodSourceOfficialAlipay = svc_payments.VisibleMethodSourceOfficialAlipay

const VisibleMethodSourceOfficialWechat = svc_payments.VisibleMethodSourceOfficialWechat

func CanonicalizeReturnURL(raw string, srcHost string, srcURL string) (string, error) {
	return svc_payments.CanonicalizeReturnURL(raw, srcHost, srcURL)
}

func NewLegacyAwarePaymentResumeService(legacyKey []byte) *svc_payments.PaymentResumeService {
	return svc_payments.NewLegacyAwarePaymentResumeService(legacyKey)
}

func NewPaymentConfigService(entClient *dbent.Client, settingRepo svc_contracts.SettingRepository, encryptionKey []byte) *svc_payments.PaymentConfigService {
	return svc_payments.NewPaymentConfigService(entClient, settingRepo, encryptionKey)
}

func NewPaymentOrderExpiryService(paymentSvc *svc_payments.PaymentService, interval time.Duration) *svc_payments.PaymentOrderExpiryService {
	return svc_payments.NewPaymentOrderExpiryService(paymentSvc, interval)
}

func NewPaymentResumeService(signingKey []byte, verifyFallbacks ...[]byte) *svc_payments.PaymentResumeService {
	return svc_payments.NewPaymentResumeService(signingKey, verifyFallbacks...)
}

func NewPaymentService(entClient *dbent.Client, registry *payment.Registry, loadBalancer payment.LoadBalancer, redeemService *svc_entitlement.RedeemService, subscriptionSvc *svc_entitlement.SubscriptionService, configService *svc_payments.PaymentConfigService, userRepo svc_contracts.UserRepository, groupRepo svc_contracts.GroupRepository, affiliateService *svc_entitlement.AffiliateService) *svc_payments.PaymentService {
	return svc_payments.NewPaymentService(entClient, registry, loadBalancer, redeemService, subscriptionSvc, configService, userRepo, groupRepo, affiliateService)
}

func NormalizePaymentSource(source string) string { return svc_payments.NormalizePaymentSource(source) }

func NormalizeRechargeBonusMode(raw string) (string, bool) {
	return svc_payments.NormalizeRechargeBonusMode(raw)
}

func NormalizeRechargeBonusTiers(raw []svc_payments.RechargeBonusTier) ([]svc_payments.RechargeBonusTier, error) {
	return svc_payments.NormalizeRechargeBonusTiers(raw)
}

func NormalizeVisibleMethod(method string) string { return svc_payments.NormalizeVisibleMethod(method) }

func NormalizeVisibleMethods(methods []string) []string {
	return svc_payments.NormalizeVisibleMethods(methods)
}

func PaymentOrderCurrency(order *dbent.PaymentOrder) string {
	return svc_payments.PaymentOrderCurrency(order)
}

func ValidateRechargeBonusTiersForMode(mode string, tiers []svc_payments.RechargeBonusTier) error {
	return svc_payments.ValidateRechargeBonusTiersForMode(mode, tiers)
}

func VisibleMethodProviderKeyForSource(method, source string) (string, bool) {
	return svc_payments.VisibleMethodProviderKeyForSource(method, source)
}

type CreateOrderRequest = svc_payments.CreateOrderRequest

type CreateOrderResponse = svc_payments.CreateOrderResponse

type CreatePlanRequest = svc_payments.CreatePlanRequest

type CreateProviderInstanceRequest = svc_payments.CreateProviderInstanceRequest

type CurrencyAmounts = svc_payments.CurrencyAmounts

type DailyStats = svc_payments.DailyStats

type DashboardStats = svc_payments.DashboardStats

type MethodLimits = svc_payments.MethodLimits

type MethodLimitsResponse = svc_payments.MethodLimitsResponse

type OrderListParams = svc_payments.OrderListParams

type PaymentConfig = svc_payments.PaymentConfig

type PaymentConfigService = svc_payments.PaymentConfigService

type PaymentMethodStat = svc_payments.PaymentMethodStat

type PaymentOrderExpiryService = svc_payments.PaymentOrderExpiryService

type PaymentResumeService = svc_payments.PaymentResumeService

type PaymentService = svc_payments.PaymentService

type PlanGroupInfo = svc_payments.PlanGroupInfo

type ProviderInstanceResponse = svc_payments.ProviderInstanceResponse

type RechargeBonusTier = svc_payments.RechargeBonusTier

type RefundPlan = svc_payments.RefundPlan

type RefundResult = svc_payments.RefundResult

type ResumeTokenClaims = svc_payments.ResumeTokenClaims

type TopUserStat = svc_payments.TopUserStat

type TopUsersByCurrency = svc_payments.TopUsersByCurrency

type UpdatePaymentConfigRequest = svc_payments.UpdatePaymentConfigRequest

type UpdatePlanRequest = svc_payments.UpdatePlanRequest

type UpdateProviderInstanceRequest = svc_payments.UpdateProviderInstanceRequest

type WeChatPaymentResumeClaims = svc_payments.WeChatPaymentResumeClaims

var ErrOrderNotFound = svc_payments.ErrOrderNotFound
