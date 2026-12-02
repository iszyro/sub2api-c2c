// Compatibility facade for the extracted orchestration domain.
package service

import (
	context "context"

	sql "database/sql"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	domain "github.com/Wei-Shaw/sub2api/internal/domain"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_credentials "github.com/Wei-Shaw/sub2api/internal/service/credentials"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"

	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"

	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"

	gin "github.com/gin-gonic/gin"
	redis "github.com/redis/go-redis/v9"

	time "time"
)

const AccountExtraOpenAIImageSizeTiers = svc_orchestration.AccountExtraOpenAIImageSizeTiers

const AccountModeCoding = svc_orchestration.AccountModeCoding

const AccountModeGo = svc_orchestration.AccountModeGo

const AccountModePayG = svc_orchestration.AccountModePayG

const AccountModeZen = svc_orchestration.AccountModeZen

const AccountPrivacyModeUnsetFilter = svc_orchestration.AccountPrivacyModeUnsetFilter

const AnthropicAPIKeyAuthSchemeXAPIKey = svc_orchestration.AnthropicAPIKeyAuthSchemeXAPIKey

const AntigravityPrivacyFailed = svc_orchestration.AntigravityPrivacyFailed

const ChannelMonitorDuplicateOperationIDMetadataKey = svc_orchestration.ChannelMonitorDuplicateOperationIDMetadataKey

const ChannelMonitorModeV2 = svc_orchestration.ChannelMonitorModeV2

const ChannelMonitorV2BootstrapProductWindow = svc_orchestration.ChannelMonitorV2BootstrapProductWindow

const ChannelMonitorV2GroupByPlatform = svc_orchestration.ChannelMonitorV2GroupByPlatform

const ChannelMonitorV2GroupByPlatformGroup = svc_orchestration.ChannelMonitorV2GroupByPlatformGroup

const ChannelMonitorV2GroupByPlatformGroupModel = svc_orchestration.ChannelMonitorV2GroupByPlatformGroupModel

const ChannelMonitorV2GroupByPlatformModel = svc_orchestration.ChannelMonitorV2GroupByPlatformModel

const ChannelMonitorV2OtherModel = svc_orchestration.ChannelMonitorV2OtherModel

const ChannelMonitorV2TaxonomyVersion = svc_orchestration.ChannelMonitorV2TaxonomyVersion

const CompositeRouteEndpointChatCompletions = svc_orchestration.CompositeRouteEndpointChatCompletions

const CompositeRouteEndpointCountTokens = svc_orchestration.CompositeRouteEndpointCountTokens

const CompositeRouteEndpointEmbeddings = svc_orchestration.CompositeRouteEndpointEmbeddings

const CompositeRouteEndpointGemini = svc_orchestration.CompositeRouteEndpointGemini

const CompositeRouteEndpointImages = svc_orchestration.CompositeRouteEndpointImages

const CompositeRouteEndpointMessages = svc_orchestration.CompositeRouteEndpointMessages

const CompositeRouteMatchExact = svc_orchestration.CompositeRouteMatchExact

const CompositeRouteReasonAmbiguous = svc_orchestration.CompositeRouteReasonAmbiguous

const CompositeRouteReasonOAuthAmbiguous = svc_orchestration.CompositeRouteReasonOAuthAmbiguous

const CompositeRouteSourceExplicit = svc_orchestration.CompositeRouteSourceExplicit

const ContextPricingBasisWholeRequest = svc_orchestration.ContextPricingBasisWholeRequest

const DefaultClinePassTestModel = svc_orchestration.DefaultClinePassTestModel

const DefaultClineTestModel = svc_orchestration.DefaultClineTestModel

const DefaultCommandCodeAnthropicBaseURL = svc_orchestration.DefaultCommandCodeAnthropicBaseURL

const DefaultCommandCodeTestModel = svc_orchestration.DefaultCommandCodeTestModel

const DefaultDeepseekAnthropicBaseURL = svc_orchestration.DefaultDeepseekAnthropicBaseURL

const DefaultKimiCodingAnthropicBaseURL = svc_orchestration.DefaultKimiCodingAnthropicBaseURL

const DefaultKimiPayGAnthropicBaseURL = svc_orchestration.DefaultKimiPayGAnthropicBaseURL

const DefaultMiniMaxAnthropicBaseURL = svc_orchestration.DefaultMiniMaxAnthropicBaseURL

const DefaultOpenCodeGoAnthropicBaseURL = svc_orchestration.DefaultOpenCodeGoAnthropicBaseURL

const DefaultOpenCodeGoTestModel = svc_orchestration.DefaultOpenCodeGoTestModel

const DefaultOpenCodeZenAnthropicBaseURL = svc_orchestration.DefaultOpenCodeZenAnthropicBaseURL

const DefaultZhipuAnthropicBaseURL = svc_orchestration.DefaultZhipuAnthropicBaseURL

const FallbackModeDirect = svc_orchestration.FallbackModeDirect

const GeminiCachedContentListDefaultPageSize = svc_orchestration.GeminiCachedContentListDefaultPageSize

const GeminiCachedContentListMaxPageSize = svc_orchestration.GeminiCachedContentListMaxPageSize

const GeminiCachedContentNotFoundMessage = svc_orchestration.GeminiCachedContentNotFoundMessage

const GeminiExplicitCacheUpstreamCredentialKey = svc_orchestration.GeminiExplicitCacheUpstreamCredentialKey

const GeminiExplicitCacheUpstreamMaxTTLCredentialKey = svc_orchestration.GeminiExplicitCacheUpstreamMaxTTLCredentialKey

const IdempotencyStatusFailedRetryable = svc_orchestration.IdempotencyStatusFailedRetryable

const IdempotencyStatusSucceeded = svc_orchestration.IdempotencyStatusSucceeded

const MonitorAPIModeChatCompletions = svc_orchestration.MonitorAPIModeChatCompletions

const MonitorAPIModeResponses = svc_orchestration.MonitorAPIModeResponses

const MonitorBodyOverrideModeMerge = svc_orchestration.MonitorBodyOverrideModeMerge

const MonitorBodyOverrideModeOff = svc_orchestration.MonitorBodyOverrideModeOff

const MonitorBodyOverrideModeReplace = svc_orchestration.MonitorBodyOverrideModeReplace

const MonitorCheckModeProbe = svc_orchestration.MonitorCheckModeProbe

const MonitorCheckModeQuota = svc_orchestration.MonitorCheckModeQuota

const MonitorCheckModeQuotaProbe = svc_orchestration.MonitorCheckModeQuotaProbe

const MonitorDefaultGrokModel = svc_orchestration.MonitorDefaultGrokModel

const MonitorDefaultQuotaModel = svc_orchestration.MonitorDefaultQuotaModel

const MonitorHistoryDefaultLimit = svc_orchestration.MonitorHistoryDefaultLimit

const MonitorHistoryMaxLimit = svc_orchestration.MonitorHistoryMaxLimit

const MonitorProviderAnthropic = svc_orchestration.MonitorProviderAnthropic

const MonitorProviderAntigravity = svc_orchestration.MonitorProviderAntigravity

const MonitorProviderDeepseek = svc_orchestration.MonitorProviderDeepseek

const MonitorProviderGemini = svc_orchestration.MonitorProviderGemini

const MonitorProviderGrok = svc_orchestration.MonitorProviderGrok

const MonitorProviderKimi = svc_orchestration.MonitorProviderKimi

const MonitorProviderMiniMax = svc_orchestration.MonitorProviderMiniMax

const MonitorProviderOpenAI = svc_orchestration.MonitorProviderOpenAI

const MonitorProviderZhipu = svc_orchestration.MonitorProviderZhipu

const MonitorStatusDegraded = svc_orchestration.MonitorStatusDegraded

const MonitorStatusError = svc_orchestration.MonitorStatusError

const MonitorStatusFailed = svc_orchestration.MonitorStatusFailed

const MonitorStatusOperational = svc_orchestration.MonitorStatusOperational

const NewMetadataFormatMinVersion = svc_orchestration.NewMetadataFormatMinVersion

const NotificationEmailEventAuthPasswordReset = svc_orchestration.NotificationEmailEventAuthPasswordReset

const NotificationEmailEventAuthVerifyCode = svc_orchestration.NotificationEmailEventAuthVerifyCode

const NotificationEmailEventOpsAlert = svc_orchestration.NotificationEmailEventOpsAlert

const NotificationEmailEventOpsScheduledReport = svc_orchestration.NotificationEmailEventOpsScheduledReport

const OpenAIAuthModePersonalAccessToken = svc_orchestration.OpenAIAuthModePersonalAccessToken

const OpenAICompactModeAuto = svc_orchestration.OpenAICompactModeAuto

const OpenAICompactModeForceOff = svc_orchestration.OpenAICompactModeForceOff

const OpenAICompactModeForceOn = svc_orchestration.OpenAICompactModeForceOn

