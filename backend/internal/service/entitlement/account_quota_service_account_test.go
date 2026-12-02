package entitlement_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestAccountSupportsAccountQuota(t *testing.T) {
	tests := []struct {
		accountType string
		want        bool
	}{
		{svc_contracts.AccountTypeAPIKey, true},
		{svc_contracts.AccountTypeBedrock, true},
		{svc_contracts.AccountTypeServiceAccount, true},
		{svc_contracts.AccountTypeOAuth, false},
		{svc_contracts.AccountTypeSetupToken, false},
		{svc_contracts.AccountTypeUpstream, false},
	}
	for _, tt := range tests {
		t.Run(tt.accountType, func(t *testing.T) {
			account := &svc_contracts.Account{Type: tt.accountType}
			require.Equal(t, tt.want, account.SupportsAccountQuota())
		})
	}
}

// 配额专用判定放开 service_account，不能连带放开池模式等其它 IsAPIKeyOrBedrock 特性。
func TestServiceAccountQuotaDoesNotWidenPoolMode(t *testing.T) {
	account := &svc_contracts.Account{
		Platform:    svc_contracts.PlatformGemini,
		Type:        svc_contracts.AccountTypeServiceAccount,
		Credentials: map[string]any{"pool_mode": true},
	}
	require.True(t, account.SupportsAccountQuota())
	require.False(t, account.IsAPIKeyOrBedrock())
	require.False(t, account.IsPoolMode())
}

func TestShouldUpdateAccountQuota(t *testing.T) {
	tests := []struct {
		name      string
		account   *svc_contracts.Account
		totalCost float64
		want      bool
	}{
		{
			name:      "apikey without limit does not accumulate",
			account:   &svc_contracts.Account{Type: svc_contracts.AccountTypeAPIKey, Extra: map[string]any{}},
			totalCost: 1.5,
			want:      false,
		},
		{
			name:      "apikey with total limit accumulates",
			account:   &svc_contracts.Account{Type: svc_contracts.AccountTypeAPIKey, Extra: map[string]any{"quota_limit": 100.0}},
			totalCost: 1.5,
			want:      true,
		},
		{
			name:      "bedrock with daily limit accumulates",
			account:   &svc_contracts.Account{Type: svc_contracts.AccountTypeBedrock, Extra: map[string]any{"quota_daily_limit": 10.0}},
			totalCost: 1.5,
			want:      true,
		},
		{
			name:      "service_account without limit does not accumulate",
			account:   &svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount, Extra: map[string]any{"quota_used": 30.0}},
			totalCost: 1.5,
			want:      false,
		},
		{
			name:      "service_account with limit accumulates",
			account:   &svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount, Extra: map[string]any{"quota_weekly_limit": 50.0}},
			totalCost: 1.5,
			want:      true,
		},
		{
			name:      "service_account zero cost does not accumulate",
			account:   &svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount, Extra: map[string]any{"quota_limit": 100.0}},
			totalCost: 0,
			want:      false,
		},
		{
			name:      "oauth with limit is not quota eligible",
			account:   &svc_contracts.Account{Type: svc_contracts.AccountTypeOAuth, Extra: map[string]any{"quota_limit": 100.0}},
			totalCost: 1.5,
			want:      false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &svc_contracts.PostUsageBillingParams{
				Cost:    &svc_contracts.CostBreakdown{TotalCost: tt.totalCost},
				Account: tt.account,
			}
			require.Equal(t, tt.want, p.ShouldUpdateAccountQuota())
		})
	}
}

func TestBuildUsageBillingCommandAccountQuotaCostForServiceAccount(t *testing.T) {
	build := func(account *svc_contracts.Account) *svc_entitlement.UsageBillingCommand {
		return svc_entitlement.BuildUsageBillingCommand("req-sa-quota", nil, &svc_contracts.PostUsageBillingParams{
			Cost:                  &svc_contracts.CostBreakdown{TotalCost: 2, ActualCost: 3},
			User:                  &svc_contracts.User{ID: 7},
			APIKey:                &svc_contracts.APIKey{ID: 13},
			Account:               account,
			AccountRateMultiplier: 1.5,
		})
	}

	// service_account 设了上限：AccountQuotaCost = TotalCost × 账号倍率
	cmd := build(&svc_contracts.Account{ID: 9, Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount, Extra: map[string]any{"quota_limit": 100.0}})
	require.NotNil(t, cmd)
	require.Equal(t, svc_contracts.AccountTypeServiceAccount, cmd.AccountType)
	require.InDelta(t, 3.0, cmd.AccountQuotaCost, 1e-9)

	// service_account 不设上限：与 apikey 一致不累加
	cmd = build(&svc_contracts.Account{ID: 10, Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount})
	require.NotNil(t, cmd)
	require.Zero(t, cmd.AccountQuotaCost)
}

