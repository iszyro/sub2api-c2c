//go:build unit

package gateway_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	testing "testing"
)

func newTestBillingService() *svc_contracts.BillingService {
	return svc_orchestration.NewBillingService(&config.Config{}, nil)
}

func newTokenCostTestEnv(t *testing.T, groupPlatform string, pricing []svc_contracts.ChannelModelPricing, catalog *svc_contracts.PricingService) (*svc_contracts.BillingService, *svc_contracts.ModelPricingResolver) {
	t.Helper()
	repo := &mockChannelRepository{
		listAllFn: func(_ context.Context) ([]svc_gateway.Channel, error) {
			return []svc_gateway.Channel{{
				ID: 1, Name: "ch", Status: svc_contracts.StatusActive, GroupIDs: []int64{100}, ModelPricing: pricing,
			}}, nil
		},
		getGroupPlatformsFn: func(_ context.Context, _ []int64) (map[int64]string, error) {
			return map[int64]string{100: groupPlatform}, nil
		},
	}
	cs := svc_orchestration.NewChannelService(repo, nil, nil, nil, nil)
	bs := svc_orchestration.NewBillingService(&config.Config{}, catalog)
	return bs, svc_gateway.NewModelPricingResolver(cs, bs)
}

func floatPtr(v float64) *float64 { return &v }

const geminiLadderCatalogJSON = `{
	"gemini-2.5-pro": {"litellm_provider": "vertex_ai-language-models", "mode": "chat",
		"input_cost_per_token": 1.25e-06, "output_cost_per_token": 1e-05,
		"cache_read_input_token_cost": 1.25e-07,
		"cache_creation_input_token_cost": 1.25e-06,
		"input_cost_per_token_above_200k_tokens": 2.5e-06,
		"output_cost_per_token_above_200k_tokens": 1.5e-05,
		"cache_read_input_token_cost_above_200k_tokens": 2.5e-07,
		"cache_creation_input_token_cost_above_200k_tokens": 2.5e-06}
}`
