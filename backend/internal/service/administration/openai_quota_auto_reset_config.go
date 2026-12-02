package administration

import (
	json "encoding/json"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	http "net/http"
	strconv "strconv"
	strings "strings"
)

// normalizeOpenAIAutoResetCreditExtra 校验管理请求中的配置并剥离服务运行态。
// enabled=true 时补齐两个 100% 默认阈值；关闭时保留已设置阈值，方便再次开启。
func NormalizeOpenAIAutoResetCreditExtra(platform, accountType string, isShadow bool, extra map[string]any) (map[string]any, error) {
	if extra == nil {
		return nil, nil
	}
	normalized := CloneOpenAIAutoResetExtra(extra)
	delete(normalized, svc_contracts.OpenAIAutoResetCreditStateExtraKey)

	_, hasEnabled := normalized[svc_contracts.OpenAIAutoResetCreditEnabledExtraKey]
	_, has5h := normalized[svc_contracts.OpenAIAutoResetCredit5hThresholdExtraKey]
	_, has7d := normalized[svc_contracts.OpenAIAutoResetCredit7dThresholdExtraKey]
	if !hasEnabled && !has5h && !has7d {
		return normalized, nil
	}
	if platform != svc_contracts.PlatformOpenAI || accountType != svc_contracts.AccountTypeOAuth || isShadow {
		return nil, infraerrors.New(http.StatusBadRequest, "OPENAI_AUTO_RESET_CREDIT_ACCOUNT_INVALID", "automatic reset credits are only supported for OpenAI OAuth parent accounts")
	}

	enabled := false
	if hasEnabled {
		value, ok := normalized[svc_contracts.OpenAIAutoResetCreditEnabledExtraKey].(bool)
		if !ok {
			return nil, infraerrors.New(http.StatusBadRequest, "OPENAI_AUTO_RESET_CREDIT_ENABLED_INVALID", "auto_reset_credit_enabled must be a boolean")
		}
		enabled = value
	}
	for key, present := range map[string]bool{
		svc_contracts.OpenAIAutoResetCredit5hThresholdExtraKey: has5h,
		svc_contracts.OpenAIAutoResetCredit7dThresholdExtraKey: has7d,
	} {
		if !present {
			if enabled {
				normalized[key] = svc_contracts.OpenAIAutoResetCreditDefaultThreshold
			}
			continue
		}
		value, ok := parseOpenAIAutoResetThreshold(normalized[key])
		if !ok || !svc_contracts.IsValidOpenAIAutoResetThreshold(value) {
			return nil, infraerrors.Newf(http.StatusBadRequest, "OPENAI_AUTO_RESET_CREDIT_THRESHOLD_INVALID", "%s must be between 0.001 and 1.0", key)
		}
		normalized[key] = value
	}
	return normalized, nil
}

func stripOpenAIAutoResetCreditManagedExtra(extra map[string]any, stripConfig bool) map[string]any {
	if extra == nil {
		return nil
	}
	delete(extra, svc_contracts.OpenAIAutoResetCreditStateExtraKey)
	if stripConfig {
		delete(extra, svc_contracts.OpenAIAutoResetCreditEnabledExtraKey)
		delete(extra, svc_contracts.OpenAIAutoResetCredit5hThresholdExtraKey)
		delete(extra, svc_contracts.OpenAIAutoResetCredit7dThresholdExtraKey)
	}
	return extra
}

func parseOpenAIAutoResetThreshold(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case json.Number:
		parsed, err := typed.Float64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}

func CloneOpenAIAutoResetExtra(source map[string]any) map[string]any {
	if source == nil {
		return nil
	}
	cloned := make(map[string]any, len(source))
	for key, value := range source {
		cloned[key] = value
	}
	return cloned
}
