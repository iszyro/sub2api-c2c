package accountusage

import (
	xai "github.com/Wei-Shaw/sub2api/internal/pkg/xai"
	accountdomain "github.com/Wei-Shaw/sub2api/internal/service/account"

	time "time"
)

const OpenAIEndpointCapabilityGrokMediaGeneration = accountdomain.OpenAIEndpointCapabilityGrokMediaGeneration

func parseExtraFloat64(value any) float64 { return accountdomain.ParseExtraFloat64(value) }

const grokQuotaUpstreamTimeout = accountdomain.GrokQuotaUpstreamTimeout

const grokBillingMaxAttempts = accountdomain.GrokBillingMaxAttempts

const grokBillingRetryDelay = accountdomain.GrokBillingRetryDelay

func grokBillingHasAuthoritativeQuota(billing *xai.BillingSummary) bool {
	return accountdomain.GrokBillingHasAuthoritativeQuota(billing)
}

const openAICodexAutoPauseStaleAfter = accountdomain.OpenAICodexAutoPauseStaleAfter

func resolveOpenAIQuotaUtilization(extra map[string]any, window string, now time.Time) (float64, bool) {
	return accountdomain.ResolveOpenAIQuotaUtilization(extra, window, now)
}

func readOpenAIQuotaUsedPercent(extra map[string]any, window string) float64 {
	return accountdomain.ReadOpenAIQuotaUsedPercent(extra, window)
}
