// Compatibility facade for the extracted gateway domain.
package service

import (
	context "context"

	config "github.com/Wei-Shaw/sub2api/internal/config"

	antigravity "github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"

	geminicli "github.com/Wei-Shaw/sub2api/internal/pkg/geminicli"

	svc_accountusage "github.com/Wei-Shaw/sub2api/internal/service/accountusage"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_credentials "github.com/Wei-Shaw/sub2api/internal/service/credentials"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"

	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"

	coderws "github.com/coder/websocket"
	gin "github.com/gin-gonic/gin"

	io "io"

	http "net/http"

	time "time"
)

const AccountExtraImagesURLToB64JSON = svc_gateway.AccountExtraImagesURLToB64JSON

const AccountSchedulingThresholdReasonSource = svc_gateway.AccountSchedulingThresholdReasonSource

const AntigravityCredentialRejectedClientMessage = svc_gateway.AntigravityCredentialRejectedClientMessage

const AntigravityCredentialRejectedReason = svc_gateway.AntigravityCredentialRejectedReason

const BillingModeVideo = svc_gateway.BillingModeVideo

const BillingModelSourceChannelMapped = svc_gateway.BillingModelSourceChannelMapped

const BillingModelSourceRequested = svc_gateway.BillingModelSourceRequested

const BillingModelSourceResponse = svc_gateway.BillingModelSourceResponse

const BillingModelSourceUpstream = svc_gateway.BillingModelSourceUpstream

const BudgetRectifyBudgetTokens = svc_gateway.BudgetRectifyBudgetTokens

const BudgetRectifyMaxTokens = svc_gateway.BudgetRectifyMaxTokens

const BudgetRectifyMinMaxTokens = svc_gateway.BudgetRectifyMinMaxTokens

const CodexClientRestrictionReasonBlacklisted = svc_gateway.CodexClientRestrictionReasonBlacklisted

const CodexClientRestrictionReasonDisabled = svc_gateway.CodexClientRestrictionReasonDisabled

const CodexClientRestrictionReasonForceCodexCLI = svc_gateway.CodexClientRestrictionReasonForceCodexCLI

const CodexClientRestrictionReasonMatchedAppServerClient = svc_gateway.CodexClientRestrictionReasonMatchedAppServerClient

const CodexClientRestrictionReasonMatchedOriginator = svc_gateway.CodexClientRestrictionReasonMatchedOriginator

const CodexClientRestrictionReasonMatchedUA = svc_gateway.CodexClientRestrictionReasonMatchedUA

const CodexClientRestrictionReasonMatchedWhitelistClient = svc_gateway.CodexClientRestrictionReasonMatchedWhitelistClient

const CodexClientRestrictionReasonMissingEngineFingerprint = svc_gateway.CodexClientRestrictionReasonMissingEngineFingerprint

const CodexClientRestrictionReasonNotMatchedUA = svc_gateway.CodexClientRestrictionReasonNotMatchedUA

const CodexClientRestrictionReasonVersionTooHigh = svc_gateway.CodexClientRestrictionReasonVersionTooHigh

const CodexClientRestrictionReasonVersionTooLow = svc_gateway.CodexClientRestrictionReasonVersionTooLow

const CodexClientRestrictionReasonVersionUndetectable = svc_gateway.CodexClientRestrictionReasonVersionUndetectable

const CodexOfficialClientsOnlyMessage = svc_gateway.CodexOfficialClientsOnlyMessage

const CompositeRouteEndpointAny = svc_gateway.CompositeRouteEndpointAny

const CompositeRouteEndpointResponses = svc_gateway.CompositeRouteEndpointResponses

const CompositeRouteMatchPrefix = svc_gateway.CompositeRouteMatchPrefix

const CompositeRouteSourceDetector = svc_gateway.CompositeRouteSourceDetector

const ErrorPolicyMatched = svc_gateway.ErrorPolicyMatched

const ErrorPolicyNone = svc_gateway.ErrorPolicyNone

const ErrorPolicySkipped = svc_gateway.ErrorPolicySkipped

const ErrorPolicyTempUnscheduled = svc_gateway.ErrorPolicyTempUnscheduled

const GB = svc_gateway.GB

const GatewayFailureScopeAccount = svc_gateway.GatewayFailureScopeAccount

const GatewayFailureScopeProvider = svc_gateway.GatewayFailureScopeProvider

const GatewayFailureScopeRequest = svc_gateway.GatewayFailureScopeRequest

const GatewayFailureStageAccountAuth = svc_gateway.GatewayFailureStageAccountAuth

const GatewayFailureStageInference = svc_gateway.GatewayFailureStageInference

const GeminiCachedContentNamePrefix = svc_gateway.GeminiCachedContentNamePrefix

const GeminiCachedContentNotFoundResponse = svc_gateway.GeminiCachedContentNotFoundResponse

const GeminiCachedContentUsageRequestIDPrefix = svc_gateway.GeminiCachedContentUsageRequestIDPrefix

const GrokCredentialReasonAccountChanged = svc_gateway.GrokCredentialReasonAccountChanged

const GrokCredentialReasonEntitlement = svc_gateway.GrokCredentialReasonEntitlement

const GrokCredentialReasonFailoverTimeout = svc_gateway.GrokCredentialReasonFailoverTimeout

const GrokCredentialReasonMissing = svc_gateway.GrokCredentialReasonMissing

const GrokCredentialReasonProviderConfig = svc_gateway.GrokCredentialReasonProviderConfig

const GrokCredentialReasonProviderDown = svc_gateway.GrokCredentialReasonProviderDown

const GrokCredentialReasonProxyInvalid = svc_gateway.GrokCredentialReasonProxyInvalid

const GrokCredentialReasonRefreshTransient = svc_gateway.GrokCredentialReasonRefreshTransient

const GrokCredentialReasonRevoked = svc_gateway.GrokCredentialReasonRevoked

const GrokCredentialReasonStateUpdate = svc_gateway.GrokCredentialReasonStateUpdate

const GrokCredentialUnavailableClientMessage = svc_gateway.GrokCredentialUnavailableClientMessage

const ImageBillingSize1K = svc_gateway.ImageBillingSize1K

const ImageSizeSourceDefault = svc_gateway.ImageSizeSourceDefault

const ImageSizeSourceInput = svc_gateway.ImageSizeSourceInput

const ImageSizeSourceLegacy = svc_gateway.ImageSizeSourceLegacy

const ImageSizeSourceOutput = svc_gateway.ImageSizeSourceOutput

const ImageTaskStatusCompleted = svc_gateway.ImageTaskStatusCompleted

const ImageTaskStatusFailed = svc_gateway.ImageTaskStatusFailed

const ImageTaskStatusProcessing = svc_gateway.ImageTaskStatusProcessing

const InflightEstimateAudio = svc_gateway.InflightEstimateAudio

const InflightEstimateImage = svc_gateway.InflightEstimateImage

const InflightEstimatePerRequest = svc_gateway.InflightEstimatePerRequest

const InflightEstimateToken = svc_gateway.InflightEstimateToken

const InflightEstimateVideo = svc_gateway.InflightEstimateVideo

const LiveControllerClosed = svc_gateway.LiveControllerClosed

const LiveControllerObserver = svc_gateway.LiveControllerObserver

const LiveControllerPending = svc_gateway.LiveControllerPending

const LiveControllerProxy = svc_gateway.LiveControllerProxy

const NextAccountLegacyRetry = svc_gateway.NextAccountLegacyRetry

const NextAccountRetry = svc_gateway.NextAccountRetry

const NextAccountStop = svc_gateway.NextAccountStop

const OllamaCloudMaxTokensCapExtraKey = svc_gateway.OllamaCloudMaxTokensCapExtraKey

const OpenAIAuthModeAgentIdentity = svc_gateway.OpenAIAuthModeAgentIdentity

const OpenAIClientTransportHTTP = svc_gateway.OpenAIClientTransportHTTP

const OpenAIClientTransportUnknown = svc_gateway.OpenAIClientTransportUnknown

const OpenAIClientTransportWS = svc_gateway.OpenAIClientTransportWS

const OpenAIEndpointCapabilityLive = svc_gateway.OpenAIEndpointCapabilityLive

const OpenAIEndpointCapabilitySeedance = svc_gateway.OpenAIEndpointCapabilitySeedance

const OpenAIHTTPContinuationUnsupportedReason = svc_gateway.OpenAIHTTPContinuationUnsupportedReason

const OpenAIImagesCapabilityBasic = svc_gateway.OpenAIImagesCapabilityBasic

const OpenAIImagesCapabilityNative = svc_gateway.OpenAIImagesCapabilityNative

const OpenAIImagesInsufficientBalanceCode = svc_gateway.OpenAIImagesInsufficientBalanceCode

const OpenAIImagesInsufficientBalanceMessage = svc_gateway.OpenAIImagesInsufficientBalanceMessage

const OpenAIImagesInsufficientBalanceReason = svc_gateway.OpenAIImagesInsufficientBalanceReason

const OpenAIPreviousResponseIDKindEmpty = svc_gateway.OpenAIPreviousResponseIDKindEmpty

const OpenAIPreviousResponseIDKindMessageID = svc_gateway.OpenAIPreviousResponseIDKindMessageID

const OpenAIPreviousResponseIDKindResponseID = svc_gateway.OpenAIPreviousResponseIDKindResponseID

const OpenAIPreviousResponseIDKindUnknown = svc_gateway.OpenAIPreviousResponseIDKindUnknown

const OpenAIRequestBodyTooLargeClientMessage = svc_gateway.OpenAIRequestBodyTooLargeClientMessage

const OpenAIUpstreamAccessStateReason = svc_gateway.OpenAIUpstreamAccessStateReason

const OpenAIUpstreamHTTP2StreamErrorCode = svc_gateway.OpenAIUpstreamHTTP2StreamErrorCode

const OpenAIUpstreamStreamReadErrorCode = svc_gateway.OpenAIUpstreamStreamReadErrorCode

const OpenAIUpstreamStreamTruncatedCode = svc_gateway.OpenAIUpstreamStreamTruncatedCode

const OpenAIUpstreamTransportAny = svc_gateway.OpenAIUpstreamTransportAny

