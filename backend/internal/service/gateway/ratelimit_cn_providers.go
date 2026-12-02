package gateway

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	accountprovider "github.com/Wei-Shaw/sub2api/internal/service/account"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	slog "log/slog"
	http "net/http"
	strings "strings"
	time "time"
)

// cnBalanceExtraSuffixLow 标记账号响应过「余额不足」，供余额检测任务区分
// 「确属余额不足」与「尚未探测」。
const cnBalanceExtraSuffixLow = accountprovider.CnBalanceExtraSuffixLow

// cnBalanceLowReasonPrefix 是余额不足临时停调 reason 的稳定前缀。
// 周期余额检测任务据此识别「是我们停调的」并在余额恢复后安全清除——不会误清
// 其他子系统（阈值/限流/401）写入的临时停调。
const CnBalanceLowReasonPrefix = accountprovider.CnBalanceLowReasonPrefix

const KimiConcurrentRequestLimitMessage = accountprovider.KimiConcurrentRequestLimitMessage

const cnConcurrencyLimitReasonPrefix = accountprovider.CnConcurrencyLimitReasonPrefix

func IsCNProviderConcurrencyLimit403(account *svc_contracts.Account, upstreamMsg string) bool {
	return accountprovider.IsCNProviderConcurrencyLimit403(account, upstreamMsg)
}

// cnQuotaExhausted403ErrorType 是 Kimi Coding Plan 配额窗口耗尽的 403 错误类型。
// 与并发限制 403（见 isCNProviderConcurrencyLimit403）不同，这是 5h/weekly
// 窗口耗尽的限流信号：窗口到期后自动恢复，绝不能落入通用 403 升级计数
// （连续 3 次永久 SetError），必须按 429 口径冷却到真实窗口重置点。
const cnQuotaExhausted403ErrorType = accountprovider.CnQuotaExhausted403ErrorType

// cnQuotaExhaustedReasonPrefix 是配额耗尽 403 临时停调 reason 的稳定前缀。
const CnQuotaExhaustedReasonPrefix = accountprovider.CnQuotaExhaustedReasonPrefix

// isCNProviderQuotaExhausted403 识别 CN 供应商配额窗口耗尽的 403。
// 先做廉价的文案子串匹配（usage limit / quota will reset），未命中再解析
// 响应体匹配结构化错误类型（Kimi 的 access_terminated_error），以兼容同族
// 供应商的文案变体。与并发限制文案互斥，两类信号不会误判。
// 仅限 Coding Plan 账号：滚动窗口快照（含重置时间）只有 Coding Plan 账号才有，
// 非 Coding Plan 账号的同类 403 语义不明（可能是需要升级套餐的硬上限），
// 应回退到通用 403 升级逻辑而非无限临时冷却。
func IsCNProviderQuotaExhausted403(account *svc_contracts.Account, responseBody []byte, upstreamMsg string) bool {
	return accountprovider.IsCNProviderQuotaExhausted403(account, responseBody, upstreamMsg)
}

// handleCNProviderQuotaExhausted403 把 CN 供应商配额窗口耗尽的 403 按 429
// 同口径处理：有配额快照时冷却到最早的未来窗口重置点（SetRateLimited，
// 窗口过期后调度自动恢复）；快照缺失（额度探测尚未刷新）时兜底默认 403
// 冷却时长的临时停调，避免过度停调到数天后的窗口。无论哪条路径都不写
// 账号 error 状态。
func (s *RateLimitService) handleCNProviderQuotaExhausted403(
	ctx context.Context,
	account *svc_contracts.Account,
	upstreamMsg string,
) {
	if s.cooldownCNProviderToQuotaSnapshotReset(ctx, account, CnQuotaExhaustedReasonPrefix, "cn_quota_exhausted_rate_limited") != nil {
		return
	}

	// upstreamMsg 由调用方（HandleUpstreamError）从同一响应体提取，此处直接复用；
	// 为空时仅存前缀，保证 reason 稳定可检索。
	reason := CnQuotaExhaustedReasonPrefix
	if msg := strings.TrimSpace(upstreamMsg); msg != "" {
		reason += ": " + msg
	}
	until := time.Now().Add(time.Duration(openAI403CooldownMinutesDefault) * time.Minute)
	s.setCNProviderTempUnschedulable(ctx, account, until, CnQuotaExhaustedReasonPrefix, reason, "cn_quota_exhausted_temp_unschedulable")
}

func (s *RateLimitService) handleCNProviderConcurrencyLimit403(
	ctx context.Context,
	account *svc_contracts.Account,
) {
	s.apply429FallbackRateLimit(ctx, account, cnConcurrencyLimitReasonPrefix)
}

// cnBalanceLowReason 构造余额不足临时停调的 reason（带稳定前缀）。
func CnBalanceLowReason(upstreamMsg string) string {
	return accountprovider.CnBalanceLowReason(upstreamMsg)
}

// cnProviderResponseIndicatesInsufficientBalance 通过响应体文案识别余额不足
// （智谱 payg 无独立余额端点，仅能靠响应文案识别）。
func CnProviderResponseIndicatesInsufficientBalance(body []byte) bool {
	return accountprovider.CnProviderResponseIndicatesInsufficientBalance(body)
}

