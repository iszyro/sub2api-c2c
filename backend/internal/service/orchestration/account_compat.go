package orchestration

import (
	context "context"

	accountdomain "github.com/Wei-Shaw/sub2api/internal/service/account"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	time "time"
)

const OpenAIEndpointCapabilityAlphaSearch = accountdomain.OpenAIEndpointCapabilityAlphaSearch

const OpenAIEndpointCapabilityResponses = accountdomain.OpenAIEndpointCapabilityResponses

const OpenAIAuthModePersonalAccessToken = accountdomain.OpenAIAuthModePersonalAccessToken

const OpenAIAuthModeCredentialKey = accountdomain.OpenAIAuthModeCredentialKey

const openAIAuthModeLegacyCredentialKey = accountdomain.OpenAIAuthModeLegacyCredentialKey

func isOpenAIPersonalAccessTokenAuthMode(value string) bool {
	return accountdomain.IsOpenAIPersonalAccessTokenAuthMode(value)
}

func normalizeTempUnschedScope(raw any) string { return accountdomain.NormalizeTempUnschedScope(raw) }

func parseTempUnschedString(value any) string { return accountdomain.ParseTempUnschedString(value) }

func parseTempUnschedStrings(value any) []string { return accountdomain.ParseTempUnschedStrings(value) }

func parseTempUnschedInt(value any) int { return accountdomain.ParseTempUnschedInt(value) }

const OpenAICompactModeAuto = accountdomain.OpenAICompactModeAuto

const OpenAICompactModeForceOn = accountdomain.OpenAICompactModeForceOn

const OpenAICompactModeForceOff = accountdomain.OpenAICompactModeForceOff

func normalizeOpenAICompactMode(mode string) string {
	return accountdomain.NormalizeOpenAICompactMode(mode)
}

func mapPtr(m map[string]any) uintptr { return accountdomain.MapPtr(m) }

const modelMappingSignatureFNVOffset = accountdomain.ModelMappingSignatureFNVOffset

const modelMappingSignatureFNVPrime = accountdomain.ModelMappingSignatureFNVPrime

func modelMappingSignature(rawMapping map[string]any) uint64 {
	return accountdomain.ModelMappingSignature(rawMapping)
}

func fnv1aString(h uint64, s string) uint64 { return accountdomain.Fnv1aString(h, s) }

func fnv1aByte(h uint64, b byte) uint64 { return accountdomain.Fnv1aByte(h, b) }

func fmix64(h uint64) uint64 { return accountdomain.Fmix64(h) }

func ensureAntigravityDefaultPassthrough(mapping map[string]string, model string) {
	accountdomain.EnsureAntigravityDefaultPassthrough(mapping, model)
}

func ensureAntigravityDefaultPassthroughs(mapping map[string]string, models []string) {
	accountdomain.EnsureAntigravityDefaultPassthroughs(mapping, models)
}

func applyAntigravityGemini31ProAliases(mapping map[string]string) {
	accountdomain.ApplyAntigravityGemini31ProAliases(mapping)
}

func mappingHasWildcardForModel(mapping map[string]string, model string) bool {
	return accountdomain.MappingHasWildcardForModel(mapping, model)
}

func mappingSupportsRequestedModel(mapping map[string]string, requestedModel string) bool {
	return accountdomain.MappingSupportsRequestedModel(mapping, requestedModel)
}

func matchAntigravityWildcard(pattern, str string) bool {
	return accountdomain.MatchAntigravityWildcard(pattern, str)
}

func matchWildcardMappingResult(mapping map[string]string, requestedModel string) (string, bool) {
	return accountdomain.MatchWildcardMappingResult(mapping, requestedModel)
}

const defaultPoolModeRetryCount = accountdomain.DefaultPoolModeRetryCount

const maxPoolModeRetryCount = accountdomain.MaxPoolModeRetryCount