const OpenAIEndpointCapabilityAlphaSearch = svc_orchestration.OpenAIEndpointCapabilityAlphaSearch

const OpenAIEndpointCapabilityResponses = svc_orchestration.OpenAIEndpointCapabilityResponses

const OpsAlertStatusFiring = svc_orchestration.OpsAlertStatusFiring

const OpsAlertStatusManualResolved = svc_orchestration.OpsAlertStatusManualResolved

const OpsAlertStatusResolved = svc_orchestration.OpsAlertStatusResolved

const OpsAuthLatencyMsKey = svc_orchestration.OpsAuthLatencyMsKey

const OpsClientBusinessLimitedKey = svc_orchestration.OpsClientBusinessLimitedKey

const OpsClientBusinessLimitedReasonAPIKeyGroupUnassigned = svc_orchestration.OpsClientBusinessLimitedReasonAPIKeyGroupUnassigned

const OpsClientBusinessLimitedReasonAPIKeyGroupUnavailable = svc_orchestration.OpsClientBusinessLimitedReasonAPIKeyGroupUnavailable

const OpsClientBusinessLimitedReasonIPRestriction = svc_orchestration.OpsClientBusinessLimitedReasonIPRestriction

const OpsClientBusinessLimitedReasonKey = svc_orchestration.OpsClientBusinessLimitedReasonKey

const OpsClientBusinessLimitedReasonLocalModelConfiguration = svc_orchestration.OpsClientBusinessLimitedReasonLocalModelConfiguration

const OpsErrorLogQueueBodyMaxBytes = svc_orchestration.OpsErrorLogQueueBodyMaxBytes

const OpsLocalErrorCodeKey = svc_orchestration.OpsLocalErrorCodeKey

const OpsLocalErrorTypeKey = svc_orchestration.OpsLocalErrorTypeKey

const OpsQueryModeAuto = svc_orchestration.OpsQueryModeAuto

const OpsQueryModePreagg = svc_orchestration.OpsQueryModePreagg

const OpsQueryModeRaw = svc_orchestration.OpsQueryModeRaw

const OpsRequestKindError = svc_orchestration.OpsRequestKindError

const OpsRequestKindSuccess = svc_orchestration.OpsRequestKindSuccess

const OpsRequestScopedErrorKey = svc_orchestration.OpsRequestScopedErrorKey

const OpsResponseLatencyMsKey = svc_orchestration.OpsResponseLatencyMsKey

const OpsRoutingLatencyMsKey = svc_orchestration.OpsRoutingLatencyMsKey

const OpsStreamErrorKey = svc_orchestration.OpsStreamErrorKey

const OpsStreamErrorsKey = svc_orchestration.OpsStreamErrorsKey

const OpsStreamTurnKey = svc_orchestration.OpsStreamTurnKey

const OpsTimeToFirstTokenMsKey = svc_orchestration.OpsTimeToFirstTokenMsKey

const OpsUpstreamErrorDetailKey = svc_orchestration.OpsUpstreamErrorDetailKey

const OpsUpstreamErrorMessageKey = svc_orchestration.OpsUpstreamErrorMessageKey

const OpsUpstreamErrorsKey = svc_orchestration.OpsUpstreamErrorsKey

const OpsUpstreamModelKey = svc_orchestration.OpsUpstreamModelKey

const OpsUpstreamStatusCodeKey = svc_orchestration.OpsUpstreamStatusCodeKey

const PricingSourceFallback = svc_orchestration.PricingSourceFallback

const PricingSourceLiteLLM = svc_orchestration.PricingSourceLiteLLM

const PrivacyModeCFBlocked = svc_orchestration.PrivacyModeCFBlocked

const PrivacyModeFailed = svc_orchestration.PrivacyModeFailed

const PrivacyModeTrainingOff = svc_orchestration.PrivacyModeTrainingOff

const ProfitPreviewClassAdmitted = svc_orchestration.ProfitPreviewClassAdmitted

const ProfitPreviewClassRejectedInvalidRate = svc_orchestration.ProfitPreviewClassRejectedInvalidRate

const ProfitPreviewClassRejectedThreshold = svc_orchestration.ProfitPreviewClassRejectedThreshold

const ProfitPreviewRateSourceManual = svc_orchestration.ProfitPreviewRateSourceManual

const ProfitPreviewRateSourceUpstreamProbe = svc_orchestration.ProfitPreviewRateSourceUpstreamProbe

const ProfitPreviewWarningManualRateOne = svc_orchestration.ProfitPreviewWarningManualRateOne

const ProfitPreviewWarningProbeFailed = svc_orchestration.ProfitPreviewWarningProbeFailed

const ProfitPreviewWarningProbeMissing = svc_orchestration.ProfitPreviewWarningProbeMissing

const ProfitPreviewWarningProbeStale = svc_orchestration.ProfitPreviewWarningProbeStale

const ProfitPreviewWarningProbeUnsupported = svc_orchestration.ProfitPreviewWarningProbeUnsupported

const ProviderRoutingByInbound = svc_orchestration.ProviderRoutingByInbound

const ProviderRoutingByModel = svc_orchestration.ProviderRoutingByModel

const ResponseCommittedKey = svc_orchestration.ResponseCommittedKey

const SchedulerModeForced = svc_orchestration.SchedulerModeForced

const SchedulerModeMixed = svc_orchestration.SchedulerModeMixed

const SchedulerModeSingle = svc_orchestration.SchedulerModeSingle

const SchedulerOutboxEventAccountBulkChanged = svc_orchestration.SchedulerOutboxEventAccountBulkChanged

const SchedulerOutboxEventAccountChanged = svc_orchestration.SchedulerOutboxEventAccountChanged

const SchedulerOutboxEventAccountGroupsChanged = svc_orchestration.SchedulerOutboxEventAccountGroupsChanged

const SchedulerOutboxEventAccountLastUsed = svc_orchestration.SchedulerOutboxEventAccountLastUsed

const SchedulerOutboxEventFullRebuild = svc_orchestration.SchedulerOutboxEventFullRebuild

const SchedulerOutboxEventGroupChanged = svc_orchestration.SchedulerOutboxEventGroupChanged

const SettingKeyOpsMetricThresholds = svc_orchestration.SettingKeyOpsMetricThresholds

const TaskTypePasswordReset = svc_orchestration.TaskTypePasswordReset

const TaskTypeVerifyCode = svc_orchestration.TaskTypeVerifyCode

const VideoBillingDefaultDurationSeconds = svc_orchestration.VideoBillingDefaultDurationSeconds

const VideoBillingMaxDurationSeconds = svc_orchestration.VideoBillingMaxDurationSeconds

const VideoBillingMinDurationSeconds = svc_orchestration.VideoBillingMinDurationSeconds

const VideoBillingResolution1080P = svc_orchestration.VideoBillingResolution1080P

const VideoBillingResolution480P = svc_orchestration.VideoBillingResolution480P

const VideoBillingResolution720P = svc_orchestration.VideoBillingResolution720P

const VideoPriceFamilyGrokImagineVideo = svc_orchestration.VideoPriceFamilyGrokImagineVideo

const VideoPriceFamilyGrokImagineVideo15 = svc_orchestration.VideoPriceFamilyGrokImagineVideo15

const WebSearchModeDefault = svc_orchestration.WebSearchModeDefault

func AccountSwitchCountFromContext(ctx context.Context) (int, bool) {
	return svc_orchestration.AccountSwitchCountFromContext(ctx)
}

func AccountTypeSupportsQuota(accountType string) bool {
	return svc_orchestration.AccountTypeSupportsQuota(accountType)
}

func BeginOpsStreamTurn(c *gin.Context, turn int) { svc_orchestration.BeginOpsStreamTurn(c, turn) }

func BindErrorPassthroughService(c *gin.Context, svc *svc_contracts.ErrorPassthroughService) {
	svc_orchestration.BindErrorPassthroughService(c, svc)
}

func BuildAccountSchedulingThresholdReason(errorMessage string) string {
	return svc_orchestration.BuildAccountSchedulingThresholdReason(errorMessage)
}

func BuildIdempotencyFingerprint(method, route, actorScope string, payload any) (string, error) {
	return svc_orchestration.BuildIdempotencyFingerprint(method, route, actorScope, payload)
}

func BuildPlatformCatalog() svc_orchestration.PlatformCatalog {
	return svc_orchestration.BuildPlatformCatalog()
}

func BuildTempUnschedReasonPayload(source string, errorMessage string) string {
	return svc_orchestration.BuildTempUnschedReasonPayload(source, errorMessage)
}

func CalculateMaxWait(userConcurrency int) int {
	return svc_orchestration.CalculateMaxWait(userConcurrency)
}

func CanonicalGrokImagineVideoPriceFamily(model string) string {
	return svc_orchestration.CanonicalGrokImagineVideoPriceFamily(model)
}

func CategoryToFilter(category string) (phases []string, errorTypes []string) {
	return svc_orchestration.CategoryToFilter(category)
}

