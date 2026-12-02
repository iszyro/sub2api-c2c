package service_test

import (
	"context"
	service "github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
	"testing"
)

type monitorConstructorAccountRepository struct {
	service.AccountRepository
	account *service.Account
}

func (r *monitorConstructorAccountRepository) GetByID(context.Context, int64) (*service.Account, error) {
	return r.account, nil
}

func TestChannelMonitorConstructorNilServiceDependencies(t *testing.T) {
	var usage *service.AccountUsageService
	var quota *service.CNProviderQuotaService
	var balance *service.CNProviderBalanceService
	for _, tc := range []struct{ platform, source, message string }{
		{service.PlatformAnthropic, "usage", "usage service is not configured"},
		{service.PlatformOpenCodeGo, "cn_quota", "cn quota service is not configured"},
		{service.PlatformDeepseek, "cn_balance", "cn balance service is not configured"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			repo := &monitorConstructorAccountRepository{account: &service.Account{ID: 1, Platform: tc.platform, Type: service.AccountTypeOAuth}}
			fetcher := service.NewChannelMonitorQuotaFetcher(usage, quota, balance, repo, nil)
			snapshot := fetcher.Fetch(context.Background(), 1)
			require.NotNil(t, snapshot)
			require.False(t, snapshot.Success)
			require.Equal(t, tc.source, snapshot.Source)
			require.Equal(t, tc.message, snapshot.Error)
		})
	}
}
