package reporting

import (
	billing "github.com/Wei-Shaw/sub2api/internal/service/billing"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

type ContextPricingBasis = billing.ContextPricingBasis

type ContextPricingTier = billing.ContextPricingTier

type TimePricingSchedule = billing.TimePricingSchedule

type ContextPricingSchedule = billing.ContextPricingSchedule

type ContextPricingScheduleInput = billing.ContextPricingScheduleInput

func matchGroupModelPricing(group *svc_contracts.Group, model string) *svc_contracts.ChannelModelPricing {
	return billing.MatchGroupModelPricing(group, model)
}