func ChannelMonitorV2BootstrapProgress(now, coveredFrom time.Time, hasData bool) *svc_orchestration.ChannelMonitorV2Bootstrap {
	return svc_orchestration.ChannelMonitorV2BootstrapProgress(now, coveredFrom, hasData)
}

func ChannelMonitorV2HealthFor(metrics svc_orchestration.ChannelMonitorV2Metric) svc_orchestration.ChannelMonitorV2Health {
	return svc_orchestration.ChannelMonitorV2HealthFor(metrics)
}

func ChannelMonitorV2HealthForWithThresholds(metrics svc_orchestration.ChannelMonitorV2Metric, thresholds svc_orchestration.ChannelMonitorV2HealthThresholds) svc_orchestration.ChannelMonitorV2Health {
	return svc_orchestration.ChannelMonitorV2HealthForWithThresholds(metrics, thresholds)
}

func ChannelMonitorV2IgnoredCategorySet(cfg svc_orchestration.ChannelMonitorV2Config) map[string]struct{} {
	return svc_orchestration.ChannelMonitorV2IgnoredCategorySet(cfg)
}

func ClassifyChannelMonitorV2Error(input svc_orchestration.ChannelMonitorV2ErrorInput) string {
	return svc_orchestration.ClassifyChannelMonitorV2Error(input)
}

func ClearOpsUpstreamModel(c *gin.Context) { svc_orchestration.ClearOpsUpstreamModel(c) }

func DefaultChannelMonitorV2HealthThresholds() svc_orchestration.ChannelMonitorV2HealthThresholds {
	return svc_orchestration.DefaultChannelMonitorV2HealthThresholds()
}

func DefaultCommandCodeProtocolRules() []svc_contracts.ProtocolRule {
	return svc_orchestration.DefaultCommandCodeProtocolRules()
}

func DefaultIdempotencyConfig() svc_orchestration.IdempotencyConfig {
	return svc_orchestration.DefaultIdempotencyConfig()
}

func DefaultIdempotencyCoordinator() *svc_contracts.IdempotencyCoordinator {
	return svc_orchestration.DefaultIdempotencyCoordinator()
}

func DefaultOpenCodeGoProtocolRules() []svc_contracts.ProtocolRule {
	return svc_orchestration.DefaultOpenCodeGoProtocolRules()
}

func DefaultOpenCodeZenProtocolRules() []svc_contracts.ProtocolRule {
	return svc_orchestration.DefaultOpenCodeZenProtocolRules()
}

func DefaultSystemOperationIdempotencyTTL() time.Duration {
	return svc_orchestration.DefaultSystemOperationIdempotencyTTL()
}

func DefaultWriteIdempotencyTTL() time.Duration {
	return svc_orchestration.DefaultWriteIdempotencyTTL()
}

func DomainGroupModelAllowlist(cfg svc_contracts.GroupModelAllowlist) domain.GroupModelAllowlist {
	return svc_orchestration.DomainGroupModelAllowlist(cfg)
}

func FunctionCallOutputCallIDs(reqBody map[string]any) []string {
	return svc_orchestration.FunctionCallOutputCallIDs(reqBody)
}

func GetClaudeCodeVersion(ctx context.Context) string {
	return svc_orchestration.GetClaudeCodeVersion(ctx)
}

func GetIdempotencyMetricsSnapshot() svc_orchestration.IdempotencyMetricsSnapshot {
	return svc_orchestration.GetIdempotencyMetricsSnapshot()
}

func GetOpsStreamError(c *gin.Context) (svc_contracts.OpsStreamError, bool) {
	return svc_orchestration.GetOpsStreamError(c)
}

func GetOpsStreamErrors(c *gin.Context) []svc_contracts.OpsStreamError {
	return svc_orchestration.GetOpsStreamErrors(c)
}

func GroupModelAllowlistFromDomain(cfg domain.GroupModelAllowlist) svc_contracts.GroupModelAllowlist {
	return svc_orchestration.GroupModelAllowlistFromDomain(cfg)
}

func GroupUsageDate(at time.Time) string { return svc_orchestration.GroupUsageDate(at) }

func GroupUsageTimezoneName() string { return svc_orchestration.GroupUsageTimezoneName() }

func GroupUsageYesterdayStart(at time.Time) time.Time {
	return svc_orchestration.GroupUsageYesterdayStart(at)
}

func HTTPUpstreamProfileFromContext(ctx context.Context) svc_contracts.HTTPUpstreamProfile {
	return svc_orchestration.HTTPUpstreamProfileFromContext(ctx)
}

func HTTPUpstreamPublicHostsOnly(ctx context.Context) bool {
	return svc_orchestration.HTTPUpstreamPublicHostsOnly(ctx)
}

func HTTPUpstreamRedirectsDisabled(ctx context.Context) bool {
	return svc_orchestration.HTTPUpstreamRedirectsDisabled(ctx)
}

func HasFunctionCallOutputMissingCallID(reqBody map[string]any) bool {
	return svc_orchestration.HasFunctionCallOutputMissingCallID(reqBody)
}

func HasItemReferenceForCallIDs(reqBody map[string]any, callIDs []string) bool {
	return svc_orchestration.HasItemReferenceForCallIDs(reqBody, callIDs)
}

func HasOpsClientBusinessLimited(c *gin.Context) bool {
	return svc_orchestration.HasOpsClientBusinessLimited(c)
}

func HasToolCallContext(reqBody map[string]any) bool {
	return svc_orchestration.HasToolCallContext(reqBody)
}

func IsAccountSchedulingThresholdReason(rawReason string) bool {
	return svc_orchestration.IsAccountSchedulingThresholdReason(rawReason)
}

func IsCNProvider(platform string) bool { return svc_orchestration.IsCNProvider(platform) }

func IsExplicitImageGenerationIntent(endpoint string, requestedModel string, body []byte) bool {
	return svc_orchestration.IsExplicitImageGenerationIntent(endpoint, requestedModel, body)
}

func IsForbiddenHeaderName(name string) bool { return svc_orchestration.IsForbiddenHeaderName(name) }

func IsImageGenerationEndpoint(endpoint string) bool {
	return svc_orchestration.IsImageGenerationEndpoint(endpoint)
}

func IsMaxTokensOneHaikuRequestFromContext(ctx context.Context) (bool, bool) {
	return svc_orchestration.IsMaxTokensOneHaikuRequestFromContext(ctx)
}

func IsMultiProtocolAPIKeyProvider(platform string) bool {
	return svc_orchestration.IsMultiProtocolAPIKeyProvider(platform)
}

func IsNewMetadataFormatVersion(version string) bool {
	return svc_orchestration.IsNewMetadataFormatVersion(version)
}

func IsOpenCodeGo(platform string) bool { return svc_orchestration.IsOpenCodeGo(platform) }

func IsOpsRequestScopedError(c *gin.Context) bool {
	return svc_orchestration.IsOpsRequestScopedError(c)
}

func IsSensitiveCredentialKey(key string) bool {
	return svc_orchestration.IsSensitiveCredentialKey(key)
}

func LookupVideoBillingResolution(resolution string) (string, bool) {
	return svc_orchestration.LookupVideoBillingResolution(resolution)
}

func LookupVideoModelPrice(prices map[string]map[string]float64, model, resolution string) *float64 {
	return svc_orchestration.LookupVideoModelPrice(prices, model, resolution)
}

func MapUserErrorCategory(phase, errType string) string {
	return svc_orchestration.MapUserErrorCategory(phase, errType)
}

func NewAccountExpiryService(accountRepo svc_contracts.AccountRepository, interval time.Duration) *svc_orchestration.AccountExpiryService {
	return svc_orchestration.NewAccountExpiryService(accountRepo, interval)
}

func NewAccountService(accountRepo svc_contracts.AccountRepository, groupRepo svc_contracts.GroupRepository) *svc_orchestration.AccountService {
	return svc_orchestration.NewAccountService(accountRepo, groupRepo)
}

