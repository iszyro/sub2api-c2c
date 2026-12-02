// Compatibility facade for the extracted accounttest domain.
package service

import (
	sql "database/sql"

	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_credentials "github.com/Wei-Shaw/sub2api/internal/service/credentials"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"

	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	time "time"
)

const AccountTestModeCompact = svc_accounttest.AccountTestModeCompact

const AccountTestModeDefault = svc_accounttest.AccountTestModeDefault

const UpstreamModelMetadataIncompleteCode = svc_accounttest.UpstreamModelMetadataIncompleteCode

const UpstreamModelMetadataPartialCode = svc_accounttest.UpstreamModelMetadataPartialCode

func EvaluateGrokModelDiagnostics(account *svc_contracts.Account, current *svc_contracts.GrokCatalogScope, snapshot *svc_contracts.GrokObservedModelsSnapshot, now time.Time) *svc_accounttest.GrokModelDiagnostics {
	return svc_accounttest.EvaluateGrokModelDiagnostics(account, current, snapshot, now)
}

func NewAccountTestService(
	accountRepo svc_contracts.AccountRepository,
	geminiTokenProvider *svc_credentials.GeminiTokenProvider,
	claudeTokenProvider *svc_credentials.ClaudeTokenProvider,
	grokTokenProvider *svc_credentials.GrokTokenProvider,
	antigravityGatewayService *svc_gateway.AntigravityGatewayService,
	httpUpstream svc_contracts.HTTPUpstream,
	cfg *config.Config,
	tlsFPProfileService *svc_contracts.TLSFingerprintProfileService,
) *svc_accounttest.AccountTestService {
	return svc_accounttest.NewAccountTestService(accountRepo, geminiTokenProvider, claudeTokenProvider, grokTokenProvider, antigravityGatewayService, httpUpstream, cfg, tlsFPProfileService)
}

func NewScheduledTestRunnerService(
	planRepo svc_accounttest.ScheduledTestPlanRepository,
	scheduledSvc *svc_accounttest.ScheduledTestService,
	accountTestSvc *svc_accounttest.AccountTestService,
	rateLimitSvc *svc_gateway.RateLimitService,
	cfg *config.Config,
) *svc_accounttest.ScheduledTestRunnerService {
	return svc_accounttest.NewScheduledTestRunnerService(planRepo, scheduledSvc, accountTestSvc, rateLimitSvc, cfg)
}

func NewScheduledTestService(
	planRepo svc_accounttest.ScheduledTestPlanRepository,
	resultRepo svc_accounttest.ScheduledTestResultRepository,
) *svc_accounttest.ScheduledTestService {
	return svc_accounttest.NewScheduledTestService(planRepo, resultRepo)
}

func NewUpstreamBillingProbeService(
	accountRepo svc_contracts.AccountRepository,
	accountTestService *svc_accounttest.AccountTestService,
	settingService *svc_settings.SettingService,
) *svc_accounttest.UpstreamBillingProbeService {
	return svc_accounttest.NewUpstreamBillingProbeService(accountRepo, accountTestService, settingService)
}

func ProvideUpstreamBillingProbeService(
	accountRepo svc_contracts.AccountRepository,
	accountTestService *svc_accounttest.AccountTestService,
	settingService *svc_settings.SettingService,
	lockCache svc_contracts.LeaderLockCache,
	db *sql.DB,
) *svc_accounttest.UpstreamBillingProbeService {
	return svc_accounttest.ProvideUpstreamBillingProbeService(accountRepo, accountTestService, settingService, lockCache, db)
}

type AccountTestService = svc_accounttest.AccountTestService

type GrokModelDiagnosticItem = svc_accounttest.GrokModelDiagnosticItem

type GrokModelDiagnostics = svc_accounttest.GrokModelDiagnostics

type ScheduledTestPlan = svc_accounttest.ScheduledTestPlan

type ScheduledTestPlanRepository = svc_accounttest.ScheduledTestPlanRepository

type ScheduledTestResult = svc_accounttest.ScheduledTestResult

type ScheduledTestResultRepository = svc_accounttest.ScheduledTestResultRepository

type ScheduledTestRunnerService = svc_accounttest.ScheduledTestRunnerService

type ScheduledTestService = svc_accounttest.ScheduledTestService

type UpstreamBillingProbeResult = svc_accounttest.UpstreamBillingProbeResult

type UpstreamBillingProbeService = svc_accounttest.UpstreamBillingProbeService

type UpstreamModelCatalog = svc_accounttest.UpstreamModelCatalog

type UpstreamModelMetadataSnapshot = svc_accounttest.UpstreamModelMetadataSnapshot

type UpstreamModelSyncWarning = svc_accounttest.UpstreamModelSyncWarning
