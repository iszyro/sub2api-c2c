package account

import (
	"net/url"
	"strings"
)

const (
	// DefaultClineTestModel 是连接测试的默认模型（按量积分，价格低、长期在售）。
	DefaultClineTestModel = "deepseek/deepseek-v4-flash"
	// DefaultClinePassTestModel 是订阅了 ClinePass 的账号连接测试的默认模型。
	DefaultClinePassTestModel = "cline-pass/glm-5.3-flash"

	ClineAPIHost = "api.cline.bot"

	ClinePassModelPrefix = "cline-pass/"
	ClineFreeModelPrefix = "cline-free/"

	// clinePassRateLimitKey / clineCreditsRateLimitKey 是两个钱包的模型级冷却键：
	// 命中后该钱包的全部模型都不再调度到该账号，另一边不受影响。
	ClinePassRateLimitKey    = "cline:pass"
	ClineCreditsRateLimitKey = "cline:credits"
)

// IsCline 报告账号是否为 Cline 平台账号。
func (a *Account) IsCline() bool {
	return a != nil && a.Platform == PlatformCline
}

// clineWalletRateLimitKey 返回模型所属钱包的冷却键；免费模型不属于任何钱包，返回空串。
func ClineWalletRateLimitKey(model string) string {
	model = strings.ToLower(strings.TrimSpace(model))
	switch {
	case model == "":
		return ""
	case strings.HasPrefix(model, ClinePassModelPrefix):
		return ClinePassRateLimitKey
	case strings.HasPrefix(model, ClineFreeModelPrefix):
		return ""
	default:
		return ClineCreditsRateLimitKey
	}
}

// isOfficialClineHost 报告 URL 是否指向官方 Cline API 主机。
func IsOfficialClineHost(target string) bool {
	parsed, err := url.Parse(strings.TrimSpace(target))
	if err != nil {
		return false
	}
	return strings.EqualFold(parsed.Scheme, "https") && strings.EqualFold(parsed.Hostname(), ClineAPIHost)
}

// clineAccountAPISupported 报告账号能否查询积分余额与 ClinePass 用量：API Key 账号且
// 推理端点指向官方主机。自定义中转的 Key 不发往官方账号接口。
func (a *Account) ClineAccountAPISupported() bool {
	return a.IsCline() && a.Type == AccountTypeAPIKey && IsOfficialClineHost(a.GetOpenAIBaseURL())
}

// clinePassSubscribed 报告最近一次用量探测是否显示账号订阅了 ClinePass（有窗口快照）。

// DefaultCommandCodeTestModel 是管理端连接测试未指定模型时使用的模型（Chat Completions）。

// DefaultCommandCodeProtocolRules 是 Command Code 的内置分流表：Claude 只走 Anthropic；
// GPT 同时支持 Responses 与 Chat Completions（入站同协议直通，其余入站首选 Responses）；
// 其余模型只保证 Chat Completions，是否支持 Responses 以上游模型目录为准。

// IsCommandCode 报告账号是否为 Command Code 平台账号。

// commandCodeExtraSuffixPurchasedCredits 记录充值积分，供阈值停调与 429 冷却判断
// 滚动窗口是否生效。

// commandCodeUsageSupported 报告账号能否查询 Command Code 用量：API Key 账号且推理
// 端点指向官方主机。自定义中转的 Key 不发往官方用量接口。

// commandCodeWindowsBinding 报告账号快照中的滚动 / 月度窗口是否限制调度：
// 有充值积分时上游跳过窗口检查，窗口用满也不会被拒绝。

func (a *Account) ClinePassSubscribed() bool {
	if a == nil || a.Extra == nil {
		return false
	}
	for _, suffix := range []string{CnExtraSuffix5hUsed, CnExtraSuffixWeeklyUsed, CnExtraSuffixMonthlyUsed} {
		if value, ok := a.Extra[CnExtraKey(PlatformCline, suffix)]; ok && value != nil {
			return true
		}
	}
	return false
}

const DefaultCommandCodeTestModel = "deepseek/deepseek-v4-flash"

func DefaultCommandCodeProtocolRules() []ProtocolRule {
	return []ProtocolRule{
		{Pattern: "claude-*", Protocol: APIProtocolAnthropic},
		{Pattern: "gpt-*", Protocol: APIProtocolResponses, Protocols: []string{APIProtocolResponses, APIProtocolChatCompletions}},
	}
}

func (a *Account) IsCommandCode() bool {
	return a != nil && a.Platform == PlatformCommandCode
}

const (
	CommandCodeAPIBase = "https://api.commandcode.ai"

	CommandCodeExtraSuffixPurchasedCredits = "purchased_credits"
)

func (a *Account) CommandCodeUsageSupported() bool {
	return a.IsCommandCode() && a.Type == AccountTypeAPIKey && IsOfficialCommandCodeHost(a.GetOpenAIBaseURL())
}

func CommandCodeWindowsBinding(extra map[string]any) bool {
	purchased, ok := CnParseF64(extra[CnExtraKey(PlatformCommandCode, CommandCodeExtraSuffixPurchasedCredits)])
	return !ok || purchased <= 0
}