func parsePoolModeRetryCount(value any) int { return accountdomain.ParsePoolModeRetryCount(value) }

func isPoolModeRetryableStatus(statusCode int) bool {
	return accountdomain.IsPoolModeRetryableStatus(statusCode)
}

func AccountTypeSupportsQuota(accountType string) bool {
	return accountdomain.AccountTypeSupportsQuota(accountType)
}

func isKimiCodingBaseURL(baseURL string) bool { return accountdomain.IsKimiCodingBaseURL(baseURL) }

func grokMediaEligibilityOverride(extra map[string]any) (bool, bool) {
	return accountdomain.GrokMediaEligibilityOverride(extra)
}

func normalizeOpenAIWSIngressMode(mode string) string {
	return accountdomain.NormalizeOpenAIWSIngressMode(mode)
}

func normalizeOpenAIWSIngressDefaultMode(mode string) string {
	return accountdomain.NormalizeOpenAIWSIngressDefaultMode(mode)
}

const WebSearchModeDefault = accountdomain.WebSearchModeDefault

type WindowCostSchedulability = accountdomain.WindowCostSchedulability

func nextFixedDailyReset(hour int, tz *time.Location, after time.Time) time.Time {
	return accountdomain.NextFixedDailyReset(hour, tz, after)
}

func lastFixedDailyReset(hour int, tz *time.Location, now time.Time) time.Time {
	return accountdomain.LastFixedDailyReset(hour, tz, now)
}

func nextFixedWeeklyReset(day, hour int, tz *time.Location, after time.Time) time.Time {
	return accountdomain.NextFixedWeeklyReset(day, hour, tz, after)
}

func lastFixedWeeklyReset(day, hour int, tz *time.Location, now time.Time) time.Time {
	return accountdomain.LastFixedWeeklyReset(day, hour, tz, now)
}

func isPeriodExpired(periodStart time.Time, dur time.Duration) bool {
	return accountdomain.IsPeriodExpired(periodStart, dur)
}

func parseExtraTime(value any) time.Time { return accountdomain.ParseExtraTime(value) }

func ParseExtraInt(value any) int { return accountdomain.ParseExtraInt(value) }

type AccountCredentialsUpdater = accountdomain.AccountCredentialsUpdater

func IsSensitiveCredentialKey(key string) bool { return accountdomain.IsSensitiveCredentialKey(key) }

type AccountExpiryService = accountdomain.AccountExpiryService

func NewAccountExpiryService(accountRepo svc_contracts.AccountRepository, interval time.Duration) *AccountExpiryService {
	return accountdomain.NewAccountExpiryService(accountRepo, interval)
}

const maxHeaderOverrideEntries = accountdomain.MaxHeaderOverrideEntries

const maxHeaderOverrideNameLength = accountdomain.MaxHeaderOverrideNameLength

const maxHeaderOverrideValueLength = accountdomain.MaxHeaderOverrideValueLength

func isHeaderOverrideBlockedName(lowerName string) bool {
	return accountdomain.IsHeaderOverrideBlockedName(lowerName)
}

func resolveHeaderOverrides(raw map[string]string) map[string]string {
	return accountdomain.ResolveHeaderOverrides(raw)
}

func normalizeHeaderOverrideEntry(name, value string) (string, string, error) {
	return accountdomain.NormalizeHeaderOverrideEntry(name, value)
}

type AccountSchedulingThresholdCandidate = accountdomain.AccountSchedulingThresholdCandidate

const accountSchedulingThresholdCredentialKey = accountdomain.AccountSchedulingThresholdCredentialKey

func isAllowedSchedulingThresholdPlatform(platform string) bool {
	return accountdomain.IsAllowedSchedulingThresholdPlatform(platform)
}

func resolveEffectiveAccountSchedulingThreshold(account *svc_contracts.Account, thresholds map[string]int, platform string) (int, bool) {
	return accountdomain.ResolveEffectiveAccountSchedulingThreshold(account, thresholds, platform)
}

