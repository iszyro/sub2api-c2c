package orchestration

import (
	context "context"
	clientidentity "github.com/Wei-Shaw/sub2api/internal/service/clientidentity"
)

func SetClaudeCodeClient(ctx context.Context, isClaudeCode bool) context.Context {
	return clientidentity.SetClaudeCodeClient(ctx, isClaudeCode)
}

func SetClaudeCodeVersion(ctx context.Context, version string) context.Context {
	return clientidentity.SetClaudeCodeVersion(ctx, version)
}

func GetClaudeCodeVersion(ctx context.Context) string {
	return clientidentity.GetClaudeCodeVersion(ctx)
}

const NewMetadataFormatMinVersion = clientidentity.NewMetadataFormatMinVersion

func IsNewMetadataFormatVersion(version string) bool {
	return clientidentity.IsNewMetadataFormatVersion(version)
}

type RequestMetadata = clientidentity.RequestMetadata

func WithIsMaxTokensOneHaikuRequest(ctx context.Context, value bool, bridgeOldKeys bool) context.Context {
	return clientidentity.WithIsMaxTokensOneHaikuRequest(ctx, value, bridgeOldKeys)
}

func WithThinkingEnabled(ctx context.Context, value bool, bridgeOldKeys bool) context.Context {
	return clientidentity.WithThinkingEnabled(ctx, value, bridgeOldKeys)
}

func WithPrefetchedStickySession(ctx context.Context, accountID, groupID int64, bridgeOldKeys bool) context.Context {
	return clientidentity.WithPrefetchedStickySession(ctx, accountID, groupID, bridgeOldKeys)
}

func WithSingleAccountRetry(ctx context.Context, value bool, bridgeOldKeys bool) context.Context {
	return clientidentity.WithSingleAccountRetry(ctx, value, bridgeOldKeys)
}

func WithAccountSwitchCount(ctx context.Context, value int, bridgeOldKeys bool) context.Context {
	return clientidentity.WithAccountSwitchCount(ctx, value, bridgeOldKeys)
}

func IsMaxTokensOneHaikuRequestFromContext(ctx context.Context) (bool, bool) {
	return clientidentity.IsMaxTokensOneHaikuRequestFromContext(ctx)
}

func AccountSwitchCountFromContext(ctx context.Context) (int, bool) {
	return clientidentity.AccountSwitchCountFromContext(ctx)
}
