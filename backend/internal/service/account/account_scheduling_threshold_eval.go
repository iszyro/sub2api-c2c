package account

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"
)

// AccountSchedulingThresholdDecision captures the pure pause decision for one account.
type AccountSchedulingThresholdDecision struct {
	ShouldPause      bool
	Platform         string
	Window           string
	Scope            string
	ThresholdPercent int
	UsedPercent      float64
	Until            *time.Time
}

type AccountSchedulingThresholdCandidate struct {
	window      string
	scope       string
	usedPercent float64
	until       *time.Time
}

const AccountSchedulingThresholdCredentialKey = "account_scheduling_threshold"

// EvaluateAccountSchedulingThreshold evaluates whether an account should be paused
// based on the current per-platform scheduling threshold snapshot.
func EvaluateAccountSchedulingThreshold(account *Account, thresholds map[string]int, now time.Time) AccountSchedulingThresholdDecision {
	decision := AccountSchedulingThresholdDecision{}
	if account == nil {
		return decision
	}

	decision.Platform = strings.ToLower(strings.TrimSpace(account.Platform))
	if decision.Platform == "" {
		return decision
	}
	if !IsAllowedSchedulingThresholdPlatform(decision.Platform) {
		return decision
	}

	threshold, ok := ResolveEffectiveAccountSchedulingThreshold(account, thresholds, decision.Platform)
	decision.ThresholdPercent = threshold
	if !ok || threshold >= 100 {
		return decision
	}

	var winner *AccountSchedulingThresholdCandidate
	switch decision.Platform {
	case PlatformOpenAI:
		winner = PickLatestResetSchedulingCandidate(OpenAIThresholdCandidates(account, now), threshold, now)
	case PlatformAnthropic:
		winner = PickLatestResetSchedulingCandidate(AnthropicThresholdCandidates(account), threshold, now)
	case PlatformGrok:
		winner = PickLatestResetSchedulingCandidate(GrokThresholdCandidates(account), threshold, now)
	case PlatformKimi, PlatformZhipu, PlatformMiniMax, PlatformOpenCodeGo, PlatformCommandCode:
		winner = PickLatestResetSchedulingCandidate(CnProviderThresholdCandidates(account, decision.Platform), threshold, now)
	default:
		return decision
	}

	if winner == nil {
		return decision
	}

	decision.ShouldPause = true
	decision.Window = winner.window
	decision.Scope = winner.scope
	decision.UsedPercent = winner.usedPercent
	decision.Until = winner.until
	return decision
}

func EvaluateAnthropicFableSchedulingThreshold(account *Account, thresholds map[string]int, now time.Time) AccountSchedulingThresholdDecision {
	decision := AccountSchedulingThresholdDecision{}
	if account == nil || !strings.EqualFold(strings.TrimSpace(account.Platform), PlatformAnthropic) {
		return decision
	}

	decision.Platform = PlatformAnthropic
	threshold, ok := ResolveEffectiveAccountSchedulingThreshold(account, thresholds, PlatformAnthropic)
	decision.ThresholdPercent = threshold
	if !ok || threshold >= 100 {
		return decision
	}

	candidate := AnthropicFableThresholdCandidate(account)
	if !CandidateMatchesThreshold(candidate, threshold, now) {
		return decision
	}

	decision.ShouldPause = true
	decision.Window = candidate.window
	decision.Scope = candidate.scope
	decision.UsedPercent = candidate.usedPercent
	decision.Until = candidate.until
	return decision
}

func IsAllowedSchedulingThresholdPlatform(platform string) bool {
	for _, allowed := range AllowedSchedulingThresholdPlatforms {
		if platform == allowed {
			return true
		}
	}
	return false
}

func ResolveEffectiveAccountSchedulingThreshold(account *Account, thresholds map[string]int, platform string) (int, bool) {
	if account != nil {
		if threshold, ok := AccountSchedulingThresholdOverride(account); ok {
			return threshold, true
		}
	}
	return LookupAccountSchedulingThreshold(thresholds, platform)
}

func AccountSchedulingThresholdOverride(account *Account) (int, bool) {
	if account == nil || len(account.Credentials) == 0 {
		return 0, false
	}
	raw, ok := account.Credentials[AccountSchedulingThresholdCredentialKey]
	if !ok {
		return 0, false
	}
	return ParseAccountSchedulingThresholdValue(raw)
}

