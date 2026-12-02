package payments

import (
	dbent "github.com/Wei-Shaw/sub2api/ent"
	payment "github.com/Wei-Shaw/sub2api/internal/payment"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	paymentconfig "github.com/Wei-Shaw/sub2api/internal/service/paymentconfig"
)

const SettingMinRechargeAmount = paymentconfig.SettingMinRechargeAmount

const SettingMaxRechargeAmount = paymentconfig.SettingMaxRechargeAmount

const SettingDailyRechargeLimit = paymentconfig.SettingDailyRechargeLimit

const SettingOrderTimeoutMinutes = paymentconfig.SettingOrderTimeoutMinutes

const SettingMaxPendingOrders = paymentconfig.SettingMaxPendingOrders

const SettingEnabledPaymentTypes = paymentconfig.SettingEnabledPaymentTypes

const SettingLoadBalanceStrategy = paymentconfig.SettingLoadBalanceStrategy

const SettingBalanceRechargeMult = paymentconfig.SettingBalanceRechargeMult

const SettingSubscriptionUSDToCNYRate = paymentconfig.SettingSubscriptionUSDToCNYRate

const SettingRechargeFeeRate = paymentconfig.SettingRechargeFeeRate

const SettingProductNamePrefix = paymentconfig.SettingProductNamePrefix

const SettingProductNameSuffix = paymentconfig.SettingProductNameSuffix

const SettingHelpImageURL = paymentconfig.SettingHelpImageURL

const SettingHelpText = paymentconfig.SettingHelpText

const SettingCancelRateLimitOn = paymentconfig.SettingCancelRateLimitOn

const SettingCancelRateLimitMax = paymentconfig.SettingCancelRateLimitMax

const SettingCancelWindowSize = paymentconfig.SettingCancelWindowSize

const SettingCancelWindowUnit = paymentconfig.SettingCancelWindowUnit

const SettingCancelWindowMode = paymentconfig.SettingCancelWindowMode

const SettingAlipayForceQRCode = paymentconfig.SettingAlipayForceQRCode

const SettingAlipayMobilePrecreateDeepLink = paymentconfig.SettingAlipayMobilePrecreateDeepLink

const defaultOrderTimeoutMin = paymentconfig.DefaultOrderTimeoutMin

const defaultMaxPendingOrders = paymentconfig.DefaultMaxPendingOrders

type PaymentConfig = paymentconfig.PaymentConfig

type UpdatePaymentConfigRequest = paymentconfig.UpdatePaymentConfigRequest

type MethodLimits = paymentconfig.MethodLimits

type MethodLimitsResponse = paymentconfig.MethodLimitsResponse

type CreateProviderInstanceRequest = paymentconfig.CreateProviderInstanceRequest

type UpdateProviderInstanceRequest = paymentconfig.UpdateProviderInstanceRequest

type CreatePlanRequest = paymentconfig.CreatePlanRequest

type UpdatePlanRequest = paymentconfig.UpdatePlanRequest

type PaymentConfigService = paymentconfig.PaymentConfigService

func NewPaymentConfigService(entClient *dbent.Client, settingRepo svc_contracts.SettingRepository, encryptionKey []byte) *PaymentConfigService {
	return paymentconfig.NewPaymentConfigService(entClient, settingRepo, encryptionKey)
}

func splitTypes(s string) []string { return paymentconfig.SplitTypes(s) }

type ProviderInstanceResponse = paymentconfig.ProviderInstanceResponse

const PaymentSourceHostedRedirect = paymentconfig.PaymentSourceHostedRedirect

const PaymentSourceWechatInAppResume = paymentconfig.PaymentSourceWechatInAppResume

const VisibleMethodSourceOfficialAlipay = paymentconfig.VisibleMethodSourceOfficialAlipay

const VisibleMethodSourceEasyPayAlipay = paymentconfig.VisibleMethodSourceEasyPayAlipay

const VisibleMethodSourceOfficialWechat = paymentconfig.VisibleMethodSourceOfficialWechat

const VisibleMethodSourceEasyPayWechat = paymentconfig.VisibleMethodSourceEasyPayWechat

type ResumeTokenClaims = paymentconfig.ResumeTokenClaims

type WeChatPaymentResumeClaims = paymentconfig.WeChatPaymentResumeClaims

type PaymentResumeService = paymentconfig.PaymentResumeService

func NewPaymentResumeService(signingKey []byte, verifyFallbacks ...[]byte) *PaymentResumeService {
	return paymentconfig.NewPaymentResumeService(signingKey, verifyFallbacks...)
}

