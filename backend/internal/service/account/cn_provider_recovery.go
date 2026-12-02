package account

import (
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/tidwall/gjson"
)

// cnBalanceExtraSuffixLow 标记账号响应过「余额不足」，供余额检测任务区分
// 「确属余额不足」与「尚未探测」。
const CnBalanceExtraSuffixLow = "balance_low"

// cnBalanceLowReasonPrefix 是余额不足临时停调 reason 的稳定前缀。
// 周期余额检测任务据此识别「是我们停调的」并在余额恢复后安全清除——不会误清
// 其他子系统（阈值/限流/401）写入的临时停调。
const CnBalanceLowReasonPrefix = "cn_balance_low"

const KimiConcurrentRequestLimitMessage = "You've reached your concurrent request limit. Please wait for your ongoing requests to finish and try again."

const CnConcurrencyLimitReasonPrefix = "cn_concurrency_limit"

func IsCNProviderConcurrencyLimit403(account *Account, upstreamMsg string) bool {
	return account != nil && account.Platform == PlatformKimi &&
		strings.TrimSpace(upstreamMsg) == KimiConcurrentRequestLimitMessage
}

// cnQuotaExhausted403ErrorType 是 Kimi Coding Plan 配额窗口耗尽的 403 错误类型。
// 与并发限制 403（见 isCNProviderConcurrencyLimit403）不同，这是 5h/weekly
// 窗口耗尽的限流信号：窗口到期后自动恢复，绝不能落入通用 403 升级计数
// （连续 3 次永久 SetError），必须按 429 口径冷却到真实窗口重置点。
const CnQuotaExhausted403ErrorType = "access_terminated_error"

// cnQuotaExhaustedReasonPrefix 是配额耗尽 403 临时停调 reason 的稳定前缀。
const CnQuotaExhaustedReasonPrefix = "cn_quota_exhausted"

// isCNProviderQuotaExhausted403 识别 CN 供应商配额窗口耗尽的 403。
// 先做廉价的文案子串匹配（usage limit / quota will reset），未命中再解析
// 响应体匹配结构化错误类型（Kimi 的 access_terminated_error），以兼容同族
// 供应商的文案变体。与并发限制文案互斥，两类信号不会误判。
// 仅限 Coding Plan 账号：滚动窗口快照（含重置时间）只有 Coding Plan 账号才有，
// 非 Coding Plan 账号的同类 403 语义不明（可能是需要升级套餐的硬上限），
// 应回退到通用 403 升级逻辑而非无限临时冷却。
func IsCNProviderQuotaExhausted403(account *Account, responseBody []byte, upstreamMsg string) bool {
	if account == nil || !account.IsCNProvider() || !account.IsCodingPlan() {
		return false
	}
	msg := strings.ToLower(strings.TrimSpace(upstreamMsg))
	if strings.Contains(msg, "usage limit") || strings.Contains(msg, "quota will reset") {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(gjson.GetBytes(responseBody, "error.type").String()), CnQuotaExhausted403ErrorType)
}

// cnBalanceLowReason 构造余额不足临时停调的 reason（带稳定前缀）。
func CnBalanceLowReason(upstreamMsg string) string {
	if upstreamMsg = strings.TrimSpace(upstreamMsg); upstreamMsg != "" {
		return CnBalanceLowReasonPrefix + ": " + upstreamMsg
	}
	return CnBalanceLowReasonPrefix + ": 余额不足，账号临时停调"
}

// cnProviderResponseIndicatesInsufficientBalance 通过响应体文案识别余额不足
// （智谱 payg 无独立余额端点，仅能靠响应文案识别）。
func CnProviderResponseIndicatesInsufficientBalance(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	s := strings.ToLower(string(body))
	return strings.Contains(s, "余额不足") ||
		strings.Contains(s, "insufficient balance") ||
		strings.Contains(s, "insufficient_credit") ||
		strings.Contains(s, "balance is not enough") ||
		strings.Contains(s, "no enough balance")
}

// cnFrequencyLimitQuotaGuardPercent 是「频率型 429」降级前必须通过的额度护栏：
// 快照里任一窗口用量达到该百分比，就不再按频控处理，仍冷却到窗口重置点。
// 快照最多滞后一个额度探测周期（默认 10 分钟），因此真实耗尽在极端情况下可能
// 被短暂降级成秒级冷却；5 秒后重试仍会拿到 429，下一轮探测刷新快照后自动纠正。
const CnFrequencyLimitQuotaGuardPercent = 90

// cnFrequencyLimitMarkers 是「请求频率/速率限制」类 429 的文案特征（小写比较）。
// 智谱实测文案：「您的账户已达到速率限制，请您控制请求频率」。
var CnFrequencyLimitMarkers = []string{
	"速率限制",
	"请求频率",
	"访问频率",
	"请求过于频繁",
	"请求太频繁",
	"too many requests",
	"rate limit exceeded",
	"rate_limit_exceeded",
	"ratelimit exceeded",
}

