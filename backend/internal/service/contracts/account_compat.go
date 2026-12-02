package contracts

import (
	context "context"
	xai "github.com/Wei-Shaw/sub2api/internal/pkg/xai"
	accountdomain "github.com/Wei-Shaw/sub2api/internal/service/account"

	time "time"
)

type Account = accountdomain.Account

type OpenAIEndpointCapability = accountdomain.OpenAIEndpointCapability

const OpenAILongContextBillingEnabledKey = accountdomain.OpenAILongContextBillingEnabledKey

func NormalizeAccountNotes(value *string) *string { return accountdomain.NormalizeAccountNotes(value) }

func stringMappingFromRaw(raw any) map[string]string { return accountdomain.StringMappingFromRaw(raw) }

func MatchWildcard(pattern, str string) bool { return accountdomain.MatchWildcard(pattern, str) }

func ComputeQuotaResetAt(extra map[string]any) { accountdomain.ComputeQuotaResetAt(extra) }

func NormalizeFixedQuotaWindows(extra map[string]any) {
	accountdomain.NormalizeFixedQuotaWindows(extra)
}

func ValidateQuotaResetConfig(extra map[string]any) error {
	return accountdomain.ValidateQuotaResetConfig(extra)
}

func InternalParseExtraInt(value any) int { return accountdomain.InternalParseExtraInt(value) }

func PersistAccountCredentials(ctx context.Context, repo AccountRepository, account *Account, credentials map[string]any) error {
	return accountdomain.PersistAccountCredentials(ctx, repo, account, credentials)
}

const CredKeyHeaderOverrideEnabled = accountdomain.CredKeyHeaderOverrideEnabled

const CredKeyHeaderOverrides = accountdomain.CredKeyHeaderOverrides

type AccountSchedulingThresholdReasonInput = accountdomain.AccountSchedulingThresholdReasonInput

var ErrAccountNotFound = accountdomain.ErrAccountNotFound

type AccountRepository = accountdomain.AccountRepository

type AccountBulkUpdate = accountdomain.AccountBulkUpdate

func ParseTime(s string) (time.Time, error) { return accountdomain.ParseTime(s) }

const AnthropicAPIKeyAuthSchemeAuthorizationBearer = accountdomain.AnthropicAPIKeyAuthSchemeAuthorizationBearer

const CreditsExhaustedKey = accountdomain.CreditsExhaustedKey

const AntigravityPrivacySet = accountdomain.AntigravityPrivacySet

const EmailSendTimeout = accountdomain.EmailSendTimeout

const BillingModeToken = accountdomain.BillingModeToken

const BillingModePerRequest = accountdomain.BillingModePerRequest

const BillingModeImage = accountdomain.BillingModeImage

type ChannelModelPricing = accountdomain.ChannelModelPricing

type PricingInterval = accountdomain.PricingInterval

func ResolveCredentialAccount(ctx context.Context, repo AccountRepository, account *Account) (*Account, error) {
	return accountdomain.ResolveCredentialAccount(ctx, repo, account)
}

func SanitizeStoredCredentials(platform string, creds map[string]any) map[string]any {
	return accountdomain.SanitizeStoredCredentials(platform, creds)
}

const ToolNameWebSearch = accountdomain.ToolNameWebSearch

type GrokMediaEndpoint = accountdomain.GrokMediaEndpoint

const GrokMediaEndpointImagesGenerations = accountdomain.GrokMediaEndpointImagesGenerations

const GrokMediaEndpointImagesEdits = accountdomain.GrokMediaEndpointImagesEdits

const GrokMediaEndpointVideosGenerations = accountdomain.GrokMediaEndpointVideosGenerations

const GrokMediaEndpointVideosEdits = accountdomain.GrokMediaEndpointVideosEdits

const GrokMediaEndpointVideosExtensions = accountdomain.GrokMediaEndpointVideosExtensions

const GrokMediaEndpointVideoStatus = accountdomain.GrokMediaEndpointVideoStatus

const GrokMediaEndpointVideoContent = accountdomain.GrokMediaEndpointVideoContent

