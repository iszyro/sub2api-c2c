package orchestration

import (
	account "github.com/Wei-Shaw/sub2api/internal/service/account"
	concurrency "github.com/Wei-Shaw/sub2api/internal/service/concurrency"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func NewGroupCapacityService(accountRepo svc_contracts.AccountRepository, groupRepo svc_contracts.GroupRepository, service *svc_contracts.ConcurrencyService, sessions svc_contracts.SessionLimitCache, rpm svc_contracts.RPMCache) *GroupCapacityService {
	return account.NewGroupCapacityService(accountRepo, groupRepo, (*concurrency.ConcurrencyService)(service), sessions, rpm)
}
