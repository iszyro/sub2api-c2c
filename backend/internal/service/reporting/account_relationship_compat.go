package reporting

import (
	account "github.com/Wei-Shaw/sub2api/internal/service/account"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func fillGlobalPricingFallback(pricingService *svc_contracts.PricingService, models []SupportedModel) {
	account.FillGlobalPricingFallback(pricingService, models)
}

func nonZeroPtr(v float64) *float64 { return account.NonZeroPtr(v) }