func NewAdminService(
	cfg *config.Config,
	userRepo svc_contracts.UserRepository,
	groupRepo svc_orchestration.AdminGroupRepository,
	accountRepo svc_orchestration.AdminAccountRepository,
	proxyRepo svc_contracts.ProxyRepository,
	apiKeyRepo svc_contracts.APIKeyRepository,
	redeemCodeRepo svc_contracts.RedeemCodeRepository,
	userGroupRateRepo svc_contracts.UserGroupRateRepository,
	userRPMCache svc_contracts.UserRPMCache,
	billingCacheService *svc_entitlement.BillingCacheService,
	proxyProber svc_contracts.ProxyExitInfoProber,
	proxyLatencyCache svc_contracts.ProxyLatencyCache,
	authCacheInvalidator svc_contracts.APIKeyAuthCacheInvalidator,
	entClient *dbent.Client,
	settingService *svc_settings.SettingService,
	defaultSubAssigner svc_contracts.DefaultSubscriptionAssigner,
	userSubRepo svc_contracts.UserSubscriptionRepository,
	privacyClientFactory svc_contracts.PrivacyClientFactory,
	runtimeBlocker svc_contracts.AccountRuntimeBlocker,
	affiliateService *svc_entitlement.AffiliateService,
	compositeRouteRepo svc_contracts.CompositeModelRouteRepository,
	compositeResolver *svc_contracts.CompositeRouteResolver,
	channelCacheInvalidator svc_contracts.ChannelCacheInvalidator,
) svc_orchestration.AdminService {
	return svc_orchestration.NewAdminService(cfg, userRepo, groupRepo, accountRepo, proxyRepo, apiKeyRepo, redeemCodeRepo, userGroupRateRepo, userRPMCache, billingCacheService, proxyProber, proxyLatencyCache, authCacheInvalidator, entClient, settingService, defaultSubAssigner, userSubRepo, privacyClientFactory, runtimeBlocker, affiliateService, compositeRouteRepo, compositeResolver, channelCacheInvalidator)
}

func NewBackupService(
	settingRepo svc_contracts.SettingRepository,
	cfg *config.Config,
	encryptor svc_contracts.SecretEncryptor,
	storeFactory svc_orchestration.BackupObjectStoreFactory,
	dumper svc_orchestration.DBDumper,
) *svc_contracts.BackupService {
	return svc_orchestration.NewBackupService(settingRepo, cfg, encryptor, storeFactory, dumper)
}

func NewBillingService(cfg *config.Config, pricingService *svc_contracts.PricingService) *svc_contracts.BillingService {
	return svc_orchestration.NewBillingService(cfg, pricingService)
}

func NewCNProviderBalanceCheckService(
	accountRepo svc_contracts.AccountRepository,
	balanceService *svc_contracts.CNProviderBalanceService,
	quotaService *svc_contracts.CNProviderQuotaService,
	cfg *config.Config,
	interval time.Duration,
) *svc_orchestration.CNProviderBalanceCheckService {
	return svc_orchestration.NewCNProviderBalanceCheckService(accountRepo, balanceService, quotaService, cfg, interval)
}

func NewCNProviderBalanceService(
	accountRepo svc_contracts.AccountRepository,
	proxyRepo svc_contracts.ProxyRepository,
	httpUpstream svc_contracts.HTTPUpstream,
	cfg *config.Config,
) *svc_contracts.CNProviderBalanceService {
	return svc_orchestration.NewCNProviderBalanceService(accountRepo, proxyRepo, httpUpstream, cfg)
}

func NewCNProviderQuotaService(
	accountRepo svc_contracts.AccountRepository,
	proxyRepo svc_contracts.ProxyRepository,
	httpUpstream svc_contracts.HTTPUpstream,
	cfg *config.Config,
) *svc_contracts.CNProviderQuotaService {
	return svc_orchestration.NewCNProviderQuotaService(accountRepo, proxyRepo, httpUpstream, cfg)
}

func NewChannelMonitorRequestTemplateService(repo svc_orchestration.ChannelMonitorRequestTemplateRepository) *svc_orchestration.ChannelMonitorRequestTemplateService {
	return svc_orchestration.NewChannelMonitorRequestTemplateService(repo)
}

func NewChannelMonitorService(repo svc_orchestration.ChannelMonitorRepository, encryptor svc_contracts.SecretEncryptor) *svc_contracts.ChannelMonitorService {
	return svc_orchestration.NewChannelMonitorService(repo, encryptor)
}

func NewChannelMonitorV2Aggregator(repo svc_orchestration.ChannelMonitorV2Repository, db *sql.DB, settings svc_orchestration.ChannelMonitorRuntimeReader) *svc_orchestration.ChannelMonitorV2Aggregator {
	return svc_orchestration.NewChannelMonitorV2Aggregator(repo, db, settings)
}

func NewChannelMonitorV2Service(repo svc_orchestration.ChannelMonitorV2Repository) *svc_orchestration.ChannelMonitorV2Service {
	return svc_orchestration.NewChannelMonitorV2Service(repo)
}

func NewChannelService(repo svc_contracts.ChannelRepository, groupRepo svc_contracts.GroupRepository, authCacheInvalidator svc_contracts.APIKeyAuthCacheInvalidator, pricingService *svc_contracts.PricingService, cachePubSub svc_orchestration.ChannelCachePubSub) *svc_contracts.ChannelService {
	return svc_orchestration.NewChannelService(repo, groupRepo, authCacheInvalidator, pricingService, cachePubSub)
}

func NewClaudeResetCreditService(accounts svc_contracts.AccountRepository, tokens *svc_credentials.ClaudeTokenProvider, proxies svc_contracts.ProxyRepository, settings *svc_settings.SettingService) *svc_settings.ClaudeResetCreditService {
	return svc_orchestration.NewClaudeResetCreditService(accounts, tokens, proxies, settings)
}

func NewConcurrencyService(cache svc_contracts.ConcurrencyCache) *svc_contracts.ConcurrencyService {
	return svc_orchestration.NewConcurrencyService(cache)
}

func NewDeferredService(accountRepo svc_contracts.AccountRepository, timingWheel *svc_contracts.TimingWheelService, interval time.Duration) *svc_contracts.DeferredService {
	return svc_orchestration.NewDeferredService(accountRepo, timingWheel, interval)
}

func NewEmailQueueService(emailService *svc_contracts.EmailService, workers int) *svc_contracts.EmailQueueService {
	return svc_orchestration.NewEmailQueueService(emailService, workers)
}

func NewEmailService(settingRepo svc_contracts.SettingRepository, cache svc_contracts.EmailCache) *svc_contracts.EmailService {
	return svc_orchestration.NewEmailService(settingRepo, cache)
}

func NewErrorPassthroughService(
	repo svc_orchestration.ErrorPassthroughRepository,
	cache svc_orchestration.ErrorPassthroughCache,
) *svc_contracts.ErrorPassthroughService {
	return svc_orchestration.NewErrorPassthroughService(repo, cache)
}

func NewGroupCapacityService(accountRepo svc_contracts.AccountRepository, groupRepo svc_contracts.GroupRepository, service *svc_contracts.ConcurrencyService, sessions svc_contracts.SessionLimitCache, rpm svc_contracts.RPMCache) *svc_orchestration.GroupCapacityService {
	return svc_orchestration.NewGroupCapacityService(accountRepo, groupRepo, service, sessions, rpm)
}

func NewGroupService(groupRepo svc_contracts.GroupRepository, authCacheInvalidator svc_contracts.APIKeyAuthCacheInvalidator) *svc_orchestration.GroupService {
	return svc_orchestration.NewGroupService(groupRepo, authCacheInvalidator)
}

func NewIdempotencyCleanupService(repo svc_orchestration.IdempotencyRepository, cfg *config.Config) *svc_orchestration.IdempotencyCleanupService {
	return svc_orchestration.NewIdempotencyCleanupService(repo, cfg)
}

func NewIdempotencyCoordinator(repo svc_orchestration.IdempotencyRepository, cfg svc_orchestration.IdempotencyConfig) *svc_contracts.IdempotencyCoordinator {
	return svc_orchestration.NewIdempotencyCoordinator(repo, cfg)
}

func NewIdentityService(cache svc_contracts.IdentityCache) *svc_contracts.IdentityService {
	return svc_orchestration.NewIdentityService(cache)
}

func NewNotificationEmailService(settingRepo svc_contracts.SettingRepository, emailService *svc_contracts.EmailService) *svc_contracts.NotificationEmailService {
	return svc_orchestration.NewNotificationEmailService(settingRepo, emailService)
}

func NewOpsAggregationService(
	opsRepo svc_contracts.OpsRepository,
	settingRepo svc_contracts.SettingRepository,
	db *sql.DB,
	redisClient *redis.Client,
	cfg *config.Config,
) *svc_orchestration.OpsAggregationService {
	return svc_orchestration.NewOpsAggregationService(opsRepo, settingRepo, db, redisClient, cfg)
}

func NewOpsAlertEvaluatorService(opsService *svc_contracts.OpsService, opsRepo svc_contracts.OpsRepository, emailService *svc_contracts.EmailService, redisClient *redis.Client, cfg *config.Config, proxyRepo svc_contracts.ProxyRepository) *svc_orchestration.OpsAlertEvaluatorService {
	return svc_orchestration.NewOpsAlertEvaluatorService(opsService, opsRepo, emailService, redisClient, cfg, proxyRepo)
}

func NewOpsCleanupService(opsRepo svc_contracts.OpsRepository, db *sql.DB, redisClient *redis.Client, cfg *config.Config, channelMonitorSvc *svc_contracts.ChannelMonitorService, settingRepo svc_contracts.SettingRepository) *svc_orchestration.OpsCleanupService {
	return svc_orchestration.NewOpsCleanupService(opsRepo, db, redisClient, cfg, channelMonitorSvc, settingRepo)
}