func IsGrokCLIProxyTarget(rawURL string) bool { return accountdomain.IsGrokCLIProxyTarget(rawURL) }

const GrokQuotaSnapshotExtraKey = accountdomain.GrokQuotaSnapshotExtraKey

func GrokBillingSnapshotFromExtra(extra map[string]any) (*xai.BillingSummary, error) {
	return accountdomain.GrokBillingSnapshotFromExtra(extra)
}

func GrokQuotaSnapshotFromExtra(extra map[string]any) (*xai.QuotaSnapshot, error) {
	return accountdomain.GrokQuotaSnapshotFromExtra(extra)
}

const GrokQuotaProbeInput = accountdomain.GrokQuotaProbeInput

const GrokQuotaDefaultModel = accountdomain.GrokQuotaDefaultModel

const GrokBillingExtraKey = accountdomain.GrokBillingExtraKey

type OpenAIMessagesDispatchModelConfig = accountdomain.OpenAIMessagesDispatchModelConfig

type GroupCodexModelsManifestConfig = accountdomain.GroupCodexModelsManifestConfig

type ReasoningEffortMapping = accountdomain.ReasoningEffortMapping

type Group = accountdomain.Group

func parseMinutes(hhmm string) (int, bool) { return accountdomain.ParseMinutes(hhmm) }

func ProfitControlPlatformSupported(platform string) bool {
	return accountdomain.ProfitControlPlatformSupported(platform)
}

type GroupI18n = accountdomain.GroupI18n

type GroupModelAllowlist = accountdomain.GroupModelAllowlist

var ErrGroupNotFound = accountdomain.ErrGroupNotFound

func ResolveWireCasing(key string) string { return accountdomain.ResolveWireCasing(key) }

const ImageBillingSize2K = accountdomain.ImageBillingSize2K

const ImageBillingSize4K = accountdomain.ImageBillingSize4K

const ModelRateLimitsKey = accountdomain.ModelRateLimitsKey

const OllamaCloudUsageSessionExtraKey = accountdomain.OllamaCloudUsageSessionExtraKey

const OllamaCloudUsageAutoRefreshExtraKey = accountdomain.OllamaCloudUsageAutoRefreshExtraKey

const OllamaCloudUsageSnapshotExtraKey = accountdomain.OllamaCloudUsageSnapshotExtraKey

const agentIdentityAuthAPIBaseURL = accountdomain.AgentIdentityAuthAPIBaseURL

const agentIdentityTaskRegistrationTimeout = accountdomain.AgentIdentityTaskRegistrationTimeout

func NormalizeOpenAIModelForUpstream(account *Account, model string) string {
	return accountdomain.NormalizeOpenAIModelForUpstream(account, model)
}

type CodexFingerprintMode = accountdomain.CodexFingerprintMode

const CodexFingerprintOff = accountdomain.CodexFingerprintOff

const CodexFingerprintDevice = accountdomain.CodexFingerprintDevice

const CodexFingerprintSession = accountdomain.CodexFingerprintSession

const CodexFingerprintFull = accountdomain.CodexFingerprintFull

func CodexFingerprintSeed(extra map[string]any) (string, bool) {
	return accountdomain.CodexFingerprintSeed(extra)
}

func prepareCodexFingerprintExtraForCreate(platform, accountType string, extra map[string]any) map[string]any {
	return accountdomain.PrepareCodexFingerprintExtraForCreate(platform, accountType, extra)
}

const GrokDefaultResponsesModel = accountdomain.GrokDefaultResponsesModel

const GrokRateLimitFallbackCooldown = accountdomain.GrokRateLimitFallbackCooldown

const GrokRateLimitRepeatCooldown = accountdomain.GrokRateLimitRepeatCooldown

const GrokRateLimitSustainedCooldown = accountdomain.GrokRateLimitSustainedCooldown

const GrokRateLimitMaxAdaptiveCooldown = accountdomain.GrokRateLimitMaxAdaptiveCooldown

const GrokRateLimitBackoffQuietPeriod = accountdomain.GrokRateLimitBackoffQuietPeriod

