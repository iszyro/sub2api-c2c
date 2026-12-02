package gateway

import (
	context "context"

	accountdomain "github.com/Wei-Shaw/sub2api/internal/service/account"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	http "net/http"
	time "time"
)

const OpenAIEndpointCapabilityLive = accountdomain.OpenAIEndpointCapabilityLive

const TempUnschedScopeAccount = accountdomain.TempUnschedScopeAccount

const TempUnschedScopeModel = accountdomain.TempUnschedScopeModel

type TempUnschedulableRule = accountdomain.TempUnschedulableRule

func normalizeRequestedModelForLookup(platform, requestedModel string) string {
	return accountdomain.NormalizeRequestedModelForLookup(platform, requestedModel)
}

func resolveRequestedModelInMapping(mapping map[string]string, requestedModel string) (mappedModel string, matched bool) {
	return accountdomain.ResolveRequestedModelInMapping(mapping, requestedModel)
}

const OpenAIWSIngressModeOff = accountdomain.OpenAIWSIngressModeOff

const OpenAIWSIngressModeShared = accountdomain.OpenAIWSIngressModeShared

const OpenAIWSIngressModeDedicated = accountdomain.OpenAIWSIngressModeDedicated

const OpenAIWSIngressModeCtxPool = accountdomain.OpenAIWSIngressModeCtxPool

const OpenAIWSIngressModePassthrough = accountdomain.OpenAIWSIngressModePassthrough

const OpenAIWSIngressModeHTTPBridge = accountdomain.OpenAIWSIngressModeHTTPBridge

const WindowCostSchedulable = accountdomain.WindowCostSchedulable

const WindowCostStickyOnly = accountdomain.WindowCostStickyOnly

const WindowCostNotSchedulable = accountdomain.WindowCostNotSchedulable

type AccountSchedulingThresholdDecision = accountdomain.AccountSchedulingThresholdDecision

func EvaluateAccountSchedulingThreshold(account *svc_contracts.Account, thresholds map[string]int, now time.Time) AccountSchedulingThresholdDecision {
	return accountdomain.EvaluateAccountSchedulingThreshold(account, thresholds, now)
}

func evaluateAnthropicFableSchedulingThreshold(account *svc_contracts.Account, thresholds map[string]int, now time.Time) AccountSchedulingThresholdDecision {
	return accountdomain.EvaluateAnthropicFableSchedulingThreshold(account, thresholds, now)
}

func parseSchedulingResetAt(raw any) *time.Time { return accountdomain.ParseSchedulingResetAt(raw) }

func cloneTimePtr(src *time.Time) *time.Time { return accountdomain.CloneTimePtr(src) }

const AccountSchedulingThresholdReasonSource = accountdomain.AccountSchedulingThresholdReasonSource

type TempUnschedReasonPayload = accountdomain.TempUnschedReasonPayload

func BuildDetailedAccountSchedulingThresholdReason(input svc_contracts.AccountSchedulingThresholdReasonInput) string {
	return accountdomain.BuildDetailedAccountSchedulingThresholdReason(input)
}

func parseTempUnschedReasonPayload(rawReason string) (TempUnschedReasonPayload, bool) {
	return accountdomain.ParseTempUnschedReasonPayload(rawReason)
}

func tempUnschedStateFromStoredReason(rawReason string, fallbackUntilUnix int64) *svc_contracts.TempUnschedState {
	return accountdomain.TempUnschedStateFromStoredReason(rawReason, fallbackUntilUnix)
}

const creditsExhaustedDuration = accountdomain.CreditsExhaustedDuration

func MapAntigravityModel(account *svc_contracts.Account, requestedModel string) string {
	return accountdomain.MapAntigravityModel(account, requestedModel)
}

func ApplyThinkingModelSuffix(mappedModel string, thinkingEnabled bool) string {
	return accountdomain.ApplyThinkingModelSuffix(mappedModel, thinkingEnabled)
}

func NormalizeAntigravityModelName(model string) string {
	return accountdomain.NormalizeAntigravityModelName(model)
}

type VideoPriceConfig = accountdomain.VideoPriceConfig

const BillingModeVideo = accountdomain.BillingModeVideo

const BillingModelSourceRequested = accountdomain.BillingModelSourceRequested

const BillingModelSourceUpstream = accountdomain.BillingModelSourceUpstream

const BillingModelSourceChannelMapped = accountdomain.BillingModelSourceChannelMapped

const BillingModelSourceResponse = accountdomain.BillingModelSourceResponse

type Channel = accountdomain.Channel

