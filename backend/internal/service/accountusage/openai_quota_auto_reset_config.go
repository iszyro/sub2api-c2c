package accountusage

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// OpenAIAutoResetCreditConfig 是账号级自动用卡配置。阈值采用 0-1 比例，
// 避免后端调度与前端百分比展示混用同一数值语义。
type OpenAIAutoResetCreditConfig struct {
	Enabled     bool
	Threshold5h float64
	Threshold7d float64
}

// ResolveOpenAIAutoResetCreditConfig 只接受 OpenAI OAuth 母账号；历史账号未配置时
// 始终保持关闭，防止升级后产生意外消费。
func ResolveOpenAIAutoResetCreditConfig(account *svc_contracts.Account) OpenAIAutoResetCreditConfig {
	config := OpenAIAutoResetCreditConfig{
		Threshold5h: svc_contracts.OpenAIAutoResetCreditDefaultThreshold,
		Threshold7d: svc_contracts.OpenAIAutoResetCreditDefaultThreshold,
	}
	if !isOpenAIAutoResetCreditAccount(account) || account.Extra == nil {
		return config
	}
	config.Enabled = resolveAccountExtraBool(account.Extra, svc_contracts.OpenAIAutoResetCreditEnabledExtraKey)
	if value, ok := svc_contracts.ResolveAccountExtraNumber(account.Extra, svc_contracts.OpenAIAutoResetCredit5hThresholdExtraKey); ok && svc_contracts.IsValidOpenAIAutoResetThreshold(value) {
		config.Threshold5h = value
	}
	if value, ok := svc_contracts.ResolveAccountExtraNumber(account.Extra, svc_contracts.OpenAIAutoResetCredit7dThresholdExtraKey); ok && svc_contracts.IsValidOpenAIAutoResetThreshold(value) {
		config.Threshold7d = value
	}
	return config
}

func isOpenAIAutoResetCreditAccount(account *svc_contracts.Account) bool {
	return account != nil && account.Platform == svc_contracts.PlatformOpenAI && account.Type == svc_contracts.AccountTypeOAuth && !account.IsShadow()
}
