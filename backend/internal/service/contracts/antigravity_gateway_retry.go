package contracts

import (
	os "os"

	antigravity "github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	strings "strings"
	time "time"
)

// resolveAntigravityForwardBaseURL 解析转发用 base URL。
//
// 显式环境变量优先。未配置时，LoadCodeAssist 返回 paidTier 的付费账号使用
// daily 端点，其他账号继续使用生产端点，避免免费账号的 OAuth token 出现 401。
//
// 历史上这里改用 ForwardBaseURLs()（把 daily/sandbox 排到首位）并默认取首个地址，
// 导致网关把带生产 OAuth token 的请求发到 daily-cloudcode-pa.sandbox.googleapis.com，
// 上游拒绝 → 账号被 401「Invalid bearer token」/502 打入临时不可调度且无法恢复
// （见 #3611 / #2962）。后台「测试连接」用的是生产端点，所以「测试成功但网关 401」。
func ResolveAntigravityForwardBaseURL(account *Account) string {
	baseURLs := antigravity.BaseURLs
	if len(baseURLs) == 0 {
		return ""
	}
	mode := strings.ToLower(strings.TrimSpace(os.Getenv(AntigravityForwardBaseURLEnv)))
	if (mode == "daily" || mode == "sandbox") && len(baseURLs) > 1 {
		return baseURLs[1]
	}
	if mode == "" && accountHasAntigravityPaidTier(account) && len(baseURLs) > 1 {
		return baseURLs[1]
	}
	return baseURLs[0]
}

func accountHasAntigravityPaidTier(account *Account) bool {
	if account == nil || account.Credentials == nil {
		return false
	}
	planType, ok := account.Credentials["plan_type"].(string)
	if !ok {
		return false
	}
	return antigravity.IsPaidPlanType(planType)
}

// handleModelRateLimitResult 模型级限流处理结果
type HandleModelRateLimitResult struct {
	Handled      bool                           // 是否已处理
	ShouldRetry  bool                           // 是否等待后重试
	WaitDuration time.Duration                  // 等待时间
	SwitchError  *AntigravityAccountSwitchError // 账号切换错误
}
