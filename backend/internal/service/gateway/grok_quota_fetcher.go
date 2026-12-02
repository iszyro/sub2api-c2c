package gateway

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func NewGrokQuotaFetcher() *svc_contracts.GrokQuotaFetcher {
	return &svc_contracts.GrokQuotaFetcher{}
}