func accountSchedulingThresholdOverride(account *svc_contracts.Account) (int, bool) {
	return accountdomain.AccountSchedulingThresholdOverride(account)
}

func parseAccountSchedulingThresholdValue(raw any) (int, bool) {
	return accountdomain.ParseAccountSchedulingThresholdValue(raw)
}

func lookupAccountSchedulingThreshold(thresholds map[string]int, platform string) (int, bool) {
	return accountdomain.LookupAccountSchedulingThreshold(thresholds, platform)
}

func openAIThresholdCandidates(account *svc_contracts.Account, now time.Time) []*AccountSchedulingThresholdCandidate {
	return accountdomain.OpenAIThresholdCandidates(account, now)
}

func openAICodexSnapshotIdentityTrusted(account *svc_contracts.Account) bool {
	return accountdomain.OpenAICodexSnapshotIdentityTrusted(account)
}

func identityValuesConflict(left, right string) bool {
	return accountdomain.IdentityValuesConflict(left, right)
}

func firstStringValue(values map[string]any, keys ...string) string {
	return accountdomain.FirstStringValue(values, keys...)
}

func openAIThresholdCandidate(extra map[string]any, window string, now time.Time) *AccountSchedulingThresholdCandidate {
	return accountdomain.OpenAIThresholdCandidate(extra, window, now)
}

func anthropicThresholdCandidates(account *svc_contracts.Account) []*AccountSchedulingThresholdCandidate {
	return accountdomain.AnthropicThresholdCandidates(account)
}

func anthropicFableThresholdCandidate(account *svc_contracts.Account) *AccountSchedulingThresholdCandidate {
	return accountdomain.AnthropicFableThresholdCandidate(account)
}

func grokThresholdCandidates(account *svc_contracts.Account) []*AccountSchedulingThresholdCandidate {
	return accountdomain.GrokThresholdCandidates(account)
}

func CnProviderThresholdCandidates(account *svc_contracts.Account, provider string) []*AccountSchedulingThresholdCandidate {
	return accountdomain.CnProviderThresholdCandidates(account, provider)
}

func cnQuotaHasMonthlyWindow(provider string) bool {
	return accountdomain.CnQuotaHasMonthlyWindow(provider)
}

func cnThresholdCandidate(extra map[string]any, provider, window string) *AccountSchedulingThresholdCandidate {
	return accountdomain.CnThresholdCandidate(extra, provider, window)
}

func pickLatestResetSchedulingCandidate(candidates []*AccountSchedulingThresholdCandidate, threshold int, now time.Time) *AccountSchedulingThresholdCandidate {
	return accountdomain.PickLatestResetSchedulingCandidate(candidates, threshold, now)
}

func candidateMatchesThreshold(candidate *AccountSchedulingThresholdCandidate, threshold int, now time.Time) bool {
	return accountdomain.CandidateMatchesThreshold(candidate, threshold, now)
}

func utilizationAsPercent(raw any) float64 { return accountdomain.UtilizationAsPercent(raw) }

func schedulingPercentValue(raw any) float64 { return accountdomain.SchedulingPercentValue(raw) }

func parseSchedulingTime(raw string) (time.Time, error) {
	return accountdomain.ParseSchedulingTime(raw)
}

const defaultTempUnschedReasonErrorMessage = accountdomain.DefaultTempUnschedReasonErrorMessage

const defaultAccountSchedulingThresholdErrorMessage = accountdomain.DefaultAccountSchedulingThresholdErrorMessage

func BuildTempUnschedReasonPayload(source string, errorMessage string) string {
	return accountdomain.BuildTempUnschedReasonPayload(source, errorMessage)
}

func BuildAccountSchedulingThresholdReason(errorMessage string) string {
	return accountdomain.BuildAccountSchedulingThresholdReason(errorMessage)
}

