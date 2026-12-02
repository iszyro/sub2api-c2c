package gateway

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// Keep the request-path credential mutation lock API introduced by #4212
// while sharing the context-aware mutex implementation used by pool refresh.
type OauthRefreshLocalLock = svc_contracts.ContextMutex

func newOAuthRefreshLocalLock() *OauthRefreshLocalLock {
	return svc_contracts.NewContextMutex()
}
