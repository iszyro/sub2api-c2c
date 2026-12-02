package gateway

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// NewAntigravityQuotaFetcher 创建 AntigravityQuotaFetcher
func NewAntigravityQuotaFetcher(proxyRepo svc_contracts.ProxyRepository, cfg *config.Config) *svc_contracts.AntigravityQuotaFetcher {
	return &svc_contracts.AntigravityQuotaFetcher{ProxyRepo: proxyRepo, Cfg: cfg}
}
