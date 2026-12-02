package orchestration

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	time "time"
)

// NewDeferredService creates a new DeferredService instance
func NewDeferredService(accountRepo svc_contracts.AccountRepository, timingWheel *svc_contracts.TimingWheelService, interval time.Duration) *svc_contracts.DeferredService {
	return &svc_contracts.DeferredService{
		InternalAccountRepo: accountRepo,
		TimingWheel:         timingWheel,
		Interval:            interval,
	}
}
