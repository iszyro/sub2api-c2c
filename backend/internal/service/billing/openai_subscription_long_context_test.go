//go:build unit

package billing

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCalculateCostUnified_ModelLongContextExemptionPreservesCustomIntervals(t *testing.T) {
	service := NewBillingService(nil, nil)
	for _, withResolver := range []bool{false, true} {
		input := CostInput{Model: "gpt-6.1-sol", Tokens: UsageTokens{InputTokens: 300000}, RateMultiplier: 1,
			LongContextBillingEnabled: boolPtr(true), DisableModelLongContextPricing: true}
		if withResolver {
			input.Ctx = context.Background()
			input.Resolver = NewModelPricingResolver(nil, service)
		}
		cost, err := service.CalculateCostUnified(input)
		require.NoError(t, err)
		require.InDelta(t, 0.6, cost.TotalCost, 1e-12)
		require.False(t, cost.LongContextBillingApplied)
		if withResolver {
			input.Resolved = &ResolvedPricing{
				BasePricing:               &ModelPricing{InputPricePerToken: 2e-6},
				Intervals:                 []PricingInterval{{MinTokens: 272000, InputMultiplier: pricingMultiplier(3)}},
				longContextPricingEnabled: true,
			}
			cost, err = service.CalculateCostUnified(input)
			require.NoError(t, err)
			require.InDelta(t, 1.8, cost.TotalCost, 1e-12, "管理员显式区间价格应保留")
		}
	}
}
