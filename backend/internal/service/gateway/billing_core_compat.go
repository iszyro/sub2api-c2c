package gateway

import (
	billing "github.com/Wei-Shaw/sub2api/internal/service/billing"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func normalizeBillingServiceTier(serviceTier string) string {
	return billing.NormalizeBillingServiceTier(serviceTier)
}

type UsageTokens = billing.UsageTokens

func ReasoningEffortBillingMultiplier(effort string, multipliers map[string]float64) float64 {
	return billing.ReasoningEffortBillingMultiplier(effort, multipliers)
}

var ErrModelPricingUnavailable = billing.ErrModelPricingUnavailable

func isDeepSeekModel(model string) bool { return billing.IsDeepSeekModel(model) }

type CostInput = billing.CostInput

func normalizeCacheCreationBreakdown(tokens UsageTokens) (int, int) {
	return billing.NormalizeCacheCreationBreakdown(tokens)
}

type ImagePriceConfig = billing.ImagePriceConfig

type AudioPriceConfig = billing.AudioPriceConfig

type TokenCostRequest = billing.TokenCostRequest

const PricingSourceGroup = billing.PricingSourceGroup

const PricingSourceChannel = billing.PricingSourceChannel

type ResolvedPricing = billing.ResolvedPricing

func NewModelPricingResolver(channelService *svc_contracts.ChannelService, billingService *svc_contracts.BillingService) *svc_contracts.ModelPricingResolver {
	return billing.NewModelPricingResolver(channelService, billingService)
}

func NormalizeVideoBillingDurationSecondsOrDefault(durationSeconds int) int {
	return billing.NormalizeVideoBillingDurationSecondsOrDefault(durationSeconds)
}
