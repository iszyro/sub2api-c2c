package accountusage

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	monitor "github.com/Wei-Shaw/sub2api/internal/service/monitor"
)

// Keep optional concrete pointers nil when converting them to dependency ports.
func NewChannelMonitorQuotaFetcher(usage *AccountUsageService, quota *svc_contracts.CNProviderQuotaService, balance *svc_contracts.CNProviderBalanceService, accounts svc_contracts.AccountRepository, cfg *config.Config) *ChannelMonitorQuotaFetcher {
	var usageSource monitor.UsageSource
	if usage != nil {
		usageSource = usage
	}
	var quotaSource monitor.CNQuotaSource
	if quota != nil {
		quotaSource = quota
	}
	var balanceSource monitor.CNBalanceSource
	if balance != nil {
		balanceSource = balance
	}
	return monitor.NewChannelMonitorQuotaFetcher(usageSource, quotaSource, balanceSource, accounts, cfg)
}