func ParseAccountSchedulingThresholdValue(raw any) (int, bool) {
	var value int
	switch v := raw.(type) {
	case int:
		value = v
	case int64:
		value = int(v)
	case float64:
		value = int(math.Round(v))
	case float32:
		value = int(math.Round(float64(v)))
	case json.Number:
		parsed, err := v.Float64()
		if err != nil {
			return 0, false
		}
		value = int(math.Round(parsed))
	case string:
		raw := strings.TrimSpace(v)
		parsed, err := strconv.Atoi(raw)
		if err == nil {
			value = parsed
			break
		}
		parsedFloat, floatErr := strconv.ParseFloat(raw, 64)
		if floatErr != nil {
			return 0, false
		}
		value = int(math.Round(parsedFloat))
	default:
		return 0, false
	}
	if value < 1 || value > 100 {
		return 0, false
	}
	return value, true
}

func LookupAccountSchedulingThreshold(thresholds map[string]int, platform string) (int, bool) {
	if len(thresholds) == 0 {
		return 0, false
	}
	value, ok := thresholds[platform]
	return value, ok
}

func OpenAIThresholdCandidates(account *Account, now time.Time) []*AccountSchedulingThresholdCandidate {
	if account == nil {
		return nil
	}
	if !OpenAICodexSnapshotIdentityTrusted(account) {
		return nil
	}
	return []*AccountSchedulingThresholdCandidate{
		OpenAIThresholdCandidate(account.Extra, "5h", now),
		OpenAIThresholdCandidate(account.Extra, "7d", now),
	}
}

func OpenAICodexSnapshotIdentityTrusted(account *Account) bool {
	if account == nil || !account.IsOpenAIOAuth() || len(account.Extra) == 0 {
		return true
	}

	if IdentityValuesConflict(
		FirstStringValue(account.Credentials, "email"),
		FirstStringValue(account.Extra, "email", "email_address"),
	) {
		return false
	}
	if IdentityValuesConflict(
		FirstStringValue(account.Credentials, "chatgpt_account_id"),
		FirstStringValue(account.Extra, "chatgpt_account_id", "account_id"),
	) {
		return false
	}
	if IdentityValuesConflict(
		FirstStringValue(account.Credentials, "workspace_id", "chatgpt_workspace_id", "organization_id", "org_id"),
		FirstStringValue(account.Extra, "workspace_id", "chatgpt_workspace_id", "organization_id", "org_id"),
	) {
		return false
	}
	return true
}

func IdentityValuesConflict(left, right string) bool {
	left = strings.TrimSpace(left)
	right = strings.TrimSpace(right)
	return left != "" && right != "" && !strings.EqualFold(left, right)
}

// firstStringValue returns the first non-empty string among the given map keys.
// Used by OpenAI codex snapshot identity matching for scheduling thresholds.
func FirstStringValue(values map[string]any, keys ...string) string {
	if len(values) == 0 {
		return ""
	}
	for _, key := range keys {
		raw, ok := values[key]
		if !ok || raw == nil {
			continue
		}
		switch typed := raw.(type) {
		case string:
			if v := strings.TrimSpace(typed); v != "" {
				return v
			}
		default:
			if v := strings.TrimSpace(StringValue(raw)); v != "" {
				return v
			}
		}
	}
	return ""
}

func OpenAIThresholdCandidate(extra map[string]any, window string, now time.Time) *AccountSchedulingThresholdCandidate {
	if len(extra) == 0 {
		return nil
	}

	var (
		usedPercentKey string
		resetAtKey     string
	)
	switch window {
	case "5h":
		usedPercentKey = "codex_5h_used_percent"
		resetAtKey = "codex_5h_reset_at"
	case "7d":
		usedPercentKey = "codex_7d_used_percent"
		resetAtKey = "codex_7d_reset_at"
	default:
		return nil
	}

	usedPercent, ok := extra[usedPercentKey]
	if !ok {
		return nil
	}
	if OpenAIQuotaWindowReset(extra, window, now) || (OpenAICodexSnapshotStaleForPause(extra, now) && !OpenAIQuotaWindowResetPending(extra, window, now)) {
		return nil
	}
	until := ParseSchedulingResetAt(extra[resetAtKey])
	if until == nil {
		if resetAt, ok := OpenAICodexWindowResetAt(extra, window); ok {
			until = &resetAt
		}
	}
	return &AccountSchedulingThresholdCandidate{
		window:      window,
		usedPercent: SchedulingPercentValue(usedPercent),
		until:       until,
	}
}

