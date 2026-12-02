//go:build unit

package gateway_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestOpenAISelectAccountForModelWithExclusions_ChannelMappedRestrictionRejectsEarly(t *testing.T) {
	t.Parallel()

	channelSvc := newTestChannelService(makeStandardRepo(svc_gateway.Channel{
		ID:                 1,
		Status:             svc_contracts.StatusActive,
		GroupIDs:           []int64{10},
		RestrictModels:     true,
		BillingModelSource: svc_gateway.BillingModelSourceChannelMapped,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: svc_contracts.PlatformOpenAI, Models: []string{"gpt-4o"}},
		},
		ModelMapping: map[string]map[string]string{
			svc_contracts.PlatformOpenAI: {"gpt-4.1": "o3-mini"},
		},
	}, map[int64]string{10: svc_contracts.PlatformOpenAI}))

	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo: stubOpenAIAccountRepo{accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive, Schedulable: true},
		}},
		InternalChannelService: channelSvc,
	}

	groupID := int64(10)
	_, err := svc.SelectAccountForModelWithExclusions(context.Background(), &groupID, "", "gpt-4.1", nil)
	require.ErrorIs(t, err, svc_gateway.ErrNoAvailableAccounts)
	require.Contains(t, err.Error(), "channel pricing restriction")
}

func TestOpenAISelectAccountForModelWithExclusions_UpstreamRestrictionSkipsDisallowedAccount(t *testing.T) {
	t.Parallel()

	channelSvc := newTestChannelService(makeStandardRepo(svc_gateway.Channel{
		ID:                 1,
		Status:             svc_contracts.StatusActive,
		GroupIDs:           []int64{10},
		RestrictModels:     true,
		BillingModelSource: svc_gateway.BillingModelSourceUpstream,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: svc_contracts.PlatformOpenAI, Models: []string{"o3-mini"}},
		},
	}, map[int64]string{10: svc_contracts.PlatformOpenAI}))

	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo: stubOpenAIAccountRepo{accounts: []svc_contracts.Account{
			{
				ID:          1,
				Platform:    svc_contracts.PlatformOpenAI,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Priority:    10,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"gpt-4.1": "gpt-4o"},
				},
			},
			{
				ID:          2,
				Platform:    svc_contracts.PlatformOpenAI,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Priority:    20,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"gpt-4.1": "o3-mini"},
				},
			},
		}},
		InternalChannelService: channelSvc,
	}

	groupID := int64(10)
	account, err := svc.SelectAccountForModelWithExclusions(context.Background(), &groupID, "", "gpt-4.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(2), account.ID)
}

func TestIsUpstreamModelRestrictedByChannel_CompactMappingMatchesForwardPath(t *testing.T) {
	t.Parallel()

	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenAI,
		Credentials: map[string]any{
			"model_mapping":         map[string]any{"gpt-5.4-channel": "gpt-5.4-account"},
			"compact_model_mapping": map[string]any{"gpt-5.4-account": "gpt-5.4-compact"},
		},
	}
	tests := []struct {
		name                   string
		allowedUpstreamModel   string
		useCompactModelMapping bool
	}{
		{
			name:                   "legacy compact applies compact mapping after channel and account mapping",
			allowedUpstreamModel:   "gpt-5.4-compact",
			useCompactModelMapping: true,
		},
		{
			name:                   "native v2 stops after channel and account mapping",
			allowedUpstreamModel:   "gpt-5.4-account",
			useCompactModelMapping: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			channelSvc := newTestChannelService(makeStandardRepo(svc_gateway.Channel{
				ID:                 1,
				Status:             svc_contracts.StatusActive,
				GroupIDs:           []int64{10},
				RestrictModels:     true,
				BillingModelSource: svc_gateway.BillingModelSourceUpstream,
				ModelPricing: []svc_contracts.ChannelModelPricing{
					{Platform: svc_contracts.PlatformOpenAI, Models: []string{tt.allowedUpstreamModel}},
				},
				ModelMapping: map[string]map[string]string{
					svc_contracts.PlatformOpenAI: {"gpt-5.4": "gpt-5.4-channel"},
				},
			}, map[int64]string{10: svc_contracts.PlatformOpenAI}))
			svc := &svc_gateway.OpenAIGatewayService{InternalChannelService: channelSvc}
			mapping := channelSvc.ResolveChannelMapping(context.Background(), 10, "gpt-5.4")
			require.True(t, mapping.Mapped)
			require.Equal(t, "gpt-5.4-channel", mapping.MappedModel)

			ctx := svc_gateway.WithOpenAIForwardModel(
				context.Background(),
				mapping.MappedModel,
				tt.useCompactModelMapping,
			)
			require.False(t, svc.IsUpstreamModelRestrictedByChannel(
				ctx, 10, account, "gpt-5.4", true,
			))
			require.True(t, svc.IsUpstreamModelRestrictedByChannel(
				context.Background(), 10, account, "gpt-5.4", true,
			), "without the forward-model context the restriction check follows a different chain")
		})
	}
}

