// Compatibility facade for the extracted reporting domain.
package service

import (
	dbent "github.com/Wei-Shaw/sub2api/ent"
	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"

	time "time"
)

const AnnouncementConditionTypeBalance = svc_reporting.AnnouncementConditionTypeBalance

const AnnouncementConditionTypeSubscription = svc_reporting.AnnouncementConditionTypeSubscription

const AnnouncementNotifyModePopup = svc_reporting.AnnouncementNotifyModePopup

const AnnouncementNotifyModeSilent = svc_reporting.AnnouncementNotifyModeSilent

const AnnouncementOperatorEQ = svc_reporting.AnnouncementOperatorEQ

const AnnouncementOperatorGT = svc_reporting.AnnouncementOperatorGT

const AnnouncementOperatorGTE = svc_reporting.AnnouncementOperatorGTE

const AnnouncementOperatorIn = svc_reporting.AnnouncementOperatorIn

const AnnouncementOperatorLT = svc_reporting.AnnouncementOperatorLT

const AnnouncementOperatorLTE = svc_reporting.AnnouncementOperatorLTE

const AnnouncementStatusActive = svc_reporting.AnnouncementStatusActive

const AnnouncementStatusArchived = svc_reporting.AnnouncementStatusArchived

const AnnouncementStatusDraft = svc_reporting.AnnouncementStatusDraft

const AuditActionAuditLogClear = svc_reporting.AuditActionAuditLogClear

const AuditActionLogin = svc_reporting.AuditActionLogin

const AuditActionLogin2FA = svc_reporting.AuditActionLogin2FA

const AuditActionRegister = svc_reporting.AuditActionRegister

const AuditActionSessionBindingMismatch = svc_reporting.AuditActionSessionBindingMismatch

const AuditActionStepUpVerify = svc_reporting.AuditActionStepUpVerify

const AuditActionTokenRefresh = svc_reporting.AuditActionTokenRefresh

const AuditAuthMethodAdminAPIKey = svc_reporting.AuditAuthMethodAdminAPIKey

const AuditAuthMethodJWT = svc_reporting.AuditAuthMethodJWT

const AuditAuthMethodMCPOAuth = svc_reporting.AuditAuthMethodMCPOAuth

const AuditAuthMethodPasskey = svc_reporting.AuditAuthMethodPasskey

const AuditRequestBodyCaptureLimit = svc_reporting.AuditRequestBodyCaptureLimit

const BackupAgentSocketMissingReason = svc_reporting.BackupAgentSocketMissingReason

const BackupAgentUnavailableReason = svc_reporting.BackupAgentUnavailableReason

const DataManagementAgentSocketMissingReason = svc_reporting.DataManagementAgentSocketMissingReason

const DataManagementAgentUnavailableReason = svc_reporting.DataManagementAgentUnavailableReason

const DataManagementDeprecatedReason = svc_reporting.DataManagementDeprecatedReason

const DefaultBackupAgentSocketPath = svc_reporting.DefaultBackupAgentSocketPath

const DefaultDataManagementAgentSocketPath = svc_reporting.DefaultDataManagementAgentSocketPath

const LegacyBackupAgentSocketPath = svc_reporting.LegacyBackupAgentSocketPath

const UsageBillingMonetaryScale = svc_reporting.UsageBillingMonetaryScale

const UsageCleanupStatusCanceled = svc_reporting.UsageCleanupStatusCanceled

const UsageCleanupStatusFailed = svc_reporting.UsageCleanupStatusFailed

const UsageCleanupStatusPending = svc_reporting.UsageCleanupStatusPending

const UsageCleanupStatusRunning = svc_reporting.UsageCleanupStatusRunning

const UsageCleanupStatusSucceeded = svc_reporting.UsageCleanupStatusSucceeded

const UsageRecordSubmitModeDropped = svc_reporting.UsageRecordSubmitModeDropped

const UsageRecordSubmitModeDroppedStopped = svc_reporting.UsageRecordSubmitModeDroppedStopped

const UsageRecordSubmitModeEnqueued = svc_reporting.UsageRecordSubmitModeEnqueued

const UsageRecordSubmitModeSync = svc_reporting.UsageRecordSubmitModeSync

func GroupUsageTodayStart(at time.Time) time.Time { return svc_reporting.GroupUsageTodayStart(at) }