func IsAccountSchedulingThresholdReason(rawReason string) bool {
	return accountdomain.IsAccountSchedulingThresholdReason(rawReason)
}

func normalizeTempUnschedReasonErrorMessage(errorMessage string, fallback string) string {
	return accountdomain.NormalizeTempUnschedReasonErrorMessage(errorMessage, fallback)
}

func buildAccountSchedulingThresholdErrorMessage(input svc_contracts.AccountSchedulingThresholdReasonInput) string {
	return accountdomain.BuildAccountSchedulingThresholdErrorMessage(input)
}

var ErrAccountNilInput = accountdomain.ErrAccountNilInput

var ErrAccountNotInFallback = accountdomain.ErrAccountNotInFallback

const AccountPrivacyModeUnsetFilter = accountdomain.AccountPrivacyModeUnsetFilter

type OAuthRefreshCandidatePage = accountdomain.OAuthRefreshCandidatePage

type AdminAccountRepository = accountdomain.AdminAccountRepository

type CreateAccountRequest = accountdomain.CreateAccountRequest

type UpdateAccountRequest = accountdomain.UpdateAccountRequest

type AccountService = accountdomain.AccountService

type GroupExistenceBatchChecker = accountdomain.GroupExistenceBatchChecker

func NewAccountService(accountRepo svc_contracts.AccountRepository, groupRepo svc_contracts.GroupRepository) *AccountService {
	return accountdomain.NewAccountService(accountRepo, groupRepo)
}

const AnthropicAPIKeyAuthSchemeExtraKey = accountdomain.AnthropicAPIKeyAuthSchemeExtraKey

const AnthropicAPIKeyAuthSchemeXAPIKey = accountdomain.AnthropicAPIKeyAuthSchemeXAPIKey

const AntigravityPrivacyFailed = accountdomain.AntigravityPrivacyFailed

const ThresholdTypeFixed = accountdomain.ThresholdTypeFixed

const FeatureKeyBedrockCCCompat = accountdomain.FeatureKeyBedrockCCCompat

type BillingMode = accountdomain.BillingMode

type ChannelTimePricing = accountdomain.ChannelTimePricing

type ChannelTimePricingPeriod = accountdomain.ChannelTimePricingPeriod

func deepCopyFeaturesConfig(src map[string]any) map[string]any {
	return accountdomain.DeepCopyFeaturesConfig(src)
}

func ValidateIntervals(intervals []svc_contracts.PricingInterval, mode BillingMode) error {
	return accountdomain.ValidateIntervals(intervals, mode)
}

func validateSingleInterval(iv *svc_contracts.PricingInterval, idx int) error {
	return accountdomain.ValidateSingleInterval(iv, idx)
}

func validateIntervalPrices(iv *svc_contracts.PricingInterval, idx int) error {
	return accountdomain.ValidateIntervalPrices(iv, idx)
}

func validateIntervalOverlap(sorted []svc_contracts.PricingInterval) error {
	return accountdomain.ValidateIntervalOverlap(sorted)
}

func formatMaxTokensLabel(max *int) string { return accountdomain.FormatMaxTokensLabel(max) }

const wildcardSuffix = accountdomain.WildcardSuffix

func splitWildcardSuffix(pattern string) (prefix string, isWildcard bool) {
	return accountdomain.SplitWildcardSuffix(pattern)
}

type PlatformPricingIndex = accountdomain.PlatformPricingIndex

func buildPricingIndex(pricings []svc_contracts.ChannelModelPricing) map[string]*PlatformPricingIndex {
	return accountdomain.BuildPricingIndex(pricings)
}

const DefaultClineTestModel = accountdomain.DefaultClineTestModel

const DefaultClinePassTestModel = accountdomain.DefaultClinePassTestModel

const clineAPIHost = accountdomain.ClineAPIHost

const clinePassModelPrefix = accountdomain.ClinePassModelPrefix

