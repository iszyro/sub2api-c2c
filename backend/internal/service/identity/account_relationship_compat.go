package identity

import (
	context "context"

	account "github.com/Wei-Shaw/sub2api/internal/service/account"
)

func WithResolvedTargetPlatform(ctx context.Context, platform string) context.Context {
	return account.WithResolvedTargetPlatform(ctx, platform)
}
