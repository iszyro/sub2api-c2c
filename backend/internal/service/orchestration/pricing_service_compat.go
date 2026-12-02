package orchestration

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	pricing "github.com/Wei-Shaw/sub2api/internal/service/pricing"
)

type LiteLLMModelPricing = pricing.LiteLLMModelPricing

type PricingRemoteClient = pricing.PricingRemoteClient

type LiteLLMRawEntry = pricing.LiteLLMRawEntry

func NewPricingService(cfg *config.Config, remoteClient PricingRemoteClient) *svc_contracts.PricingService {
	return pricing.NewPricingService(cfg, remoteClient)
}

func normalizeAntigravityClaudeTierAlias(model string) string {
	return pricing.NormalizeAntigravityClaudeTierAlias(model)
}
