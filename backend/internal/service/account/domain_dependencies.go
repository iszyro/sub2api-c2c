package account

import (
	"github.com/Wei-Shaw/sub2api/internal/domain"
)

const StatusActive = domain.StatusActive
const PlatformAnthropic = domain.PlatformAnthropic
const PlatformOpenAI = domain.PlatformOpenAI
const PlatformGemini = domain.PlatformGemini
const PlatformAntigravity = domain.PlatformAntigravity
const PlatformGrok = domain.PlatformGrok
const PlatformKimi = domain.PlatformKimi
const PlatformZhipu = domain.PlatformZhipu
const PlatformDeepseek = domain.PlatformDeepseek
const PlatformMiniMax = domain.PlatformMiniMax
const PlatformOpenCodeGo = domain.PlatformOpenCodeGo
const PlatformTypeSafe = domain.PlatformTypeSafe
const PlatformCommandCode = domain.PlatformCommandCode
const PlatformCline = domain.PlatformCline
const PlatformComposite = domain.PlatformComposite
const AccountModePayG = domain.AccountModePayG
const AccountModeCoding = domain.AccountModeCoding
const AccountModeZen = domain.AccountModeZen
const AccountModeGo = domain.AccountModeGo
const APIProtocolChatCompletions = domain.APIProtocolChatCompletions
const APIProtocolAnthropic = domain.APIProtocolAnthropic
const APIProtocolResponses = domain.APIProtocolResponses
const APIProtocolAdaptive = domain.APIProtocolAdaptive
const DefaultKimiPayGBaseURL = "https://api.moonshot.cn/v1"
const DefaultKimiCodingBaseURL = "https://api.kimi.com/coding/v1"
const DefaultZhipuPayGBaseURL = "https://open.bigmodel.cn/api/paas/v4"
const DefaultZhipuCodingBaseURL = "https://open.bigmodel.cn/api/coding/paas/v4"
const DefaultDeepseekBaseURL = "https://api.deepseek.com"
const DefaultMiniMaxBaseURL = "https://api.minimaxi.com/v1"
const DefaultOpenCodeGoBaseURL = "https://opencode.ai/zen/go/v1"
const DefaultOpenCodeZenBaseURL = "https://opencode.ai/zen/v1"
const DefaultCommandCodeBaseURL = "https://api.commandcode.ai/provider/v1"
const DefaultClineBaseURL = "https://api.cline.bot/api/v1"
const DefaultKimiPayGAnthropicBaseURL = "https://api.moonshot.cn/anthropic"
const DefaultKimiCodingAnthropicBaseURL = "https://api.kimi.com/coding"
const DefaultZhipuAnthropicBaseURL = "https://open.bigmodel.cn/api/anthropic"
const DefaultDeepseekAnthropicBaseURL = "https://api.deepseek.com/anthropic"
const DefaultMiniMaxAnthropicBaseURL = "https://api.minimaxi.com/anthropic"
const DefaultOpenCodeGoAnthropicBaseURL = "https://opencode.ai/zen/go"
const DefaultOpenCodeZenAnthropicBaseURL = "https://opencode.ai/zen"
const DefaultCommandCodeAnthropicBaseURL = "https://api.commandcode.ai/provider"

func IsCNProvider(platform string) bool {
	return domain.IsCNProviderPlatform(platform)
}

func IsOpenCodeGo(platform string) bool {
	return platform == PlatformOpenCodeGo
}

func IsMultiProtocolAPIKeyProvider(platform string) bool {
	return LookupProviderProfile(platform) != nil
}

var AllowedSchedulingThresholdPlatforms = []string{
	PlatformOpenAI,
	PlatformAnthropic,
	PlatformGrok,
	PlatformKimi,
	PlatformZhipu,
	PlatformMiniMax,
	PlatformOpenCodeGo,
	PlatformCommandCode,
}

const AccountTypeOAuth = domain.AccountTypeOAuth
const AccountTypeSetupToken = domain.AccountTypeSetupToken
const AccountTypeAPIKey = domain.AccountTypeAPIKey
const AccountTypeUpstream = domain.AccountTypeUpstream
const AccountTypeBedrock = domain.AccountTypeBedrock
const AccountTypeServiceAccount = domain.AccountTypeServiceAccount
const SubscriptionTypeSubscription = domain.SubscriptionTypeSubscription
const QuotaDimensionGlobal = "global"
