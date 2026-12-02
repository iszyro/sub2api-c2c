package monitor

import (
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service/account"
)

type CNProviderBalanceEntry = account.CNProviderBalanceEntry
type CNQuotaTier = account.CNQuotaTier

const (
	AccountModeCoding     = domain.AccountModeCoding
	AccountModePayG       = domain.AccountModePayG
	AccountTypeAPIKey     = domain.AccountTypeAPIKey
	errorCodeRateLimited  = "rate_limited"
	errorCodeNetworkError = "network_error"
)

func int64Ptr(v int64) *int64 { return &v }
func strPtr(v string) *string { return &v }