type AccountStatsPricingRule = accountdomain.AccountStatsPricingRule

func FindMatchingInterval(intervals []svc_contracts.PricingInterval, totalTokens int) *svc_contracts.PricingInterval {
	return accountdomain.FindMatchingInterval(intervals, totalTokens)
}

type ChannelUsageFields = accountdomain.ChannelUsageFields

func ThinkingEnabledFromContext(ctx context.Context) (bool, bool) {
	return accountdomain.ThinkingEnabledFromContext(ctx)
}

const ClinePassRateLimitKey = accountdomain.ClinePassRateLimitKey

const ClineCreditsRateLimitKey = accountdomain.ClineCreditsRateLimitKey

func ClineWalletRateLimitKey(model string) string {
	return accountdomain.ClineWalletRateLimitKey(model)
}

const CnExtraSuffix5hReset = accountdomain.CnExtraSuffix5hReset

const CnExtraSuffixWeeklyReset = accountdomain.CnExtraSuffixWeeklyReset

const cnExtraSuffixMonthlyReset = accountdomain.CnExtraSuffixMonthlyReset

func CnExtraKey(provider, suffix string) string { return accountdomain.CnExtraKey(provider, suffix) }

const codexImageGenerationExplicitToolPolicyAllow = accountdomain.CodexImageGenerationExplicitToolPolicyAllow

const CodexImageGenerationExplicitToolPolicyStrip = accountdomain.CodexImageGenerationExplicitToolPolicyStrip

const webSearchDefaultMaxResults = accountdomain.WebSearchDefaultMaxResults

const defaultWebSearchModel = accountdomain.DefaultWebSearchModel

const webSearchMsgIDPrefix = accountdomain.WebSearchMsgIDPrefix

const webSearchToolUseIDPrefix = accountdomain.WebSearchToolUseIDPrefix

const tokenEstimateDivisor = accountdomain.TokenEstimateDivisor

const GeminiCachedContentNamePrefix = accountdomain.GeminiCachedContentNamePrefix

const GeminiCachedContentNotFoundResponse = accountdomain.GeminiCachedContentNotFoundResponse

const geminiCachedContentDefaultTTL = accountdomain.GeminiCachedContentDefaultTTL

const geminiCachedContentDefaultMaxTTL = accountdomain.GeminiCachedContentDefaultMaxTTL

const geminiCachedContentDisplayNameMaxRunes = accountdomain.GeminiCachedContentDisplayNameMaxRunes

const geminiCachedContentUpstreamTagPrefix = accountdomain.GeminiCachedContentUpstreamTagPrefix

const geminiCachedContentResponseMaxBytes = accountdomain.GeminiCachedContentResponseMaxBytes

const geminiCachedContentUpstreamTimeout = accountdomain.GeminiCachedContentUpstreamTimeout

const geminiCachedContentMutationUpstreamTimeout = accountdomain.GeminiCachedContentMutationUpstreamTimeout

const geminiCachedContentMutationLease = accountdomain.GeminiCachedContentMutationLease

const geminiCachedContentMutationRecoveryInterval = accountdomain.GeminiCachedContentMutationRecoveryInterval

const geminiCachedContentMutationRecoveryBatch = accountdomain.GeminiCachedContentMutationRecoveryBatch

const geminiCachedContentMutationRecoveryTimeout = accountdomain.GeminiCachedContentMutationRecoveryTimeout

const geminiCachedContentMutationAbandonGrace = accountdomain.GeminiCachedContentMutationAbandonGrace

func isOfficialGeminiAPIBaseURL(raw string) bool {
	return accountdomain.IsOfficialGeminiAPIBaseURL(raw)
}

const grokMediaMaxEditSourceImages = accountdomain.GrokMediaMaxEditSourceImages

func IsGroupContextValid(group *svc_contracts.Group) bool {
	return accountdomain.IsGroupContextValid(group)
}

func matchModelPattern(pattern, model string) bool {
	return accountdomain.MatchModelPattern(pattern, model)
}

const ImageBillingSize1K = accountdomain.ImageBillingSize1K

const AntigravityGeminiModelRateLimitKey = accountdomain.AntigravityGeminiModelRateLimitKey

const OpenAIImageGenerationRateLimitKey = accountdomain.OpenAIImageGenerationRateLimitKey

const openAICodexSparkRateLimitReason = accountdomain.OpenAICodexSparkRateLimitReason

const AnthropicFableRateLimitKey = accountdomain.AnthropicFableRateLimitKey

