//go:build unit

package administration_test

import (
	time "time"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

type runtimeBlockRecorder struct {
	accounts   []*svc_contracts.Account
	until      []time.Time
	reasons    []string
	clearedIDs []int64
}

func (r *runtimeBlockRecorder) BlockAccountScheduling(account *svc_contracts.Account, until time.Time, reason string) {
	r.accounts = append(r.accounts, account)
	r.until = append(r.until, until)
	r.reasons = append(r.reasons, reason)
}

func (r *runtimeBlockRecorder) ClearAccountSchedulingBlock(accountID int64) {
	r.clearedIDs = append(r.clearedIDs, accountID)
}