const OpenAIUpstreamTransportHTTPSSE = svc_gateway.OpenAIUpstreamTransportHTTPSSE

const OpenAIUpstreamTransportResponsesWebsocket = svc_gateway.OpenAIUpstreamTransportResponsesWebsocket

const OpenAIUpstreamTransportResponsesWebsocketV2 = svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2

const OpenAIUpstreamTransportResponsesWebsocketV2Ingress = svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2Ingress

const OpenAIWSIngressModeCtxPool = svc_gateway.OpenAIWSIngressModeCtxPool

const OpenAIWSIngressModeDedicated = svc_gateway.OpenAIWSIngressModeDedicated

const OpenAIWSIngressModeHTTPBridge = svc_gateway.OpenAIWSIngressModeHTTPBridge

const OpenAIWSIngressModeOff = svc_gateway.OpenAIWSIngressModeOff

const OpenAIWSIngressModePassthrough = svc_gateway.OpenAIWSIngressModePassthrough

const OpenAIWSIngressModeShared = svc_gateway.OpenAIWSIngressModeShared

const OpsClientBusinessLimitedReasonLocalFeatureGate = svc_gateway.OpsClientBusinessLimitedReasonLocalFeatureGate

const OpsClientBusinessLimitedReasonLocalPolicyDenied = svc_gateway.OpsClientBusinessLimitedReasonLocalPolicyDenied

const OpsOpenAIWSConnIDKey = svc_gateway.OpsOpenAIWSConnIDKey

const OpsOpenAIWSConnPickMsKey = svc_gateway.OpsOpenAIWSConnPickMsKey

const OpsOpenAIWSConnReusedKey = svc_gateway.OpsOpenAIWSConnReusedKey

const OpsOpenAIWSQueueWaitMsKey = svc_gateway.OpsOpenAIWSQueueWaitMsKey

const OpsSkipPassthroughKey = svc_gateway.OpsSkipPassthroughKey

const OpsUpstreamLatencyMsKey = svc_gateway.OpsUpstreamLatencyMsKey

const PricingSourceChannel = svc_gateway.PricingSourceChannel

const PricingSourceGroup = svc_gateway.PricingSourceGroup

const SeedanceEndpointCreate = svc_gateway.SeedanceEndpointCreate

const SeedanceEndpointDelete = svc_gateway.SeedanceEndpointDelete

const SeedanceEndpointStatus = svc_gateway.SeedanceEndpointStatus

const StorageTierAIPremium = svc_gateway.StorageTierAIPremium

const StorageTierBasic = svc_gateway.StorageTierBasic

const StorageTierFree = svc_gateway.StorageTierFree

const StorageTierStandard = svc_gateway.StorageTierStandard

const StorageTierUnlimited = svc_gateway.StorageTierUnlimited

const TB = svc_gateway.TB

const TempUnschedScopeAccount = svc_gateway.TempUnschedScopeAccount

const TempUnschedScopeModel = svc_gateway.TempUnschedScopeModel

const ThinkingProtocolAnthropicStrict = svc_gateway.ThinkingProtocolAnthropicStrict

const ThinkingProtocolPassbackRequired = svc_gateway.ThinkingProtocolPassbackRequired

const ThinkingProtocolUnknown = svc_gateway.ThinkingProtocolUnknown

const ToolNameRewriteKey = svc_gateway.ToolNameRewriteKey

const TypeSafeCredentialRejectedReason = svc_gateway.TypeSafeCredentialRejectedReason

const UpstreamBillingProbeMaxBatchSize = svc_gateway.UpstreamBillingProbeMaxBatchSize

const WindowCostNotSchedulable = svc_gateway.WindowCostNotSchedulable

const WindowCostSchedulable = svc_gateway.WindowCostSchedulable

const WindowCostStickyOnly = svc_gateway.WindowCostStickyOnly

func AccountAllowedInResourceScope(ctx context.Context, a *svc_contracts.Account) bool {
	return svc_gateway.AccountAllowedInResourceScope(ctx, a)
}

func AdjustBedrockModelRegionPrefix(modelID, region string) string {
	return svc_gateway.AdjustBedrockModelRegionPrefix(modelID, region)
}

func AnalyzeToolCallOutputContextCoverageBytes(body []byte) svc_gateway.ToolCallOutputContextCoverage {
	return svc_gateway.AnalyzeToolCallOutputContextCoverageBytes(body)
}

func AnalyzeToolContinuationSignals(reqBody map[string]any) svc_gateway.ToolContinuationSignals {
	return svc_gateway.AnalyzeToolContinuationSignals(reqBody)
}

func AnthropicSessionTTL() time.Duration { return svc_gateway.AnthropicSessionTTL() }

func ApplyCodexCanonicalAuthIdentity(h http.Header) { svc_gateway.ApplyCodexCanonicalAuthIdentity(h) }

func ApplyForwardImageBillingResolution(result *svc_gateway.ForwardResult) {
	svc_gateway.ApplyForwardImageBillingResolution(result)
}

func ApplyForwardServiceTierBillingResolution(result *svc_gateway.ForwardResult) svc_gateway.ServiceTierBillingResolution {
	return svc_gateway.ApplyForwardServiceTierBillingResolution(result)
}

func ApplyOpenAIImageBillingResolution(result *svc_gateway.OpenAIForwardResult) {
	svc_gateway.ApplyOpenAIImageBillingResolution(result)
}

func ApplyOpenAIReasoningEffortPolicy(body []byte, maxEffort string, mappings []svc_contracts.ReasoningEffortMapping, overLimit string) ([]byte, bool, error) {
	return svc_gateway.ApplyOpenAIReasoningEffortPolicy(body, maxEffort, mappings, overLimit)
}

func ApplyOpenAIReasoningEffortPolicyFromContext(ctx context.Context, body []byte) ([]byte, bool, error) {
	return svc_gateway.ApplyOpenAIReasoningEffortPolicyFromContext(ctx, body)
}

func ApplyOpenAIServiceTierBillingResolution(account *svc_contracts.Account, result *svc_gateway.OpenAIForwardResult) svc_gateway.ServiceTierBillingResolution {
	return svc_gateway.ApplyOpenAIServiceTierBillingResolution(account, result)
}

func ApplyPinnedCodexModelsMapping(response *svc_contracts.OpenAIModelsResponse, account *svc_contracts.Account, group *svc_contracts.Group) error {
	return svc_gateway.ApplyPinnedCodexModelsMapping(response, account, group)
}

func ApplyReasoningEffortPolicy(body []byte, maxEffort string, mappings []svc_contracts.ReasoningEffortMapping, overLimit string) ([]byte, bool, error) {
	return svc_gateway.ApplyReasoningEffortPolicy(body, maxEffort, mappings, overLimit)
}

func ApplyThinkingEnabledFallback(effort *string, body []byte, mappedModel string) *string {
	return svc_gateway.ApplyThinkingEnabledFallback(effort, body, mappedModel)
}

func BedrockCrossRegionPrefix(region string) string {
	return svc_gateway.BedrockCrossRegionPrefix(region)
}

func BuildAnthropicDigestChain(parsed *svc_contracts.ParsedRequest) string {
	return svc_gateway.BuildAnthropicDigestChain(parsed)
}

func BuildCodexModelsManifest(modelIDs []string) ([]byte, error) {
	return svc_gateway.BuildCodexModelsManifest(modelIDs)
}

func BuildDeepSeekCodexModelsManifest(modelIDs []string) ([]byte, error) {
	return svc_gateway.BuildDeepSeekCodexModelsManifest(modelIDs)
}

func BuildDetailedAccountSchedulingThresholdReason(input svc_contracts.AccountSchedulingThresholdReasonInput) string {
	return svc_gateway.BuildDetailedAccountSchedulingThresholdReason(input)
}

func BuildGeminiDigestChain(req *antigravity.GeminiRequest) string {
	return svc_gateway.BuildGeminiDigestChain(req)
}

func BuildOpenAIAccountSchedulerScoreSnapshot(
	accounts []*svc_contracts.Account,
	loadMap map[int64]*svc_contracts.AccountLoadInfo,
) map[int64]svc_gateway.OpenAIAccountSchedulerScoreSnapshot {
	return svc_gateway.BuildOpenAIAccountSchedulerScoreSnapshot(accounts, loadMap)
}

func BuildUpstreamBillingRateSnapshotItems(accounts []svc_contracts.Account) []svc_gateway.UpstreamBillingRateSnapshotItem {
	return svc_gateway.BuildUpstreamBillingRateSnapshotItems(accounts)
}

func CanonicalRequestedReasoningEffort(body []byte, modelCandidates ...string) *string {
	return svc_gateway.CanonicalRequestedReasoningEffort(body, modelCandidates...)
}

func CanonicalRequestedReasoningEffortFromReqBody(reqBody map[string]any, modelCandidates ...string) *string {
	return svc_gateway.CanonicalRequestedReasoningEffortFromReqBody(reqBody, modelCandidates...)
}

func ClampGeminiCachedContentExpire(upstream, limit time.Time) time.Time {
	return svc_gateway.ClampGeminiCachedContentExpire(upstream, limit)
}

func ClassifyImageBillingTier(size string) (string, bool) {
	return svc_gateway.ClassifyImageBillingTier(size)
}

func ClassifyOpenAIPreviousResponseIDKind(id string) string {
	return svc_gateway.ClassifyOpenAIPreviousResponseIDKind(id)
}

func CleanGeminiNativeThoughtSignatures(body []byte) []byte {
	return svc_gateway.CleanGeminiNativeThoughtSignatures(body)
}

func ClearActualOpenAIUpstreamEndpoint(c *gin.Context) {
	svc_gateway.ClearActualOpenAIUpstreamEndpoint(c)
}

func ClearOpsCyberPolicy(c *gin.Context) { svc_gateway.ClearOpsCyberPolicy(c) }

func CodexCanonicalAuthIdentity() (userAgent, originator string) {
	return svc_gateway.CodexCanonicalAuthIdentity()
}

func CodexClientRestrictionMessage(r svc_gateway.CodexClientRestrictionDetectionResult) string {
	return svc_gateway.CodexClientRestrictionMessage(r)
}

func CodexModelsManifestETag(body []byte) string { return svc_gateway.CodexModelsManifestETag(body) }

