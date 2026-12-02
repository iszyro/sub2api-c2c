//go:build unit

package gateway_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestOpenAIGatewayService_SelectAccountWithScheduler_UsesWSPassthroughSnapshotFlags(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10105)
	account := &svc_contracts.Account{
		ID:          35001,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeOAuth,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 10,
		GroupIDs:    []int64{groupID},
		Extra: map[string]any{
			"openai_oauth_responses_websockets_v2_mode": svc_gateway.OpenAIWSIngressModePassthrough,
		},
	}

	snapshotCache := &openAISnapshotCacheStub{
		snapshotAccounts: []*svc_contracts.Account{account},
		accountsByID:     map[int64]*svc_contracts.Account{account.ID: account},
	}
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.Enabled = true
	cfg.Gateway.OpenAIWS.OAuthEnabled = true
	cfg.Gateway.OpenAIWS.APIKeyEnabled = true
	cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true
	cfg.Gateway.OpenAIWS.ModeRouterV2Enabled = true
	cfg.Gateway.OpenAIWS.IngressModeDefault = svc_gateway.OpenAIWSIngressModeCtxPool

	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{*account}},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		SchedulerSnapshot:          svc_orchestration.NewSchedulerSnapshotService(snapshotCache, nil, nil, nil, nil),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"session_hash_ws_passthrough",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, account.ID, selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
}
