package gateway

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// scheduleOpenCodeGoUsageActivity records that an OpenCode Go API-key account
// actually attempted an upstream model request (including 429/5xx/transport errors).
// Local auth/validation failures must not call this. DeferredService dedupes writes.
func ScheduleOpenCodeGoUsageActivity(deferred *svc_contracts.DeferredService, account *svc_contracts.Account) {
	if deferred == nil || account == nil || !svc_contracts.IsOpenCodeGoUsageAccount(account) {
		return
	}
	deferred.ScheduleLastUsedUpdate(account.ID)
}