func NewOpsIngressRejectAggregator(repo svc_orchestration.OpsIngressRejectRepository) *svc_orchestration.OpsIngressRejectAggregator {
	return svc_orchestration.NewOpsIngressRejectAggregator(repo)
}

func NewOpsMetricsCollector(opsRepo svc_contracts.OpsRepository, settingRepo svc_contracts.SettingRepository, accountRepo svc_contracts.AccountRepository, concurrencyService *svc_contracts.ConcurrencyService, db *sql.DB, redisClient *redis.Client, cfg *config.Config) *svc_orchestration.OpsMetricsCollector {
	return svc_orchestration.NewOpsMetricsCollector(opsRepo, settingRepo, accountRepo, concurrencyService, db, redisClient, cfg)
}

func NewOpsSystemLogSink(opsRepo svc_contracts.OpsRepository) *svc_contracts.OpsSystemLogSink {
	return svc_orchestration.NewOpsSystemLogSink(opsRepo)
}

func NewPricingService(cfg *config.Config, remoteClient svc_orchestration.PricingRemoteClient) *svc_contracts.PricingService {
	return svc_orchestration.NewPricingService(cfg, remoteClient)
}

func NewProxyExpiryService(proxyRepo svc_contracts.ProxyRepository, interval time.Duration) *svc_orchestration.ProxyExpiryService {
	return svc_orchestration.NewProxyExpiryService(proxyRepo, interval)
}

func NewProxyService(proxyRepo svc_contracts.ProxyRepository) *svc_orchestration.ProxyService {
	return svc_orchestration.NewProxyService(proxyRepo)
}

func NewSchedulerSnapshotService(
	cache svc_contracts.SchedulerCache,
	outboxRepo svc_orchestration.SchedulerOutboxRepository,
	accountRepo svc_contracts.AccountRepository,
	groupRepo svc_contracts.GroupRepository,
	cfg *config.Config,
) *svc_contracts.SchedulerSnapshotService {
	return svc_orchestration.NewSchedulerSnapshotService(cache, outboxRepo, accountRepo, groupRepo, cfg)
}

func NewSystemOperationLockService(repo svc_orchestration.IdempotencyRepository, cfg svc_orchestration.IdempotencyConfig) *svc_orchestration.SystemOperationLockService {
	return svc_orchestration.NewSystemOperationLockService(repo, cfg)
}

func NewTLSFingerprintProfileService(
	repo svc_contracts.TLSFingerprintProfileRepository,
	cache svc_contracts.TLSFingerprintProfileCache,
) *svc_contracts.TLSFingerprintProfileService {
	return svc_orchestration.NewTLSFingerprintProfileService(repo, cache)
}

func NewTimingWheelService() (*svc_contracts.TimingWheelService, error) {
	return svc_orchestration.NewTimingWheelService()
}

func NewUpdateService(cache svc_orchestration.UpdateCache, githubClient svc_contracts.GitHubReleaseClient, version, buildType string) *svc_orchestration.UpdateService {
	return svc_orchestration.NewUpdateService(cache, githubClient, version, buildType)
}

func NormalizeChannelMonitorV2HealthThresholds(in svc_orchestration.ChannelMonitorV2HealthThresholds) svc_orchestration.ChannelMonitorV2HealthThresholds {
	return svc_orchestration.NormalizeChannelMonitorV2HealthThresholds(in)
}

func OpenAIImageGenerationIntentFromContext(ctx context.Context) bool {
	return svc_orchestration.OpenAIImageGenerationIntentFromContext(ctx)
}

func OpsClientBusinessLimitedReason(c *gin.Context) string {
	return svc_orchestration.OpsClientBusinessLimitedReason(c)
}

func OpsLocalErrorType(c *gin.Context) (errType, code string) {
	return svc_orchestration.OpsLocalErrorType(c)
}

func ParseChannelMonitorV2GroupBy(value string) (svc_orchestration.ChannelMonitorV2GroupBy, error) {
	return svc_orchestration.ParseChannelMonitorV2GroupBy(value)
}

func ParseExtraInt(value any) int { return svc_orchestration.ParseExtraInt(value) }

func ParseGroupUsageDate(value string) (time.Time, error) {
	return svc_orchestration.ParseGroupUsageDate(value)
}

func ParseOpsUpstreamErrors(raw string) ([]*svc_contracts.OpsUpstreamErrorEvent, error) {
	return svc_orchestration.ParseOpsUpstreamErrors(raw)
}

func ParseSchedulerBucket(raw string) (svc_orchestration.SchedulerBucket, bool) {
	return svc_orchestration.ParseSchedulerBucket(raw)
}

func PreviewProfitAdmission(inputs []svc_orchestration.ProfitPreviewGroupInput, evalAt time.Time) []svc_orchestration.ProfitPreviewGroupReport {
	return svc_orchestration.PreviewProfitAdmission(inputs, evalAt)
}

func RecordIdempotencyStoreUnavailable(endpoint, scope, strategy string) {
	svc_orchestration.RecordIdempotencyStoreUnavailable(endpoint, scope, strategy)
}

func RedactChannelMonitorV2Dimensions(dims *svc_orchestration.ChannelMonitorV2Dimensions) {
	svc_orchestration.RedactChannelMonitorV2Dimensions(dims)
}

func RequestIDPrefix() string { return svc_orchestration.RequestIDPrefix() }

func ResolveProxyFallbackTarget(start svc_contracts.Proxy, byID map[int64]svc_contracts.Proxy, now time.Time) (*int64, bool) {
	return svc_orchestration.ResolveProxyFallbackTarget(start, byID, now)
}

func RetryAfterSecondsFromError(err error) int {
	return svc_orchestration.RetryAfterSecondsFromError(err)
}

func SanitizeOpsErrorBodyForQueue(raw string) (string, bool) {
	return svc_orchestration.SanitizeOpsErrorBodyForQueue(raw)
}

func SanitizeOpsUpstreamErrorsForQueue(entry *svc_orchestration.OpsInsertErrorLogInput) error {
	return svc_orchestration.SanitizeOpsUpstreamErrorsForQueue(entry)
}

func SetClaudeCodeClient(ctx context.Context, isClaudeCode bool) context.Context {
	return svc_orchestration.SetClaudeCodeClient(ctx, isClaudeCode)
}

func SetClaudeCodeVersion(ctx context.Context, version string) context.Context {
	return svc_orchestration.SetClaudeCodeVersion(ctx, version)
}

func SetDefaultIdempotencyCoordinator(svc *svc_contracts.IdempotencyCoordinator) {
	svc_orchestration.SetDefaultIdempotencyCoordinator(svc)
}

func SetOpsLocalErrorType(c *gin.Context, errType, code string) {
	svc_orchestration.SetOpsLocalErrorType(c, errType, code)
}

func SetOpsUpstreamError(c *gin.Context, upstreamStatusCode int, upstreamMessage, upstreamDetail string) {
	svc_orchestration.SetOpsUpstreamError(c, upstreamStatusCode, upstreamMessage, upstreamDetail)
}

func ToUserErrorRequest(e *svc_orchestration.OpsErrorLog) *svc_orchestration.UserErrorRequest {
	return svc_orchestration.ToUserErrorRequest(e)
}

func ToUserErrorRequestDetail(e *svc_orchestration.OpsErrorLogDetail) *svc_orchestration.UserErrorRequestDetail {
	return svc_orchestration.ToUserErrorRequestDetail(e)
}

func ValidateFunctionCallOutputContext(reqBody map[string]any) svc_orchestration.FunctionCallOutputValidation {
	return svc_orchestration.ValidateFunctionCallOutputContext(reqBody)
}

func ValidateFunctionCallOutputContextBytes(body []byte) svc_orchestration.FunctionCallOutputValidation {
	return svc_orchestration.ValidateFunctionCallOutputContextBytes(body)
}

func ValidateIntervals(intervals []svc_contracts.PricingInterval, mode svc_orchestration.BillingMode) error {
	return svc_orchestration.ValidateIntervals(intervals, mode)
}

func WithAccountSwitchCount(ctx context.Context, value int, bridgeOldKeys bool) context.Context {
	return svc_orchestration.WithAccountSwitchCount(ctx, value, bridgeOldKeys)
}

func WithIsMaxTokensOneHaikuRequest(ctx context.Context, value bool, bridgeOldKeys bool) context.Context {
	return svc_orchestration.WithIsMaxTokensOneHaikuRequest(ctx, value, bridgeOldKeys)
}

func WithPrefetchedStickySession(ctx context.Context, accountID, groupID int64, bridgeOldKeys bool) context.Context {
	return svc_orchestration.WithPrefetchedStickySession(ctx, accountID, groupID, bridgeOldKeys)
}

func WithSingleAccountRetry(ctx context.Context, value bool, bridgeOldKeys bool) context.Context {
	return svc_orchestration.WithSingleAccountRetry(ctx, value, bridgeOldKeys)
}

