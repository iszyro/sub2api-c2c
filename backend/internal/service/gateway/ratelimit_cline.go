package gateway

import (
	context "context"
	accountprovider "github.com/Wei-Shaw/sub2api/internal/service/account"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gjson "github.com/tidwall/gjson"
	slog "log/slog"
	http "net/http"
	regexp "regexp"
	strings "strings"
	time "time"
)

type ClineErrorKind int

const (
	ClineErrorNone ClineErrorKind = iota
	// clineCreditsExhausted 积分不足：冷却积分钱包，用量探测发现余额恢复后解除。
	ClineCreditsExhausted
	// clineSpendLimit 组织花费上限：冷却后由下一次请求重新确认。
	ClineSpendLimit
	// clineInferenceCap 推理额度上限：归属由请求模型所在的钱包决定。
	ClineInferenceCap
	// clinePassLimit ClinePass 用量上限：冷却到对应窗口的重置时间。
	ClinePassLimit
	// clinePassUnavailable 没有可用的 ClinePass 订阅（未订阅或组织账户）。
	ClinePassUnavailable
	// clineFreeModelLimit 免费模型的每日额度：只限当前模型。
	ClineFreeModelLimit
)

const (
	ClinePassLimitReason       = accountprovider.ClinePassLimitReason
	ClinePassUnavailableReason = accountprovider.ClinePassUnavailableReason
	ClineSpendLimitReason      = "cline_spend_limit"
	ClineInferenceCapReason    = "cline_inference_cap"
	ClineFreeModelLimitReason  = "cline_free_model_limit"
	ClineCreditsReason         = accountprovider.ClineCreditsReason

	// clineLimitRecheck 是无法得知重置时间时的冷却：到期后由下一次请求重新确认
	// （管理员可能调高上限、订阅可能续费、滚动窗口逐步释放）。
	ClineLimitRecheck = time.Hour
	// ClinePass 7 天 / 30 天窗口没有用量快照时的冷却：窗口滚动释放，时间点无从得知，
	// 冷却较长但远短于窗口，由下一次请求或用量探测重新确认。
	ClinePassWeeklyRecheck  = 6 * time.Hour
	ClinePassMonthlyRecheck = 24 * time.Hour
	// clinePassMaxCooldown 限制按快照重置时间冷却的上限（最长的 30 天窗口）。
	clinePassMaxCooldown = accountprovider.ClinePassMaxCooldown
	// clineFreeModelMaxCooldown 是从免费模型文案解析出的重置时长上限（每日额度）。
	clineFreeModelMaxCooldown = 25 * time.Hour
)

var (
	// clinePassLimitPattern 与 Cline 客户端的判定一致："you have reached your" 开头、
	// "please try again later." 结尾，中间含 "clinepass limit"。
	clinePassLimitPattern = regexp.MustCompile(`(?is)you have reached your(.*?)clinepass limit.*?please try again later\.`)
	clineTryAgainPattern  = regexp.MustCompile(`(?i)\btry\s+again\s+in\s+`)
)

// parseClineError 返回错误分类与命中的限额消息，后者用于解析窗口和重试时间。
func ParseClineError(body []byte) (ClineErrorKind, string) {
	if !gjson.ValidBytes(body) {
		return ClineErrorNone, ""
	}
	err := gjson.GetBytes(body, "error")
	if !err.IsObject() {
		return ClineErrorNone, ""
	}
	if code := err.Get("code"); code.Type == gjson.String {
		if kind := classifyClineErrorCode(code.String()); kind != ClineErrorNone {
			return kind, ""
		}
	}
	// 官方客户端也识别 details.code 中的组织花费上限。
	if code := err.Get("details.code"); code.Type == gjson.String && classifyClineErrorCode(code.String()) == ClineSpendLimit {
		return ClineSpendLimit, ""
	}
	for _, path := range []string{"message", "details.message"} {
		message := err.Get(path)
		if message.Type != gjson.String {
			continue
		}
		if kind := classifyClineLimitMessage(message.String()); kind != ClineErrorNone {
			return kind, message.String()
		}
	}
	return ClineErrorNone, ""
}

func classifyClineErrorCode(code string) ClineErrorKind {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "insufficient_credits":
		return ClineCreditsExhausted
	case "spend_limit_exceeded":
		return ClineSpendLimit
	case "inference_cap_error":
		return ClineInferenceCap
	default:
		return ClineErrorNone
	}
}

func classifyClineLimitMessage(message string) ClineErrorKind {
	text := strings.ToLower(message)
	switch {
	case strings.Contains(text, "organization accounts cannot use individual model inference subscriptions"),
		strings.Contains(text, "the user is not subscribed to required model plan"):
		return ClinePassUnavailable
	case strings.Contains(text, "free limit reached on model"):
		return ClineFreeModelLimit
	case clinePassLimitPattern.MatchString(message):
		return ClinePassLimit
	default:
		return ClineErrorNone
	}
}

