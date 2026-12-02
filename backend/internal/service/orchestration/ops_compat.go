package orchestration

import (
	sql "database/sql"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	ops "github.com/Wei-Shaw/sub2api/internal/service/ops"
	gin "github.com/gin-gonic/gin"
	redis "github.com/redis/go-redis/v9"
	time "time"
)

type OpsSystemLog = ops.OpsSystemLog

type OpsErrorLog = ops.OpsErrorLog

type OpsErrorLogDetail = ops.OpsErrorLogDetail

type OpsErrorLogFilter = ops.OpsErrorLogFilter

type OpsErrorLogList = ops.OpsErrorLogList

type OpsInsertErrorLogInput = ops.OpsInsertErrorLogInput

type OpsInsertSystemMetricsInput = ops.OpsInsertSystemMetricsInput

type OpsInsertSystemLogInput = ops.OpsInsertSystemLogInput

type OpsSystemLogFilter = ops.OpsSystemLogFilter

type OpsSystemLogCleanupFilter = ops.OpsSystemLogCleanupFilter

type OpsSystemLogList = ops.OpsSystemLogList

type OpsSystemLogCleanupAudit = ops.OpsSystemLogCleanupAudit

type OpsSystemMetricsSnapshot = ops.OpsSystemMetricsSnapshot

type OpsUpsertJobHeartbeatInput = ops.OpsUpsertJobHeartbeatInput

type OpsJobHeartbeat = ops.OpsJobHeartbeat

type OpsWindowStats = ops.OpsWindowStats

const OpsAlertStatusFiring = ops.OpsAlertStatusFiring

const OpsAlertStatusResolved = ops.OpsAlertStatusResolved

const OpsAlertStatusManualResolved = ops.OpsAlertStatusManualResolved

type OpsAlertRule = ops.OpsAlertRule

type OpsAlertEvent = ops.OpsAlertEvent

type OpsAlertSilence = ops.OpsAlertSilence

type OpsAlertEventFilter = ops.OpsAlertEventFilter

type OpsDashboardFilter = ops.OpsDashboardFilter

type OpsRateSummary = ops.OpsRateSummary

type OpsPercentiles = ops.OpsPercentiles

type OpsOutputTPS = ops.OpsOutputTPS

type OpsDashboardOverview = ops.OpsDashboardOverview

type OpsLatencyHistogramBucket = ops.OpsLatencyHistogramBucket

type OpsLatencyHistogramResponse = ops.OpsLatencyHistogramResponse

type OpsOpenAITokenStatsFilter = ops.OpsOpenAITokenStatsFilter

type OpsOpenAITokenStatsItem = ops.OpsOpenAITokenStatsItem

type OpsOpenAITokenStatsResponse = ops.OpsOpenAITokenStatsResponse

type PlatformConcurrencyInfo = ops.PlatformConcurrencyInfo

type GroupConcurrencyInfo = ops.GroupConcurrencyInfo

type AccountConcurrencyInfo = ops.AccountConcurrencyInfo

type UserConcurrencyInfo = ops.UserConcurrencyInfo

type PlatformAvailability = ops.PlatformAvailability

type GroupAvailability = ops.GroupAvailability

type AccountAvailability = ops.AccountAvailability

type OpsRealtimeTrafficSummary = ops.OpsRealtimeTrafficSummary

type OpsThroughputTrendPoint = ops.OpsThroughputTrendPoint

type OpsThroughputPlatformBreakdownItem = ops.OpsThroughputPlatformBreakdownItem

type OpsThroughputGroupBreakdownItem = ops.OpsThroughputGroupBreakdownItem

type OpsThroughputTrendResponse = ops.OpsThroughputTrendResponse

type OpsErrorTrendPoint = ops.OpsErrorTrendPoint

type OpsErrorTrendResponse = ops.OpsErrorTrendResponse

type OpsErrorDistributionItem = ops.OpsErrorDistributionItem

type OpsErrorDistributionResponse = ops.OpsErrorDistributionResponse

type OpsEmailNotificationConfig = ops.OpsEmailNotificationConfig

type OpsEmailAlertConfig = ops.OpsEmailAlertConfig

type OpsEmailReportConfig = ops.OpsEmailReportConfig

