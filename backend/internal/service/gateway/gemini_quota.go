package gateway

import (
	time "time"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func geminiCooldownForTier(tierID string) time.Duration {
	policy := svc_contracts.NewGeminiQuotaPolicy()
	return policy.CooldownForTier(tierID)
}
