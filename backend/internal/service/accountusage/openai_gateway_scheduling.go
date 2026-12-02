package accountusage

import (
	context "context"
	json "encoding/json"

	slog "log/slog"

	strconv "strconv"
	strings "strings"
	time "time"

	xai "github.com/Wei-Shaw/sub2api/internal/pkg/xai"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// isOpenAICompatibleAccountEligibleForRequest 判断 OpenAI 兼容账号是否满足本次请求的调度条件。
// 检查内容包括：平台匹配、账号可用性、quota 自动暂停、spark 路由限制、模型支持及端点能力。
//
// 注意：对 spark 影子账号，调用方还须额外调用 parentHealthyForShadow(account, lookup)
// 检查母账号凭据可用性；该检查未内置于本函数，以避免注入 DB 依赖。
func IsOpenAICompatibleAccountEligibleForRequest(ctx context.Context, account *svc_contracts.Account, platform string, requestedModel string, requireCompact bool, requiredCapability svc_contracts.OpenAIEndpointCapability) bool {
	return OpenAICompatibleAccountEligibilityFailureReason(ctx, account, platform, requestedModel, requireCompact, requiredCapability) == ""
}

// openAICompatibleAccountEligibilityFailureReason mirrors the legacy boolean
// eligibility check while naming its first veto point. Load-batch selection uses
// the reason only for server-side no-account diagnostics; the admission behavior
// remains unchanged.
func OpenAICompatibleAccountEligibilityFailureReason(ctx context.Context, account *svc_contracts.Account, platform string, requestedModel string, requireCompact bool, requiredCapability svc_contracts.OpenAIEndpointCapability) string {
	if reason := OpenAICompatibleAccountEligibilityFailureReasonBeforeProfit(ctx, account, platform, requestedModel, requireCompact, requiredCapability); reason != "" {
		return reason
	}
	// 分组利润控制：legacy 引擎的粘性/候选循环与 DB recheck 共用
	// 本判定，任何 fallback 都不能把利润不合格账号重新放回候选。
	if vetoed, reason := svc_contracts.OpenAIProfitControlVetoReason(ctx, account); vetoed {
		return reason
	}
	return ""
}

// isOpenAICompatibleAccountEligibleForRequestBeforeProfit applies every
// ordinary scheduling gate. Legacy selection uses it before classifying the
// profit veto so earlier failures retain their actual reason.
func IsOpenAICompatibleAccountEligibleForRequestBeforeProfit(ctx context.Context, account *svc_contracts.Account, platform string, requestedModel string, requireCompact bool, requiredCapability svc_contracts.OpenAIEndpointCapability) bool {
	return OpenAICompatibleAccountEligibilityFailureReasonBeforeProfit(ctx, account, platform, requestedModel, requireCompact, requiredCapability) == ""
}

func OpenAICompatibleAccountEligibilityFailureReasonBeforeProfit(ctx context.Context, account *svc_contracts.Account, platform string, requestedModel string, requireCompact bool, requiredCapability svc_contracts.OpenAIEndpointCapability) string {
	platform = svc_contracts.NormalizeOpenAICompatiblePlatform(platform)
	if account == nil {
		return "account_nil"
	}
	// account_model composite routes publish an alias that only accounts with an
	// explicit model mapping own. Both scheduler modes (advanced and legacy) must
	// enforce ownership before any priority/sticky/transport consideration; a
	// non-owner would forward the raw public alias and get model_not_found or
	// hit an unrelated same-name upstream model.
	if source, ok := svc_contracts.CompositeRouteSourceFromContext(ctx); ok && source == svc_contracts.CompositeRouteSourceAccount {
		if publicModel, modelOK := svc_contracts.RequestedPublicModelFromContext(ctx); modelOK && !svc_contracts.ExplicitModelMappingClaims(*account, publicModel) {
			return "account_model_not_owned"
		}
	}
	if account.Platform != platform || !account.IsOpenAICompatible() {
		return "platform_mismatch"
	}
	if !account.IsSchedulableForModelWithContext(ctx, requestedModel) {
		if account.IsSchedulable() {
			return "model_rate_limited"
		}
		return "not_schedulable"
	}
	if account.IsOpenAI() {
		if paused, reason := ShouldAutoPauseOpenAIAccountByQuota(ctx, account); paused {
			// Debug level: this fires per-candidate on the scheduling hot path, so Info
			// would amplify into log spam once several accounts cross the threshold.
			slog.Debug("account_auto_paused_by_quota",
				"account_id", account.ID,
				"window", reason.InternalWindow,
				"threshold", reason.Threshold,
				"utilization", reason.InternalUtilization,
			)
			if reason.InternalWindow != "" {
				return "quota_auto_pause_" + reason.InternalWindow
			}
			return "quota_auto_pause"
		}
	}
	if account.IsGrok() {
		if paused, reason := ShouldAutoPauseGrokAccountByQuota(account); paused {
			slog.Debug("grok_account_auto_paused_by_quota",
				"account_id", account.ID,
				"window", reason.InternalWindow,
				"threshold", reason.Threshold,
				"utilization", reason.InternalUtilization,
			)
			if reason.InternalWindow != "" {
				return "quota_auto_pause_" + reason.InternalWindow
			}
			return "quota_auto_pause"
		}
	}
	if requestedModel != "" && !svc_contracts.SupportsOpenAIRequestModel(account, requestedModel, requireCompact) {
		return "model_not_supported"
	}
	if !account.SupportsOpenAIEndpointCapability(requiredCapability) {
		if account.IsGrok() && requiredCapability == OpenAIEndpointCapabilityGrokMediaGeneration {
			_, reason := account.GrokMediaGenerationEligibility()
			slog.Debug("grok_media_account_ineligible", "account_id", account.ID, "reason", reason)
		}
		return "capability_mismatch"
	}
	if requireCompact && svc_contracts.OpenAICompactSupportTier(account) == 0 {
		return "compact_unsupported"
	}
	if vetoed, reason := svc_contracts.OpenAIImageSizeVetoReason(ctx, account); vetoed {
		return reason
	}
	return ""
}

func ShouldAutoPauseGrokAccountByQuota(account *svc_contracts.Account) (bool, svc_contracts.OpenAIQuotaAutoPauseDecision) {
	if account == nil || !account.IsGrok() || account.Type != svc_contracts.AccountTypeOAuth {
		return false, svc_contracts.OpenAIQuotaAutoPauseDecision{}
	}
	snapshot, err := svc_contracts.GrokQuotaSnapshotFromExtra(account.Extra)
	if err != nil || snapshot == nil {
		return false, svc_contracts.OpenAIQuotaAutoPauseDecision{}
	}
	now := time.Now()
	if grokQuotaSnapshotStaleForPause(snapshot, now) {
		return false, svc_contracts.OpenAIQuotaAutoPauseDecision{}
	}
	if grokQuotaRetryAfterActive(snapshot, now) {
		return true, svc_contracts.OpenAIQuotaAutoPauseDecision{InternalWindow: "retry_after", Threshold: 1, InternalUtilization: 1}
	}
	if paused, decision := ShouldAutoPauseGrokQuotaWindow("requests", snapshot.Requests, now); paused {
		return true, decision
	}
	if paused, decision := ShouldAutoPauseGrokQuotaWindow("tokens", snapshot.Tokens, now); paused {
		return true, decision
	}
	return false, svc_contracts.OpenAIQuotaAutoPauseDecision{}
}

func grokQuotaRetryAfterActive(snapshot *xai.QuotaSnapshot, now time.Time) bool {
	if snapshot == nil || snapshot.RetryAfterSeconds == nil || *snapshot.RetryAfterSeconds <= 0 {
		return false
	}
	if strings.TrimSpace(snapshot.UpdatedAt) == "" {
		return true
	}
	updatedAt, err := svc_contracts.ParseTime(snapshot.UpdatedAt)
	if err != nil {
		return true
	}
	retryAfterUntil := updatedAt.Add(time.Duration(*snapshot.RetryAfterSeconds) * time.Second)
	return now.Before(retryAfterUntil)
}

func ShouldAutoPauseGrokQuotaWindow(name string, window *xai.QuotaWindow, now time.Time) (bool, svc_contracts.OpenAIQuotaAutoPauseDecision) {
	if window == nil || window.Limit == nil || window.Remaining == nil || *window.Limit <= 0 {
		return false, svc_contracts.OpenAIQuotaAutoPauseDecision{}
	}
	if window.ResetUnix != nil && *window.ResetUnix > 0 && !now.Before(time.Unix(*window.ResetUnix, 0)) {
		return false, svc_contracts.OpenAIQuotaAutoPauseDecision{}
	}
	utilization := float64(*window.Limit-*window.Remaining) / float64(*window.Limit)
	if *window.Remaining <= 0 || utilization >= 1 {
		return true, svc_contracts.OpenAIQuotaAutoPauseDecision{InternalWindow: name, Threshold: 1, InternalUtilization: utilization}
	}
	return false, svc_contracts.OpenAIQuotaAutoPauseDecision{}
}

func grokQuotaSnapshotStaleForPause(snapshot *xai.QuotaSnapshot, now time.Time) bool {
	if snapshot == nil || strings.TrimSpace(snapshot.UpdatedAt) == "" {
		return false
	}
	updatedAt, err := svc_contracts.ParseTime(snapshot.UpdatedAt)
	if err != nil {
		return false
	}
	return now.Sub(updatedAt) >= openAICodexAutoPauseStaleAfter
}

func ShouldAutoPauseOpenAIAccountByQuota(ctx context.Context, account *svc_contracts.Account) (bool, svc_contracts.OpenAIQuotaAutoPauseDecision) {
	if account == nil || !account.IsOpenAI() {
		return false, svc_contracts.OpenAIQuotaAutoPauseDecision{}
	}
	// 自动用卡有独立阈值：达到消费阈值时必须先退出调度；仅达到普通暂停阈值时，
	// 只有新鲜状态明确存在可用卡才继续放行到消费阈值。
	if config := ResolveOpenAIAutoResetCreditConfig(account); config.Enabled {
		now := time.Now()
		utilization5h, has5h := resolveOpenAIQuotaUtilization(account.Extra, "5h", now)
		utilization7d, has7d := resolveOpenAIQuotaUtilization(account.Extra, "7d", now)
		if has5h && utilization5h >= config.Threshold5h {
			notifyOpenAIAutoResetFromScheduler(account.ID)
			return true, svc_contracts.OpenAIQuotaAutoPauseDecision{InternalWindow: "5h", Threshold: config.Threshold5h, InternalUtilization: utilization5h, InternalReason: "quota_auto_reset_pending_5h"}
		}
		if has7d && utilization7d >= config.Threshold7d {
			notifyOpenAIAutoResetFromScheduler(account.ID)
			return true, svc_contracts.OpenAIQuotaAutoPauseDecision{InternalWindow: "7d", Threshold: config.Threshold7d, InternalUtilization: utilization7d, InternalReason: "quota_auto_reset_pending_7d"}
		}

		disabled5h := resolveAccountExtraBool(account.Extra, "auto_pause_5h_disabled")
		disabled7d := resolveAccountExtraBool(account.Extra, "auto_pause_7d_disabled")
		pause5h, pause7d := resolveOpenAIQuotaAutoPauseThresholds(ctx, account)
		pauseReached5h := !disabled5h && pause5h > 0 && has5h && utilization5h >= pause5h
		pauseReached7d := !disabled7d && pause7d > 0 && has7d && utilization7d >= pause7d
		if pauseReached5h || pauseReached7d {
			state := OpenAIAutoResetStateFromExtra(account.Extra)
			if state != nil && state.Status == OpenAIAutoResetStatusAvailable && state.AvailableCount > 0 && !openAIAutoResetStateStale(state, now) {
				return false, svc_contracts.OpenAIQuotaAutoPauseDecision{}
			}
			notifyOpenAIAutoResetFromScheduler(account.ID)
			if pauseReached5h {
				return true, svc_contracts.OpenAIQuotaAutoPauseDecision{InternalWindow: "5h", Threshold: pause5h, InternalUtilization: utilization5h, InternalReason: "quota_auto_reset_credit_check_5h"}
			}
			return true, svc_contracts.OpenAIQuotaAutoPauseDecision{InternalWindow: "7d", Threshold: pause7d, InternalUtilization: utilization7d, InternalReason: "quota_auto_reset_credit_check_7d"}
		}
	}
	// Per-account explicit-disable flags must take precedence over the global default.
	// Without these, leaving the account threshold blank means "use global default",
	// so an admin has no way to exempt a single account from auto-pause once a global
	// default exists. The disable flag is per-window so an account can opt out of
	// only 5h or only 7d auto-pause.
	disabled5h := resolveAccountExtraBool(account.Extra, "auto_pause_5h_disabled")
	disabled7d := resolveAccountExtraBool(account.Extra, "auto_pause_7d_disabled")
	threshold5h, threshold7d := resolveOpenAIQuotaAutoPauseThresholds(ctx, account)
	now := time.Now()
	if !disabled5h && threshold5h > 0 {
		if utilization, ok := resolveOpenAIQuotaUtilization(account.Extra, "5h", now); ok && utilization >= threshold5h {
			return true, svc_contracts.OpenAIQuotaAutoPauseDecision{InternalWindow: "5h", Threshold: threshold5h, InternalUtilization: utilization}
		}
	}
	if !disabled7d && threshold7d > 0 {
		if utilization, ok := resolveOpenAIQuotaUtilization(account.Extra, "7d", now); ok && utilization >= threshold7d {
			return true, svc_contracts.OpenAIQuotaAutoPauseDecision{InternalWindow: "7d", Threshold: threshold7d, InternalUtilization: utilization}
		}
	}
	return false, svc_contracts.OpenAIQuotaAutoPauseDecision{}
}

// resolveAccountExtraBool reads a bool-like value from account extra, tolerating
// the few shapes JSON unmarshalling may produce (real bool, "true"/"false"
// strings, 0/1 numbers).
func resolveAccountExtraBool(extra map[string]any, key string) bool {
	if len(extra) == 0 {
		return false
	}
	value, ok := extra[key]
	if !ok || value == nil {
		return false
	}
	switch v := value.(type) {
	case bool:
		return v
	case string:
		parsed, err := strconv.ParseBool(strings.TrimSpace(v))
		return err == nil && parsed
	case float64:
		return v != 0
	case float32:
		return v != 0
	case int:
		return v != 0
	case int64:
		return v != 0
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return i != 0
		}
	}
	return false
}

