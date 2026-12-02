package payments

import (
	dbent "github.com/Wei-Shaw/sub2api/ent"
	payment "github.com/Wei-Shaw/sub2api/internal/payment"
	paymentconfig "github.com/Wei-Shaw/sub2api/internal/service/paymentconfig"
)

type EasyPayCustomMethodDisplayConfig = paymentconfig.EasyPayCustomMethodDisplayConfig

func pcGroupByPaymentType(instances []*dbent.PaymentProviderInstance) map[string][]*dbent.PaymentProviderInstance {
	return paymentconfig.PcGroupByPaymentType(instances)
}

func pcInstanceTypeLimits(inst *dbent.PaymentProviderInstance, pt string) (payment.ChannelLimits, bool) {
	return paymentconfig.PcInstanceTypeLimits(inst, pt)
}

func unionFloat(agg float64, limited bool, val float64, wantMin bool) (float64, bool) {
	return paymentconfig.UnionFloat(agg, limited, val, wantMin)
}

func pcAggregateMethodLimits(pt string, instances []*dbent.PaymentProviderInstance) MethodLimits {
	return paymentconfig.PcAggregateMethodLimits(pt, instances)
}

func pcComputeGlobalRange(methods map[string]MethodLimits) (globalMin, globalMax float64) {
	return paymentconfig.PcComputeGlobalRange(methods)
}

func normalizePlanCurrency(raw string) (string, error) {
	return paymentconfig.NormalizePlanCurrency(raw)
}

func validatePlanRequired(name string, groupID int64, price float64, validityDays int, validityUnit string, originalPrice *float64) error {
	return paymentconfig.ValidatePlanRequired(name, groupID, price, validityDays, validityUnit, originalPrice)
}

func validatePlanPatch(req UpdatePlanRequest) error { return paymentconfig.ValidatePlanPatch(req) }

type PlanGroupInfo = paymentconfig.PlanGroupInfo

func paymentProviderConfigCurrency(providerKey string, cfg map[string]string) string {
	return paymentconfig.PaymentProviderConfigCurrency(providerKey, cfg)
}