func HashUsageRequestPayload(payload []byte) string {
	return svc_reporting.HashUsageRequestPayload(payload)
}

func IsUsageLogCreateDropped(err error) bool { return svc_reporting.IsUsageLogCreateDropped(err) }

func IsUsageLogCreateNotPersisted(err error) bool {
	return svc_reporting.IsUsageLogCreateNotPersisted(err)
}

func MarkUsageLogCreateDropped(err error) error { return svc_reporting.MarkUsageLogCreateDropped(err) }

func MarkUsageLogCreateNotPersisted(err error) error {
	return svc_reporting.MarkUsageLogCreateNotPersisted(err)
}

func MaskAuditCredential(credential string) string {
	return svc_reporting.MaskAuditCredential(credential)
}

func NewAnnouncementService(
	announcementRepo svc_reporting.AnnouncementRepository,
	readRepo svc_reporting.AnnouncementReadRepository,
	userRepo svc_contracts.UserRepository,
	userSubRepo svc_contracts.UserSubscriptionRepository,
) *svc_reporting.AnnouncementService {
	return svc_reporting.NewAnnouncementService(announcementRepo, readRepo, userRepo, userSubRepo)
}

func NewAuditLogService(repo svc_reporting.AuditLogRepository, settingService *svc_settings.SettingService) *svc_reporting.AuditLogService {
	return svc_reporting.NewAuditLogService(repo, settingService)
}

func NewCRSSyncService(
	accountRepo svc_contracts.AccountRepository,
	proxyRepo svc_contracts.ProxyRepository,
	oauthService *svc_contracts.OAuthService,
	openaiOAuthService *svc_contracts.OpenAIOAuthService,
	geminiOAuthService *svc_contracts.GeminiOAuthService,
	cfg *config.Config,
) *svc_reporting.CRSSyncService {
	return svc_reporting.NewCRSSyncService(accountRepo, proxyRepo, oauthService, openaiOAuthService, geminiOAuthService, cfg)
}

func NewDashboardAggregationService(repo svc_reporting.DashboardAggregationRepository, timingWheel *svc_contracts.TimingWheelService, cfg *config.Config) *svc_reporting.DashboardAggregationService {
	return svc_reporting.NewDashboardAggregationService(repo, timingWheel, cfg)
}

func NewDashboardService(usageRepo svc_contracts.UsageLogRepository, aggRepo svc_reporting.DashboardAggregationRepository, cache svc_reporting.DashboardStatsCache, cfg *config.Config) *svc_reporting.DashboardService {
	return svc_reporting.NewDashboardService(usageRepo, aggRepo, cache, cfg)
}

func NewDataManagementService() *svc_reporting.DataManagementService {
	return svc_reporting.NewDataManagementService()
}

func NewDataManagementServiceWithOptions(socketPath string, dialTimeout time.Duration) *svc_reporting.DataManagementService {
	return svc_reporting.NewDataManagementServiceWithOptions(socketPath, dialTimeout)
}

func NewModelPlazaService(
	channelRepo svc_contracts.ChannelRepository,
	groupRepo svc_contracts.GroupRepository,
	pricingService *svc_contracts.PricingService,
	billingService *svc_contracts.BillingService,
	resolver *svc_contracts.ModelPricingResolver,
) *svc_reporting.ModelPlazaService {
	return svc_reporting.NewModelPlazaService(channelRepo, groupRepo, pricingService, billingService, resolver)
}

func NewUsageCleanupService(repo svc_reporting.UsageCleanupRepository, timingWheel *svc_contracts.TimingWheelService, dashboard *svc_reporting.DashboardAggregationService, cfg *config.Config) *svc_reporting.UsageCleanupService {
	return svc_reporting.NewUsageCleanupService(repo, timingWheel, dashboard, cfg)
}

func NewUsageRecordWorkerPool(cfg *config.Config) *svc_reporting.UsageRecordWorkerPool {
	return svc_reporting.NewUsageRecordWorkerPool(cfg)
}

func NewUsageRecordWorkerPoolWithOptions(opts svc_reporting.UsageRecordWorkerPoolOptions) *svc_reporting.UsageRecordWorkerPool {
	return svc_reporting.NewUsageRecordWorkerPoolWithOptions(opts)
}