func CodexModelsManifestETagMatches(ifNoneMatch, etag string) bool {
	return svc_gateway.CodexModelsManifestETagMatches(ifNoneMatch, etag)
}

func ContextWithSelectionProfitGate(ctx context.Context, sel *svc_gateway.AccountSelectionResult) context.Context {
	return svc_gateway.ContextWithSelectionProfitGate(ctx, sel)
}

func CorrectToolName(name string) (string, bool) { return svc_gateway.CorrectToolName(name) }

func CyberSessionExplicitBlockKey(apiKeyID int64, c *gin.Context, body []byte) string {
	return svc_gateway.CyberSessionExplicitBlockKey(apiKeyID, c, body)
}

func CyberSessionScopeKey(apiKeyID int64, clientIP, userAgent string) string {
	return svc_gateway.CyberSessionScopeKey(apiKeyID, clientIP, userAgent)
}

func CyberSessionTranscriptBlockKeys(apiKeyID int64, body []byte) []string {
	return svc_gateway.CyberSessionTranscriptBlockKeys(apiKeyID, body)
}

func CyberSessionTranscriptLookupKeys(apiKeyID int64, body []byte) []string {
	return svc_gateway.CyberSessionTranscriptLookupKeys(apiKeyID, body)
}

func DeclaredModelsCover(declared []string, model string) bool {
	return svc_gateway.DeclaredModelsCover(declared, model)
}

func DefaultEffortForThinkingEnabled(mappedModel string) *string {
	return svc_gateway.DefaultEffortForThinkingEnabled(mappedModel)
}

func DeriveSessionHashFromSeed(seed string) string {
	return svc_gateway.DeriveSessionHashFromSeed(seed)
}

func DescribeInvalidJSON(body []byte) error { return svc_gateway.DescribeInvalidJSON(body) }

func DetectModelPlatform(model string) (string, bool) { return svc_gateway.DetectModelPlatform(model) }

func EstimateGrokCountTokens(body []byte) (int, error) {
	return svc_gateway.EstimateGrokCountTokens(body)
}

func EvaluateAccountSchedulingThreshold(account *svc_contracts.Account, thresholds map[string]int, now time.Time) svc_gateway.AccountSchedulingThresholdDecision {
	return svc_gateway.EvaluateAccountSchedulingThreshold(account, thresholds, now)
}

func ExtractClientSessionID(c *gin.Context) string { return svc_gateway.ExtractClientSessionID(c) }

func ExtractGrokMediaModel(contentType string, body []byte) string {
	return svc_gateway.ExtractGrokMediaModel(contentType, body)
}

func ExtractGrokVideoBillingFromStatusBody(statusBody []byte, pending *svc_gateway.GrokVideoPendingBilling, requestID string) *svc_gateway.OpenAIForwardResult {
	return svc_gateway.ExtractGrokVideoBillingFromStatusBody(statusBody, pending, requestID)
}

func ExtractResponsesReasoningEffortFromBody(body []byte, modelCandidates ...string) *string {
	return svc_gateway.ExtractResponsesReasoningEffortFromBody(body, modelCandidates...)
}

func ExtractUpstreamErrorMessage(body []byte) string {
	return svc_gateway.ExtractUpstreamErrorMessage(body)
}

func FilterSignatureSensitiveBlocksForRetry(body []byte, mappedModel string) []byte {
	return svc_gateway.FilterSignatureSensitiveBlocksForRetry(body, mappedModel)
}

func FilterThinkingBlocks(body []byte, mappedModel string) []byte {
	return svc_gateway.FilterThinkingBlocks(body, mappedModel)
}

func FilterThinkingBlocksForRetry(body []byte, mappedModel string) []byte {
	return svc_gateway.FilterThinkingBlocksForRetry(body, mappedModel)
}

func FilterWebSearchHistoryBlocks(body []byte, mappedModel string) []byte {
	return svc_gateway.FilterWebSearchHistoryBlocks(body, mappedModel)
}

func FindGeminiCachedContentReference(body []byte) (*svc_gateway.GeminiCachedContentReference, error) {
	return svc_gateway.FindGeminiCachedContentReference(body)
}

func FindMatchingInterval(intervals []svc_contracts.PricingInterval, totalTokens int) *svc_contracts.PricingInterval {
	return svc_gateway.FindMatchingInterval(intervals, totalTokens)
}

func FormatGeminiSessionValue(uuid string, accountID int64) string {
	return svc_gateway.FormatGeminiSessionValue(uuid, accountID)
}

func GatewayModelsListCacheStats() (cacheHit, cacheMiss, store int64) {
	return svc_gateway.GatewayModelsListCacheStats()
}

func GatewayTokenRequestPricingAtFromContext(ctx context.Context) time.Time {
	return svc_gateway.GatewayTokenRequestPricingAtFromContext(ctx)
}

func GatewayUserGroupRateCacheStats() (cacheHit, cacheMiss, load, singleflightShared, fallback int64) {
	return svc_gateway.GatewayUserGroupRateCacheStats()
}

func GatewayUserPlatformQuotaFlusherStats(f *svc_contracts.UserPlatformQuotaUsageFlusher) map[string]int64 {
	return svc_gateway.GatewayUserPlatformQuotaFlusherStats(f)
}

func GatewayUserPlatformQuotaIncrStats() (mainPathErr, legacyPathErr, sentinelSetErr int64) {
	return svc_gateway.GatewayUserPlatformQuotaIncrStats()
}

func GatewayWindowCostPrefetchStats() (cacheHit, cacheMiss, batchSQL, fallback, errCount int64) {
	return svc_gateway.GatewayWindowCostPrefetchStats()
}

func GeminiCachedContentCreateUsageRequestID(publicID string) string {
	return svc_gateway.GeminiCachedContentCreateUsageRequestID(publicID)
}

func GeminiCachedContentPatchUsageRequestID(publicID string) string {
	return svc_gateway.GeminiCachedContentPatchUsageRequestID(publicID)
}

func GeminiCachedContentStorageTokenHours(tokens int64, duration time.Duration) float64 {
	return svc_gateway.GeminiCachedContentStorageTokenHours(tokens, duration)
}

func GeminiCachedContentUpstreamModelResource(account *svc_contracts.Account, mappedModel string) (string, error) {
	return svc_gateway.GeminiCachedContentUpstreamModelResource(account, mappedModel)
}

func GeminiCachedContentView(record *svc_gateway.GeminiCachedContent) map[string]any {
	return svc_gateway.GeminiCachedContentView(record)
}

func GeminiImageGenerationDenied(group *svc_contracts.Group, geminiBody []byte, models ...string) bool {
	return svc_gateway.GeminiImageGenerationDenied(group, geminiBody, models...)
}

func GenerateAnthropicDigestSessionKey(prefixHash, uuid string) string {
	return svc_gateway.GenerateAnthropicDigestSessionKey(prefixHash, uuid)
}

func GenerateGeminiDigestSessionKey(prefixHash, uuid string) string {
	return svc_gateway.GenerateGeminiDigestSessionKey(prefixHash, uuid)
}

func GenerateGeminiPrefixHash(userID, apiKeyID int64, ip, userAgent, platform, model string) string {
	return svc_gateway.GenerateGeminiPrefixHash(userID, apiKeyID, ip, userAgent, platform, model)
}

func GenerateSessionUUID(seed string) string { return svc_gateway.GenerateSessionUUID(seed) }

func GetActualOpenAIUpstreamEndpoint(c *gin.Context) string {
	return svc_gateway.GetActualOpenAIUpstreamEndpoint(c)
}

func GetOpenAIClientTransport(c *gin.Context) svc_gateway.OpenAIClientTransport {
	return svc_gateway.GetOpenAIClientTransport(c)
}

func GetOpsCyberPolicy(c *gin.Context) *svc_gateway.CyberPolicyMark {
	return svc_gateway.GetOpsCyberPolicy(c)
}

func GetToolNameMapping() map[string]string { return svc_gateway.GetToolNameMapping() }

func GrokMediaVideoRequestSessionHash(requestID string, userID, apiKeyID int64) string {
	return svc_gateway.GrokMediaVideoRequestSessionHash(requestID, userID, apiKeyID)
}

func GrokSupportsXHighReasoningEffort(model string) bool {
	return svc_gateway.GrokSupportsXHighReasoningEffort(model)
}

func GrokVideoE2EDuration(createdAt string, discoveredAt time.Time) time.Duration {
	return svc_gateway.GrokVideoE2EDuration(createdAt, discoveredAt)
}

func GrokVideoPendingCreatedAtNow() string { return svc_gateway.GrokVideoPendingCreatedAtNow() }

func GroupAllowsImageGeneration(group *svc_contracts.Group) bool {
	return svc_gateway.GroupAllowsImageGeneration(group)
}

func HasCompactionTriggerInInput(body []byte) bool {
	return svc_gateway.HasCompactionTriggerInInput(body)
}

func HasFunctionCallOutput(reqBody map[string]any) bool {
	return svc_gateway.HasFunctionCallOutput(reqBody)
}

func ImageGenerationPermissionMessage() string { return svc_gateway.ImageGenerationPermissionMessage() }

func ImagesURLToB64JSONEnabled(account *svc_contracts.Account) bool {
	return svc_gateway.ImagesURLToB64JSONEnabled(account)
}

func IsAntigravityAccountSwitchError(err error) (*svc_contracts.AntigravityAccountSwitchError, bool) {
	return svc_gateway.IsAntigravityAccountSwitchError(err)
}

func IsClaudeCodeClient(ctx context.Context) bool { return svc_gateway.IsClaudeCodeClient(ctx) }

func IsForceCacheBilling(ctx context.Context) bool { return svc_gateway.IsForceCacheBilling(ctx) }

func IsForwardableOpenAIResponsesRequestPath(c *gin.Context) bool {
	return svc_gateway.IsForwardableOpenAIResponsesRequestPath(c)
}

func IsGeminiExplicitCacheAccount(account *svc_contracts.Account) bool {
	return svc_gateway.IsGeminiExplicitCacheAccount(account)
}

func IsGeminiExplicitCacheAccountType(account *svc_contracts.Account) bool {
	return svc_gateway.IsGeminiExplicitCacheAccountType(account)
}

