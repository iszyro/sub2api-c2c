package gateway

import (
	context "context"
	clientidentity "github.com/Wei-Shaw/sub2api/internal/service/clientidentity"
)

type ClaudeCodeValidator = clientidentity.ClaudeCodeValidator

const claudeCodeBillingHeaderPrefix = clientidentity.ClaudeCodeBillingHeaderPrefix

const claudeCodeEntrypointMarker = clientidentity.ClaudeCodeEntrypointMarker

func NewClaudeCodeValidator() *ClaudeCodeValidator { return clientidentity.NewClaudeCodeValidator() }

func IsClaudeCodeClient(ctx context.Context) bool { return clientidentity.IsClaudeCodeClient(ctx) }

func RequestMetadataFallbackStats() (isMaxTokensOneHaiku, thinkingEnabled, prefetchedStickyAccount, prefetchedStickyGroup, singleAccountRetry, accountSwitchCount int64) {
	return clientidentity.RequestMetadataFallbackStats()
}

func WithSingleAccountRetryProbe(ctx context.Context, check func(ctx context.Context) bool) context.Context {
	return clientidentity.WithSingleAccountRetryProbe(ctx, check)
}

func singleAccountRetryProbeResult(ctx context.Context) bool {
	return clientidentity.SingleAccountRetryProbeResult(ctx)
}

func PrefetchedStickyGroupIDFromContext(ctx context.Context) (int64, bool) {
	return clientidentity.PrefetchedStickyGroupIDFromContext(ctx)
}

func PrefetchedStickyAccountIDFromContext(ctx context.Context) (int64, bool) {
	return clientidentity.PrefetchedStickyAccountIDFromContext(ctx)
}

func SingleAccountRetryFromContext(ctx context.Context) (bool, bool) {
	return clientidentity.SingleAccountRetryFromContext(ctx)
}