type OpsEmailNotificationConfigUpdateRequest = ops.OpsEmailNotificationConfigUpdateRequest

type OpsDistributedLockSettings = ops.OpsDistributedLockSettings

type OpsAlertSilenceEntry = ops.OpsAlertSilenceEntry

type OpsAlertSilencingSettings = ops.OpsAlertSilencingSettings

type OpsMetricThresholds = ops.OpsMetricThresholds

type OpsRuntimeLogConfig = ops.OpsRuntimeLogConfig

type OpsAlertRuntimeSettings = ops.OpsAlertRuntimeSettings

type OpsDataRetentionSettings = ops.OpsDataRetentionSettings

type OpsAggregationSettings = ops.OpsAggregationSettings

const OpsQueryModeAuto = ops.OpsQueryModeAuto

const OpsQueryModeRaw = ops.OpsQueryModeRaw

const OpsQueryModePreagg = ops.OpsQueryModePreagg

var ErrOpsPreaggregatedNotPopulated = ops.ErrOpsPreaggregatedNotPopulated

func shouldFallbackOpsPreagg(filter *OpsDashboardFilter, err error) bool {
	return ops.ShouldFallbackOpsPreagg(filter, err)
}

func cloneOpsFilterWithMode(filter *OpsDashboardFilter, mode svc_contracts.OpsQueryMode) *OpsDashboardFilter {
	return ops.CloneOpsFilterWithMode(filter, mode)
}

func computeDashboardHealthScore(now time.Time, overview *OpsDashboardOverview) int {
	return ops.ComputeDashboardHealthScore(now, overview)
}

type UserErrorRequest = ops.UserErrorRequest

type UserErrorRequestList = ops.UserErrorRequestList

func MapUserErrorCategory(phase, errType string) string {
	return ops.MapUserErrorCategory(phase, errType)
}

func CategoryToFilter(category string) (phases []string, errorTypes []string) {
	return ops.CategoryToFilter(category)
}

func ToUserErrorRequest(e *OpsErrorLog) *UserErrorRequest { return ops.ToUserErrorRequest(e) }

type UserErrorRequestDetail = ops.UserErrorRequestDetail

func ToUserErrorRequestDetail(e *OpsErrorLogDetail) *UserErrorRequestDetail {
	return ops.ToUserErrorRequestDetail(e)
}

type OpsRequestKind = ops.OpsRequestKind

const OpsRequestKindSuccess = ops.OpsRequestKindSuccess

const OpsRequestKindError = ops.OpsRequestKindError

type OpsRequestDetail = ops.OpsRequestDetail

type OpsRequestDetailFilter = ops.OpsRequestDetailFilter

const OpsProxyNameDirect = ops.OpsProxyNameDirect

const OpsProxyNameUnnamed = ops.OpsProxyNameUnnamed

func NormalizeOpsUpstreamProxyAttribution(ev *svc_contracts.OpsUpstreamErrorEvent) {
	ops.NormalizeOpsUpstreamProxyAttribution(ev)
}

func MarshalOpsUpstreamErrors(events []*svc_contracts.OpsUpstreamErrorEvent) *string {
	return ops.MarshalOpsUpstreamErrors(events)
}

func ParseOpsUpstreamErrors(raw string) ([]*svc_contracts.OpsUpstreamErrorEvent, error) {
	return ops.ParseOpsUpstreamErrors(raw)
}

func NormalizeOpsUpstreamErrorsJSON(raw string) (string, error) {
	return ops.NormalizeOpsUpstreamErrorsJSON(raw)
}

const opsAlertEvaluatorLeaderLockKeyDefault = ops.OpsAlertEvaluatorLeaderLockKeyDefault

func defaultOpsEmailNotificationConfig() *OpsEmailNotificationConfig {
	return ops.DefaultOpsEmailNotificationConfig()
}

func normalizeOpsEmailNotificationConfig(cfg *OpsEmailNotificationConfig) {
	ops.NormalizeOpsEmailNotificationConfig(cfg)
}

func validateOpsEmailNotificationConfig(cfg *OpsEmailNotificationConfig) error {
	return ops.ValidateOpsEmailNotificationConfig(cfg)
}

func defaultOpsAlertRuntimeSettings() *OpsAlertRuntimeSettings {
	return ops.DefaultOpsAlertRuntimeSettings()
}