func IsGrokVideoStatusBillable(statusBody []byte) bool {
	return svc_gateway.IsGrokVideoStatusBillable(statusBody)
}

func IsGroupContextValid(group *svc_contracts.Group) bool {
	return svc_gateway.IsGroupContextValid(group)
}

func IsImageGenerationIntent(endpoint string, requestedModel string, body []byte) bool {
	return svc_gateway.IsImageGenerationIntent(endpoint, requestedModel, body)
}

func IsImageGenerationIntentForPlatform(endpoint string, requestedModel string, body []byte, platform string) bool {
	return svc_gateway.IsImageGenerationIntentForPlatform(endpoint, requestedModel, body, platform)
}

func IsImageGenerationIntentMap(endpoint string, requestedModel string, reqBody map[string]any) bool {
	return svc_gateway.IsImageGenerationIntentMap(endpoint, requestedModel, reqBody)
}

func IsOpenAICompatibleModelNotFound400(respBody []byte) bool {
	return svc_gateway.IsOpenAICompatibleModelNotFound400(respBody)
}

func IsOpenAIImagesRetryableUpstreamError(err *svc_contracts.OpenAIImagesUpstreamError) bool {
	return svc_gateway.IsOpenAIImagesRetryableUpstreamError(err)
}

func IsOpenAINativeCompactionV2(c *gin.Context) bool {
	return svc_gateway.IsOpenAINativeCompactionV2(c)
}

func IsOpenAIPreviousResponseIDLikelyMessageID(id string) bool {
	return svc_gateway.IsOpenAIPreviousResponseIDLikelyMessageID(id)
}

func IsOpenAIResponsesCompactPath(c *gin.Context) bool {
	return svc_gateway.IsOpenAIResponsesCompactPath(c)
}

func IsOpenAIResponsesInputTokensRequestPath(c *gin.Context) bool {
	return svc_gateway.IsOpenAIResponsesInputTokensRequestPath(c)
}

func IsOpenAISilentRefusalErrorBody(body []byte) bool {
	return svc_gateway.IsOpenAISilentRefusalErrorBody(body)
}

func IsOpenAIWSSessionPreemptedError(err error) bool {
	return svc_gateway.IsOpenAIWSSessionPreemptedError(err)
}

func IsPrivateResourceRequest(ctx context.Context) bool {
	return svc_gateway.IsPrivateResourceRequest(ctx)
}

func IsReasoningEffortPolicyDenied(err error) bool {
	return svc_gateway.IsReasoningEffortPolicyDenied(err)
}

func IsResponseCommitted(c *gin.Context) bool { return svc_gateway.IsResponseCommitted(c) }

func IsRetryableCodexModelsManifestError(err error) bool {
	return svc_gateway.IsRetryableCodexModelsManifestError(err)
}

func IsSafeGeminiModelPathSegment(model string) bool {
	return svc_gateway.IsSafeGeminiModelPathSegment(model)
}

func IsSystemOneRequestErrorStatus(status int) bool {
	return svc_gateway.IsSystemOneRequestErrorStatus(status)
}

func MarkOpenAICompactClientStream(c *gin.Context) { svc_gateway.MarkOpenAICompactClientStream(c) }

func MarkOpenAINativeCompactionV2(c *gin.Context) { svc_gateway.MarkOpenAINativeCompactionV2(c) }

func MarkOpsClientBusinessLimited(c *gin.Context, reason string) {
	svc_gateway.MarkOpsClientBusinessLimited(c, reason)
}

func MarkOpsCyberPolicy(c *gin.Context, mark svc_gateway.CyberPolicyMark) {
	svc_gateway.MarkOpsCyberPolicy(c, mark)
}

func MarkOpsRequestScopedError(c *gin.Context, errType string) {
	svc_gateway.MarkOpsRequestScopedError(c, errType)
}

func MarkOpsStreamError(c *gin.Context, errType, message string, intendedStatus int) {
	svc_gateway.MarkOpsStreamError(c, errType, message, intendedStatus)
}

func MarkOpsStreamErrorValue(c *gin.Context, streamErr svc_contracts.OpsStreamError) {
	svc_gateway.MarkOpsStreamErrorValue(c, streamErr)
}

func MarkOpsStreamFailure(c *gin.Context, errType, code, message string, intendedStatus int) {
	svc_gateway.MarkOpsStreamFailure(c, errType, code, message, intendedStatus)
}

func MarkResponseCommitted(c *gin.Context) { svc_gateway.MarkResponseCommitted(c) }

func NeedsToolContinuation(reqBody map[string]any) bool {
	return svc_gateway.NeedsToolContinuation(reqBody)
}

func NewAntigravityGatewayService(
	accountRepo svc_contracts.AccountRepository,
	cache svc_gateway.GatewayCache,
	schedulerSnapshot *svc_contracts.SchedulerSnapshotService,
	tokenProvider *svc_credentials.AntigravityTokenProvider,
	rateLimitService *svc_gateway.RateLimitService,
	httpUpstream svc_contracts.HTTPUpstream,
	settingService *svc_settings.SettingService,
	internal500Cache svc_gateway.Internal500CounterCache,
) *svc_gateway.AntigravityGatewayService {
	return svc_gateway.NewAntigravityGatewayService(accountRepo, cache, schedulerSnapshot, tokenProvider, rateLimitService, httpUpstream, settingService, internal500Cache)
}

func NewAntigravityOAuthService(proxyRepo svc_contracts.ProxyRepository) *svc_contracts.AntigravityOAuthService {
	return svc_gateway.NewAntigravityOAuthService(proxyRepo)
}

func NewAntigravityQuotaFetcher(proxyRepo svc_contracts.ProxyRepository, cfg *config.Config) *svc_contracts.AntigravityQuotaFetcher {
	return svc_gateway.NewAntigravityQuotaFetcher(proxyRepo, cfg)
}

func NewClaudeCodeValidator() *svc_gateway.ClaudeCodeValidator {
	return svc_gateway.NewClaudeCodeValidator()
}

func NewCodexToolCorrector() *svc_gateway.CodexToolCorrector {
	return svc_gateway.NewCodexToolCorrector()
}

func NewDigestSessionStore() *svc_gateway.DigestSessionStore {
	return svc_gateway.NewDigestSessionStore()
}

func NewGatewayService(
	accountRepo svc_contracts.AccountRepository,
	groupRepo svc_contracts.GroupRepository,
	usageLogRepo svc_contracts.UsageLogRepository,
	usageBillingRepo svc_contracts.UsageBillingRepository,
	userRepo svc_contracts.UserRepository,
	userSubRepo svc_contracts.UserSubscriptionRepository,
	userGroupRateRepo svc_contracts.UserGroupRateRepository,
	cache svc_gateway.GatewayCache,
	cfg *config.Config,
	schedulerSnapshot *svc_contracts.SchedulerSnapshotService,
	concurrencyService *svc_contracts.ConcurrencyService,
	billingService *svc_contracts.BillingService,
	rateLimitService *svc_gateway.RateLimitService,
	billingCacheService *svc_entitlement.BillingCacheService,
	identityService *svc_contracts.IdentityService,
	httpUpstream svc_contracts.HTTPUpstream,
	deferredService *svc_contracts.DeferredService,
	claudeTokenProvider *svc_credentials.ClaudeTokenProvider,
	sessionLimitCache svc_contracts.SessionLimitCache,
	rpmCache svc_contracts.RPMCache,
	digestStore *svc_gateway.DigestSessionStore,
	settingService *svc_settings.SettingService,
	tlsFPProfileService *svc_contracts.TLSFingerprintProfileService,
	channelService *svc_contracts.ChannelService,
	resolver *svc_contracts.ModelPricingResolver,
	compositeResolver *svc_contracts.CompositeRouteResolver,
	balanceNotifyService *svc_entitlement.BalanceNotifyService,
	userPlatformQuotaRepo svc_contracts.UserPlatformQuotaRepository,
) *svc_gateway.GatewayService {
	return svc_gateway.NewGatewayService(accountRepo, groupRepo, usageLogRepo, usageBillingRepo, userRepo, userSubRepo, userGroupRateRepo, cache, cfg, schedulerSnapshot, concurrencyService, billingService, rateLimitService, billingCacheService, identityService, httpUpstream, deferredService, claudeTokenProvider, sessionLimitCache, rpmCache, digestStore, settingService, tlsFPProfileService, channelService, resolver, compositeResolver, balanceNotifyService, userPlatformQuotaRepo)
}

func NewGeminiCachedContentPublicID() (string, error) {
	return svc_gateway.NewGeminiCachedContentPublicID()
}

func NewGeminiCachedContentService(repo svc_gateway.GeminiCachedContentRepository, compat *svc_gateway.GeminiMessagesCompatService, cfg *config.Config) *svc_gateway.GeminiCachedContentService {
	return svc_gateway.NewGeminiCachedContentService(repo, compat, cfg)
}

func NewGeminiMessagesCompatService(
	accountRepo svc_contracts.AccountRepository,
	groupRepo svc_contracts.GroupRepository,
	cache svc_gateway.GatewayCache,
	schedulerSnapshot *svc_contracts.SchedulerSnapshotService,
	tokenProvider *svc_credentials.GeminiTokenProvider,
	rateLimitService *svc_gateway.RateLimitService,
	httpUpstream svc_contracts.HTTPUpstream,
	antigravityGatewayService *svc_gateway.AntigravityGatewayService,
	cfg *config.Config,
) *svc_gateway.GeminiMessagesCompatService {
	return svc_gateway.NewGeminiMessagesCompatService(accountRepo, groupRepo, cache, schedulerSnapshot, tokenProvider, rateLimitService, httpUpstream, antigravityGatewayService, cfg)
}

func NewGeminiOAuthService(
	proxyRepo svc_contracts.ProxyRepository,
	oauthClient svc_gateway.GeminiOAuthClient,
	codeAssist svc_gateway.GeminiCliCodeAssistClient,
	driveClient geminicli.DriveClient,
	cfg *config.Config,
) *svc_contracts.GeminiOAuthService {
	return svc_gateway.NewGeminiOAuthService(proxyRepo, oauthClient, codeAssist, driveClient, cfg)
}