func NewUsageService(usageRepo svc_contracts.UsageLogRepository, userRepo svc_contracts.UserRepository, entClient *dbent.Client, authCacheInvalidator svc_contracts.APIKeyAuthCacheInvalidator) *svc_reporting.UsageService {
	return svc_reporting.NewUsageService(usageRepo, userRepo, entClient, authCacheInvalidator)
}

func ParseUsageRequestType(value string) (svc_contracts.RequestType, error) {
	return svc_reporting.ParseUsageRequestType(value)
}

func QuantizeUsageBillingAmount(v float64) float64 {
	return svc_reporting.QuantizeUsageBillingAmount(v)
}

func RedactAuditBody(raw []byte, contentType string) string {
	return svc_reporting.RedactAuditBody(raw, contentType)
}

func RedactAuditQuery(rawQuery string) string { return svc_reporting.RedactAuditQuery(rawQuery) }

func RequestTypeFromInt16(v int16) svc_contracts.RequestType {
	return svc_reporting.RequestTypeFromInt16(v)
}

func ShouldBillAfterUsageLogCreate(inserted bool, err error) bool {
	return svc_reporting.ShouldBillAfterUsageLogCreate(inserted, err)
}

type Announcement = svc_reporting.Announcement

type AnnouncementCondition = svc_reporting.AnnouncementCondition

type AnnouncementConditionGroup = svc_reporting.AnnouncementConditionGroup

type AnnouncementListFilters = svc_reporting.AnnouncementListFilters

type AnnouncementReadRepository = svc_reporting.AnnouncementReadRepository

type AnnouncementRepository = svc_reporting.AnnouncementRepository

type AnnouncementService = svc_reporting.AnnouncementService

type AnnouncementTargeting = svc_reporting.AnnouncementTargeting

type AnnouncementUserReadStatus = svc_reporting.AnnouncementUserReadStatus

type AuditLogFilter = svc_reporting.AuditLogFilter

type AuditLogList = svc_reporting.AuditLogList

type AuditLogRepository = svc_reporting.AuditLogRepository

type AuditLogService = svc_reporting.AuditLogService

type BatchImageBalanceHoldResult = svc_reporting.BatchImageBalanceHoldResult

type CRSPreviewAccount = svc_reporting.CRSPreviewAccount

type CRSSyncService = svc_reporting.CRSSyncService

type ContextPricingBasis = svc_reporting.ContextPricingBasis

type ContextPricingSchedule = svc_reporting.ContextPricingSchedule

type ContextPricingScheduleInput = svc_reporting.ContextPricingScheduleInput

type ContextPricingTier = svc_reporting.ContextPricingTier

type CreateAnnouncementInput = svc_reporting.CreateAnnouncementInput

type CreateUsageLogRequest = svc_reporting.CreateUsageLogRequest

type DashboardAggregationRepository = svc_reporting.DashboardAggregationRepository

type DashboardAggregationService = svc_reporting.DashboardAggregationService

type DashboardService = svc_reporting.DashboardService

type DashboardStatsCache = svc_reporting.DashboardStatsCache

type DataManagementAgentHealth = svc_reporting.DataManagementAgentHealth

type DataManagementAgentInfo = svc_reporting.DataManagementAgentInfo

type DataManagementArtifactInfo = svc_reporting.DataManagementArtifactInfo

type DataManagementBackupJob = svc_reporting.DataManagementBackupJob

type DataManagementConfig = svc_reporting.DataManagementConfig

type DataManagementCreateBackupJobInput = svc_reporting.DataManagementCreateBackupJobInput

type DataManagementCreateS3ProfileInput = svc_reporting.DataManagementCreateS3ProfileInput

type DataManagementCreateSourceProfileInput = svc_reporting.DataManagementCreateSourceProfileInput

type DataManagementListBackupJobsInput = svc_reporting.DataManagementListBackupJobsInput

type DataManagementListBackupJobsResult = svc_reporting.DataManagementListBackupJobsResult

type DataManagementPostgresConfig = svc_reporting.DataManagementPostgresConfig

type DataManagementRedisConfig = svc_reporting.DataManagementRedisConfig

type DataManagementS3Config = svc_reporting.DataManagementS3Config

type DataManagementS3ObjectInfo = svc_reporting.DataManagementS3ObjectInfo

type DataManagementS3Profile = svc_reporting.DataManagementS3Profile

type DataManagementService = svc_reporting.DataManagementService