func normalizeOpsDistributedLockSettings(s *OpsDistributedLockSettings, defaultKey string, defaultTTLSeconds int) {
	ops.NormalizeOpsDistributedLockSettings(s, defaultKey, defaultTTLSeconds)
}

func normalizeOpsAlertSilencingSettings(s *OpsAlertSilencingSettings) {
	ops.NormalizeOpsAlertSilencingSettings(s)
}

func validateOpsDistributedLockSettings(s OpsDistributedLockSettings) error {
	return ops.ValidateOpsDistributedLockSettings(s)
}

func validateOpsAlertSilencingSettings(s OpsAlertSilencingSettings) error {
	return ops.ValidateOpsAlertSilencingSettings(s)
}

func defaultOpsAdvancedSettingsForConfig(cfg *config.Config) *svc_contracts.OpsAdvancedSettings {
	return ops.DefaultOpsAdvancedSettingsForConfig(cfg)
}

func validateOpsAdvancedSettings(cfg *svc_contracts.OpsAdvancedSettings) error {
	return ops.ValidateOpsAdvancedSettings(cfg)
}

const SettingKeyOpsMetricThresholds = ops.SettingKeyOpsMetricThresholds

func defaultOpsMetricThresholds() *OpsMetricThresholds { return ops.DefaultOpsMetricThresholds() }

func defaultOpsRuntimeLogConfig(cfg *config.Config) *OpsRuntimeLogConfig {
	return ops.DefaultOpsRuntimeLogConfig(cfg)
}

func normalizeOpsRuntimeLogConfig(cfg *OpsRuntimeLogConfig, defaults *OpsRuntimeLogConfig) {
	ops.NormalizeOpsRuntimeLogConfig(cfg, defaults)
}

func validateOpsRuntimeLogConfig(cfg *OpsRuntimeLogConfig) error {
	return ops.ValidateOpsRuntimeLogConfig(cfg)
}

type OpsAggregationService = ops.OpsAggregationService

func NewOpsAggregationService(
	opsRepo svc_contracts.OpsRepository,
	settingRepo svc_contracts.SettingRepository,
	db *sql.DB,
	redisClient *redis.Client,
	cfg *config.Config,
) *OpsAggregationService {
	return ops.NewOpsAggregationService(opsRepo, settingRepo, db, redisClient, cfg)
}

type OpsSystemLogSinkHealth = ops.OpsSystemLogSinkHealth

func NewOpsSystemLogSink(opsRepo svc_contracts.OpsRepository) *svc_contracts.OpsSystemLogSink {
	return ops.NewOpsSystemLogSink(opsRepo)
}

type OpsMetricsCollector = ops.OpsMetricsCollector

func BoolPtr(v bool) *bool { return ops.BoolPtr(v) }

func IntPtr(v int) *int { return ops.IntPtr(v) }

func Float64Ptr(v float64) *float64 { return ops.Float64Ptr(v) }

type OpsCleanupService = ops.OpsCleanupService

var ErrOpsDisabled = ops.ErrOpsDisabled

const OpsErrorLogQueueBodyMaxBytes = ops.OpsErrorLogQueueBodyMaxBytes

type OpsRuntimeSettingsRefreshHealth = ops.OpsRuntimeSettingsRefreshHealth

type CleanupReloader = ops.CleanupReloader

func SanitizeOpsErrorBodyForQueue(raw string) (string, bool) {
	return ops.SanitizeOpsErrorBodyForQueue(raw)
}

func SanitizeOpsUpstreamErrorsForQueue(entry *OpsInsertErrorLogInput) error {
	return ops.SanitizeOpsUpstreamErrorsForQueue(entry)
}

type OpsRequestDetailList = ops.OpsRequestDetailList

type OpsScheduledReport = ops.OpsScheduledReport

func OpsScheduledReportDeliverySourceID(report *OpsScheduledReport) string {
	return ops.OpsScheduledReportDeliverySourceID(report)
}

const OpsUpstreamStatusCodeKey = ops.OpsUpstreamStatusCodeKey

const OpsUpstreamErrorMessageKey = ops.OpsUpstreamErrorMessageKey

