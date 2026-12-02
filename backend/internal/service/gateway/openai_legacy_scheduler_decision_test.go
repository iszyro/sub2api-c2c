//go:build unit

package gateway_test

import (
	context "context"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func newLegacySchedulerDecisionTestAccounts(groupID int64, secondWSEnabled bool) []svc_contracts.Account {
	return []svc_contracts.Account{
		{
			ID: 38101, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
			Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0,
			GroupIDs: []int64{groupID},
			Extra:    map[string]any{"openai_apikey_responses_websockets_v2_enabled": true},
		},
		{
			ID: 38102, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
			Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5,
			GroupIDs: []int64{groupID},
			Extra:    map[string]any{"openai_apikey_responses_websockets_v2_enabled": secondWSEnabled},
		},
	}
}

func newLegacySchedulerDecisionTestService(accounts []svc_contracts.Account, loadBatch bool, concurrency schedulerTestConcurrencyCache) *svc_gateway.OpenAIGatewayService {
	cfg := newSchedulerTestOpenAIWSV2Config()
	cfg.Gateway.Scheduling.LoadBatchEnabled = loadBatch
	return &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrency),
	}
}

func releaseLegacySchedulerDecisionSelection(selection *svc_gateway.AccountSelectionResult) {
	if selection != nil && selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestLegacySchedulerDecision_StickySessionLayer(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	ctx := context.Background()
	groupID := int64(38100)
	for _, loadBatch := range []bool{true, false} {
		name := "load_batch"
		if !loadBatch {
			name = "priority_lru"
		}
		t.Run(name, func(t *testing.T) {
			svc := newLegacySchedulerDecisionTestService(newLegacySchedulerDecisionTestAccounts(groupID, true), loadBatch, schedulerTestConcurrencyCache{})
			sessionHash := "legacy-sticky-session"
			require.NoError(t, svc.SetStickySessionAccountID(ctx, &groupID, sessionHash, 38102, time.Hour))

			selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
				ctx, &groupID, "", sessionHash, "gpt-5.1", nil,
				svc_gateway.OpenAIUpstreamTransportAny, svc_administration.OpenAIEndpointCapabilityChatCompletions, false, false, true,
			)
			require.NoError(t, err)
			require.NotNil(t, selection)
			require.NotNil(t, selection.Account)
			releaseLegacySchedulerDecisionSelection(selection)
			require.Equal(t, int64(38102), selection.Account.ID, "sticky binding must win over priority order")
			require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerSessionSticky, decision.Layer)
			require.True(t, decision.StickySessionHit)
			require.False(t, decision.StickyPreviousHit)
			require.Equal(t, int64(38102), decision.SelectedAccountID)
			require.Equal(t, svc_contracts.AccountTypeAPIKey, decision.SelectedAccountType)

			selection, decision, err = svc.SelectAccountWithSchedulerForCapability(
				ctx, &groupID, "", "", "gpt-5.1", nil,
				svc_gateway.OpenAIUpstreamTransportAny, svc_administration.OpenAIEndpointCapabilityChatCompletions, false, false, true,
			)
			require.NoError(t, err)
			require.NotNil(t, selection)
			require.NotNil(t, selection.Account)
			releaseLegacySchedulerDecisionSelection(selection)
			require.Equal(t, int64(38101), selection.Account.ID)
			require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
			require.False(t, decision.StickySessionHit)
			require.Equal(t, int64(38101), decision.SelectedAccountID)
		})
	}
}

