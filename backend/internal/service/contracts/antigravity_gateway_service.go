package contracts

import (
	fmt "fmt"
)

const (
	AntigravityForwardBaseURLEnv  = "GATEWAY_ANTIGRAVITY_FORWARD_BASE_URL"
	AntigravityFallbackSecondsEnv = "GATEWAY_ANTIGRAVITY_FALLBACK_COOLDOWN_SECONDS"
)

// AntigravityAccountSwitchError 账号切换信号
// 当账号限流时间超过阈值时，通知上层切换账号
type AntigravityAccountSwitchError struct {
	OriginalAccountID int64
	RateLimitedModel  string
	IsStickySession   bool // 是否为粘性会话切换（决定是否缓存计费）
}

func (e *AntigravityAccountSwitchError) Error() string {
	return fmt.Sprintf("account %d model %s rate limited, need switch",
		e.OriginalAccountID, e.RateLimitedModel)
}

// TestConnectionImage 测试连接返回的图片结果
type TestConnectionImage struct {
	ImageURL string
	MimeType string
}

// TestConnectionResult 测试连接结果
type TestConnectionResult struct {
	Text        string                // 响应文本
	Images      []TestConnectionImage // 响应图片（图片生成模型）
	MappedModel string                // 实际使用的模型
}
