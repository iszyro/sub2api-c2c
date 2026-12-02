//go:build unit

package billing

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestReasoningEffortBillingStacksWithContextTierServiceTierAndTimePricing(t *testing.T) {
	for _, interval := range []bool{false, true} {
		name := "catalog long context"
		if interval {
			name = "channel interval"
		}
		t.Run(name, func(t *testing.T) {
			resolved := &ResolvedPricing{
				Mode: BillingModeToken, Source: PricingSourceChannel,
				BasePricing: &ModelPricing{
					InputPricePerToken: 1e-6, ImageInputPricePerToken: 2e-6,
					OutputPricePerToken: 3e-6, ImageOutputPricePerToken: 4e-6,
					CacheCreationPricePerToken: 5e-6, CacheReadPricePerToken: 6e-6,
					FastMultiplier:             testPtrFloat64(2.5),
					ReasoningEffortMultipliers: map[string]float64{"high": 1.7},
					LongContextInputThreshold:  100, LongContextInputMultiplier: 2, LongContextOutputMultiplier: 3,
				},
				longContextPricingEnabled: true,
				channelPricing: &ChannelModelPricing{TimePricing: &ChannelTimePricing{
					Timezone: "UTC", Periods: []ChannelTimePricingPeriod{{StartTime: "08:00", EndTime: "16:00", Multiplier: 1.2}},
				}},
			}
			if interval {
				resolved.Intervals = []PricingInterval{{MinTokens: 100, InputMultiplier: testPtrFloat64(2), OutputMultiplier: testPtrFloat64(3)}}
			}
			input := CostInput{
				Model: "custom-model", RateMultiplier: 0.8, ServiceTier: "fast",
				Tokens:   UsageTokens{InputTokens: 200, ImageInputTokens: 20, OutputTokens: 10, ImageOutputTokens: 2, CacheCreationTokens: 5, CacheReadTokens: 3},
				Resolver: &ModelPricingResolver{}, Resolved: resolved,
				PricingAt: time.Date(2026, 9, 18, 12, 0, 0, 0, time.UTC),
			}
			bs := &BillingService{}
			standard, err := bs.CalculateCostUnified(input)
			require.NoError(t, err)
			input.ReasoningEffort = "high"
			adjusted, err := bs.CalculateCostUnified(input)
			require.NoError(t, err)
			for _, costs := range [][2]float64{
				{standard.InputCost, adjusted.InputCost}, {standard.ImageInputCost, adjusted.ImageInputCost},
				{standard.OutputCost, adjusted.OutputCost}, {standard.ImageOutputCost, adjusted.ImageOutputCost},
				{standard.CacheCreationCost, adjusted.CacheCreationCost}, {standard.CacheReadCost, adjusted.CacheReadCost},
				{standard.TotalCost, adjusted.TotalCost}, {standard.ActualCost, adjusted.ActualCost},
			} {
				require.Positive(t, costs[0])
				require.InDelta(t, costs[0]*1.7, costs[1], 1e-12)
			}
			require.Equal(t, standard.LongContextBillingApplied, adjusted.LongContextBillingApplied)
		})
	}
}

func TestReasoningEffortBillingNoResolverPreservesCatalogPolicies(t *testing.T) {
	bs := NewBillingService(&config.Config{}, nil)
	tokens := UsageTokens{InputTokens: 300000, OutputTokens: 100, CacheCreationTokens: 20, CacheReadTokens: 10}
	for _, applyLongContext := range []bool{false, true} {
		for _, serviceTier := range []string{"", "priority", "flex"} {
			for _, rateMultiplier := range []float64{-1, 0, 0.8} {
				want, err := bs.calculateCostInternalWithPolicy("gpt-5.4", tokens, rateMultiplier, serviceTier, nil, applyLongContext)
				require.NoError(t, err)
				got, err := bs.CalculateCostUnified(CostInput{
					Model: "gpt-5.4", Tokens: tokens, RateMultiplier: rateMultiplier,
					ServiceTier: serviceTier, LongContextBillingEnabled: &applyLongContext, ReasoningEffort: "max",
				})
				require.NoError(t, err)
				require.Equal(t, want, got)
			}
		}
	}
}