// cnFrequencyLimitQuotaGuardPercent 是「频率型 429」降级前必须通过的额度护栏：
// 快照里任一窗口用量达到该百分比，就不再按频控处理，仍冷却到窗口重置点。
// 快照最多滞后一个额度探测周期（默认 10 分钟），因此真实耗尽在极端情况下可能
// 被短暂降级成秒级冷却；5 秒后重试仍会拿到 429，下一轮探测刷新快照后自动纠正。
const CnFrequencyLimitQuotaGuardPercent = accountprovider.CnFrequencyLimitQuotaGuardPercent

// cnFrequencyLimitMarkers 是「请求频率/速率限制」类 429 的文案特征（小写比较）。
// 智谱实测文案：「您的账户已达到速率限制，请您控制请求频率」。
var cnFrequencyLimitMarkers = accountprovider.CnFrequencyLimitMarkers

// cnQuotaExhaustionMarkers 是额度耗尽类文案；命中任一即认为 429 与额度有关，
// 绝不降级为短冷却（宁可多停调，也不要把真耗尽当成限频反复重试）。
var cnQuotaExhaustionMarkers = accountprovider.CnQuotaExhaustionMarkers

// cnProviderResponseIndicatesFrequencyLimit 通过响应体文案识别「请求频率/速率
// 限制」类 429 —— 它与滚动窗口的额度消耗无关，重试即可能成功，不该按额度
// 耗尽冷却到窗口结束。命中频控文案且不含任何额度类文案才算频控。
func CnProviderResponseIndicatesFrequencyLimit(body []byte) bool {
	return accountprovider.CnProviderResponseIndicatesFrequencyLimit(body)
}

// cnProviderQuotaSnapshotNearExhausted 判断 Coding Plan 账号的滚动窗口用量快照
// 是否已接近耗尽（任一窗口 >= percent）。快照完全缺失（额度探测还没跑过或
// 解析失败）时返回 true：此时无法证明 429 与额度无关，保守沿用窗口冷却。
func CnProviderQuotaSnapshotNearExhausted(account *svc_contracts.Account, percent float64) bool {
	return accountprovider.CnProviderQuotaSnapshotNearExhausted(account, percent)
}

// handleCNProviderInsufficientBalance 把余额不足标记为可恢复的临时停调：
// 写入 balance_low 快照 + SetTempUnschedulable 一个余额检测周期，
// 由周期任务在余额恢复后清除。返回前已通知调度阻塞。
func (s *RateLimitService) handleCNProviderInsufficientBalance(
	ctx context.Context,
	account *svc_contracts.Account,
	upstreamMsg string,
) {
	msg := CnBalanceLowReason(upstreamMsg)

	if err := s.InternalAccountRepo.UpdateExtra(ctx, account.ID, map[string]any{
		CnExtraKey(account.Platform, cnBalanceExtraSuffixLow): true,
	}); err != nil {
		slog.Warn("cn_balance_low_mark_failed", "account_id", account.ID, "error", err)
	}

	until := time.Now().Add(s.cnBalanceCooldownDuration())
	s.notifyAccountSchedulingBlocked(account, until, "cn_insufficient_balance")
	if err := s.InternalAccountRepo.SetTempUnschedulable(ctx, account.ID, until, msg); err != nil {
		slog.Warn("cn_balance_set_temp_unschedulable_failed", "account_id", account.ID, "error", err)
		return
	}
	slog.Info("cn_provider_insufficient_balance",
		"account_id", account.ID,
		"platform", account.Platform,
		"until", until.UTC(),
	)
}

// cnBalanceCooldownDuration 返回余额不足临时停调的持续时长（= 2× 余额检测周期，
// 默认 20 分钟）。周期任务会在余额恢复后提前清除，故此处只需保证冷却覆盖到下一次
// 周期检测即可。
func (s *RateLimitService) cnBalanceCooldownDuration() time.Duration {
	if s == nil {
		return CnBalanceCheckCooldown(nil)
	}
	return CnBalanceCheckCooldown(s.Cfg)
}

// cnBalanceCheckCooldown 返回余额类冷却时长（= 2× 余额检测周期，默认周期 10 分钟）。
func CnBalanceCheckCooldown(cfg *config.Config) time.Duration {
	return accountprovider.CnBalanceCheckCooldown(cfg)
}

// cnProviderQuotaSnapshotReset 读取 Coding Plan 账号快照中最早一个仍在未来的窗口
// 重置时间（5h / weekly）。429 多数由 5h 滚动窗口触发，取较早的重置点可避免
// 把账号冷却到 weekly 重置（可达数天）的过度停调；如果确是 weekly 窗口耗尽，
// 周期额度探测刷新快照后阈值评估会再次停调到正确的时间点。
// 无快照或均已过期返回 nil。
func CnProviderQuotaSnapshotReset(account *svc_contracts.Account, now time.Time) *time.Time {
	return accountprovider.CnProviderQuotaSnapshotReset(account, now)
}

