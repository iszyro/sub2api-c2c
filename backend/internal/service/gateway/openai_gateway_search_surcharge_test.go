//go:build unit

package gateway_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestCalculateOpenAIRecordUsageCost_SearchIsAdditiveToTokens(t *testing.T) {
	t.Parallel()

	price := 10.0 // $10 / 1k searches → 100 searches = $1.0
	svc := &svc_gateway.OpenAIGatewayService{
		InternalBillingService: newTestBillingService(),
	}
	apiKey := &svc_contracts.APIKey{
		Group: &svc_contracts.Group{
			SearchPricePer1k: &price,
		},
	}

	// claude-sonnet-4 fallback: Input $3/MTok, Output $15/MTok
	// 1000 in + 500 out → 0.003 + 0.0075 = 0.0105
	// + 100 searches → +1.0 → total 1.0105
	cost, err := svc.CalculateOpenAIRecordUsageCost(
		context.Background(),
		&svc_gateway.OpenAIForwardResult{SearchCount: 100},
		apiKey,
		[]string{"claude-sonnet-4"},
		1.0,
		1.0,
		1.0,
		1.0,
		svc_gateway.UsageTokens{InputTokens: 1000, OutputTokens: 500},
		"",
		svc_orchestration.BoolPtr(false),
		false,
		time.Time{},
	)
	require.NoError(t, err)
	require.NotNil(t, cost)
	require.InDelta(t, 1.0105, cost.ActualCost, 1e-9)
	require.InDelta(t, 1.0105, cost.TotalCost, 1e-9)
}

func TestCalculateOpenAIRecordUsageCost_SearchOnlyWhenNoTokenPricing(t *testing.T) {
	t.Parallel()

	price := 10.0
	svc := &svc_gateway.OpenAIGatewayService{
		InternalBillingService: newTestBillingService(),
	}
	apiKey := &svc_contracts.APIKey{
		Group: &svc_contracts.Group{SearchPricePer1k: &price},
	}
	// Empty model list: token path fails; search-only surcharge still bills.
	cost, err := svc.CalculateOpenAIRecordUsageCost(
		context.Background(),
		&svc_gateway.OpenAIForwardResult{SearchCount: 100},
		apiKey,
		nil,
		1.0,
		1.0,
		1.0,
		1.0,
		svc_gateway.UsageTokens{},
		"",
		svc_orchestration.BoolPtr(false),
		false,
		time.Time{},
	)
	require.NoError(t, err)
	require.NotNil(t, cost)
	require.InDelta(t, 1.0, cost.ActualCost, 1e-9)
}

func TestGroupMediaPricingLooksIncomplete_VideoModelPricesComplete(t *testing.T) {
	t.Parallel()
	require.True(t, svc_gateway.GroupMediaPricingLooksIncomplete(nil))
	require.True(t, svc_gateway.GroupMediaPricingLooksIncomplete(&svc_contracts.Group{}))
	require.False(t, svc_gateway.GroupMediaPricingLooksIncomplete(&svc_contracts.Group{
		VideoModelPrices: map[string]map[string]float64{
			"grok-imagine-video": {"720p": 0.1},
		},
	}))
	price := 10.0
	require.False(t, svc_gateway.GroupMediaPricingLooksIncomplete(&svc_contracts.Group{SearchPricePer1k: &price}))
	require.False(t, svc_gateway.GroupMediaPricingLooksIncomplete(&svc_contracts.Group{AudioRealtimePricePerMin: &price}))
	// Legacy video price alone still marks complete (existing path).
	require.False(t, svc_gateway.GroupMediaPricingLooksIncomplete(&svc_contracts.Group{VideoPrice720P: &price}))
}

func TestCalculateOpenAIRecordUsageCost_TokenPricingErrorNotSwallowedBySearch(t *testing.T) {
	t.Parallel()

	price := 10.0
	svc := &svc_gateway.OpenAIGatewayService{
		InternalBillingService: newTestBillingService(),
	}
	apiKey := &svc_contracts.APIKey{
		Group: &svc_contracts.Group{SearchPricePer1k: &price},
	}
	// Unknown model → token pricing fails; search must not replace that with $0/$search bill.
	cost, err := svc.CalculateOpenAIRecordUsageCost(
		context.Background(),
		&svc_gateway.OpenAIForwardResult{SearchCount: 100},
		apiKey,
		[]string{"totally-unknown-model-xyz-no-pricing"},
		1.0,
		1.0,
		1.0,
		1.0,
		svc_gateway.UsageTokens{InputTokens: 1000, OutputTokens: 500},
		"",
		svc_orchestration.BoolPtr(false),
		false,
		time.Time{},
	)
	require.Error(t, err)
	require.Nil(t, cost)
}
