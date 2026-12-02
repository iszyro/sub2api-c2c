package gateway

import (
	context "context"
	ctxkey "github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	accountprovider "github.com/Wei-Shaw/sub2api/internal/service/account"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	strings "strings"
	time "time"
)

func WithOpenAIImageGenerationIntent(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, ctxkey.OpenAIImageGenerationIntent, true)
}

// WithOpenAIImagesEndpoint 标记请求从 /v1/images/* 专用生图端点入站。
func WithOpenAIImagesEndpoint(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, ctxkey.OpenAIImagesEndpoint, true)
}

// OpenAIImagesEndpointFromContext 报告请求是否来自 /v1/images/*。
func OpenAIImagesEndpointFromContext(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	enabled, ok := ctx.Value(ctxkey.OpenAIImagesEndpoint).(bool)
	return ok && enabled
}

func antigravityModelRateLimitKeys(model string) []string {
	model = strings.TrimSpace(model)
	if model == "" {
		return nil
	}
	keys := []string{model}
	if isAntigravityGeminiModel(model) && !isAntigravityGeminiImageModel(model) && model != AntigravityGeminiModelRateLimitKey {
		keys = append(keys, AntigravityGeminiModelRateLimitKey)
	}
	return keys
}

// setAccountModelRateLimitSnapshot 把模型级限流写进本账号对象的 Extra 快照。
// 写时复制：Extra 与其中的 model_rate_limits 可能与调度快照母本及其它副本共享，
// 这里只读取旧 map，写入新复制的 map 后替换 account.Extra，不修改任何已有 map。
func SetAccountModelRateLimitSnapshot(account *svc_contracts.Account, scope string, resetAt time.Time, reason string, now time.Time) {
	accountprovider.SetAccountModelRateLimitSnapshot(account, scope, resetAt, reason, now)
}