func NewGrokOAuthService(proxyRepo svc_contracts.ProxyRepository, oauthClient svc_gateway.GrokOAuthClient, configs ...*config.Config) *svc_contracts.GrokOAuthService {
	return svc_gateway.NewGrokOAuthService(proxyRepo, oauthClient, configs...)
}

func NewGrokQuotaFetcher() *svc_contracts.GrokQuotaFetcher { return svc_gateway.NewGrokQuotaFetcher() }

func NewImageTaskService(store svc_gateway.ImageTaskStore) *svc_gateway.ImageTaskService {
	return svc_gateway.NewImageTaskService(store)
}

func NewImageTaskServiceWithOptions(store svc_gateway.ImageTaskStore, ttl, executionTimeout time.Duration) *svc_gateway.ImageTaskService {
	return svc_gateway.NewImageTaskServiceWithOptions(store, ttl, executionTimeout)
}

func NewImageTaskServiceWithResolver(store svc_gateway.ImageTaskStore, resolve svc_contracts.ImageStorageResolver, ttl, executionTimeout time.Duration) *svc_gateway.ImageTaskService {
	return svc_gateway.NewImageTaskServiceWithResolver(store, resolve, ttl, executionTimeout)
}

func NewImageTaskServiceWithUploader(store svc_gateway.ImageTaskStore, uploader *svc_contracts.ImageResultUploader, ttl, executionTimeout time.Duration) *svc_gateway.ImageTaskService {
	return svc_gateway.NewImageTaskServiceWithUploader(store, uploader, ttl, executionTimeout)
}

func NewModelPricingResolver(channelService *svc_contracts.ChannelService, billingService *svc_contracts.BillingService) *svc_contracts.ModelPricingResolver {
	return svc_gateway.NewModelPricingResolver(channelService, billingService)
}

func NewOAuthService(proxyRepo svc_contracts.ProxyRepository, oauthClient svc_gateway.ClaudeOAuthClient) *svc_contracts.OAuthService {
	return svc_gateway.NewOAuthService(proxyRepo, oauthClient)
}

func NewOpenAICodexClientRestrictionDetector(cfg *config.Config) *svc_gateway.OpenAICodexClientRestrictionDetector {
	return svc_gateway.NewOpenAICodexClientRestrictionDetector(cfg)
}

func NewOpenAIGatewayService(
	accountRepo svc_contracts.AccountRepository,
	usageLogRepo svc_contracts.UsageLogRepository,
	usageBillingRepo svc_contracts.UsageBillingRepository,
	userRepo svc_contracts.UserRepository,
	userSubRepo svc_contracts.UserSubscriptionRepository,
	userGroupRateRepo svc_contracts.UserGroupRateRepository,
	cache svc_gateway.GatewayCache,
	cfg *config.Config,
	schedulerSnapshot *svc_contracts.SchedulerSnapshotService,
	concurrencyService *svc_contracts.ConcurrencyService,
	billingService *svc_contracts.BillingService,
	rateLimitService *svc_gateway.RateLimitService,
	billingCacheService *svc_entitlement.BillingCacheService,
	httpUpstream svc_contracts.HTTPUpstream,
	deferredService *svc_contracts.DeferredService,
	openAITokenProvider *svc_credentials.OpenAITokenProvider,
	grokTokenProvider *svc_credentials.GrokTokenProvider,
	resolver *svc_contracts.ModelPricingResolver,
	channelService *svc_contracts.ChannelService,
	balanceNotifyService *svc_entitlement.BalanceNotifyService,
	settingService *svc_settings.SettingService,
	userPlatformQuotaRepo svc_contracts.UserPlatformQuotaRepository,
) *svc_gateway.OpenAIGatewayService {
	return svc_gateway.NewOpenAIGatewayService(accountRepo, usageLogRepo, usageBillingRepo, userRepo, userSubRepo, userGroupRateRepo, cache, cfg, schedulerSnapshot, concurrencyService, billingService, rateLimitService, billingCacheService, httpUpstream, deferredService, openAITokenProvider, grokTokenProvider, resolver, channelService, balanceNotifyService, settingService, userPlatformQuotaRepo)
}

func NewOpenAIOAuthService(proxyRepo svc_contracts.ProxyRepository, oauthClient svc_gateway.OpenAIOAuthClient) *svc_contracts.OpenAIOAuthService {
	return svc_gateway.NewOpenAIOAuthService(proxyRepo, oauthClient)
}

func NewOpenAIWSClientCloseError(statusCode coderws.StatusCode, reason string, err error) error {
	return svc_gateway.NewOpenAIWSClientCloseError(statusCode, reason, err)
}

func NewOpenAIWSProtocolResolver(cfg *config.Config) svc_gateway.OpenAIWSProtocolResolver {
	return svc_gateway.NewOpenAIWSProtocolResolver(cfg)
}

func NewOpenAIWSSessionPreemptedError() error { return svc_gateway.NewOpenAIWSSessionPreemptedError() }

func NewOpenAIWSStateStore(cache svc_gateway.GatewayCache) svc_gateway.OpenAIWSStateStore {
	return svc_gateway.NewOpenAIWSStateStore(cache)
}

func NewOpsService(opsRepo svc_contracts.OpsRepository, settingRepo svc_contracts.SettingRepository, cfg *config.Config, accountRepo svc_contracts.AccountRepository, userRepo svc_contracts.UserRepository, concurrencyService *svc_contracts.ConcurrencyService, gatewayService *svc_gateway.GatewayService, openAIGatewayService *svc_gateway.OpenAIGatewayService, geminiCompatService *svc_gateway.GeminiMessagesCompatService, antigravityGatewayService *svc_gateway.AntigravityGatewayService, systemLogSink *svc_contracts.OpsSystemLogSink) *svc_contracts.OpsService {
	return svc_gateway.NewOpsService(opsRepo, settingRepo, cfg, accountRepo, userRepo, concurrencyService, gatewayService, openAIGatewayService, geminiCompatService, antigravityGatewayService, systemLogSink)
}

func NewRateLimitService(accountRepo svc_contracts.AccountRepository, usageRepo svc_contracts.UsageLogRepository, cfg *config.Config, geminiQuotaService *svc_accountusage.GeminiQuotaService, tempUnschedCache svc_contracts.TempUnschedCache) *svc_gateway.RateLimitService {
	return svc_gateway.NewRateLimitService(accountRepo, usageRepo, cfg, geminiQuotaService, tempUnschedCache)
}

func NewRequestBodyRef(data []byte) *svc_gateway.RequestBodyRef {
	return svc_gateway.NewRequestBodyRef(data)
}

func NormalizeAntigravitySubscription(resp *antigravity.LoadCodeAssistResponse) svc_gateway.AntigravitySubscriptionResult {
	return svc_gateway.NormalizeAntigravitySubscription(resp)
}

func NormalizeChineseLLMThinking(body []byte, mappedModel string) ([]byte, bool) {
	return svc_gateway.NormalizeChineseLLMThinking(body, mappedModel)
}

func NormalizeClaudeOutputEffort(raw string) *string {
	return svc_gateway.NormalizeClaudeOutputEffort(raw)
}

func NormalizeCompactionTriggerInputOrder(body []byte) ([]byte, bool, error) {
	return svc_gateway.NormalizeCompactionTriggerInputOrder(body)
}

func NormalizeGLM53AnthropicThinking(body []byte, mappedModel string) ([]byte, bool) {
	return svc_gateway.NormalizeGLM53AnthropicThinking(body, mappedModel)
}

func NormalizeGLMOpenAIReasoningEffort(body []byte, mappedModel string) ([]byte, bool) {
	return svc_gateway.NormalizeGLMOpenAIReasoningEffort(body, mappedModel)
}

func NormalizeImageBillingTierOrDefault(size string) string {
	return svc_gateway.NormalizeImageBillingTierOrDefault(size)
}

func NormalizeOpenAICompactRequestBodyForTest(body []byte) ([]byte, bool, error) {
	return svc_gateway.NormalizeOpenAICompactRequestBodyForTest(body)
}

func NormalizeOpenAICompatRequestedModel(model string) string {
	return svc_gateway.NormalizeOpenAICompatRequestedModel(model)
}

func NormalizeSessionUserAgent(raw string) string { return svc_gateway.NormalizeSessionUserAgent(raw) }

func NormalizeVideoBillingDurationSecondsOrDefault(durationSeconds int) int {
	return svc_gateway.NormalizeVideoBillingDurationSecondsOrDefault(durationSeconds)
}

func NormalizeVideoBillingResolutionOrDefault(resolution string) string {
	return svc_gateway.NormalizeVideoBillingResolutionOrDefault(resolution)
}

func OpenAIBodyHasThinkingEnabled(body []byte) bool {
	return svc_gateway.OpenAIBodyHasThinkingEnabled(body)
}

func OpenAICompactClientStreamKeyForTest() string {
	return svc_gateway.OpenAICompactClientStreamKeyForTest()
}

func OpenAICompactKeepaliveAdjustedWrittenSize(c *gin.Context) int {
	return svc_gateway.OpenAICompactKeepaliveAdjustedWrittenSize(c)
}

func OpenAICompactSessionSeedKeyForTest() string {
	return svc_gateway.OpenAICompactSessionSeedKeyForTest()
}

func OpenAIImageSizeTierUnsupportedMessage(size string, tier string) string {
	return svc_gateway.OpenAIImageSizeTierUnsupportedMessage(size, tier)
}

func OpenAIImagesEndpointFromContext(ctx context.Context) bool {
	return svc_gateway.OpenAIImagesEndpointFromContext(ctx)
}

func OpenAIImagesJSONKeepaliveAdjustedWrittenSize(c *gin.Context) int {
	return svc_gateway.OpenAIImagesJSONKeepaliveAdjustedWrittenSize(c)
}

func OpenAIImagesJSONKeepalivePresent(c *gin.Context) bool {
	return svc_gateway.OpenAIImagesJSONKeepalivePresent(c)
}

func OpenAIImagesJSONKeepaliveStarted(c *gin.Context) bool {
	return svc_gateway.OpenAIImagesJSONKeepaliveStarted(c)
}

func OpenAIPricingAtFromContext(ctx context.Context) time.Time {
	return svc_gateway.OpenAIPricingAtFromContext(ctx)
}

