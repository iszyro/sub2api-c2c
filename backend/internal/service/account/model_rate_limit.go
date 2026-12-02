package account

import (
	"context"

	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
)

const (
	ModelRateLimitsKey                 = "model_rate_limits"
	AntigravityGeminiModelRateLimitKey = "antigravity:gemini"
	OpenAIImageGenerationRateLimitKey  = "openai:image_generation"
	OpenAICodexSparkRateLimitReason    = "openai_codex_spark_rate_limit"
	// anthropicFableRateLimitKey 是 Anthropic 7d_oi（Fable 专属 7d 窗口）限流的
	// 家族级 scope：命中后所有 Fable 变体（含 [1m] 等后缀）都不再调度到该账号。
	AnthropicFableRateLimitKey = "claude-fable-5"
)

// isRateLimitActiveForKey 检查指定 key 的限流是否生效
func (a *Account) IsRateLimitActiveForKey(key string) bool {
	resetAt := a.ModelRateLimitResetAt(key)
	return resetAt != nil && time.Now().Before(*resetAt)
}

// getRateLimitRemainingForKey 获取指定 key 的限流剩余时间，0 表示未限流或已过期
func (a *Account) GetRateLimitRemainingForKey(key string) time.Duration {
	resetAt := a.ModelRateLimitResetAt(key)
	if resetAt == nil {
		return 0
	}
	remaining := time.Until(*resetAt)
	if remaining > 0 {
		return remaining
	}
	return 0
}

func (a *Account) IsModelRateLimitedWithContext(ctx context.Context, requestedModel string) bool {
	for _, key := range a.ModelRateLimitKeysForRequest(ctx, requestedModel) {
		if a.IsRateLimitActiveForKey(key) {
			return true
		}
	}
	return false
}

// GetModelRateLimitRemainingTime 获取模型限流剩余时间
// 返回 0 表示未限流或已过期
func (a *Account) GetModelRateLimitRemainingTime(requestedModel string) time.Duration {
	return a.GetModelRateLimitRemainingTimeWithContext(context.Background(), requestedModel)
}

func (a *Account) GetModelRateLimitRemainingTimeWithContext(ctx context.Context, requestedModel string) time.Duration {
	remaining := time.Duration(0)
	for _, key := range a.ModelRateLimitKeysForRequest(ctx, requestedModel) {
		if keyRemaining := a.GetRateLimitRemainingForKey(key); keyRemaining > remaining {
			remaining = keyRemaining
		}
	}
	return remaining
}

func (a *Account) ModelRateLimitKeysForRequest(ctx context.Context, requestedModel string) []string {
	if a == nil {
		return nil
	}

	modelKey := a.GetMappedModel(requestedModel)
	if a.Platform == PlatformAntigravity {
		modelKey = ResolveFinalAntigravityModelKey(ctx, a, requestedModel)
	}
	modelKey = strings.TrimSpace(modelKey)
	if modelKey == "" {
		return nil
	}

	keys := []string{modelKey}
	switch a.Platform {
	case PlatformAntigravity:
		if IsAntigravityGeminiModel(modelKey) && !IsAntigravityGeminiImageModel(modelKey) && modelKey != AntigravityGeminiModelRateLimitKey {
			keys = append(keys, AntigravityGeminiModelRateLimitKey)
		}
	case PlatformOpenAI:
		if OpenAIImageGenerationRateLimitApplies(ctx, requestedModel, modelKey) && modelKey != OpenAIImageGenerationRateLimitKey {
			keys = append(keys, OpenAIImageGenerationRateLimitKey)
		}
	case PlatformAnthropic:
		if IsAnthropicFableModel(modelKey) && modelKey != AnthropicFableRateLimitKey {
			keys = append(keys, AnthropicFableRateLimitKey)
		}
	case PlatformCline:
		if walletKey := ClineWalletRateLimitKey(modelKey); walletKey != "" {
			keys = append(keys, walletKey)
		}
	}
	return keys
}

// isAnthropicFableModel 判断是否为 Fable 模型家族（claude-fable-5、claude-fable-5[1m] 等变体）
func IsAnthropicFableModel(model string) bool {
	return strings.Contains(strings.ToLower(model), "fable")
}

func OpenAIImageGenerationRateLimitApplies(ctx context.Context, requestedModel, modelKey string) bool {
	if IsOpenAIImageGenerationModel(requestedModel) || IsOpenAIImageGenerationModel(modelKey) {
		return true
	}
	return OpenAIImageGenerationIntentFromContext(ctx)
}

func OpenAIImageGenerationIntentFromContext(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	enabled, ok := ctx.Value(ctxkey.OpenAIImageGenerationIntent).(bool)
	return ok && enabled
}

func ResolveFinalAntigravityModelKey(ctx context.Context, account *Account, requestedModel string) string {
	modelKey := MapAntigravityModel(account, requestedModel)
	if modelKey == "" {
		return ""
	}
	// thinking 会影响 Antigravity 最终模型名（例如 claude-sonnet-4-5 -> claude-sonnet-4-5-thinking）
	if enabled, ok := ThinkingEnabledFromContext(ctx); ok {
		modelKey = ApplyThinkingModelSuffix(modelKey, enabled)
	}
	return modelKey
}

func IsAntigravityGeminiModel(model string) bool {
	return strings.HasPrefix(NormalizeAntigravityModelName(model), "gemini-")
}

func IsAntigravityGeminiImageModel(model string) bool {
	normalized := NormalizeAntigravityModelName(model)
	return strings.HasPrefix(normalized, "gemini-") && strings.Contains(normalized, "-image")
}

func (a *Account) ModelRateLimitResetAt(scope string) *time.Time {
	if a == nil || a.Extra == nil || scope == "" {
		return nil
	}
	rawLimits, ok := a.Extra[ModelRateLimitsKey].(map[string]any)
	if !ok {
		return nil
	}
	rawLimit, ok := rawLimits[scope].(map[string]any)
	if !ok {
		return nil
	}
	resetAtRaw, ok := rawLimit["rate_limit_reset_at"].(string)
	if !ok || strings.TrimSpace(resetAtRaw) == "" {
		return nil
	}
	resetAt, err := time.Parse(time.RFC3339, resetAtRaw)
	if err != nil {
		return nil
	}
	return &resetAt
}

// modelRateLimitReason 返回指定 scope 冷却记录中的原因；没有记录时为空。
func (a *Account) ModelRateLimitReason(scope string) string {
	if a == nil || a.Extra == nil {
		return ""
	}
	rawLimits, _ := a.Extra[ModelRateLimitsKey].(map[string]any)
	rawLimit, _ := rawLimits[scope].(map[string]any)
	reason, _ := rawLimit["reason"].(string)
	return reason
}
