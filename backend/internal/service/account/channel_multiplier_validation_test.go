package account

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func pricingMultiplier(v float64) *float64 { return &v }
func TestMultiplierOnlyIntervalIsValid(t *testing.T) {
	require.NoError(t, ValidateIntervals([]PricingInterval{{
		MinTokens:       199999,
		InputMultiplier: pricingMultiplier(2),
	}}, BillingModeToken))
	require.NoError(t, checkIntervalsHavePrices(ChannelModelPricing{
		Models: []string{"grok-4.6"},
		Intervals: []PricingInterval{{
			MinTokens:       199999,
			InputMultiplier: pricingMultiplier(2),
		}},
	}))
}

func TestChannelMultipliersMustBePositive(t *testing.T) {
	zero := 0.0
	require.Error(t, checkPricesNotNegative(ChannelModelPricing{FastMultiplier: &zero}))
	require.Error(t, checkPricesNotNegative(ChannelModelPricing{FlexMultiplier: &zero}))
	require.Error(t, ValidateIntervals([]PricingInterval{{
		MinTokens:       100,
		InputMultiplier: &zero,
	}}, BillingModeToken))
}