func OpenAIProfitControlVeto(ctx context.Context, account *svc_contracts.Account) (bool, string) {
	return svc_gateway.OpenAIProfitControlVeto(ctx, account)
}

func OpenAIResponsesImageRequestSize(body []byte) string {
	return svc_gateway.OpenAIResponsesImageRequestSize(body)
}

func OpenAISilentRefusalClientMessage() string { return svc_gateway.OpenAISilentRefusalClientMessage() }

func OpenAIUpstreamStreamReadErrorDetails(err error) (code, message string, ok bool) {
	return svc_gateway.OpenAIUpstreamStreamReadErrorDetails(err)
}

func OpenAIWSCurrentTurnRetryPayload(err error) ([]byte, bool) {
	return svc_gateway.OpenAIWSCurrentTurnRetryPayload(err)
}

func ParseGatewayRequest(body *svc_gateway.RequestBodyRef, protocol string) (*svc_contracts.ParsedRequest, error) {
	return svc_gateway.ParseGatewayRequest(body, protocol)
}

func ParseGeminiCachedContentCreateRequest(body []byte, now time.Time, maxTTL time.Duration) (*svc_gateway.GeminiCachedContentCreateRequest, error) {
	return svc_gateway.ParseGeminiCachedContentCreateRequest(body, now, maxTTL)
}

func ParseGeminiCachedContentPatchRequest(body []byte, updateMask string, now time.Time, maxTTL time.Duration) (time.Duration, error) {
	return svc_gateway.ParseGeminiCachedContentPatchRequest(body, updateMask, now, maxTTL)
}

func ParseGeminiCachedContentPublicID(name string) (string, bool) {
	return svc_gateway.ParseGeminiCachedContentPublicID(name)
}

func ParseGeminiRateLimitResetTime(body []byte) *int64 {
	return svc_gateway.ParseGeminiRateLimitResetTime(body)
}

func ParseGeminiSessionValue(value string) (uuid string, accountID int64, ok bool) {
	return svc_gateway.ParseGeminiSessionValue(value)
}

func ParseGrokMediaRequest(contentType string, body []byte) svc_gateway.GrokMediaRequestInfo {
	return svc_gateway.ParseGrokMediaRequest(contentType, body)
}

func ParseSeedanceRequest(body []byte) (svc_gateway.GrokMediaRequestInfo, error) {
	return svc_gateway.ParseSeedanceRequest(body)
}

func PlatformFromAPIKey(apiKey *svc_contracts.APIKey) string {
	return svc_gateway.PlatformFromAPIKey(apiKey)
}

func PopulateWebSearchUsage(ctx context.Context, cfg *svc_contracts.WebSearchEmulationConfig) *svc_contracts.WebSearchEmulationConfig {
	return svc_gateway.PopulateWebSearchUsage(ctx, cfg)
}

func PrefetchedStickyAccountIDFromContext(ctx context.Context) (int64, bool) {
	return svc_gateway.PrefetchedStickyAccountIDFromContext(ctx)
}

func PrefetchedStickyGroupIDFromContext(ctx context.Context) (int64, bool) {
	return svc_gateway.PrefetchedStickyGroupIDFromContext(ctx)
}

func PrepareBedrockRequestBody(body []byte, modelID string, betaHeader string) ([]byte, error) {
	return svc_gateway.PrepareBedrockRequestBody(body, modelID, betaHeader)
}

func PrepareBedrockRequestBodyWithTokens(body []byte, modelID string, betaTokens []string, ccCompat bool) ([]byte, error) {
	return svc_gateway.PrepareBedrockRequestBodyWithTokens(body, modelID, betaTokens, ccCompat)
}

func QuotaPlatform(ctx context.Context, apiKey *svc_contracts.APIKey) string {
	return svc_gateway.QuotaPlatform(ctx, apiKey)
}

func ReadOpenAIWSClientMessage(
	controlCtx context.Context,
	conn *coderws.Conn,
	timeout time.Duration,
	timeoutStatus coderws.StatusCode,
	timeoutReason string,
) (coderws.MessageType, []byte, error) {
	return svc_gateway.ReadOpenAIWSClientMessage(controlCtx, conn, timeout, timeoutStatus, timeoutReason)
}

func ReadUpstreamResponseBody(reader io.Reader, cfg *config.Config, c *gin.Context, onTooLarge svc_gateway.TooLargeWriter) ([]byte, error) {
	return svc_gateway.ReadUpstreamResponseBody(reader, cfg, c, onTooLarge)
}

func RectifyThinkingBudget(body []byte) ([]byte, bool) {
	return svc_gateway.RectifyThinkingBudget(body)
}

func RemovePreviousResponseIDFromBody(body []byte) []byte {
	return svc_gateway.RemovePreviousResponseIDFromBody(body)
}

func ReplaceModelInBody(body []byte, newModel string) []byte {
	return svc_gateway.ReplaceModelInBody(body, newModel)
}

func RequestMetadataFallbackStats() (isMaxTokensOneHaiku, thinkingEnabled, prefetchedStickyAccount, prefetchedStickyGroup, singleAccountRetry, accountSwitchCount int64) {
	return svc_gateway.RequestMetadataFallbackStats()
}

func RequestedReasoningEffortFromContext(ctx context.Context) *string {
	return svc_gateway.RequestedReasoningEffortFromContext(ctx)
}

func ResetWebSearchUsage(ctx context.Context, providerType string) error {
	return svc_gateway.ResetWebSearchUsage(ctx, providerType)
}

func ResolveBedrockBetaTokens(betaHeader string, body []byte, modelID string) []string {
	return svc_gateway.ResolveBedrockBetaTokens(betaHeader, body, modelID)
}

func ResolveBillingServiceTier(requested, observed string) svc_gateway.ServiceTierBillingResolution {
	return svc_gateway.ResolveBillingServiceTier(requested, observed)
}

func ResolveImageBillingSize(inputSize string, outputSizes []string) svc_gateway.ImageBillingSizeResolution {
	return svc_gateway.ResolveImageBillingSize(inputSize, outputSizes)
}

func ResolveOpenAIAccountUpstreamModelForRequest(account *svc_contracts.Account, requestedModel string, requireCompact bool) string {
	return svc_gateway.ResolveOpenAIAccountUpstreamModelForRequest(account, requestedModel, requireCompact)
}

func ResolveOpenAIServiceTierBilling(account *svc_contracts.Account, requested, observed string) svc_gateway.ServiceTierBillingResolution {
	return svc_gateway.ResolveOpenAIServiceTierBilling(account, requested, observed)
}

func ResolveOpenAIWSClientFirstMessageTimeout(cfg *config.Config) time.Duration {
	return svc_gateway.ResolveOpenAIWSClientFirstMessageTimeout(cfg)
}

func ResolveOpenAIWSClientReadLimitBytes(cfg *config.Config) int64 {
	return svc_gateway.ResolveOpenAIWSClientReadLimitBytes(cfg)
}

func ResolveThinkingProtocol(modelID string) svc_gateway.ThinkingProtocol {
	return svc_gateway.ResolveThinkingProtocol(modelID)
}

func ResolvedTargetPlatformFromContext(ctx context.Context) (string, bool) {
	return svc_gateway.ResolvedTargetPlatformFromContext(ctx)
}

func ResolvedUpstreamModelFromContext(ctx context.Context) (string, bool) {
	return svc_gateway.ResolvedUpstreamModelFromContext(ctx)
}

func ResourceScopeFromContext(ctx context.Context) (svc_contracts.ResourceScope, bool) {
	return svc_gateway.ResourceScopeFromContext(ctx)
}

func RevalidatePrivateResource(ctx context.Context, repo svc_contracts.AccountRepository, account *svc_contracts.Account) error {
	return svc_gateway.RevalidatePrivateResource(ctx, repo, account)
}

func RewriteGeminiCachedContentReference(body []byte, ref *svc_gateway.GeminiCachedContentReference, upstreamName string) ([]byte, error) {
	return svc_gateway.RewriteGeminiCachedContentReference(body, ref, upstreamName)
}

func SanitizeOpenAICrossModeFailoverReasoning(body []byte) (sanitized []byte, changed bool, err error) {
	return svc_gateway.SanitizeOpenAICrossModeFailoverReasoning(body)
}

func SanitizeUpstreamErrorMessage(message string) string {
	return svc_gateway.SanitizeUpstreamErrorMessage(message)
}

func SanitizeWebSearchConfig(ctx context.Context, cfg *svc_contracts.WebSearchEmulationConfig) *svc_contracts.WebSearchEmulationConfig {
	return svc_gateway.SanitizeWebSearchConfig(ctx, cfg)
}

func SeedanceTaskKey(id string) string { return svc_gateway.SeedanceTaskKey(id) }

func SetActualOpenAIUpstreamEndpoint(c *gin.Context, endpoint string) {
	svc_gateway.SetActualOpenAIUpstreamEndpoint(c, endpoint)
}

func SetCodexCanonicalUserAgentResolver(resolver func() string) {
	svc_gateway.SetCodexCanonicalUserAgentResolver(resolver)
}

func SetCodexIdentityEnforcementEnabled(enabled bool) {
	svc_gateway.SetCodexIdentityEnforcementEnabled(enabled)
}

func SetOpenAIClientTransport(c *gin.Context, transport svc_gateway.OpenAIClientTransport) {
	svc_gateway.SetOpenAIClientTransport(c, transport)
}

func SetOpenAIHTTPResponseOwner(c *gin.Context, userID, apiKeyID int64) {
	svc_gateway.SetOpenAIHTTPResponseOwner(c, userID, apiKeyID)
}

func SetOpenAIImageIntentHint(c *gin.Context, imageIntent bool) {
	svc_gateway.SetOpenAIImageIntentHint(c, imageIntent)
}

func SetOpsLatencyMs(c *gin.Context, key string, value int64) {
	svc_gateway.SetOpsLatencyMs(c, key, value)
}

func SetOpsUpstreamModel(c *gin.Context, model string) { svc_gateway.SetOpsUpstreamModel(c, model) }

func ShouldApplyRetryFilters(modelID string) bool {
	return svc_gateway.ShouldApplyRetryFilters(modelID)
}

func ShouldPreFilterThinkingBlocks(modelID string) bool {
	return svc_gateway.ShouldPreFilterThinkingBlocks(modelID)
}

