package orchestration

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// NewIdentityService 创建新的IdentityService
func NewIdentityService(cache svc_contracts.IdentityCache) *svc_contracts.IdentityService {
	return &svc_contracts.IdentityService{Cache: cache}
}