type DataManagementSourceConfig = svc_reporting.DataManagementSourceConfig

type DataManagementSourceProfile = svc_reporting.DataManagementSourceProfile

type DataManagementTestS3Result = svc_reporting.DataManagementTestS3Result

type DataManagementUpdateS3ProfileInput = svc_reporting.DataManagementUpdateS3ProfileInput

type DataManagementUpdateSourceProfileInput = svc_reporting.DataManagementUpdateSourceProfileInput

type GroupUsageRollupRepository = svc_reporting.GroupUsageRollupRepository

type ModelPlazaService = svc_reporting.ModelPlazaService

type PlazaGroup = svc_reporting.PlazaGroup

type PlazaModel = svc_reporting.PlazaModel

type PlazaOfficialPricing = svc_reporting.PlazaOfficialPricing

type PreviewFromCRSResult = svc_reporting.PreviewFromCRSResult

type SupportedModel = svc_reporting.SupportedModel

type SyncFromCRSInput = svc_reporting.SyncFromCRSInput

type SyncFromCRSItemResult = svc_reporting.SyncFromCRSItemResult

type SyncFromCRSResult = svc_reporting.SyncFromCRSResult

type TimePricingSchedule = svc_reporting.TimePricingSchedule

type UpdateAnnouncementInput = svc_reporting.UpdateAnnouncementInput

type UsageCleanupFilters = svc_reporting.UsageCleanupFilters

type UsageCleanupRepository = svc_reporting.UsageCleanupRepository

type UsageCleanupService = svc_reporting.UsageCleanupService

type UsageCleanupTask = svc_reporting.UsageCleanupTask

type UsageLogCreateError = svc_reporting.UsageLogCreateError

type UsageRecordSubmitMode = svc_reporting.UsageRecordSubmitMode

type UsageRecordTask = svc_reporting.UsageRecordTask

type UsageRecordWorkerPool = svc_reporting.UsageRecordWorkerPool

type UsageRecordWorkerPoolOptions = svc_reporting.UsageRecordWorkerPoolOptions

type UsageRecordWorkerPoolStats = svc_reporting.UsageRecordWorkerPoolStats

type UsageService = svc_reporting.UsageService

type UsageStats = svc_reporting.UsageStats

type UserAnnouncement = svc_reporting.UserAnnouncement

var ErrAnnouncementContentRequired = svc_reporting.ErrAnnouncementContentRequired

var ErrAnnouncementInvalidNotifyMode = svc_reporting.ErrAnnouncementInvalidNotifyMode

var ErrAnnouncementInvalidSchedule = svc_reporting.ErrAnnouncementInvalidSchedule

var ErrAnnouncementInvalidStatus = svc_reporting.ErrAnnouncementInvalidStatus

var ErrAnnouncementInvalidTarget = svc_reporting.ErrAnnouncementInvalidTarget

var ErrAnnouncementInvalidTitle = svc_reporting.ErrAnnouncementInvalidTitle

var ErrAnnouncementNilInput = svc_reporting.ErrAnnouncementNilInput

var ErrAnnouncementNotFound = svc_reporting.ErrAnnouncementNotFound

var ErrAuditLogNotFound = svc_reporting.ErrAuditLogNotFound

var ErrBackupAgentSocketMissing = svc_reporting.ErrBackupAgentSocketMissing

var ErrBackupAgentUnavailable = svc_reporting.ErrBackupAgentUnavailable

var ErrDashboardBackfillDisabled = svc_reporting.ErrDashboardBackfillDisabled

var ErrDashboardBackfillTooLarge = svc_reporting.ErrDashboardBackfillTooLarge

var ErrDashboardStatsCacheMiss = svc_reporting.ErrDashboardStatsCacheMiss

var ErrDataManagementAgentSocketMissing = svc_reporting.ErrDataManagementAgentSocketMissing

var ErrDataManagementAgentUnavailable = svc_reporting.ErrDataManagementAgentUnavailable

var ErrDataManagementDeprecated = svc_reporting.ErrDataManagementDeprecated

var ErrUsageBillingRequestIDRequired = svc_reporting.ErrUsageBillingRequestIDRequired

var ErrUsageLogNotFound = svc_reporting.ErrUsageLogNotFound

var SensitiveCredentialKeys = svc_reporting.SensitiveCredentialKeys
