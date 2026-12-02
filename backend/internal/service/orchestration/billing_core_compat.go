package orchestration

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	billing "github.com/Wei-Shaw/sub2api/internal/service/billing"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func configuredServiceTierMultiplier(serviceTier string, pricing *svc_contracts.ModelPricing) float64 {
	return billing.ConfiguredServiceTierMultiplier(serviceTier, pricing)
}

func NewBillingService(cfg *config.Config, pricingService *svc_contracts.PricingService) *svc_contracts.BillingService {
	return billing.NewBillingService(cfg, pricingService)
}

func applyChannelTokenPriceOverrides(pricing *svc_contracts.ModelPricing, channelPricing *svc_contracts.ChannelModelPricing) {
	billing.ApplyChannelTokenPriceOverrides(pricing, channelPricing)
}

const ContextPricingBasisWholeRequest = billing.ContextPricingBasisWholeRequest

type TimePricingPeriod = billing.TimePricingPeriod

const PricingSourceLiteLLM = billing.PricingSourceLiteLLM

const PricingSourceFallback = billing.PricingSourceFallback

func intervalToModelPricing(iv *svc_contracts.PricingInterval, base *svc_contracts.ModelPricing, chPricing *svc_contracts.ChannelModelPricing) *svc_contracts.ModelPricing {
	return billing.IntervalToModelPricing(iv, base, chPricing)
}

const VideoBillingMinDurationSeconds = billing.VideoBillingMinDurationSeconds

const VideoBillingMaxDurationSeconds = billing.VideoBillingMaxDurationSeconds

const VideoBillingDefaultDurationSeconds = billing.VideoBillingDefaultDurationSeconds
