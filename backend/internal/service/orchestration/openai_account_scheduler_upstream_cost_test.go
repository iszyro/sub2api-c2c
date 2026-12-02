package orchestration_test

import (
	time "time"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func upstreamCostTestAccount(id int64, status string, rate float64, receivedAt time.Time, interval time.Duration) *svc_contracts.Account {
	return &svc_contracts.Account{
		ID:       id,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Extra: map[string]any{
			svc_contracts.UpstreamBillingProbeExtraKey: map[string]any{
				"status": status,
				"data": map[string]any{
					"billing_scope":             "token",
					"resolved_rate_multiplier":  rate,
					"peak_rate_enabled":         false,
					"effective_rate_multiplier": rate,
				},
				"received_at":     receivedAt.UTC().Format(time.RFC3339Nano),
				"fresh_until":     receivedAt.Add(2 * interval).UTC().Format(time.RFC3339Nano),
				"last_attempt_at": receivedAt.UTC().Format(time.RFC3339Nano),
				"next_probe_at":   receivedAt.Add(interval).UTC().Format(time.RFC3339Nano),
			},
		},
	}
}

func upstreamCostTestOAuthAccount(id int64) *svc_contracts.Account {
	return &svc_contracts.Account{ID: id, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
}