// cnQuotaExhaustionMarkers 是额度耗尽类文案；命中任一即认为 429 与额度有关，
// 绝不降级为短冷却（宁可多停调，也不要把真耗尽当成限频反复重试）。
var CnQuotaExhaustionMarkers = []string{
	"额度",
	"已用尽",
	"用完",
	"quota",
	"usage limit",
	"insufficient",
	"balance",
}

// cnProviderResponseIndicatesFrequencyLimit 通过响应体文案识别「请求频率/速率
// 限制」类 429 —— 它与滚动窗口的额度消耗无关，重试即可能成功，不该按额度
// 耗尽冷却到窗口结束。命中频控文案且不含任何额度类文案才算频控。
func CnProviderResponseIndicatesFrequencyLimit(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	s := strings.ToLower(string(body))
	matched := false
	for _, marker := range CnFrequencyLimitMarkers {
		if strings.Contains(s, marker) {
			matched = true
			break
		}
	}
	if !matched {
		return false
	}
	for _, marker := range CnQuotaExhaustionMarkers {
		if strings.Contains(s, marker) {
			return false
		}
	}
	return true
}

// cnProviderQuotaSnapshotNearExhausted 判断 Coding Plan 账号的滚动窗口用量快照
// 是否已接近耗尽（任一窗口 >= percent）。快照完全缺失（额度探测还没跑过或
// 解析失败）时返回 true：此时无法证明 429 与额度无关，保守沿用窗口冷却。
func CnProviderQuotaSnapshotNearExhausted(account *Account, percent float64) bool {
	if account == nil || len(account.Extra) == 0 {
		return true
	}
	provider := account.Platform
	suffixes := []string{CnExtraSuffix5hUsed, CnExtraSuffixWeeklyUsed}
	if CnQuotaHasMonthlyWindow(provider) {
		suffixes = append(suffixes, CnExtraSuffixMonthlyUsed)
	}
	seen := false
	for _, suffix := range suffixes {
		raw, ok := account.Extra[CnExtraKey(provider, suffix)]
		if !ok {
			continue
		}
		seen = true
		if SchedulingPercentValue(raw) >= percent {
			return true
		}
	}
	return !seen
}

// cnBalanceCheckCooldown 返回余额类冷却时长（= 2× 余额检测周期，默认周期 10 分钟）。
func CnBalanceCheckCooldown(cfg *config.Config) time.Duration {
	minutes := 10
	if cfg != nil {
		if cfgMin := cfg.Gateway.CNProviders.BalanceCheckIntervalMinutes; cfgMin > 0 {
			minutes = cfgMin
		}
	}
	cooldown := time.Duration(minutes) * time.Minute * 2
	if cooldown < time.Minute {
		cooldown = 10 * time.Minute
	}
	return cooldown
}

// cnProviderQuotaSnapshotReset 读取 Coding Plan 账号快照中最早一个仍在未来的窗口
// 重置时间（5h / weekly）。429 多数由 5h 滚动窗口触发，取较早的重置点可避免
// 把账号冷却到 weekly 重置（可达数天）的过度停调；如果确是 weekly 窗口耗尽，
// 周期额度探测刷新快照后阈值评估会再次停调到正确的时间点。
// 无快照或均已过期返回 nil。
func CnProviderQuotaSnapshotReset(account *Account, now time.Time) *time.Time {
	if account == nil || len(account.Extra) == 0 {
		return nil
	}
	switch {
	case account.IsOpenCodeGo():
	case account.IsCommandCode():
		// 有充值积分时上游跳过窗口检查，429 与窗口无关。
		if !CommandCodeWindowsBinding(account.Extra) {
			return nil
		}
	case account.IsCNProvider() && account.IsCodingPlan():
	default:
		return nil
	}
	provider := account.Platform
	suffixes := []string{CnExtraSuffix5hReset, CnExtraSuffixWeeklyReset}
	if CnQuotaHasMonthlyWindow(provider) {
		suffixes = append(suffixes, CnExtraSuffixMonthlyReset)
	}
	var earliest *time.Time
	for _, suffix := range suffixes {
		t := ParseSchedulingResetAt(account.Extra[CnExtraKey(provider, suffix)])
		if t == nil || !t.After(now) {
			continue
		}
		if earliest == nil || t.Before(*earliest) {
			earliest = t
		}
	}
	return earliest
}

// commandCodeUsageLimitReason 是窗口用满临时停调的原因前缀，充值后据此只清除这一类停调。
const CommandCodeUsageLimitReason = "command_code_usage_limit"

const CommandCodeSpendLimitReason = "command_code_spend_limit"

const ClinePassLimitReason = "cline_pass_limit"

const ClinePassUnavailableReason = "cline_pass_unavailable"

const ClineCreditsReason = "cline_credits_exhausted"

// clinePassMaxCooldown 限制按快照重置时间冷却的上限（最长的 30 天窗口）。
const ClinePassMaxCooldown = 31 * 24 * time.Hour