const clineFreeModelPrefix = accountdomain.ClineFreeModelPrefix

func isOfficialClineHost(target string) bool { return accountdomain.IsOfficialClineHost(target) }

const cnQuotaUpstreamTimeout = accountdomain.CnQuotaUpstreamTimeout

const cnQuotaMaxBodyBytes = accountdomain.CnQuotaMaxBodyBytes

const CnExtraSuffix5hUsed = accountdomain.CnExtraSuffix5hUsed

const CnExtraSuffixWeeklyUsed = accountdomain.CnExtraSuffixWeeklyUsed

const cnExtraSuffixMonthlyUsed = accountdomain.CnExtraSuffixMonthlyUsed

const cnExtraSuffixUsageUpdated = accountdomain.CnExtraSuffixUsageUpdated

func CnParseF64(raw any) (float64, bool) { return accountdomain.CnParseF64(raw) }

const FeatureKeyCodexImageGenerationBridge = accountdomain.FeatureKeyCodexImageGenerationBridge

const FeatureKeyCodexImageGenerationExplicitToolPolicy = accountdomain.FeatureKeyCodexImageGenerationExplicitToolPolicy

func boolOverridePtr(v bool) *bool { return accountdomain.BoolOverridePtr(v) }

func boolOverrideFromMap(values map[string]any, keys ...string) *bool {
	return accountdomain.BoolOverrideFromMap(values, keys...)
}

func stringOverrideFromMap(values map[string]any, keys ...string) (string, bool) {
	return accountdomain.StringOverrideFromMap(values, keys...)
}

func normalizeCodexImageGenerationExplicitToolPolicy(value string) string {
	return accountdomain.NormalizeCodexImageGenerationExplicitToolPolicy(value)
}

func platformBoolOverride(values map[string]any, key string, platform string) *bool {
	return accountdomain.PlatformBoolOverride(values, key, platform)
}

const DefaultCommandCodeTestModel = accountdomain.DefaultCommandCodeTestModel

func DefaultCommandCodeProtocolRules() []svc_contracts.ProtocolRule {
	return accountdomain.DefaultCommandCodeProtocolRules()
}

const commandCodeAPIBase = accountdomain.CommandCodeAPIBase

const commandCodeExtraSuffixPurchasedCredits = accountdomain.CommandCodeExtraSuffixPurchasedCredits

func commandCodeWindowsBinding(extra map[string]any) bool {
	return accountdomain.CommandCodeWindowsBinding(extra)
}

type ParsedChannelTimePeriod = accountdomain.ParsedChannelTimePeriod

func validateChannelTimePricing(config *ChannelTimePricing) error {
	return accountdomain.ValidateChannelTimePricing(config)
}

func loadChannelTimePricingLocation(name string) (*time.Location, error) {
	return accountdomain.LoadChannelTimePricingLocation(name)
}

func parseChannelTime(value string, end bool) (int, error) {
	return accountdomain.ParseChannelTime(value, end)
}

func parseChannelTimePeriods(periods []ChannelTimePricingPeriod) ([]ParsedChannelTimePeriod, error) {
	return accountdomain.ParseChannelTimePeriods(periods)
}

func normalizeClaudeCodeLongContextModel(model string) string {
	return accountdomain.NormalizeClaudeCodeLongContextModel(model)
}

const FeatureKeyWebSearchEmulation = accountdomain.FeatureKeyWebSearchEmulation

const GeminiCachedContentNotFoundMessage = accountdomain.GeminiCachedContentNotFoundMessage

const geminiCachedContentOfficialHost = accountdomain.GeminiCachedContentOfficialHost

const GeminiCachedContentListDefaultPageSize = accountdomain.GeminiCachedContentListDefaultPageSize

const GeminiCachedContentListMaxPageSize = accountdomain.GeminiCachedContentListMaxPageSize