func IsAnthropicFableModel(model string) bool { return accountdomain.IsAnthropicFableModel(model) }

func ResolveFinalAntigravityModelKey(ctx context.Context, account *svc_contracts.Account, requestedModel string) string {
	return accountdomain.ResolveFinalAntigravityModelKey(ctx, account, requestedModel)
}

func isAntigravityGeminiModel(model string) bool {
	return accountdomain.IsAntigravityGeminiModel(model)
}

func isAntigravityGeminiImageModel(model string) bool {
	return accountdomain.IsAntigravityGeminiImageModel(model)
}

const OpenAIAuthModeAgentIdentity = accountdomain.OpenAIAuthModeAgentIdentity

func NormalizeOpenAICompatRequestedModel(model string) string {
	return accountdomain.NormalizeOpenAICompatRequestedModel(model)
}

func splitOpenAICompatReasoningModel(model string) (normalizedModel string, reasoningEffort string, ok bool) {
	return accountdomain.SplitOpenAICompatReasoningModel(model)
}

func ShouldForwardOpenAIResponsesViaRawChatCompletions(account *svc_contracts.Account) bool {
	return accountdomain.ShouldForwardOpenAIResponsesViaRawChatCompletions(account)
}

const grokComposerImageBridgeVisionModel = accountdomain.GrokComposerImageBridgeVisionModel

const grokComposerImageBridgeMaxOutputTokens = accountdomain.GrokComposerImageBridgeMaxOutputTokens

func isKnownGrokFreeAccount(account *svc_contracts.Account) bool {
	return accountdomain.IsKnownGrokFreeAccount(account)
}

func openAIQuotaWindowReset(extra map[string]any, window string, now time.Time) bool {
	return accountdomain.OpenAIQuotaWindowReset(extra, window, now)
}

func openAICodexWindowResetAt(extra map[string]any, window string) (time.Time, bool) {
	return accountdomain.OpenAICodexWindowResetAt(extra, window)
}

const openaiPlatformAPIURL = accountdomain.OpenaiPlatformAPIURL

const OpenaiPlatformAPIInputTokensURL = accountdomain.OpenaiPlatformAPIInputTokensURL

const OpenaiStickySessionTTL = accountdomain.OpenaiStickySessionTTL

const codexCLIOnlyHeaderValueMaxBytes = accountdomain.CodexCLIOnlyHeaderValueMaxBytes

const OpenAIWSReconnectRetryLimit = accountdomain.OpenAIWSReconnectRetryLimit

const OpenAIUpstreamErrorBodyReadLimit = accountdomain.OpenAIUpstreamErrorBodyReadLimit

const openAIWSRetryBackoffInitialDefault = accountdomain.OpenAIWSRetryBackoffInitialDefault

const openAIWSRetryBackoffMaxDefault = accountdomain.OpenAIWSRetryBackoffMaxDefault

const openAIWSRetryJitterRatioDefault = accountdomain.OpenAIWSRetryJitterRatioDefault

const openAICompactSessionSeedKey = accountdomain.OpenAICompactSessionSeedKey

const openAIUpstreamEndpointContextKey = accountdomain.OpenAIUpstreamEndpointContextKey

const openAICodexSnapshotPersistMinInterval = accountdomain.OpenAICodexSnapshotPersistMinInterval

const OpenAIImagesCapabilityBasic = accountdomain.OpenAIImagesCapabilityBasic

const OpenAIImagesCapabilityNative = accountdomain.OpenAIImagesCapabilityNative

func lastOpenAIModelSegment(model string) string { return accountdomain.LastOpenAIModelSegment(model) }

func NormalizeCodexModel(model string) string { return accountdomain.NormalizeCodexModel(model) }

func ResolveOpenAIForwardModel(account *svc_contracts.Account, requestedModel, messagesDispatchMappedModel string) string {
	return accountdomain.ResolveOpenAIForwardModel(account, requestedModel, messagesDispatchMappedModel)
}

const SeedanceEndpointCreate = accountdomain.SeedanceEndpointCreate

const SeedanceEndpointStatus = accountdomain.SeedanceEndpointStatus

const SeedanceEndpointDelete = accountdomain.SeedanceEndpointDelete

const OpenAIEndpointCapabilitySeedance = accountdomain.OpenAIEndpointCapabilitySeedance

func NormalizeVideoBillingResolutionOrDefault(resolution string) string {
	return accountdomain.NormalizeVideoBillingResolutionOrDefault(resolution)
}

func GetHeaderRaw(h http.Header, key string) string { return accountdomain.GetHeaderRaw(h, key) }