func StringValue(value any) string { return accountdomain.StringValue(value) }

func InternalResolveOpenAIAccountUpstreamModelForRequest(account *Account, requestedModel string, requireCompact bool) string {
	return accountdomain.ResolveOpenAIAccountUpstreamModelForRequest(account, requestedModel, requireCompact)
}

const ChatgptCodexURL = accountdomain.ChatgptCodexURL

const CodexCLIUserAgent = accountdomain.CodexCLIUserAgent

const CodexCLIVersion = accountdomain.CodexCLIVersion

type OpenAIImagesCapability = accountdomain.OpenAIImagesCapability

const OpenAIImagesCapabilityAPIKey = accountdomain.OpenAIImagesCapabilityAPIKey

func CanonicalizeOpenAIModelAliasSpelling(model string) string {
	return accountdomain.CanonicalizeOpenAIModelAliasSpelling(model)
}

func IsOpenAIImageGenerationModel(model string) bool {
	return accountdomain.IsOpenAIImageGenerationModel(model)
}

func IsRetiredOpenAISubscriptionModel(account *Account, upstreamModel string) bool {
	return accountdomain.IsRetiredOpenAISubscriptionModel(account, upstreamModel)
}

func SupportsOpenAIRequestModel(account *Account, requestedModel string, requireCompact bool) bool {
	return accountdomain.SupportsOpenAIRequestModel(account, requestedModel, requireCompact)
}

func isOfficialCommandCodeHost(targetURL string) bool {
	return accountdomain.IsOfficialCommandCodeHost(targetURL)
}

func NormalizeOpenCodeGoModelID(model string) string {
	return accountdomain.NormalizeOpenCodeGoModelID(model)
}

type ProtocolRule = accountdomain.ProtocolRule

type ProviderProfile = accountdomain.ProviderProfile

func LookupProviderProfile(platform string) *ProviderProfile {
	return accountdomain.LookupProviderProfile(platform)
}

type Proxy = accountdomain.Proxy

type ProxyWithAccountCount = accountdomain.ProxyWithAccountCount

type ProxyAccountSummary = accountdomain.ProxyAccountSummary

type TempUnschedState = accountdomain.TempUnschedState

const UpstreamModelMetadataExtraKey = accountdomain.UpstreamModelMetadataExtraKey

const vertexPublisherModelsPageSize = accountdomain.VertexPublisherModelsPageSize

const VertexPublisherModelsMaxPages = accountdomain.VertexPublisherModelsMaxPages

const vertexGooglePublisherModelPrefix = accountdomain.VertexGooglePublisherModelPrefix

type UpstreamModelMetadata = accountdomain.UpstreamModelMetadata

const VertexDefaultLocation = accountdomain.VertexDefaultLocation

const VertexDefaultTokenURL = accountdomain.VertexDefaultTokenURL

const vertexCloudPlatformScope = accountdomain.VertexCloudPlatformScope

const vertexServiceAccountCacheSkew = accountdomain.VertexServiceAccountCacheSkew

const vertexLockWaitTime = accountdomain.VertexLockWaitTime

const VertexAnthropicVersion = accountdomain.VertexAnthropicVersion

const vertexGlobalHost = accountdomain.VertexGlobalHost

type VertexServiceAccountKey = accountdomain.VertexServiceAccountKey

func ParseVertexServiceAccountKey(account *Account) (*VertexServiceAccountKey, error) {
	key, err := accountdomain.ParseVertexServiceAccountKey(account)
	if key != nil {
		key.TokenURI = VertexServiceAccountTokenURL
	}
	return key, err
}

func NormalizeVideoModelPrices(in map[string]map[string]float64) map[string]map[string]float64 {
	return accountdomain.NormalizeVideoModelPrices(in)
}

func ResolveAccountExtraNumber(extra map[string]any, keys ...string) (float64, bool) {
	return accountdomain.ResolveAccountExtraNumber(extra, keys...)
}

type AccountGroup = accountdomain.AccountGroup
type AccountDuplicateRepository = accountdomain.AccountDuplicateRepository