func TestLegacySchedulerDecision_PreviousResponseRouting(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	ctx := context.Background()
	groupID := int64(38110)
	responseID := "resp_legacy_route"

	t.Run("routes to the account owning the response", func(t *testing.T) {
		svc := newLegacySchedulerDecisionTestService(newLegacySchedulerDecisionTestAccounts(groupID, true), true, schedulerTestConcurrencyCache{})
		require.NoError(t, svc.GetOpenAIWSStateStore().BindResponseAccount(ctx, groupID, responseID, 38102, time.Hour))

		selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
			ctx, &groupID, responseID, "legacy-prev-session", "gpt-5.1", nil,
			svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2Ingress, svc_administration.OpenAIEndpointCapabilityChatCompletions, false, true, true,
		)
		require.NoError(t, err)
		require.NotNil(t, selection)
		require.NotNil(t, selection.Account)
		releaseLegacySchedulerDecisionSelection(selection)
		require.Equal(t, int64(38102), selection.Account.ID, "previous_response_id must route to the owning account")
		require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerPreviousResponse, decision.Layer)
		require.True(t, decision.StickyPreviousHit)
		require.False(t, decision.StickySessionHit)
		require.Equal(t, int64(38102), decision.SelectedAccountID)
	})

	t.Run("excluded owner falls back to load balance", func(t *testing.T) {
		svc := newLegacySchedulerDecisionTestService(newLegacySchedulerDecisionTestAccounts(groupID, true), true, schedulerTestConcurrencyCache{})
		require.NoError(t, svc.GetOpenAIWSStateStore().BindResponseAccount(ctx, groupID, responseID, 38102, time.Hour))

		selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
			ctx, &groupID, responseID, "", "gpt-5.1", map[int64]struct{}{38102: {}},
			svc_gateway.OpenAIUpstreamTransportAny, svc_administration.OpenAIEndpointCapabilityChatCompletions, false, true, true,
		)
		require.NoError(t, err)
		require.NotNil(t, selection)
		require.NotNil(t, selection.Account)
		releaseLegacySchedulerDecisionSelection(selection)
		require.Equal(t, int64(38101), selection.Account.ID)
		require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
		require.False(t, decision.StickyPreviousHit)
	})

	t.Run("transport-incompatible owner releases its slot and falls back", func(t *testing.T) {
		released := make([]int64, 0)
		svc := newLegacySchedulerDecisionTestService(newLegacySchedulerDecisionTestAccounts(groupID, false), true, schedulerTestConcurrencyCache{releasedIDs: &released})
		require.NoError(t, svc.GetOpenAIWSStateStore().BindResponseAccount(ctx, groupID, responseID, 38102, time.Hour))

		selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
			ctx, &groupID, responseID, "", "gpt-5.1", nil,
			svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2Ingress, svc_administration.OpenAIEndpointCapabilityChatCompletions, false, true, true,
		)
		require.NoError(t, err)
		require.NotNil(t, selection)
		require.NotNil(t, selection.Account)
		releaseLegacySchedulerDecisionSelection(selection)
		require.Equal(t, int64(38101), selection.Account.ID)
		require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
		require.False(t, decision.StickyPreviousHit)
		require.Contains(t, released, int64(38102), "the owning account's slot must be released after the transport check fails")
	})

	t.Run("channel-restricted request model fails before routing", func(t *testing.T) {
		released := make([]int64, 0)
		svc := newLegacySchedulerDecisionTestService(newLegacySchedulerDecisionTestAccounts(groupID, true), true, schedulerTestConcurrencyCache{releasedIDs: &released})
		svc.InternalChannelService = newTestChannelService(makeStandardRepo(svc_gateway.Channel{
			ID:                 38111,
			Status:             svc_contracts.StatusActive,
			GroupIDs:           []int64{groupID},
			RestrictModels:     true,
			BillingModelSource: svc_gateway.BillingModelSourceChannelMapped,
			ModelPricing:       []svc_contracts.ChannelModelPricing{{Platform: svc_contracts.PlatformOpenAI, Models: []string{"gpt-4o"}}},
			ModelMapping:       map[string]map[string]string{svc_contracts.PlatformOpenAI: {"gpt-5.1": "o3-mini"}},
		}, map[int64]string{groupID: svc_contracts.PlatformOpenAI}))
		require.NoError(t, svc.GetOpenAIWSStateStore().BindResponseAccount(ctx, groupID, responseID, 38102, time.Hour))

		selection, _, err := svc.SelectAccountWithSchedulerForCapability(
			ctx, &groupID, responseID, "", "gpt-5.1", nil,
			svc_gateway.OpenAIUpstreamTransportAny, svc_administration.OpenAIEndpointCapabilityChatCompletions, false, true, true,
		)
		require.ErrorIs(t, err, svc_gateway.ErrNoAvailableAccounts)
		require.Contains(t, err.Error(), "channel pricing restriction")
		require.Nil(t, selection)
		require.Empty(t, released, "the owning account's slot must not be touched for a channel-restricted model")
	})

	t.Run("channel-restricted upstream model of the owner releases its slot and falls back", func(t *testing.T) {
		released := make([]int64, 0)
		accounts := newLegacySchedulerDecisionTestAccounts(groupID, true)
		accounts[1].Credentials = map[string]any{"model_mapping": map[string]any{"gpt-5.1": "o3-mini"}}
		svc := newLegacySchedulerDecisionTestService(accounts, true, schedulerTestConcurrencyCache{releasedIDs: &released})
		svc.InternalChannelService = newTestChannelService(makeStandardRepo(svc_gateway.Channel{
			ID:                 38112,
			Status:             svc_contracts.StatusActive,
			GroupIDs:           []int64{groupID},
			RestrictModels:     true,
			BillingModelSource: svc_gateway.BillingModelSourceUpstream,
			ModelPricing:       []svc_contracts.ChannelModelPricing{{Platform: svc_contracts.PlatformOpenAI, Models: []string{"gpt-5.1"}}},
		}, map[int64]string{groupID: svc_contracts.PlatformOpenAI}))
		require.NoError(t, svc.GetOpenAIWSStateStore().BindResponseAccount(ctx, groupID, responseID, 38102, time.Hour))

		selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
			ctx, &groupID, responseID, "", "gpt-5.1", nil,
			svc_gateway.OpenAIUpstreamTransportAny, svc_administration.OpenAIEndpointCapabilityChatCompletions, false, true, true,
		)
		require.NoError(t, err)
		require.NotNil(t, selection)
		require.NotNil(t, selection.Account)
		releaseLegacySchedulerDecisionSelection(selection)
		require.Equal(t, int64(38101), selection.Account.ID)
		require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
		require.False(t, decision.StickyPreviousHit)
		require.Contains(t, released, int64(38102), "the owning account's slot must be released after the upstream model restriction check fails")
	})

	t.Run("quarantined owner proxy releases its slot and falls back", func(t *testing.T) {
		released := make([]int64, 0)
		healthyProxy, quarantinedProxy := int64(38113), int64(38114)
		accounts := newLegacySchedulerDecisionTestAccounts(groupID, true)
		accounts[0].ProxyID = &healthyProxy
		accounts[1].ProxyID = &quarantinedProxy
		svc := newLegacySchedulerDecisionTestService(accounts, false, schedulerTestConcurrencyCache{releasedIDs: &released})
		svc.OpenaiProxyStreamCircuit = svc_gateway.NewOpenAIProxyStreamCircuit(svc_gateway.OpenAIProxyStreamCircuitSettings{
			InternalFailureThreshold: 1,
			FailureWindow:            time.Minute,
			QuarantineTTL:            10 * time.Minute,
			MaxEntries:               16,
		})
		tripped, _ := svc.OpenaiProxyStreamCircuit.RecordFailure(quarantinedProxy, time.Now())
		require.True(t, tripped)
		require.NoError(t, svc.GetOpenAIWSStateStore().BindResponseAccount(ctx, groupID, responseID, 38102, time.Hour))

		selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
			ctx, &groupID, responseID, "", "gpt-5.1", nil,
			svc_gateway.OpenAIUpstreamTransportAny, svc_administration.OpenAIEndpointCapabilityChatCompletions, false, true, true,
		)
		require.NoError(t, err)
		require.NotNil(t, selection)
		require.NotNil(t, selection.Account)
		releaseLegacySchedulerDecisionSelection(selection)
		require.Equal(t, int64(38101), selection.Account.ID)
		require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
		require.False(t, decision.StickyPreviousHit)
		require.Contains(t, released, int64(38102), "the owning account's slot must be released after the proxy quarantine check fails")
	})

	t.Run("all proxies quarantined fails open to the owner", func(t *testing.T) {
		proxy := int64(38115)
		accounts := newLegacySchedulerDecisionTestAccounts(groupID, true)
		accounts[0].ProxyID = &proxy
		accounts[1].ProxyID = &proxy
		svc := newLegacySchedulerDecisionTestService(accounts, false, schedulerTestConcurrencyCache{})
		svc.OpenaiProxyStreamCircuit = svc_gateway.NewOpenAIProxyStreamCircuit(svc_gateway.OpenAIProxyStreamCircuitSettings{
			InternalFailureThreshold: 1,
			FailureWindow:            time.Minute,
			QuarantineTTL:            10 * time.Minute,
			MaxEntries:               16,
		})
		tripped, _ := svc.OpenaiProxyStreamCircuit.RecordFailure(proxy, time.Now())
		require.True(t, tripped)
		require.NoError(t, svc.GetOpenAIWSStateStore().BindResponseAccount(ctx, groupID, responseID, 38102, time.Hour))

		selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
			ctx, &groupID, responseID, "", "gpt-5.1", nil,
			svc_gateway.OpenAIUpstreamTransportAny, svc_administration.OpenAIEndpointCapabilityChatCompletions, false, true, true,
		)
		require.NoError(t, err, "quarantine must fail open instead of returning no available accounts")
		require.NotNil(t, selection)
		require.NotNil(t, selection.Account)
		releaseLegacySchedulerDecisionSelection(selection)
		require.Equal(t, int64(38102), selection.Account.ID)
		require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerPreviousResponse, decision.Layer)
		require.True(t, decision.StickyPreviousHit)
	})
}