const GeminiExplicitCacheUpstreamCredentialKey = accountdomain.GeminiExplicitCacheUpstreamCredentialKey

const GeminiExplicitCacheUpstreamMaxTTLCredentialKey = accountdomain.GeminiExplicitCacheUpstreamMaxTTLCredentialKey

func validProfitControlRatio(v float64) bool { return accountdomain.ValidProfitControlRatio(v) }

func GroupAllowlistPatternMatches(pattern, model string) bool {
	return accountdomain.GroupAllowlistPatternMatches(pattern, model)
}

func groupModelAllowlistCandidates(model string) []string {
	return accountdomain.GroupModelAllowlistCandidates(model)
}

func allowlistSourcePatternAllowsModel(patterns []string, model string) bool {
	return accountdomain.AllowlistSourcePatternAllowsModel(patterns, model)
}

var ErrGroupNotEmpty = accountdomain.ErrGroupNotEmpty

func openAIImageGenerationRateLimitApplies(ctx context.Context, requestedModel, modelKey string) bool {
	return accountdomain.OpenAIImageGenerationRateLimitApplies(ctx, requestedModel, modelKey)
}

func OpenAIImageGenerationIntentFromContext(ctx context.Context) bool {
	return accountdomain.OpenAIImageGenerationIntentFromContext(ctx)
}

const CodexFingerprintModeExtraKey = accountdomain.CodexFingerprintModeExtraKey

func canonicalCodexFingerprintSeed(value any) (string, bool) {
	return accountdomain.CanonicalCodexFingerprintSeed(value)
}

func newCodexFingerprintSeed() string { return accountdomain.NewCodexFingerprintSeed() }

func stripCodexFingerprintSeed(extra map[string]any) map[string]any {
	return accountdomain.StripCodexFingerprintSeed(extra)
}

const GrokCLIVersion = accountdomain.GrokCLIVersion

func isGrokFreeSubscriptionTier(tier string) bool {
	return accountdomain.IsGrokFreeSubscriptionTier(tier)
}

func isGrokUnknownSubscriptionTier(tier string) bool {
	return accountdomain.IsGrokUnknownSubscriptionTier(tier)
}

func openAIQuotaWindowResetPending(extra map[string]any, window string, now time.Time) bool {
	return accountdomain.OpenAIQuotaWindowResetPending(extra, window, now)
}

func openAICodexSnapshotStaleForPause(extra map[string]any, now time.Time) bool {
	return accountdomain.OpenAICodexSnapshotStaleForPause(extra, now)
}

const AccountExtraOpenAIImageSizeTiers = accountdomain.AccountExtraOpenAIImageSizeTiers

const defaultOpenAIMessagesDispatchOpusMappedModel = accountdomain.DefaultOpenAIMessagesDispatchOpusMappedModel

const defaultOpenAIMessagesDispatchSonnetMappedModel = accountdomain.DefaultOpenAIMessagesDispatchSonnetMappedModel

const defaultOpenAIMessagesDispatchHaikuMappedModel = accountdomain.DefaultOpenAIMessagesDispatchHaikuMappedModel

func normalizeOpenAIMessagesDispatchMappedModel(model string) string {
	return accountdomain.NormalizeOpenAIMessagesDispatchMappedModel(model)
}

func claudeMessagesDispatchFamily(model string) string {
	return accountdomain.ClaudeMessagesDispatchFamily(model)
}

func IsOpenAIOAuthServableModel(requestedModel string) bool {
	return accountdomain.IsOpenAIOAuthServableModel(requestedModel)
}

func isDeepseekServableModel(requestedModel string) bool {
	return accountdomain.IsDeepseekServableModel(requestedModel)
}

func ResolveOpenAICompactForwardModel(account *svc_contracts.Account, model string) string {
	return accountdomain.ResolveOpenAICompactForwardModel(account, model)
}

const openAISettingsURL = accountdomain.OpenAISettingsURL