func NormalizeVisibleMethod(method string) string {
	return paymentconfig.NormalizeVisibleMethod(method)
}

func NormalizeVisibleMethods(methods []string) []string {
	return paymentconfig.NormalizeVisibleMethods(methods)
}

func NormalizePaymentSource(source string) string {
	return paymentconfig.NormalizePaymentSource(source)
}

func VisibleMethodProviderKeyForSource(method, source string) (string, bool) {
	return paymentconfig.VisibleMethodProviderKeyForSource(method, source)
}

func NewVisibleMethodLoadBalancer(inner payment.LoadBalancer, configService *PaymentConfigService) payment.LoadBalancer {
	return paymentconfig.NewVisibleMethodLoadBalancer(inner, configService)
}

func CanonicalizeReturnURL(raw string, srcHost string, srcURL string) (string, error) {
	return paymentconfig.CanonicalizeReturnURL(raw, srcHost, srcURL)
}

func buildPaymentReturnURL(base string, orderID int64, outTradeNo string, resumeToken string) (string, error) {
	return paymentconfig.BuildPaymentReturnURL(base, orderID, outTradeNo, resumeToken)
}

const SettingRechargeBonusTiers = paymentconfig.SettingRechargeBonusTiers

const SettingRechargeBonusNotice = paymentconfig.SettingRechargeBonusNotice

const SettingRechargeBonusMode = paymentconfig.SettingRechargeBonusMode

const RechargeBonusModeBonus = paymentconfig.RechargeBonusModeBonus

const RechargeBonusModeDiscount = paymentconfig.RechargeBonusModeDiscount

type RechargeBonusTier = paymentconfig.RechargeBonusTier

func NormalizeRechargeBonusMode(raw string) (string, bool) {
	return paymentconfig.NormalizeRechargeBonusMode(raw)
}

func ValidateRechargeBonusTiersForMode(mode string, tiers []RechargeBonusTier) error {
	return paymentconfig.ValidateRechargeBonusTiersForMode(mode, tiers)
}

func NormalizeRechargeBonusTiers(raw []RechargeBonusTier) ([]RechargeBonusTier, error) {
	return paymentconfig.NormalizeRechargeBonusTiers(raw)
}

type RechargeBonusQuote = paymentconfig.RechargeBonusQuote

func quoteRechargeBonus(cfg *PaymentConfig, paymentAmount float64, currency string) RechargeBonusQuote {
	return paymentconfig.QuoteRechargeBonus(cfg, paymentAmount, currency)
}

func paymentOrderAmountWithoutBonus(o *dbent.PaymentOrder) float64 {
	return paymentconfig.PaymentOrderAmountWithoutBonus(o)
}

func normalizeSubscriptionUSDToCNYRate(rate float64) float64 {
	return paymentconfig.NormalizeSubscriptionUSDToCNYRate(rate)
}

func CalculateCreditedBalance(paymentAmount, multiplier float64) float64 {
	return paymentconfig.CalculateCreditedBalance(paymentAmount, multiplier)
}

func CalculateGatewayRefundAmount(orderAmount, payAmount, refundAmount float64, currency string) float64 {
	return paymentconfig.CalculateGatewayRefundAmount(orderAmount, payAmount, refundAmount, currency)
}

func filterEnabledVisibleMethodInstances(instances []*dbent.PaymentProviderInstance, method string) []*dbent.PaymentProviderInstance {
	return paymentconfig.FilterEnabledVisibleMethodInstances(instances, method)
}

func filterVisibleMethodInstancesByProviderKey(instances []*dbent.PaymentProviderInstance, method string, providerKey string) []*dbent.PaymentProviderInstance {
	return paymentconfig.FilterVisibleMethodInstancesByProviderKey(instances, method, providerKey)
}

func IsOfficialAlipayProviderInstance(instance *dbent.PaymentProviderInstance) bool {
	return paymentconfig.IsOfficialAlipayProviderInstance(instance)
}

func PaymentAmountToleranceForCurrency(currency string) float64 {
	return paymentconfig.PaymentAmountToleranceForCurrency(currency)
}

const AmountToleranceCNY = paymentconfig.AmountToleranceCNY

const WechatPaymentResumeTokenType = paymentconfig.WechatPaymentResumeTokenType

func VisibleMethodSourceSettingKey(method string) string {
	return paymentconfig.VisibleMethodSourceSettingKey(method)
}

func visibleMethodEnabledSettingKey(method string) string {
	return paymentconfig.VisibleMethodEnabledSettingKey(method)
}