func TestIsUpstreamModelRestrictedByChannel_PassthroughMatchesForwardPath(t *testing.T) {
	t.Parallel()

	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			"model_mapping": map[string]any{"gpt-5.4-channel": "gpt-5.4-account"},
			"compact_model_mapping": map[string]any{
				"gpt-5.4-channel": "gpt-5.4-compact",
			},
		},
		Extra: map[string]any{"openai_passthrough": true},
	}
	tests := []struct {
		name                   string
		allowedUpstreamModel   string
		useCompactModelMapping bool
	}{
		{
			name:                   "native v2 keeps channel-mapped model and ignores normal account mapping",
			allowedUpstreamModel:   "gpt-5.4-channel",
			useCompactModelMapping: false,
		},
		{
			name:                   "legacy compact applies compact mapping to channel-mapped model",
			allowedUpstreamModel:   "gpt-5.4-compact",
			useCompactModelMapping: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			channelSvc := newTestChannelService(makeStandardRepo(svc_gateway.Channel{
				ID:                 1,
				Status:             svc_contracts.StatusActive,
				GroupIDs:           []int64{10},
				RestrictModels:     true,
				BillingModelSource: svc_gateway.BillingModelSourceUpstream,
				ModelPricing: []svc_contracts.ChannelModelPricing{
					{Platform: svc_contracts.PlatformOpenAI, Models: []string{tt.allowedUpstreamModel}},
				},
				ModelMapping: map[string]map[string]string{
					svc_contracts.PlatformOpenAI: {"gpt-5.4": "gpt-5.4-channel"},
				},
			}, map[int64]string{10: svc_contracts.PlatformOpenAI}))
			svc := &svc_gateway.OpenAIGatewayService{InternalChannelService: channelSvc}
			mapping := channelSvc.ResolveChannelMapping(context.Background(), 10, "gpt-5.4")
			require.True(t, mapping.Mapped)
			require.Equal(t, "gpt-5.4-channel", mapping.MappedModel)

			ctx := svc_gateway.WithOpenAIForwardModel(
				context.Background(),
				mapping.MappedModel,
				tt.useCompactModelMapping,
			)
			require.False(t, svc.IsUpstreamModelRestrictedByChannel(
				ctx, 10, account, "gpt-5.4", true,
			))
		})
	}
}