// clineErrorWallet 返回错误本身指明的钱包冷却键，用于请求模型未知的情况。
func clineErrorWallet(kind ClineErrorKind) string {
	switch kind {
	case ClinePassLimit, ClinePassUnavailable, ClineInferenceCap:
		return ClinePassRateLimitKey
	case ClineCreditsExhausted, ClineSpendLimit:
		return ClineCreditsRateLimitKey
	default:
		return ""
	}
}

// clinePassWindow 返回 ClinePass 超限文案所指的窗口（5h / weekly / monthly）。
func ClinePassWindow(body []byte) string {
	match := clinePassLimitPattern.FindSubmatch(body)
	if match == nil {
		return "5h"
	}
	window := strings.ToLower(string(match[1]))
	switch {
	case strings.Contains(window, "month"):
		return "monthly"
	case strings.Contains(window, "week"):
		return "weekly"
	default:
		return "5h"
	}
}

// clinePassLimitCooldown 冷却到用量快照中该窗口的重置时间；没有可用快照时按窗口估计。
func ClinePassLimitCooldown(account *svc_contracts.Account, window string, now time.Time) time.Duration {
	if account != nil && account.Extra != nil {
		resetKey := map[string]string{
			"5h":      CnExtraSuffix5hReset,
			"weekly":  CnExtraSuffixWeeklyReset,
			"monthly": cnExtraSuffixMonthlyReset,
		}[window]
		if resetAt := parseSchedulingResetAt(account.Extra[CnExtraKey(svc_contracts.PlatformCline, resetKey)]); resetAt != nil {
			if wait := resetAt.Sub(now); wait > 0 && wait <= clinePassMaxCooldown {
				return wait
			}
		}
	}
	switch window {
	case "monthly":
		return ClinePassMonthlyRecheck
	case "weekly":
		return ClinePassWeeklyRecheck
	default:
		return ClineLimitRecheck
	}
}

// clineFreeModelResetAfter 解析 "try again in 3h 20m"；无法解析或超出上限时返回 0。
func ClineFreeModelResetAfter(body []byte) time.Duration {
	text := string(body)
	loc := clineTryAgainPattern.FindStringIndex(text)
	if loc == nil {
		return 0
	}
	after := svc_contracts.ParseOpenCodeGoUsageLimitResetDuration("resets in " + text[loc[1]:])
	if after <= 0 || after > clineFreeModelMaxCooldown {
		return 0
	}
	return after
}

// handleClineError 处理已识别的 Cline 上游错误：冷却对应钱包（或免费模型本身），不停
// 整个账号。handled=false 时由调用方继续走默认逻辑。
func (s *RateLimitService) handleClineError(
	ctx context.Context,
	account *svc_contracts.Account,
	statusCode int,
	responseBody []byte,
	upstreamMsg string,
) bool {
	kind, limitMessage := ParseClineError(responseBody)
	if kind == ClineErrorNone && statusCode == http.StatusPaymentRequired {
		// 402 只会来自积分不足（ClinePass 超限走 429 等其他状态码）。
		kind = ClineCreditsExhausted
	}
	if kind == ClineErrorNone {
		return false
	}
	now := time.Now()
	modelKey := modelRateLimitKeyForUpstreamModelNotFound(ctx, account, tempUnschedulableModel(ctx, nil))

	scope := modelKey
	if kind != ClineFreeModelLimit {
		if scope = ClineWalletRateLimitKey(modelKey); scope == "" {
			scope = clineErrorWallet(kind)
		}
	}
	if scope == "" {
		return false
	}

	var cooldown time.Duration
	var reason string
	switch kind {
	case ClineCreditsExhausted:
		cooldown, reason = s.cnBalanceCooldownDuration(), ClineCreditsReason
	case ClineSpendLimit:
		cooldown, reason = ClineLimitRecheck, ClineSpendLimitReason
	case ClineInferenceCap:
		cooldown, reason = ClineLimitRecheck, ClineInferenceCapReason
		if scope == ClinePassRateLimitKey {
			cooldown = ClinePassLimitCooldown(account, "5h", now)
		}
	case ClinePassLimit:
		cooldown, reason = ClinePassLimitCooldown(account, ClinePassWindow([]byte(limitMessage)), now), ClinePassLimitReason
	case ClinePassUnavailable:
		cooldown, reason = ClineLimitRecheck, ClinePassUnavailableReason
	case ClineFreeModelLimit:
		cooldown, reason = ClineFreeModelResetAfter([]byte(limitMessage)), ClineFreeModelLimitReason
		if cooldown <= 0 {
			cooldown = ClineLimitRecheck
		}
	}
	until := now.Add(cooldown)
	if msg := strings.TrimSpace(upstreamMsg); msg != "" {
		reason += ": " + msg
	}

	SetAccountModelRateLimitSnapshot(account, scope, until, reason, now)
	if err := s.InternalAccountRepo.SetModelRateLimit(ctx, account.ID, scope, until, reason); err != nil {
		slog.Warn("cline_limit_set_failed", "account_id", account.ID, "scope", scope, "error", err)
		return false
	}
	slog.Info("cline_limit", "account_id", account.ID, "scope", scope, "model", modelKey,
		"status_code", statusCode, "until", until.UTC())
	return true
}