func WithThinkingEnabled(ctx context.Context, value bool, bridgeOldKeys bool) context.Context {
	return svc_orchestration.WithThinkingEnabled(ctx, value, bridgeOldKeys)
}

type APIKeyConcurrencyCache = svc_orchestration.APIKeyConcurrencyCache

type AccountAvailability = svc_orchestration.AccountAvailability

type AccountConcurrencyInfo = svc_orchestration.AccountConcurrencyInfo

type AccountExpiryService = svc_orchestration.AccountExpiryService

type AccountService = svc_orchestration.AccountService

type AdminAccountRepository = svc_orchestration.AdminAccountRepository

type AdminGroupRepository = svc_orchestration.AdminGroupRepository

type AdminService = svc_orchestration.AdminService

type Asset = svc_orchestration.Asset

type AssociatedMonitorBrief = svc_orchestration.AssociatedMonitorBrief

type AvailableChannel = svc_orchestration.AvailableChannel

type AvailableGroupRef = svc_orchestration.AvailableGroupRef

type BackupDownloadPart = svc_orchestration.BackupDownloadPart

type BackupDownloadResponse = svc_orchestration.BackupDownloadResponse

type BackupMonthlyArchive = svc_orchestration.BackupMonthlyArchive

type BackupMonthlyArchiveConfig = svc_orchestration.BackupMonthlyArchiveConfig

type BackupObjectStore = svc_orchestration.BackupObjectStore

type BackupObjectStoreFactory = svc_orchestration.BackupObjectStoreFactory

type BackupPart = svc_orchestration.BackupPart

type BackupRecord = svc_orchestration.BackupRecord

type BackupScheduleConfig = svc_orchestration.BackupScheduleConfig

type BillingMode = svc_orchestration.BillingMode

type CNProviderBalanceCheckService = svc_orchestration.CNProviderBalanceCheckService

type CNProviderBalanceEntry = svc_orchestration.CNProviderBalanceEntry

type CNProviderBalanceResult = svc_orchestration.CNProviderBalanceResult

type CNProviderQuotaProbeResult = svc_orchestration.CNProviderQuotaProbeResult

type CNQuotaTier = svc_orchestration.CNQuotaTier

type ChannelCachePubSub = svc_orchestration.ChannelCachePubSub

type ChannelMonitor = svc_orchestration.ChannelMonitor

type ChannelMonitorAvailability = svc_orchestration.ChannelMonitorAvailability

type ChannelMonitorCreateParams = svc_orchestration.ChannelMonitorCreateParams

type ChannelMonitorHistoryEntry = svc_orchestration.ChannelMonitorHistoryEntry

type ChannelMonitorHistoryRow = svc_orchestration.ChannelMonitorHistoryRow

type ChannelMonitorLatest = svc_orchestration.ChannelMonitorLatest

type ChannelMonitorListParams = svc_orchestration.ChannelMonitorListParams

type ChannelMonitorRepository = svc_orchestration.ChannelMonitorRepository

type ChannelMonitorRequestTemplate = svc_orchestration.ChannelMonitorRequestTemplate

type ChannelMonitorRequestTemplateCreateParams = svc_orchestration.ChannelMonitorRequestTemplateCreateParams

type ChannelMonitorRequestTemplateListParams = svc_orchestration.ChannelMonitorRequestTemplateListParams

type ChannelMonitorRequestTemplateRepository = svc_orchestration.ChannelMonitorRequestTemplateRepository

type ChannelMonitorRequestTemplateService = svc_orchestration.ChannelMonitorRequestTemplateService

type ChannelMonitorRequestTemplateUpdateParams = svc_orchestration.ChannelMonitorRequestTemplateUpdateParams

type ChannelMonitorUpdateParams = svc_orchestration.ChannelMonitorUpdateParams

type ChannelMonitorV2AggregationWatermark = svc_orchestration.ChannelMonitorV2AggregationWatermark

type ChannelMonitorV2Aggregator = svc_orchestration.ChannelMonitorV2Aggregator

type ChannelMonitorV2Bootstrap = svc_orchestration.ChannelMonitorV2Bootstrap

type ChannelMonitorV2Config = svc_orchestration.ChannelMonitorV2Config

type ChannelMonitorV2Coverage = svc_orchestration.ChannelMonitorV2Coverage

type ChannelMonitorV2Dimension = svc_orchestration.ChannelMonitorV2Dimension

type ChannelMonitorV2Dimensions = svc_orchestration.ChannelMonitorV2Dimensions

type ChannelMonitorV2ErrorDetail = svc_orchestration.ChannelMonitorV2ErrorDetail

type ChannelMonitorV2ErrorInput = svc_orchestration.ChannelMonitorV2ErrorInput

type ChannelMonitorV2ErrorRow = svc_orchestration.ChannelMonitorV2ErrorRow

type ChannelMonitorV2Filter = svc_orchestration.ChannelMonitorV2Filter

type ChannelMonitorV2GroupBy = svc_orchestration.ChannelMonitorV2GroupBy

type ChannelMonitorV2GroupDimension = svc_orchestration.ChannelMonitorV2GroupDimension

type ChannelMonitorV2Health = svc_orchestration.ChannelMonitorV2Health

type ChannelMonitorV2HealthThresholds = svc_orchestration.ChannelMonitorV2HealthThresholds

type ChannelMonitorV2Latency = svc_orchestration.ChannelMonitorV2Latency

type ChannelMonitorV2List[T any] = svc_orchestration.ChannelMonitorV2List[T]

type ChannelMonitorV2Matrix = svc_orchestration.ChannelMonitorV2Matrix

type ChannelMonitorV2MatrixRow = svc_orchestration.ChannelMonitorV2MatrixRow

type ChannelMonitorV2Metric = svc_orchestration.ChannelMonitorV2Metric

type ChannelMonitorV2ModelRow = svc_orchestration.ChannelMonitorV2ModelRow

type ChannelMonitorV2PlatformConfig = svc_orchestration.ChannelMonitorV2PlatformConfig

type ChannelMonitorV2Repository = svc_orchestration.ChannelMonitorV2Repository

type ChannelMonitorV2Service = svc_orchestration.ChannelMonitorV2Service

type ChannelMonitorV2Snapshot = svc_orchestration.ChannelMonitorV2Snapshot

type ChannelMonitorV2TrendPoint = svc_orchestration.ChannelMonitorV2TrendPoint

type ChannelMonitorV2UserRow = svc_orchestration.ChannelMonitorV2UserRow

type ChannelTimePricing = svc_orchestration.ChannelTimePricing

type ChannelTimePricingPeriod = svc_orchestration.ChannelTimePricingPeriod

type CheckOptions = svc_orchestration.CheckOptions

type CheckResult = svc_orchestration.CheckResult

type CleanupReloader = svc_orchestration.CleanupReloader

type CompositeModelOwnershipResolver = svc_orchestration.CompositeModelOwnershipResolver

type CreateAccountRequest = svc_orchestration.CreateAccountRequest

type CreateChannelInput = svc_orchestration.CreateChannelInput

type CreateGroupRequest = svc_orchestration.CreateGroupRequest

type CreateProxyRequest = svc_orchestration.CreateProxyRequest

type DBDumper = svc_orchestration.DBDumper

type EmailTask = svc_orchestration.EmailTask

type ErrorPassthroughCache = svc_orchestration.ErrorPassthroughCache

type ErrorPassthroughRepository = svc_orchestration.ErrorPassthroughRepository

type ExtraModelStatus = svc_orchestration.ExtraModelStatus

type FunctionCallOutputValidation = svc_orchestration.FunctionCallOutputValidation

type GitHubAsset = svc_orchestration.GitHubAsset

type GroupAccountCapacityRow = svc_orchestration.GroupAccountCapacityRow

type GroupAvailability = svc_orchestration.GroupAvailability

type GroupCapacityService = svc_orchestration.GroupCapacityService

type GroupCapacitySummary = svc_orchestration.GroupCapacitySummary

type GroupConcurrencyInfo = svc_orchestration.GroupConcurrencyInfo

type GroupService = svc_orchestration.GroupService

type IdempotencyCleanupService = svc_orchestration.IdempotencyCleanupService

type IdempotencyConfig = svc_orchestration.IdempotencyConfig

type IdempotencyExecuteResult = svc_orchestration.IdempotencyExecuteResult

type IdempotencyMetricsSnapshot = svc_orchestration.IdempotencyMetricsSnapshot

type IdempotencyRepository = svc_orchestration.IdempotencyRepository

type LiteLLMModelPricing = svc_orchestration.LiteLLMModelPricing

type LiteLLMRawEntry = svc_orchestration.LiteLLMRawEntry

type ModelDetail = svc_orchestration.ModelDetail

type MonitorScheduler = svc_orchestration.MonitorScheduler

type MonitorStatusSummary = svc_orchestration.MonitorStatusSummary