const PrivacyModeTrainingOff = accountdomain.PrivacyModeTrainingOff

const PrivacyModeFailed = accountdomain.PrivacyModeFailed

const PrivacyModeCFBlocked = accountdomain.PrivacyModeCFBlocked

const openCodeGoUsagePath = accountdomain.OpenCodeGoUsagePath

const DefaultOpenCodeGoTestModel = accountdomain.DefaultOpenCodeGoTestModel

const maxProtocolRules = accountdomain.MaxProtocolRules

const maxProtocolRulePatternLength = accountdomain.MaxProtocolRulePatternLength

func normalizeProtocolSet(preferred string, protocols []string) []string {
	return accountdomain.NormalizeProtocolSet(preferred, protocols)
}

func DefaultOpenCodeGoProtocolRules() []svc_contracts.ProtocolRule {
	return accountdomain.DefaultOpenCodeGoProtocolRules()
}

func DefaultOpenCodeZenProtocolRules() []svc_contracts.ProtocolRule {
	return accountdomain.DefaultOpenCodeZenProtocolRules()
}

func IsNativeUpstreamProtocol(protocol string) bool {
	return accountdomain.IsNativeUpstreamProtocol(protocol)
}

func protocolRulePatternMatches(pattern, model string) bool {
	return accountdomain.ProtocolRulePatternMatches(pattern, model)
}

func MatchProtocolRules(model string, rules []svc_contracts.ProtocolRule) string {
	return accountdomain.MatchProtocolRules(model, rules)
}

func matchProtocolRuleSet(model string, rules []svc_contracts.ProtocolRule) ([]string, bool) {
	return accountdomain.MatchProtocolRuleSet(model, rules)
}

func protocolRuleProtocols(raw any) ([]string, error) {
	return accountdomain.ProtocolRuleProtocols(raw)
}

func protocolRuleItems(raw any) ([]any, error) { return accountdomain.ProtocolRuleItems(raw) }

func normalizeProtocolRulePattern(pattern string) (string, error) {
	return accountdomain.NormalizeProtocolRulePattern(pattern)
}

type ProviderEndpoints = accountdomain.ProviderEndpoints

type ProviderRouting = accountdomain.ProviderRouting

const ProviderRoutingByInbound = accountdomain.ProviderRoutingByInbound

const ProviderRoutingByModel = accountdomain.ProviderRoutingByModel

const FallbackModeDirect = accountdomain.FallbackModeDirect

const vertexAuthModeAPIKey = accountdomain.VertexAuthModeAPIKey

func parseVertexServiceAccountJSON(raw []byte) (*svc_contracts.VertexServiceAccountKey, error) {
	key, err := accountdomain.ParseVertexServiceAccountJSON(raw)
	if key != nil {
		key.TokenURI = svc_contracts.VertexServiceAccountTokenURL
	}
	return key, err
}

const VideoPriceFamilyGrokImagineVideo = accountdomain.VideoPriceFamilyGrokImagineVideo

const VideoPriceFamilyGrokImagineVideo15 = accountdomain.VideoPriceFamilyGrokImagineVideo15

func CanonicalGrokImagineVideoPriceFamily(model string) string {
	return accountdomain.CanonicalGrokImagineVideoPriceFamily(model)
}

func LookupVideoModelPrice(prices map[string]map[string]float64, model, resolution string) *float64 {
	return accountdomain.LookupVideoModelPrice(prices, model, resolution)
}

const VideoBillingResolution480P = accountdomain.VideoBillingResolution480P

const VideoBillingResolution720P = accountdomain.VideoBillingResolution720P

const VideoBillingResolution1080P = accountdomain.VideoBillingResolution1080P

func LookupVideoBillingResolution(resolution string) (string, bool) {
	return accountdomain.LookupVideoBillingResolution(resolution)
}

func KimiQuotaURL(baseURL string) string { return accountdomain.KimiQuotaURL(baseURL) }