func ShouldRectifyThinkingSignatureError(modelID string) bool {
	return svc_gateway.ShouldRectifyThinkingSignatureError(modelID)
}

func SingleAccountRetryFromContext(ctx context.Context) (bool, bool) {
	return svc_gateway.SingleAccountRetryFromContext(ctx)
}

func SnapshotOpenAICompatibilityFallbackMetrics() svc_gateway.OpenAICompatibilityFallbackMetricsSnapshot {
	return svc_gateway.SnapshotOpenAICompatibilityFallbackMetrics()
}

func SortedImageBillingBreakdownKeys(breakdown map[string]int) []string {
	return svc_gateway.SortedImageBillingBreakdownKeys(breakdown)
}

func StableGrokAudioBillingRequestID(upstreamRequestID string) string {
	return svc_gateway.StableGrokAudioBillingRequestID(upstreamRequestID)
}

func StableGrokRealtimeBillingRequestID(sessionID string) string {
	return svc_gateway.StableGrokRealtimeBillingRequestID(sessionID)
}

func StableGrokVideoBillingRequestID(taskRequestID string) string {
	return svc_gateway.StableGrokVideoBillingRequestID(taskRequestID)
}

func StartOpenAICompactSSEKeepalive(c *gin.Context, interval time.Duration) func() {
	return svc_gateway.StartOpenAICompactSSEKeepalive(c, interval)
}

func StartOpenAIImagesJSONKeepalive(c *gin.Context, interval time.Duration) func() {
	return svc_gateway.StartOpenAIImagesJSONKeepalive(c, interval)
}

func StopOpenAICompactSSEKeepaliveCommitted(c *gin.Context) bool {
	return svc_gateway.StopOpenAICompactSSEKeepaliveCommitted(c)
}

func StopOpenAIImagesJSONKeepaliveCommitted(c *gin.Context) bool {
	return svc_gateway.StopOpenAIImagesJSONKeepaliveCommitted(c)
}

func StripEmptyTextBlocks(body []byte) []byte { return svc_gateway.StripEmptyTextBlocks(body) }

func SupportsVerbosity(model string) bool { return svc_gateway.SupportsVerbosity(model) }

func TestWebSearch(ctx context.Context, query string) (*svc_gateway.WebSearchTestResult, error) {
	return svc_gateway.TestWebSearch(ctx, query)
}

func ThinkingEnabledFromContext(ctx context.Context) (bool, bool) {
	return svc_gateway.ThinkingEnabledFromContext(ctx)
}

func UpstreamRequestIDFromHeaders(account *svc_contracts.Account, h http.Header) string {
	return svc_gateway.UpstreamRequestIDFromHeaders(account, h)
}

func UpstreamRequestIDHeaderName(account *svc_contracts.Account) string {
	return svc_gateway.UpstreamRequestIDHeaderName(account)
}

func ValidateLiveCallRequest(request *svc_gateway.LiveCallRequest) error {
	return svc_gateway.ValidateLiveCallRequest(request)
}

func ValidateOpenAIAgentIdentityPrivateKey(encoded string) error {
	return svc_gateway.ValidateOpenAIAgentIdentityPrivateKey(encoded)
}

func ValidateOpenAIServiceTierField(body []byte) (string, error) {
	return svc_gateway.ValidateOpenAIServiceTierField(body)
}

func WithCompositeRouteDecision(ctx context.Context, decision svc_contracts.CompositeRouteDecision) context.Context {
	return svc_gateway.WithCompositeRouteDecision(ctx, decision)
}

func WithForceCacheBilling(ctx context.Context) context.Context {
	return svc_gateway.WithForceCacheBilling(ctx)
}

func WithForwardGeminiSession(groupID int64, sessionHash string) svc_gateway.ForwardGeminiOption {
	return svc_gateway.WithForwardGeminiSession(groupID, sessionHash)
}

func WithGatewayTokenRequestPricing(ctx context.Context) (context.Context, time.Time) {
	return svc_gateway.WithGatewayTokenRequestPricing(ctx)
}

func WithGeminiCachedContentBound(ctx context.Context) context.Context {
	return svc_gateway.WithGeminiCachedContentBound(ctx)
}

func WithHTTPUpstreamPublicHostsOnly(ctx context.Context) context.Context {
	return svc_gateway.WithHTTPUpstreamPublicHostsOnly(ctx)
}

func WithOpenAIForwardModel(ctx context.Context, forwardModel string, useCompactModelMapping bool) context.Context {
	return svc_gateway.WithOpenAIForwardModel(ctx, forwardModel, useCompactModelMapping)
}

func WithOpenAIGuardianParentAffinity(ctx context.Context, c *gin.Context, body []byte, requestedModel string) context.Context {
	return svc_gateway.WithOpenAIGuardianParentAffinity(ctx, c, body, requestedModel)
}

func WithOpenAIImageGenerationIntent(ctx context.Context) context.Context {
	return svc_gateway.WithOpenAIImageGenerationIntent(ctx)
}

func WithOpenAIImageSizeRouting(ctx context.Context, size string) context.Context {
	return svc_gateway.WithOpenAIImageSizeRouting(ctx, size)
}

func WithOpenAIImagesEndpoint(ctx context.Context) context.Context {
	return svc_gateway.WithOpenAIImagesEndpoint(ctx)
}

func WithOpenAIProfitControlSuppressed(ctx context.Context) context.Context {
	return svc_gateway.WithOpenAIProfitControlSuppressed(ctx)
}

func WithOpenAIReasoningEffortPolicy(ctx context.Context, maxEffort string, mappings []svc_contracts.ReasoningEffortMapping, overLimit string) context.Context {
	return svc_gateway.WithOpenAIReasoningEffortPolicy(ctx, maxEffort, mappings, overLimit)
}

func WithRequestedReasoningEffort(ctx context.Context, effort string) context.Context {
	return svc_gateway.WithRequestedReasoningEffort(ctx, effort)
}

func WithSessionBinding(ctx context.Context, binding *svc_contracts.SessionBinding) context.Context {
	return svc_gateway.WithSessionBinding(ctx, binding)
}

func WithSingleAccountRetryProbe(ctx context.Context, check func(ctx context.Context) bool) context.Context {
	return svc_gateway.WithSingleAccountRetryProbe(ctx, check)
}

func WriteOpenAIUpstreamClientError(c *gin.Context, statusCode int, body []byte, upstreamMsg string) {
	svc_gateway.WriteOpenAIUpstreamClientError(c, statusCode, body, upstreamMsg)
}

type AccountSchedulingThresholdDecision = svc_gateway.AccountSchedulingThresholdDecision

type AccountSelectionResult = svc_gateway.AccountSelectionResult

type AccountStatsPricingRule = svc_gateway.AccountStatsPricingRule

type AccountWaitPlan = svc_gateway.AccountWaitPlan

type AntigravityAuthURLResult = svc_gateway.AntigravityAuthURLResult

type AntigravityExchangeCodeInput = svc_gateway.AntigravityExchangeCodeInput

type AntigravityGatewayService = svc_gateway.AntigravityGatewayService

type AntigravitySubscriptionResult = svc_gateway.AntigravitySubscriptionResult

type AntigravityTokenInfo = svc_gateway.AntigravityTokenInfo

type AudioUsage = svc_gateway.AudioUsage

type BetaBlockedError = svc_gateway.BetaBlockedError

type Channel = svc_gateway.Channel

type ChannelMappingResult = svc_gateway.ChannelMappingResult

type ChannelUsageFields = svc_gateway.ChannelUsageFields

type ChatGPTAccountInfo = svc_gateway.ChatGPTAccountInfo

type ClaudeCodeValidator = svc_gateway.ClaudeCodeValidator

type ClaudeOAuthClient = svc_gateway.ClaudeOAuthClient

type ClaudeUsage = svc_gateway.ClaudeUsage

type CodexClientRestrictionDetectionResult = svc_gateway.CodexClientRestrictionDetectionResult

type CodexClientRestrictionDetector = svc_gateway.CodexClientRestrictionDetector

type CodexToolCorrector = svc_gateway.CodexToolCorrector

type CompositeModelOwnership = svc_gateway.CompositeModelOwnership

type CookieAuthInput = svc_gateway.CookieAuthInput

type CostInput = svc_gateway.CostInput

type CyberPolicyMark = svc_gateway.CyberPolicyMark

type CyberPolicyUsageInput = svc_gateway.CyberPolicyUsageInput

type CyberSessionBlockStore = svc_gateway.CyberSessionBlockStore

type DigestSessionStore = svc_gateway.DigestSessionStore

type ErrInvalidOpenAIServiceTier = svc_gateway.ErrInvalidOpenAIServiceTier

type ErrorPolicyResult = svc_gateway.ErrorPolicyResult

type ExchangeCodeInput = svc_gateway.ExchangeCodeInput

type ForwardGeminiOption = svc_gateway.ForwardGeminiOption

type ForwardResult = svc_gateway.ForwardResult

type GatewayCache = svc_gateway.GatewayCache

type GatewayFailureReason = svc_gateway.GatewayFailureReason

type GatewayFailureScope = svc_gateway.GatewayFailureScope

type GatewayFailureStage = svc_gateway.GatewayFailureStage

type GatewayOpenAIWSSchedulerScoreWeightsView = svc_gateway.GatewayOpenAIWSSchedulerScoreWeightsView

type GatewayService = svc_gateway.GatewayService

type GeminiAuthURLResult = svc_gateway.GeminiAuthURLResult

type GeminiCachedContent = svc_gateway.GeminiCachedContent

type GeminiCachedContentCreateRequest = svc_gateway.GeminiCachedContentCreateRequest

type GeminiCachedContentMalformedResponseError = svc_gateway.GeminiCachedContentMalformedResponseError

type GeminiCachedContentMutation = svc_gateway.GeminiCachedContentMutation

type GeminiCachedContentReference = svc_gateway.GeminiCachedContentReference

type GeminiCachedContentRepository = svc_gateway.GeminiCachedContentRepository

type GeminiCachedContentService = svc_gateway.GeminiCachedContentService

type GeminiCachedContentUpstream = svc_gateway.GeminiCachedContentUpstream

type GeminiCachedContentUpstreamError = svc_gateway.GeminiCachedContentUpstreamError