type NotificationEmailEventInfo = svc_orchestration.NotificationEmailEventInfo

type NotificationEmailPreview = svc_orchestration.NotificationEmailPreview

type NotificationEmailPreviewInput = svc_orchestration.NotificationEmailPreviewInput

type NotificationEmailTemplate = svc_orchestration.NotificationEmailTemplate

type NotificationEmailUnsubscribeResult = svc_orchestration.NotificationEmailUnsubscribeResult

type OAuthRefreshCandidatePage = svc_orchestration.OAuthRefreshCandidatePage

type OpenAIWSIngressLeaseCache = svc_orchestration.OpenAIWSIngressLeaseCache

type OpsAccountAvailability = svc_orchestration.OpsAccountAvailability

type OpsAggregationService = svc_orchestration.OpsAggregationService

type OpsAggregationSettings = svc_orchestration.OpsAggregationSettings

type OpsAlertEvaluatorService = svc_orchestration.OpsAlertEvaluatorService

type OpsAlertEvent = svc_orchestration.OpsAlertEvent

type OpsAlertEventFilter = svc_orchestration.OpsAlertEventFilter

type OpsAlertRule = svc_orchestration.OpsAlertRule

type OpsAlertRuntimeSettings = svc_orchestration.OpsAlertRuntimeSettings

type OpsAlertSilence = svc_orchestration.OpsAlertSilence

type OpsAlertSilenceEntry = svc_orchestration.OpsAlertSilenceEntry

type OpsAlertSilencingSettings = svc_orchestration.OpsAlertSilencingSettings

type OpsAuthCacheInvalidationHealth = svc_orchestration.OpsAuthCacheInvalidationHealth

type OpsCleanupService = svc_orchestration.OpsCleanupService

type OpsDashboardFilter = svc_orchestration.OpsDashboardFilter

type OpsDashboardOverview = svc_orchestration.OpsDashboardOverview

type OpsDataRetentionSettings = svc_orchestration.OpsDataRetentionSettings

type OpsDistributedLockSettings = svc_orchestration.OpsDistributedLockSettings

type OpsEmailAlertConfig = svc_orchestration.OpsEmailAlertConfig

type OpsEmailNotificationConfig = svc_orchestration.OpsEmailNotificationConfig

type OpsEmailNotificationConfigUpdateRequest = svc_orchestration.OpsEmailNotificationConfigUpdateRequest

type OpsEmailReportConfig = svc_orchestration.OpsEmailReportConfig

type OpsErrorDistributionItem = svc_orchestration.OpsErrorDistributionItem

type OpsErrorDistributionResponse = svc_orchestration.OpsErrorDistributionResponse

type OpsErrorLog = svc_orchestration.OpsErrorLog

type OpsErrorLogDetail = svc_orchestration.OpsErrorLogDetail

type OpsErrorLogFilter = svc_orchestration.OpsErrorLogFilter

type OpsErrorLogList = svc_orchestration.OpsErrorLogList

type OpsErrorTrendPoint = svc_orchestration.OpsErrorTrendPoint

type OpsErrorTrendResponse = svc_orchestration.OpsErrorTrendResponse

type OpsIngressRejectAggregate = svc_orchestration.OpsIngressRejectAggregate

type OpsIngressRejectAggregator = svc_orchestration.OpsIngressRejectAggregator

type OpsIngressRejectFilter = svc_orchestration.OpsIngressRejectFilter

type OpsIngressRejectHealth = svc_orchestration.OpsIngressRejectHealth

type OpsIngressRejectList = svc_orchestration.OpsIngressRejectList

type OpsIngressRejectRepository = svc_orchestration.OpsIngressRejectRepository

type OpsInsertErrorLogInput = svc_orchestration.OpsInsertErrorLogInput

type OpsInsertSystemLogInput = svc_orchestration.OpsInsertSystemLogInput

type OpsInsertSystemMetricsInput = svc_orchestration.OpsInsertSystemMetricsInput

type OpsJobHeartbeat = svc_orchestration.OpsJobHeartbeat

type OpsLatencyHistogramBucket = svc_orchestration.OpsLatencyHistogramBucket

type OpsLatencyHistogramResponse = svc_orchestration.OpsLatencyHistogramResponse

type OpsMetricThresholds = svc_orchestration.OpsMetricThresholds

type OpsMetricsCollector = svc_orchestration.OpsMetricsCollector

type OpsOpenAITokenStatsFilter = svc_orchestration.OpsOpenAITokenStatsFilter

type OpsOpenAITokenStatsItem = svc_orchestration.OpsOpenAITokenStatsItem

type OpsOpenAITokenStatsResponse = svc_orchestration.OpsOpenAITokenStatsResponse

type OpsOutputTPS = svc_orchestration.OpsOutputTPS

type OpsPercentiles = svc_orchestration.OpsPercentiles

type OpsRateSummary = svc_orchestration.OpsRateSummary

type OpsRealtimeTrafficSummary = svc_orchestration.OpsRealtimeTrafficSummary

type OpsRequestDetail = svc_orchestration.OpsRequestDetail

type OpsRequestDetailFilter = svc_orchestration.OpsRequestDetailFilter

type OpsRequestDetailList = svc_orchestration.OpsRequestDetailList

type OpsRequestKind = svc_orchestration.OpsRequestKind

type OpsRuntimeLogConfig = svc_orchestration.OpsRuntimeLogConfig

type OpsRuntimeSettingsRefreshHealth = svc_orchestration.OpsRuntimeSettingsRefreshHealth

type OpsSystemLog = svc_orchestration.OpsSystemLog

type OpsSystemLogCleanupAudit = svc_orchestration.OpsSystemLogCleanupAudit

type OpsSystemLogCleanupFilter = svc_orchestration.OpsSystemLogCleanupFilter

type OpsSystemLogFilter = svc_orchestration.OpsSystemLogFilter

type OpsSystemLogList = svc_orchestration.OpsSystemLogList

type OpsSystemLogSinkHealth = svc_orchestration.OpsSystemLogSinkHealth

type OpsSystemMetricsSnapshot = svc_orchestration.OpsSystemMetricsSnapshot

type OpsThroughputGroupBreakdownItem = svc_orchestration.OpsThroughputGroupBreakdownItem

type OpsThroughputPlatformBreakdownItem = svc_orchestration.OpsThroughputPlatformBreakdownItem

type OpsThroughputTrendPoint = svc_orchestration.OpsThroughputTrendPoint

type OpsThroughputTrendResponse = svc_orchestration.OpsThroughputTrendResponse

type OpsUpsertJobHeartbeatInput = svc_orchestration.OpsUpsertJobHeartbeatInput

type OpsWindowStats = svc_orchestration.OpsWindowStats

type PasswordResetTokenData = svc_orchestration.PasswordResetTokenData

type PlatformAvailability = svc_orchestration.PlatformAvailability

type PlatformCatalog = svc_orchestration.PlatformCatalog

type PlatformCatalogEntry = svc_orchestration.PlatformCatalogEntry

type PlatformConcurrencyInfo = svc_orchestration.PlatformConcurrencyInfo

type PricingRemoteClient = svc_orchestration.PricingRemoteClient

type ProfitPreviewAccountVerdict = svc_orchestration.ProfitPreviewAccountVerdict

type ProfitPreviewGroupInput = svc_orchestration.ProfitPreviewGroupInput

type ProfitPreviewGroupReport = svc_orchestration.ProfitPreviewGroupReport

type ProviderEndpoints = svc_orchestration.ProviderEndpoints

type ProviderModeInfo = svc_orchestration.ProviderModeInfo

type ProviderProfileInfo = svc_orchestration.ProviderProfileInfo

type ProviderRouting = svc_orchestration.ProviderRouting

type ProxyExpiryService = svc_orchestration.ProxyExpiryService

type ProxyService = svc_orchestration.ProxyService

type ReleaseInfo = svc_orchestration.ReleaseInfo

type RequestMetadata = svc_orchestration.RequestMetadata

type RollbackVersion = svc_orchestration.RollbackVersion

type SMTPConfig = svc_orchestration.SMTPConfig

type SchedulerBucket = svc_orchestration.SchedulerBucket

type SchedulerBucketWriteToken = svc_orchestration.SchedulerBucketWriteToken

type SchedulerGroupLifecycleLease = svc_orchestration.SchedulerGroupLifecycleLease

type SchedulerOutboxCleanupLease = svc_orchestration.SchedulerOutboxCleanupLease

type SchedulerOutboxEvent = svc_orchestration.SchedulerOutboxEvent

type SchedulerOutboxRepository = svc_orchestration.SchedulerOutboxRepository

type SystemOperationLock = svc_orchestration.SystemOperationLock

type SystemOperationLockService = svc_orchestration.SystemOperationLockService

type TimePricingPeriod = svc_orchestration.TimePricingPeriod

type UpdateAccountRequest = svc_orchestration.UpdateAccountRequest