func resolveOpenAIQuotaAutoPauseThresholds(ctx context.Context, account *svc_contracts.Account) (float64, float64) {
	threshold5h, _ := svc_contracts.ResolveAccountExtraNumber(account.Extra, "auto_pause_5h_threshold")
	threshold7d, _ := svc_contracts.ResolveAccountExtraNumber(account.Extra, "auto_pause_7d_threshold")
	threshold5h = svc_contracts.Clamp01(threshold5h)
	threshold7d = svc_contracts.Clamp01(threshold7d)
	if threshold5h > 0 && threshold7d > 0 {
		return threshold5h, threshold7d
	}
	settings := openAIQuotaAutoPauseSettingsFromContext(ctx)
	if threshold5h <= 0 {
		threshold5h = svc_contracts.Clamp01(settings.DefaultThreshold5h)
	}
	if threshold7d <= 0 {
		threshold7d = svc_contracts.Clamp01(settings.DefaultThreshold7d)
	}
	return threshold5h, threshold7d
}

func openAIQuotaAutoPauseSettingsFromContext(ctx context.Context) svc_contracts.OpsOpenAIAccountQuotaAutoPauseSettings {
	if ctx == nil {
		return svc_contracts.OpsOpenAIAccountQuotaAutoPauseSettings{}
	}
	settings, _ := ctx.Value(svc_contracts.OpenAIQuotaAutoPauseCtxKey{}).(svc_contracts.OpsOpenAIAccountQuotaAutoPauseSettings)
	return settings
}