const OpsUpstreamErrorDetailKey = ops.OpsUpstreamErrorDetailKey

const OpsUpstreamErrorsKey = ops.OpsUpstreamErrorsKey

const OpsUpstreamModelKey = ops.OpsUpstreamModelKey

const OpsAuthLatencyMsKey = ops.OpsAuthLatencyMsKey

const OpsRoutingLatencyMsKey = ops.OpsRoutingLatencyMsKey

const OpsResponseLatencyMsKey = ops.OpsResponseLatencyMsKey

const OpsTimeToFirstTokenMsKey = ops.OpsTimeToFirstTokenMsKey

const OpsStreamErrorKey = ops.OpsStreamErrorKey

const OpsStreamErrorsKey = ops.OpsStreamErrorsKey

const OpsStreamTurnKey = ops.OpsStreamTurnKey

const ResponseCommittedKey = ops.ResponseCommittedKey

const OpsLocalErrorTypeKey = ops.OpsLocalErrorTypeKey

const OpsLocalErrorCodeKey = ops.OpsLocalErrorCodeKey

const OpsRequestScopedErrorKey = ops.OpsRequestScopedErrorKey

const OpsClientBusinessLimitedKey = ops.OpsClientBusinessLimitedKey

const OpsClientBusinessLimitedReasonKey = ops.OpsClientBusinessLimitedReasonKey

const OpsClientBusinessLimitedReasonIPRestriction = ops.OpsClientBusinessLimitedReasonIPRestriction

const OpsClientBusinessLimitedReasonAPIKeyGroupUnavailable = ops.OpsClientBusinessLimitedReasonAPIKeyGroupUnavailable

const OpsClientBusinessLimitedReasonAPIKeyGroupUnassigned = ops.OpsClientBusinessLimitedReasonAPIKeyGroupUnassigned

const OpsClientBusinessLimitedReasonLocalModelConfiguration = ops.OpsClientBusinessLimitedReasonLocalModelConfiguration

func ClearOpsUpstreamModel(c *gin.Context) { ops.ClearOpsUpstreamModel(c) }

func HasOpsClientBusinessLimited(c *gin.Context) bool { return ops.HasOpsClientBusinessLimited(c) }

func OpsClientBusinessLimitedReason(c *gin.Context) string {
	return ops.OpsClientBusinessLimitedReason(c)
}

func SetOpsLocalErrorType(c *gin.Context, errType, code string) {
	ops.SetOpsLocalErrorType(c, errType, code)
}

func OpsLocalErrorType(c *gin.Context) (errType, code string) { return ops.OpsLocalErrorType(c) }

func IsOpsRequestScopedError(c *gin.Context) bool { return ops.IsOpsRequestScopedError(c) }

func BeginOpsStreamTurn(c *gin.Context, turn int) { ops.BeginOpsStreamTurn(c, turn) }

func GetOpsStreamError(c *gin.Context) (svc_contracts.OpsStreamError, bool) {
	return ops.GetOpsStreamError(c)
}

func GetOpsStreamErrors(c *gin.Context) []svc_contracts.OpsStreamError {
	return ops.GetOpsStreamErrors(c)
}

func SetOpsUpstreamError(c *gin.Context, upstreamStatusCode int, upstreamMessage, upstreamDetail string) {
	ops.SetOpsUpstreamError(c, upstreamStatusCode, upstreamMessage, upstreamDetail)
}

type OpsAccountAvailability = ops.OpsAccountAvailability

type OpsAlertEvaluatorService = ops.OpsAlertEvaluatorService

type OpsAuthCacheInvalidationHealth = ops.OpsAuthCacheInvalidationHealth

type OpsIngressRejectAggregate = ops.OpsIngressRejectAggregate

type OpsIngressRejectFilter = ops.OpsIngressRejectFilter

type OpsIngressRejectList = ops.OpsIngressRejectList

type OpsIngressRejectHealth = ops.OpsIngressRejectHealth

type OpsIngressRejectRepository = ops.OpsIngressRejectRepository

type OpsIngressRejectAggregator = ops.OpsIngressRejectAggregator

func NewOpsIngressRejectAggregator(repo OpsIngressRejectRepository) *OpsIngressRejectAggregator {
	return ops.NewOpsIngressRejectAggregator(repo)
}
