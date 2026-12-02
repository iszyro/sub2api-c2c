package account

import (
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service/concurrency"
	"github.com/Wei-Shaw/sub2api/internal/service/pricing"
)

type ConcurrencyCache = concurrency.ConcurrencyCache

func NewConcurrencyService(cache ConcurrencyCache) *ConcurrencyService {
	return concurrency.NewConcurrencyService(cache)
}

func testPtrFloat64(v float64) *float64 { return &v }
func newStubPricingServiceFromMap(data map[string]*LiteLLMModelPricing) *PricingService {
	return pricing.NewStatic(data)
}

const StatusDisabled = domain.StatusDisabled

func testPtrInt(v int) *int          { return &v }
func testPtrString(v string) *string { return &v }