type UpdateCache = svc_orchestration.UpdateCache

type UpdateChannelInput = svc_orchestration.UpdateChannelInput

type UpdateGroupRequest = svc_orchestration.UpdateGroupRequest

type UpdateInfo = svc_orchestration.UpdateInfo

type UpdateProxyRequest = svc_orchestration.UpdateProxyRequest

type UpdateService = svc_orchestration.UpdateService

type UserConcurrencyInfo = svc_orchestration.UserConcurrencyInfo

type UserErrorRequest = svc_orchestration.UserErrorRequest

type UserErrorRequestDetail = svc_orchestration.UserErrorRequestDetail

type UserErrorRequestList = svc_orchestration.UserErrorRequestList

type UserMonitorDetail = svc_orchestration.UserMonitorDetail

type UserMonitorTimelinePoint = svc_orchestration.UserMonitorTimelinePoint

type UserMonitorView = svc_orchestration.UserMonitorView

type WindowCostSchedulability = svc_orchestration.WindowCostSchedulability

var ChannelMonitorV2ErrorCategories = svc_orchestration.ChannelMonitorV2ErrorCategories

var DefaultChannelMonitorV2IgnoredErrorCategories = svc_orchestration.DefaultChannelMonitorV2IgnoredErrorCategories

var ErrAccountNilInput = svc_orchestration.ErrAccountNilInput

var ErrAccountNotInFallback = svc_orchestration.ErrAccountNotInFallback

var ErrBackupArchiveProtected = svc_orchestration.ErrBackupArchiveProtected

var ErrBackupInProgress = svc_orchestration.ErrBackupInProgress

var ErrBackupNotFound = svc_orchestration.ErrBackupNotFound

var ErrBackupRecordsCorrupt = svc_orchestration.ErrBackupRecordsCorrupt

var ErrBackupS3ConfigCorrupt = svc_orchestration.ErrBackupS3ConfigCorrupt

var ErrBackupS3NotConfigured = svc_orchestration.ErrBackupS3NotConfigured

var ErrChannelExists = svc_orchestration.ErrChannelExists

var ErrChannelMonitorAPIKeyDecryptFailed = svc_orchestration.ErrChannelMonitorAPIKeyDecryptFailed

var ErrChannelMonitorAccountNotSupportable = svc_orchestration.ErrChannelMonitorAccountNotSupportable

var ErrChannelMonitorAccountRequired = svc_orchestration.ErrChannelMonitorAccountRequired

var ErrChannelMonitorActiveProbesRetired = svc_orchestration.ErrChannelMonitorActiveProbesRetired

var ErrChannelMonitorDisabled = svc_orchestration.ErrChannelMonitorDisabled

var ErrChannelMonitorEndpointPath = svc_orchestration.ErrChannelMonitorEndpointPath

var ErrChannelMonitorEndpointPrivate = svc_orchestration.ErrChannelMonitorEndpointPrivate

var ErrChannelMonitorEndpointScheme = svc_orchestration.ErrChannelMonitorEndpointScheme

var ErrChannelMonitorEndpointUnreachable = svc_orchestration.ErrChannelMonitorEndpointUnreachable

var ErrChannelMonitorInvalidAPIMode = svc_orchestration.ErrChannelMonitorInvalidAPIMode

var ErrChannelMonitorInvalidCheckMode = svc_orchestration.ErrChannelMonitorInvalidCheckMode

var ErrChannelMonitorInvalidEndpoint = svc_orchestration.ErrChannelMonitorInvalidEndpoint

var ErrChannelMonitorInvalidInterval = svc_orchestration.ErrChannelMonitorInvalidInterval

var ErrChannelMonitorInvalidJitter = svc_orchestration.ErrChannelMonitorInvalidJitter

var ErrChannelMonitorInvalidProvider = svc_orchestration.ErrChannelMonitorInvalidProvider

var ErrChannelMonitorInvalidRequestBody = svc_orchestration.ErrChannelMonitorInvalidRequestBody

var ErrChannelMonitorMissingAPIKey = svc_orchestration.ErrChannelMonitorMissingAPIKey

var ErrChannelMonitorMissingPrimaryModel = svc_orchestration.ErrChannelMonitorMissingPrimaryModel

var ErrChannelMonitorModeMismatch = svc_orchestration.ErrChannelMonitorModeMismatch

var ErrChannelMonitorNotFound = svc_orchestration.ErrChannelMonitorNotFound

var ErrChannelMonitorProviderIncompatible = svc_orchestration.ErrChannelMonitorProviderIncompatible

var ErrChannelMonitorTemplateAPIModeMismatch = svc_orchestration.ErrChannelMonitorTemplateAPIModeMismatch

var ErrChannelMonitorTemplateApplyEmpty = svc_orchestration.ErrChannelMonitorTemplateApplyEmpty

var ErrChannelMonitorTemplateBodyRequired = svc_orchestration.ErrChannelMonitorTemplateBodyRequired

var ErrChannelMonitorTemplateHeaderForbidden = svc_orchestration.ErrChannelMonitorTemplateHeaderForbidden

var ErrChannelMonitorTemplateHeaderInvalidName = svc_orchestration.ErrChannelMonitorTemplateHeaderInvalidName

var ErrChannelMonitorTemplateInvalidAPIMode = svc_orchestration.ErrChannelMonitorTemplateInvalidAPIMode

var ErrChannelMonitorTemplateInvalidBodyMode = svc_orchestration.ErrChannelMonitorTemplateInvalidBodyMode

var ErrChannelMonitorTemplateInvalidProvider = svc_orchestration.ErrChannelMonitorTemplateInvalidProvider

var ErrChannelMonitorTemplateMissingName = svc_orchestration.ErrChannelMonitorTemplateMissingName

var ErrChannelMonitorTemplateNotFound = svc_orchestration.ErrChannelMonitorTemplateNotFound

var ErrChannelMonitorTemplateProviderMismatch = svc_orchestration.ErrChannelMonitorTemplateProviderMismatch

var ErrChannelMonitorV2ConfigConflict = svc_orchestration.ErrChannelMonitorV2ConfigConflict

var ErrChannelMonitorV2InvalidConfig = svc_orchestration.ErrChannelMonitorV2InvalidConfig

var ErrChannelMonitorV2InvalidGroupBy = svc_orchestration.ErrChannelMonitorV2InvalidGroupBy

var ErrChannelMonitorV2InvalidRange = svc_orchestration.ErrChannelMonitorV2InvalidRange

var ErrChannelNotFound = svc_orchestration.ErrChannelNotFound

var ErrCompositeRouteExists = svc_orchestration.ErrCompositeRouteExists

var ErrGroupAlreadyInChannel = svc_orchestration.ErrGroupAlreadyInChannel

var ErrGroupNotEmpty = svc_orchestration.ErrGroupNotEmpty

var ErrIdempotencyInvalidPayload = svc_orchestration.ErrIdempotencyInvalidPayload

var ErrIdempotencyKeyConflict = svc_orchestration.ErrIdempotencyKeyConflict

var ErrIdempotencyKeyInvalid = svc_orchestration.ErrIdempotencyKeyInvalid

var ErrInvalidVerifyCode = svc_orchestration.ErrInvalidVerifyCode

var ErrNoUpdateAvailable = svc_orchestration.ErrNoUpdateAvailable

var ErrOpsDisabled = svc_orchestration.ErrOpsDisabled

var ErrOpsPreaggregatedNotPopulated = svc_orchestration.ErrOpsPreaggregatedNotPopulated

var ErrProxyNotFound = svc_orchestration.ErrProxyNotFound

var ErrRestoreInProgress = svc_orchestration.ErrRestoreInProgress

var ErrRollbackVersionNotAllowed = svc_orchestration.ErrRollbackVersionNotAllowed

var ErrSchedulerBucketRebuildBusy = svc_orchestration.ErrSchedulerBucketRebuildBusy

var ErrSchedulerBucketRetired = svc_orchestration.ErrSchedulerBucketRetired

var ErrSchedulerBucketWriteFenced = svc_orchestration.ErrSchedulerBucketWriteFenced

var ErrSchedulerCacheNotReady = svc_orchestration.ErrSchedulerCacheNotReady

var ErrSchedulerFallbackLimited = svc_orchestration.ErrSchedulerFallbackLimited

var ErrSchedulerGroupLifecycleLeaseBusy = svc_orchestration.ErrSchedulerGroupLifecycleLeaseBusy

var ErrSchedulerGroupLifecycleLeaseInvalid = svc_orchestration.ErrSchedulerGroupLifecycleLeaseInvalid

var ErrSchedulerGroupLifecycleLeaseLost = svc_orchestration.ErrSchedulerGroupLifecycleLeaseLost

var ErrSystemOperationBusy = svc_orchestration.ErrSystemOperationBusy

var ErrVerifyCodeMaxAttempts = svc_orchestration.ErrVerifyCodeMaxAttempts
