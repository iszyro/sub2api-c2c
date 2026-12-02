package gateway_test

import (
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	strings "strings"
	testing "testing"
	time "time"
)

func legacyProfitDiagnosticService(accounts []svc_contracts.Account) *svc_gateway.OpenAIGatewayService {
	return &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        stubOpenAIAccountRepo{accounts: accounts},
		Cfg:                        &config.Config{},
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("false"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(stubConcurrencyCache{}),
	}
}

func legacyProfitDiagnosticAccount(id int64) *svc_contracts.Account {
	now := time.Now()
	a := upstreamCostTestAccount(id, svc_contracts.UpstreamBillingProbeStatusOK, 0.9, now.Add(-time.Minute), 30*time.Minute)
	a.Status = svc_contracts.StatusActive
	a.Schedulable = true
	a.Concurrency = 1
	return a
}

func TestSelectAccountWithScheduler_LegacyProfitDiagnostics(t *testing.T) {
	groupID := int64(5313)
	ctx := profitControlTestCtx(profitControlTestGroup(groupID, 0.5, 0))

	t.Run("threshold reports deterministic pool count", func(t *testing.T) {
		account := legacyProfitDiagnosticAccount(53131)
		profitControlTestAccountWithRate(account, 0.9)
		svc := legacyProfitDiagnosticService([]svc_contracts.Account{*account})

		selection, _, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
		require.Nil(t, selection)
		require.ErrorIs(t, err, svc_gateway.ErrNoAvailableAccounts)
		require.Contains(t, err.Error(), "pool=1, filtered: profit_threshold=1")
	})

	t.Run("missing account rate reports invalid rate", func(t *testing.T) {
		account := upstreamCostTestOAuthAccount(53132)
		account.Status = svc_contracts.StatusActive
		account.Schedulable = true
		account.Concurrency = 1
		svc := legacyProfitDiagnosticService([]svc_contracts.Account{*account})

		selection, _, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
		require.Nil(t, selection)
		require.ErrorIs(t, err, svc_gateway.ErrNoAvailableAccounts)
		require.Contains(t, err.Error(), "profit_invalid_account_rate=1")
	})

	t.Run("model support gate does not report profit reasons", func(t *testing.T) {
		account := legacyProfitDiagnosticAccount(53133)
		profitControlTestAccountWithRate(account, 0.9)
		account.Credentials = map[string]any{"model_mapping": map[string]any{"other-model": "other-model"}}
		svc := legacyProfitDiagnosticService([]svc_contracts.Account{*account})

		selection, _, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
		require.Nil(t, selection)
		require.ErrorIs(t, err, svc_gateway.ErrNoAvailableAccounts)
		require.Contains(t, err.Error(), "ineligible=1")
		require.NotContains(t, err.Error(), svc_contracts.OpenAIProfitFilterReasonThreshold)
		require.NotContains(t, err.Error(), svc_contracts.OpenAIProfitFilterReasonInvalidAccountRate)
	})

	t.Run("compact preserves compact sentinel", func(t *testing.T) {
		account := legacyProfitDiagnosticAccount(53134)
		account.Extra = map[string]any{"openai_compact_supported": false}
		profitControlTestAccountWithRate(account, 0.4)
		svc := legacyProfitDiagnosticService([]svc_contracts.Account{*account})

		selection, _, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, true)
		require.Nil(t, selection)
		require.ErrorIs(t, err, svc_gateway.ErrNoAvailableCompactAccounts)
		require.False(t, strings.Contains(err.Error(), "pool="), err)
		require.False(t, errors.Is(err, svc_gateway.ErrNoAvailableAccounts))
	})
}