func AnthropicThresholdCandidates(account *Account) []*AccountSchedulingThresholdCandidate {
	if account == nil {
		return nil
	}

	var candidates []*AccountSchedulingThresholdCandidate
	if usedPercent := UtilizationAsPercent(account.Extra["session_window_utilization"]); usedPercent > 0 {
		candidates = append(candidates, &AccountSchedulingThresholdCandidate{
			window:      "5h",
			usedPercent: usedPercent,
			until:       CloneTimePtr(account.SessionWindowEnd),
		})
	}
	if usedPercent := UtilizationAsPercent(account.Extra["passive_usage_7d_utilization"]); usedPercent > 0 {
		candidates = append(candidates, &AccountSchedulingThresholdCandidate{
			window:      "7d",
			usedPercent: usedPercent,
			until:       ParseSchedulingResetAt(account.Extra["passive_usage_7d_reset"]),
		})
	}
	return candidates
}

func AnthropicFableThresholdCandidate(account *Account) *AccountSchedulingThresholdCandidate {
	if account == nil {
		return nil
	}
	usedPercent := UtilizationAsPercent(account.Extra["passive_usage_7d_oi_utilization"])
	if usedPercent <= 0 {
		return nil
	}
	return &AccountSchedulingThresholdCandidate{
		window:      "7d_oi",
		scope:       AnthropicFableRateLimitKey,
		usedPercent: usedPercent,
		until:       ParseSchedulingResetAt(account.Extra["passive_usage_7d_oi_reset"]),
	}
}

// grokThresholdCandidates uses only header-projected
// grok_sched_utilization / grok_sched_reset_at (rolling quota window, reset
// capped at ~25h when written). Official billing 7d/30d windows are not used
// for auto-pause here.
func GrokThresholdCandidates(account *Account) []*AccountSchedulingThresholdCandidate {
	if account == nil {
		return nil
	}
	return []*AccountSchedulingThresholdCandidate{
		{
			window:      "quota",
			scope:       "grok",
			usedPercent: SchedulingPercentValue(account.Extra["grok_sched_utilization"]),
			until:       ParseSchedulingResetAt(account.Extra["grok_sched_reset_at"]),
		},
	}
}

// cnProviderThresholdCandidates 读取国产供应商 Coding Plan、OpenCode Go 与 Command Code
// 账号的 5h / weekly（及月度）窗口用量快照（由 CNProviderQuotaService 写入 account.Extra，
// 键形如 <provider>_5h_used_percent / <provider>_weekly_reset_at）。payg 账号无此快照，
// 候选为空 → 不触发阈值停调（余额型走余额检测）。与 openai 的快照驱动停调一致：
// 仅当用量超阈值且窗口尚未重置时才停调。
func CnProviderThresholdCandidates(account *Account, provider string) []*AccountSchedulingThresholdCandidate {
	if account == nil || len(account.Extra) == 0 {
		return nil
	}
	if provider == PlatformCommandCode && !CommandCodeWindowsBinding(account.Extra) {
		return nil
	}
	candidates := []*AccountSchedulingThresholdCandidate{
		CnThresholdCandidate(account.Extra, provider, "5h"),
		CnThresholdCandidate(account.Extra, provider, "weekly"),
	}
	if CnQuotaHasMonthlyWindow(provider) {
		candidates = append(candidates, CnThresholdCandidate(account.Extra, provider, "monthly"))
	}
	return candidates
}

// cnQuotaHasMonthlyWindow 报告供应商的额度快照是否含月度窗口（OpenCode Go、Command Code）。
func CnQuotaHasMonthlyWindow(provider string) bool {
	return provider == PlatformOpenCodeGo || provider == PlatformCommandCode
}