// cooldownCNProviderToQuotaSnapshotReset 把账号冷却到配额快照中最早的未来窗口
// 重置点（SetRateLimited，窗口过期后调度自动恢复），供 429（OpenCodeGo /
// Coding Plan）与配额耗尽 403 共用。仅在冷却成功持久化后返回非 nil；
// 无快照或写库失败时返回 nil，由调用方落入各自的兜底逻辑（避免写库失败
// 时账号完全失去持久冷却）。
func (s *RateLimitService) cooldownCNProviderToQuotaSnapshotReset(ctx context.Context, account *svc_contracts.Account, reason, logEvent string) *time.Time {
	until := CnProviderQuotaSnapshotReset(account, time.Now())
	if until == nil {
		return nil
	}
	s.notifyAccountSchedulingBlocked(account, *until, reason)
	if err := s.InternalAccountRepo.SetRateLimited(ctx, account.ID, *until); err != nil {
		slog.Warn("rate_limit_set_failed", "account_id", account.ID, "error", err)
		return nil
	}
	slog.Info(logEvent,
		"account_id", account.ID,
		"platform", account.Platform,
		"reset_at", until.UTC(),
	)
	return until
}

// setCNProviderTempUnschedulable 写临时停调（含调度层通知与日志），供 CN 403
// 各分支（并发限制、配额耗尽兜底）共用。告警 key 由 notifyReason 派生，保持
// 各分支既有日志 key 稳定（<prefix>_set_temp_unschedulable_failed）。
func (s *RateLimitService) setCNProviderTempUnschedulable(ctx context.Context, account *svc_contracts.Account, until time.Time, notifyReason, storeReason, logEvent string) {
	s.notifyAccountSchedulingBlocked(account, until, notifyReason)
	if err := s.InternalAccountRepo.SetTempUnschedulable(ctx, account.ID, until, storeReason); err != nil {
		slog.Warn(notifyReason+"_set_temp_unschedulable_failed", "account_id", account.ID, "error", err)
		return
	}
	slog.Info(logEvent,
		"account_id", account.ID,
		"platform", account.Platform,
		"until", until.UTC(),
	)
}

// applyCNProviderReactive429 处理国产供应商的 429 响应。
// 返回 true 表示已处理（调用方应 return），false 表示未命中、继续走默认 429 逻辑。
func (s *RateLimitService) applyCNProviderReactive429(
	ctx context.Context,
	account *svc_contracts.Account,
	headers http.Header,
	responseBody []byte,
) bool {
	if account.IsOpenCodeGo() {
		if s.cooldownCNProviderToQuotaSnapshotReset(ctx, account, "429", "opencode_go_rate_limited") != nil {
			return true
		}
		if resetAt := svc_contracts.ParseOpenAIRateLimitResetTime(responseBody); resetAt != nil {
			resetTime := time.Unix(*resetAt, 0)
			s.notifyAccountSchedulingBlocked(account, resetTime, "429")
			if err := s.InternalAccountRepo.SetRateLimited(ctx, account.ID, resetTime); err != nil {
				slog.Warn("rate_limit_set_failed", "account_id", account.ID, "error", err)
				return true
			}
			slog.Info("opencode_go_rate_limited",
				"account_id", account.ID,
				"platform", account.Platform,
				"reset_at", resetTime,
			)
			return true
		}
		return false
	}
	if !account.IsCNProvider() {
		return false
	}
	// 1) 余额不足文案：可恢复临时停调（含智谱 payg 这类无余额端点的场景）。
	if CnProviderResponseIndicatesInsufficientBalance(responseBody) {
		s.handleCNProviderInsufficientBalance(ctx, account, svc_contracts.InternalExtractUpstreamErrorMessage(responseBody))
		return true
	}
	// 2) 频率型 429（"速率限制"/"请求频率"）：与滚动窗口额度无关，交给默认 429
	// 兜底使用秒级冷却（管理端可配，默认 5s）。否则一次并发突发会把账号冷却到
	// 5h 窗口结束（实测 1.5~4.8 小时），把「限频」误伤成「额度耗尽」。
	// 护栏：快照显示窗口用量已接近耗尽时不降级，仍按窗口冷却（见
	// cnProviderQuotaSnapshotNearExhausted）。
	if account.IsCodingPlan() &&
		CnProviderResponseIndicatesFrequencyLimit(responseBody) &&
		!CnProviderQuotaSnapshotNearExhausted(account, CnFrequencyLimitQuotaGuardPercent) {
		slog.Info("cn_coding_plan_frequency_429",
			"account_id", account.ID,
			"platform", account.Platform,
			"handling", "short_429_cooldown",
		)
		return false
	}
	// 3) Coding Plan 窗口耗尽：冷却到快照中最早的窗口重置点（见
	// cnProviderQuotaSnapshotReset：429 多由 5h 窗口触发，取较早点避免过度停调）。
	if account.IsCodingPlan() &&
		s.cooldownCNProviderToQuotaSnapshotReset(ctx, account, "429", "cn_coding_plan_rate_limited") != nil {
		return true
	}
	return false
}