func TestIsUpstreamModelRestrictedByChannel_PassthroughFlagWithRawChatFallbackMatchesForwardPath(t *testing.T) {
	t.Parallel()

	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			"model_mapping": map[string]any{"gpt-5.4-channel": "gpt-5.4-account"},
			"compact_model_mapping": map[string]any{
				"gpt-5.4-account": "gpt-5.4-compact",
			},
		},
		Extra: map[string]any{
			"openai_passthrough":         true,
			"openai_responses_supported": false,
		},
	}

	for _, useCompactModelMapping := range []bool{false, true} {
		useCompactModelMapping := useCompactModelMapping
		name := "native v2"
		if useCompactModelMapping {
			name = "legacy compact"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			channelSvc := newTestChannelService(makeStandardRepo(svc_gateway.Channel{
				ID:                 1,
				Status:             svc_contracts.StatusActive,
				GroupIDs:           []int64{10},
				RestrictModels:     true,
				BillingModelSource: svc_gateway.BillingModelSourceUpstream,
				ModelPricing: []svc_contracts.ChannelModelPricing{
					{Platform: svc_contracts.PlatformOpenAI, Models: []string{"gpt-5.4-account"}},
				},
				ModelMapping: map[string]map[string]string{
					svc_contracts.PlatformOpenAI: {"gpt-5.4": "gpt-5.4-channel"},
				},
			}, map[int64]string{10: svc_contracts.PlatformOpenAI}))
			svc := &svc_gateway.OpenAIGatewayService{InternalChannelService: channelSvc}
			ctx := svc_gateway.WithOpenAIForwardModel(
				context.Background(),
				"gpt-5.4-channel",
				useCompactModelMapping,
			)

			require.False(t, svc.IsUpstreamModelRestrictedByChannel(
				ctx, 10, account, "gpt-5.4", true,
			))
		})
	}
}

func TestIsUpstreamModelRestrictedByChannel_ForwardModelContextMatchesNormalForwardPath(t *testing.T) {
	t.Parallel()

	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			"model_mapping": map[string]any{"gpt-5.4-channel": "gpt-5.4-account"},
		},
		Extra: map[string]any{
			"openai_passthrough":         true,
			"openai_responses_supported": false,
		},
	}
	channelSvc := newTestChannelService(makeStandardRepo(svc_gateway.Channel{
		ID:                 1,
		Status:             svc_contracts.StatusActive,
		GroupIDs:           []int64{10},
		RestrictModels:     true,
		BillingModelSource: svc_gateway.BillingModelSourceUpstream,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: svc_contracts.PlatformOpenAI, Models: []string{"gpt-5.4-account"}},
		},
		ModelMapping: map[string]map[string]string{
			svc_contracts.PlatformOpenAI: {"gpt-5.4": "gpt-5.4-channel"},
		},
	}, map[int64]string{10: svc_contracts.PlatformOpenAI}))
	svc := &svc_gateway.OpenAIGatewayService{InternalChannelService: channelSvc}
	ctx := svc_gateway.WithOpenAIForwardModel(context.Background(), "gpt-5.4-channel", false)

	require.False(t, svc.IsUpstreamModelRestrictedByChannel(
		ctx, 10, account, "gpt-5.4", false,
	))
}

func TestOpenAISelectAccountForModelWithExclusions_StickyRestrictedUpstreamFallsBack(t *testing.T) {
	t.Parallel()

	channelSvc := newTestChannelService(makeStandardRepo(svc_gateway.Channel{
		ID:                 1,
		Status:             svc_contracts.StatusActive,
		GroupIDs:           []int64{10},
		RestrictModels:     true,
		BillingModelSource: svc_gateway.BillingModelSourceUpstream,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: svc_contracts.PlatformOpenAI, Models: []string{"o3-mini"}},
		},
	}, map[int64]string{10: svc_contracts.PlatformOpenAI}))

	cache := &stubGatewayCache{
		sessionBindings: map[string]int64{"openai:sticky-session": 1},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo: stubOpenAIAccountRepo{accounts: []svc_contracts.Account{
			{
				ID:          1,
				Platform:    svc_contracts.PlatformOpenAI,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Priority:    10,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"gpt-4.1": "gpt-4o"},
				},
			},
			{
				ID:          2,
				Platform:    svc_contracts.PlatformOpenAI,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Priority:    20,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"gpt-4.1": "o3-mini"},
				},
			},
		}},
		InternalChannelService: channelSvc,
		Cache:                  cache,
	}

	groupID := int64(10)
	account, err := svc.SelectAccountForModelWithExclusions(context.Background(), &groupID, "sticky-session", "gpt-4.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(2), account.ID)
	require.Equal(t, 1, cache.deletedSessions["openai:sticky-session"])
	require.Equal(t, int64(2), cache.sessionBindings["openai:sticky-session"])
}
