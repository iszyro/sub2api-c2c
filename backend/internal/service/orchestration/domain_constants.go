package orchestration

import (
	domain "github.com/Wei-Shaw/sub2api/internal/domain"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// 账号接入模式（国产供应商）：按量付费 vs Coding Plan。
const (
	AccountModePayG   = domain.AccountModePayG
	AccountModeCoding = domain.AccountModeCoding
	AccountModeZen    = domain.AccountModeZen
	AccountModeGo     = domain.AccountModeGo
)

// 国产供应商 Anthropic 协议端点的默认 base_url（上游路径为 {base}/v1/messages）。
// 与前端 credentialsBuilder.ts 中的预设保持一致。
const (
	DefaultKimiPayGAnthropicBaseURL   = "https://api.moonshot.cn/anthropic"
	DefaultKimiCodingAnthropicBaseURL = "https://api.kimi.com/coding"
	DefaultZhipuAnthropicBaseURL      = "https://open.bigmodel.cn/api/anthropic"
	DefaultDeepseekAnthropicBaseURL   = "https://api.deepseek.com/anthropic"
	DefaultMiniMaxAnthropicBaseURL    = "https://api.minimaxi.com/anthropic"
	// OpenCode Go Anthropic 基址不含 /v1：nativeAnthropicTargetURL 会再拼 /v1/messages。
	DefaultOpenCodeGoAnthropicBaseURL  = "https://opencode.ai/zen/go"
	DefaultOpenCodeZenAnthropicBaseURL = "https://opencode.ai/zen"
	// Command Code 的 Anthropic 端点为 /provider/v1/messages（Claude 系模型只在此端点提供）。
	DefaultCommandCodeAnthropicBaseURL = "https://api.commandcode.ai/provider"
)

// IsCNProvider 报告 platform 是否为国产 OpenAI 兼容供应商（kimi/zhipu/deepseek/minimax），
// 以平台清单（domain/platforms.go）为准。
func IsCNProvider(platform string) bool {
	return domain.IsCNProviderPlatform(platform)
}

// IsOpenCodeGo 报告 platform 是否为 OpenCode Go 订阅网关。
func IsOpenCodeGo(platform string) bool {
	return platform == svc_contracts.PlatformOpenCodeGo
}

// IsMultiProtocolAPIKeyProvider 报告 platform 是否为多协议 API Key 网关
// （国产供应商 + OpenCode）：走 OpenAI 网关、支持 adaptive 协议分流。
// 归属以 provider profile 登记为准（见 provider_profile.go）。
func IsMultiProtocolAPIKeyProvider(platform string) bool {
	return svc_contracts.LookupProviderProfile(platform) != nil
}
