package account

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service/concurrency"
	"github.com/Wei-Shaw/sub2api/internal/service/pricing"
)

type APIKeyAuthCacheInvalidator interface {
	InvalidateAuthCacheByKey(context.Context, string)
	InvalidateAuthCacheByUserID(context.Context, int64)
	InvalidateAuthCacheByGroupID(context.Context, int64)
}
type ConcurrencyService = concurrency.ConcurrencyService
type PricingService = pricing.PricingService
type LiteLLMModelPricing = pricing.LiteLLMModelPricing

const SubscriptionTypeStandard = domain.SubscriptionTypeStandard