func CnThresholdCandidate(extra map[string]any, provider, window string) *AccountSchedulingThresholdCandidate {
	var usedKey, resetKey string
	switch window {
	case "5h":
		usedKey = CnExtraKey(provider, CnExtraSuffix5hUsed)
		resetKey = CnExtraKey(provider, CnExtraSuffix5hReset)
	case "weekly":
		usedKey = CnExtraKey(provider, CnExtraSuffixWeeklyUsed)
		resetKey = CnExtraKey(provider, CnExtraSuffixWeeklyReset)
	case "monthly":
		usedKey = CnExtraKey(provider, CnExtraSuffixMonthlyUsed)
		resetKey = CnExtraKey(provider, CnExtraSuffixMonthlyReset)
	default:
		return nil
	}
	usedPercent, ok := extra[usedKey]
	if !ok {
		return nil
	}
	return &AccountSchedulingThresholdCandidate{
		window:      window,
		scope:       provider,
		usedPercent: SchedulingPercentValue(usedPercent),
		until:       ParseSchedulingResetAt(extra[resetKey]),
	}
}

func PickLatestResetSchedulingCandidate(candidates []*AccountSchedulingThresholdCandidate, threshold int, now time.Time) *AccountSchedulingThresholdCandidate {
	var winner *AccountSchedulingThresholdCandidate
	for _, candidate := range candidates {
		if !CandidateMatchesThreshold(candidate, threshold, now) {
			continue
		}
		if winner == nil || candidate.until.After(*winner.until) {
			winner = candidate
			continue
		}
		if winner.until.Equal(*candidate.until) && candidate.usedPercent > winner.usedPercent {
			winner = candidate
		}
	}
	return winner
}

func CandidateMatchesThreshold(candidate *AccountSchedulingThresholdCandidate, threshold int, now time.Time) bool {
	if candidate == nil || candidate.until == nil || !candidate.until.After(now) {
		return false
	}
	return candidate.usedPercent >= float64(threshold)
}

func UtilizationAsPercent(raw any) float64 {
	switch v := raw.(type) {
	case float64:
		if v >= 0 && v <= 1 {
			return v * 100
		}
		return v
	case float32:
		value := float64(v)
		if value >= 0 && value <= 1 {
			return value * 100
		}
		return value
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case json.Number:
		value, err := v.Float64()
		if err != nil {
			return 0
		}
		if strings.Contains(v.String(), ".") && value >= 0 && value <= 1 {
			return value * 100
		}
		return value
	case string:
		trimmed := strings.TrimSpace(v)
		value, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return 0
		}
		if strings.Contains(trimmed, ".") && value >= 0 && value <= 1 {
			return value * 100
		}
		return value
	default:
		return 0
	}
}

func SchedulingPercentValue(raw any) float64 {
	switch v := raw.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case json.Number:
		value, err := v.Float64()
		if err != nil {
			return 0
		}
		return value
	case string:
		value, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil {
			return 0
		}
		return value
	default:
		return 0
	}
}

func ParseSchedulingResetAt(raw any) *time.Time {
	switch v := raw.(type) {
	case nil:
		return nil
	case time.Time:
		ts := v
		return &ts
	case *time.Time:
		return CloneTimePtr(v)
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return nil
		}
		ts, err := ParseSchedulingTime(trimmed)
		if err != nil {
			return nil
		}
		return &ts
	case json.Number:
		if value, err := v.Int64(); err == nil && value > 0 {
			ts := time.Unix(value, 0)
			return &ts
		}
		if value, err := v.Float64(); err == nil && value > 0 {
			ts := time.Unix(int64(value), 0)
			return &ts
		}
	case float64:
		if v > 0 {
			ts := time.Unix(int64(v), 0)
			return &ts
		}
	case float32:
		if v > 0 {
			ts := time.Unix(int64(v), 0)
			return &ts
		}
	case int:
		if v > 0 {
			ts := time.Unix(int64(v), 0)
			return &ts
		}
	case int64:
		if v > 0 {
			ts := time.Unix(v, 0)
			return &ts
		}
	}
	return nil
}

func ParseSchedulingTime(raw string) (time.Time, error) {
	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05.000Z",
	}
	for _, format := range formats {
		if ts, err := time.Parse(format, raw); err == nil {
			return ts, nil
		}
	}
	return time.Time{}, strconv.ErrSyntax
}

func CloneTimePtr(src *time.Time) *time.Time {
	if src == nil {
		return nil
	}
	value := *src
	return &value
}
