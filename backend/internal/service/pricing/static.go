package pricing

import (
	"github.com/Wei-Shaw/sub2api/internal/config"
	"maps"
)

// NewStatic creates an in-memory price catalog without disk, network, or background work.
// It copies the map; pricing entries are shared and must be treated as immutable.
func NewStatic(data map[string]*LiteLLMModelPricing) *PricingService {
	s := NewPricingService(&config.Config{}, nil)
	s.pricingData = maps.Clone(data)
	return s
}