type accountQuotaIncrementRepoStub struct {
	svc_contracts.AccountRepository
	calls []float64
}

func (s *accountQuotaIncrementRepoStub) IncrementQuotaUsed(_ context.Context, _ int64, amount float64) error {
	s.calls = append(s.calls, amount)
	return nil
}

func TestPostUsageBillingLegacyAccumulatesServiceAccountQuota(t *testing.T) {
	repo := &accountQuotaIncrementRepoStub{}
	svc_entitlement.PostUsageBilling(context.Background(), &svc_contracts.PostUsageBillingParams{
		Cost:                  &svc_contracts.CostBreakdown{TotalCost: 2},
		User:                  &svc_contracts.User{ID: 7},
		APIKey:                &svc_contracts.APIKey{ID: 13},
		Account:               &svc_contracts.Account{ID: 9, Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount, Extra: map[string]any{"quota_limit": 100.0}},
		AccountRateMultiplier: 1.25,
	}, &svc_entitlement.BillingDeps{InternalAccountRepo: repo})

	require.Len(t, repo.calls, 1)
	require.InDelta(t, 2.5, repo.calls[0], 1e-9)
}

type settingGetValueCounter struct {
	svc_contracts.SettingRepository
	calls int
}

func (s *settingGetValueCounter) GetValue(context.Context, string) (string, error) {
	s.calls++
	return "false", nil
}

// 未设任何上限的账号没有可跨越的阈值，不应逐请求读取通知设置。
func TestNotifyAccountQuotaSkipsAccountWithoutLimit(t *testing.T) {
	tests := []struct {
		name      string
		account   *svc_contracts.Account
		wantCalls int
	}{
		{
			name:      "service_account without limit",
			account:   &svc_contracts.Account{ID: 9, Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount},
			wantCalls: 0,
		},
		{
			name:      "service_account with total limit",
			account:   &svc_contracts.Account{ID: 9, Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount, Extra: map[string]any{"quota_limit": 100.0}},
			wantCalls: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := &settingGetValueCounter{}
			svc_entitlement.NotifyAccountQuota(context.Background(), &svc_contracts.PostUsageBillingParams{
				Cost:                  &svc_contracts.CostBreakdown{TotalCost: 2},
				Account:               tt.account,
				AccountRateMultiplier: 1,
			}, &svc_entitlement.BillingDeps{
				InternalBalanceNotifyService: svc_entitlement.NewBalanceNotifyService(svc_orchestration.NewEmailService(settings, nil), settings, nil),
			}, nil)
			require.Equal(t, tt.wantCalls, settings.calls)
		})
	}
}

// 账号已删除时计数被跳过、无递增后状态，不应回退到快照做阈值判定。
func TestNotifyAccountQuotaSkipsWhenQuotaIncrementSkipped(t *testing.T) {
	settings := &settingGetValueCounter{}
	svc_entitlement.NotifyAccountQuota(context.Background(), &svc_contracts.PostUsageBillingParams{
		Cost:                  &svc_contracts.CostBreakdown{TotalCost: 2},
		Account:               &svc_contracts.Account{ID: 9, Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount, Extra: map[string]any{"quota_limit": 100.0}},
		AccountRateMultiplier: 1,
	}, &svc_entitlement.BillingDeps{
		InternalBalanceNotifyService: svc_entitlement.NewBalanceNotifyService(svc_orchestration.NewEmailService(settings, nil), settings, nil),
	}, &svc_entitlement.UsageBillingApplyResult{Applied: true})
	require.Zero(t, settings.calls)
}
