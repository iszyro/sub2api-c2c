package identity_test

import (
	context "context"
	json "encoding/json"
	billingcore "github.com/Wei-Shaw/sub2api/internal/service/billing"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestAPIKeyAuthSnapshotGroupPricingRoundtrip(t *testing.T) {
	groupID := int64(50)
	inputPrice := 1e-6
	outputPrice := 2e-6
	apiKey := &svc_contracts.APIKey{
		ID: 82, UserID: 40, GroupID: &groupID, Key: "sk-pricing-roundtrip", Status: svc_contracts.StatusActive,
		User: &svc_contracts.User{ID: 40, Status: svc_contracts.StatusActive},
		Group: &svc_contracts.Group{
			ID: groupID, Name: "pricing-roundtrip", Platform: svc_contracts.PlatformAnthropic, Status: svc_contracts.StatusActive,
			LongContextPricingEnabled: true,
			ModelPricing: []svc_contracts.ChannelModelPricing{{
				Models: []string{"claude-sonnet-*"}, BillingMode: svc_contracts.BillingModeToken,
				InputPrice: &inputPrice, OutputPrice: &outputPrice,
			}},
		},
	}
	svc := &svc_identity.APIKeyService{}

	payload, err := json.Marshal(&svc_identity.APIKeyAuthCacheEntry{Snapshot: svc.SnapshotFromAPIKey(context.Background(), apiKey)})
	require.NoError(t, err)
	var cached svc_identity.APIKeyAuthCacheEntry
	require.NoError(t, json.Unmarshal(payload, &cached))

	materialized, used, err := svc.ApplyAuthCacheEntry(apiKey.Key, &cached)
	require.NoError(t, err)
	require.True(t, used)
	require.NotNil(t, materialized.Group)
	require.True(t, materialized.Group.LongContextPricingEnabled)
	require.Equal(t, apiKey.Group.ModelPricing, materialized.Group.ModelPricing)

	billing := billingcore.NewStatic(map[string]*svc_contracts.ModelPricing{
		"claude-sonnet-4": {InputPricePerToken: 3e-6, OutputPricePerToken: 15e-6},
	})
	resolver := svc_gateway.NewModelPricingResolver(nil, billing)
	resolved := resolver.Resolve(context.Background(), svc_contracts.PricingInput{Model: "claude-sonnet-4", Group: materialized.Group})
	require.Equal(t, svc_gateway.PricingSourceGroup, resolved.Source)
	require.True(t, resolved.LongContextPricingEnabled())
	require.InDelta(t, inputPrice, resolved.BasePricing.InputPricePerToken, 1e-12)
	require.InDelta(t, outputPrice, resolved.BasePricing.OutputPricePerToken, 1e-12)
}