type GeminiCliCodeAssistClient = svc_gateway.GeminiCliCodeAssistClient

type GeminiExchangeCodeInput = svc_gateway.GeminiExchangeCodeInput

type GeminiMessagesCompatService = svc_gateway.GeminiMessagesCompatService

type GeminiOAuthCapabilities = svc_gateway.GeminiOAuthCapabilities

type GeminiOAuthClient = svc_gateway.GeminiOAuthClient

type GeminiTokenInfo = svc_gateway.GeminiTokenInfo

type GenerateAuthURLResult = svc_gateway.GenerateAuthURLResult

type GrokAuthURLResult = svc_gateway.GrokAuthURLResult

type GrokExchangeCodeInput = svc_gateway.GrokExchangeCodeInput

type GrokFreeQuotaPolicy = svc_gateway.GrokFreeQuotaPolicy

type GrokMediaRequestInfo = svc_gateway.GrokMediaRequestInfo

type GrokOAuthCapabilities = svc_gateway.GrokOAuthCapabilities

type GrokOAuthClient = svc_gateway.GrokOAuthClient

type GrokOAuthReconciler = svc_gateway.GrokOAuthReconciler

type GrokPasswordLoginResult = svc_gateway.GrokPasswordLoginResult

type GrokRealtimeDialError = svc_gateway.GrokRealtimeDialError

type GrokRealtimeUpstream = svc_gateway.GrokRealtimeUpstream

type GrokTokenInfo = svc_gateway.GrokTokenInfo

type GrokVideoPendingBilling = svc_gateway.GrokVideoPendingBilling

type ImageBillingSizeResolution = svc_gateway.ImageBillingSizeResolution

type ImagePriceConfig = svc_gateway.ImagePriceConfig

type ImageTask = svc_gateway.ImageTask

type ImageTaskOwner = svc_gateway.ImageTaskOwner

type ImageTaskRecord = svc_gateway.ImageTaskRecord

type ImageTaskService = svc_gateway.ImageTaskService

type ImageTaskStore = svc_gateway.ImageTaskStore

type InflightEstimateKind = svc_gateway.InflightEstimateKind

type InflightEstimateRequest = svc_gateway.InflightEstimateRequest

type Internal500CounterCache = svc_gateway.Internal500CounterCache

type LiveAttestationUnavailableError = svc_gateway.LiveAttestationUnavailableError

type LiveCallCreated = svc_gateway.LiveCallCreated

type LiveCallIdentity = svc_gateway.LiveCallIdentity

type LiveCallRecord = svc_gateway.LiveCallRecord

type LiveCallRequest = svc_gateway.LiveCallRequest

type LiveCallStore = svc_gateway.LiveCallStore

type LiveConcurrencyCache = svc_gateway.LiveConcurrencyCache

type ModelAvailabilityDiagnoser = svc_gateway.ModelAvailabilityDiagnoser

type ModelAvailabilityDiagnosis = svc_gateway.ModelAvailabilityDiagnosis

type NextAccountAction = svc_gateway.NextAccountAction

type OpenAI403CounterCache = svc_gateway.OpenAI403CounterCache

type OpenAIAPIKeyHealthCache = svc_gateway.OpenAIAPIKeyHealthCache

type OpenAIAccountScheduleDecision = svc_gateway.OpenAIAccountScheduleDecision

type OpenAIAccountScheduleRequest = svc_gateway.OpenAIAccountScheduleRequest

type OpenAIAccountScheduler = svc_gateway.OpenAIAccountScheduler

type OpenAIAccountSchedulerMetricsSnapshot = svc_gateway.OpenAIAccountSchedulerMetricsSnapshot

type OpenAIAccountSchedulerScoreSnapshot = svc_gateway.OpenAIAccountSchedulerScoreSnapshot

type OpenAIAuthURLResult = svc_gateway.OpenAIAuthURLResult

type OpenAIClientTransport = svc_gateway.OpenAIClientTransport

type OpenAICodexClientRestrictionDetector = svc_gateway.OpenAICodexClientRestrictionDetector

type OpenAICompatibilityFallbackMetricsSnapshot = svc_gateway.OpenAICompatibilityFallbackMetricsSnapshot

type OpenAIExchangeCodeInput = svc_gateway.OpenAIExchangeCodeInput

type OpenAIFastBlockedError = svc_gateway.OpenAIFastBlockedError

type OpenAIForwardResult = svc_gateway.OpenAIForwardResult

type OpenAIGatewayService = svc_gateway.OpenAIGatewayService

type OpenAIOAuth429FailoverState = svc_gateway.OpenAIOAuth429FailoverState

type OpenAIOAuthClient = svc_gateway.OpenAIOAuthClient

type OpenAIRecordUsageInput = svc_gateway.OpenAIRecordUsageInput

type OpenAIResponsesImageBillingConfig = svc_gateway.OpenAIResponsesImageBillingConfig

type OpenAIUpstreamTransport = svc_gateway.OpenAIUpstreamTransport

type OpenAIUsage = svc_gateway.OpenAIUsage

type OpenAIWSClientCloseError = svc_gateway.OpenAIWSClientCloseError

type OpenAIWSIngressHooks = svc_gateway.OpenAIWSIngressHooks

type OpenAIWSPerformanceMetricsSnapshot = svc_gateway.OpenAIWSPerformanceMetricsSnapshot

type OpenAIWSPoolMetricsSnapshot = svc_gateway.OpenAIWSPoolMetricsSnapshot

type OpenAIWSProtocolDecision = svc_gateway.OpenAIWSProtocolDecision

type OpenAIWSProtocolResolver = svc_gateway.OpenAIWSProtocolResolver

type OpenAIWSRetryMetricsSnapshot = svc_gateway.OpenAIWSRetryMetricsSnapshot

type OpenAIWSSessionPreemptionCache = svc_gateway.OpenAIWSSessionPreemptionCache

type OpenAIWSStateStore = svc_gateway.OpenAIWSStateStore

type PluginAccountInfo = svc_gateway.PluginAccountInfo

type PluginOutboundIdentity = svc_gateway.PluginOutboundIdentity

type PromptTooLongError = svc_gateway.PromptTooLongError

type RateLimitService = svc_gateway.RateLimitService

type ReasoningEffortMappingDeniedError = svc_gateway.ReasoningEffortMappingDeniedError

type ReasoningEffortOverLimitError = svc_gateway.ReasoningEffortOverLimitError

type RecordUsageInput = svc_gateway.RecordUsageInput

type RequestBodyRef = svc_gateway.RequestBodyRef

type ResolvedPricing = svc_gateway.ResolvedPricing

type ServiceTierBillingResolution = svc_gateway.ServiceTierBillingResolution

type SessionContext = svc_gateway.SessionContext

type SystemOneForwardResult = svc_gateway.SystemOneForwardResult

type SystemOneUpstreamError = svc_gateway.SystemOneUpstreamError

type TempUnschedulableRule = svc_gateway.TempUnschedulableRule

type ThinkingProtocol = svc_gateway.ThinkingProtocol

type TimeoutCounterCache = svc_gateway.TimeoutCounterCache

type TokenCostRequest = svc_gateway.TokenCostRequest

type TooLargeWriter = svc_gateway.TooLargeWriter

type ToolCallOutputContextCoverage = svc_gateway.ToolCallOutputContextCoverage

type ToolContinuationSignals = svc_gateway.ToolContinuationSignals

type ToolCorrectionStats = svc_gateway.ToolCorrectionStats

type ToolNameRewrite = svc_gateway.ToolNameRewrite

type UpstreamBillingRateSnapshotItem = svc_gateway.UpstreamBillingRateSnapshotItem

type UpstreamFailoverError = svc_gateway.UpstreamFailoverError

type UpstreamHTTPResult = svc_gateway.UpstreamHTTPResult

type UsageTokens = svc_gateway.UsageTokens

type VideoPriceConfig = svc_gateway.VideoPriceConfig

type WebSearchTestResult = svc_gateway.WebSearchTestResult

var ErrClaudeCodeOnly = svc_gateway.ErrClaudeCodeOnly

var ErrGeminiCachedContentExists = svc_gateway.ErrGeminiCachedContentExists

var ErrGeminiCachedContentMutationConflict = svc_gateway.ErrGeminiCachedContentMutationConflict

var ErrGeminiCachedContentNotFound = svc_gateway.ErrGeminiCachedContentNotFound

var ErrGeminiCachedContentRequestNotSent = svc_gateway.ErrGeminiCachedContentRequestNotSent

var ErrImageTaskForbidden = svc_gateway.ErrImageTaskForbidden

var ErrImageTaskNotFound = svc_gateway.ErrImageTaskNotFound

var ErrImageTaskUnavailable = svc_gateway.ErrImageTaskUnavailable

var ErrLiveCallNotFound = svc_gateway.ErrLiveCallNotFound

var ErrLiveConcurrencyFull = svc_gateway.ErrLiveConcurrencyFull

var ErrLiveControllerChanged = svc_gateway.ErrLiveControllerChanged

var ErrLiveIdentityMismatch = svc_gateway.ErrLiveIdentityMismatch

var ErrLiveUnavailable = svc_gateway.ErrLiveUnavailable

var ErrModelPricingUnavailable = svc_gateway.ErrModelPricingUnavailable

var ErrNoAvailableAccounts = svc_gateway.ErrNoAvailableAccounts

var ErrNoAvailableCompactAccounts = svc_gateway.ErrNoAvailableCompactAccounts

var ErrNoPinnedCodexModelsAccounts = svc_gateway.ErrNoPinnedCodexModelsAccounts

var ErrOpenAIUpstreamStreamTruncated = svc_gateway.ErrOpenAIUpstreamStreamTruncated

var ErrOpenAIWSIngressLeaseLost = svc_gateway.ErrOpenAIWSIngressLeaseLost

var ErrReasoningContentNotFound = svc_gateway.ErrReasoningContentNotFound

var ErrStickySessionNotFound = svc_gateway.ErrStickySessionNotFound

var ErrUpstreamResponseBodyTooLarge = svc_gateway.ErrUpstreamResponseBodyTooLarge

var ForceCacheBillingContextKey = svc_gateway.ForceCacheBillingContextKey
