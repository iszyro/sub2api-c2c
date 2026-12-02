package orchestration

import (
	sql "database/sql"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	monitor "github.com/Wei-Shaw/sub2api/internal/service/monitor"
)

const MonitorProviderOpenAI = monitor.MonitorProviderOpenAI

const MonitorProviderAnthropic = monitor.MonitorProviderAnthropic

const MonitorProviderGemini = monitor.MonitorProviderGemini

const MonitorProviderGrok = monitor.MonitorProviderGrok

const MonitorProviderAntigravity = monitor.MonitorProviderAntigravity

const MonitorProviderKimi = monitor.MonitorProviderKimi

const MonitorProviderZhipu = monitor.MonitorProviderZhipu

const MonitorProviderDeepseek = monitor.MonitorProviderDeepseek

const MonitorProviderMiniMax = monitor.MonitorProviderMiniMax

const MonitorCheckModeProbe = monitor.MonitorCheckModeProbe

const MonitorCheckModeQuota = monitor.MonitorCheckModeQuota

const MonitorCheckModeQuotaProbe = monitor.MonitorCheckModeQuotaProbe

const MonitorDefaultQuotaModel = monitor.MonitorDefaultQuotaModel

const MonitorDefaultGrokModel = monitor.MonitorDefaultGrokModel

const MonitorStatusOperational = monitor.MonitorStatusOperational

const MonitorStatusDegraded = monitor.MonitorStatusDegraded

const MonitorStatusFailed = monitor.MonitorStatusFailed

const MonitorStatusError = monitor.MonitorStatusError

const MonitorHistoryDefaultLimit = monitor.MonitorHistoryDefaultLimit

const MonitorHistoryMaxLimit = monitor.MonitorHistoryMaxLimit

var ErrChannelMonitorNotFound = monitor.ErrChannelMonitorNotFound

var ErrChannelMonitorInvalidProvider = monitor.ErrChannelMonitorInvalidProvider

var ErrChannelMonitorInvalidCheckMode = monitor.ErrChannelMonitorInvalidCheckMode

var ErrChannelMonitorAccountRequired = monitor.ErrChannelMonitorAccountRequired

var ErrChannelMonitorProviderIncompatible = monitor.ErrChannelMonitorProviderIncompatible

var ErrChannelMonitorAccountNotSupportable = monitor.ErrChannelMonitorAccountNotSupportable

var ErrChannelMonitorInvalidAPIMode = monitor.ErrChannelMonitorInvalidAPIMode

var ErrChannelMonitorInvalidRequestBody = monitor.ErrChannelMonitorInvalidRequestBody

var ErrChannelMonitorInvalidInterval = monitor.ErrChannelMonitorInvalidInterval

var ErrChannelMonitorInvalidJitter = monitor.ErrChannelMonitorInvalidJitter

var ErrChannelMonitorInvalidEndpoint = monitor.ErrChannelMonitorInvalidEndpoint

var ErrChannelMonitorEndpointScheme = monitor.ErrChannelMonitorEndpointScheme

var ErrChannelMonitorEndpointPath = monitor.ErrChannelMonitorEndpointPath

var ErrChannelMonitorEndpointPrivate = monitor.ErrChannelMonitorEndpointPrivate

var ErrChannelMonitorEndpointUnreachable = monitor.ErrChannelMonitorEndpointUnreachable

var ErrChannelMonitorMissingAPIKey = monitor.ErrChannelMonitorMissingAPIKey

var ErrChannelMonitorMissingPrimaryModel = monitor.ErrChannelMonitorMissingPrimaryModel

var ErrChannelMonitorAPIKeyDecryptFailed = monitor.ErrChannelMonitorAPIKeyDecryptFailed

var ErrChannelMonitorActiveProbesRetired = monitor.ErrChannelMonitorActiveProbesRetired

var ErrChannelMonitorModeMismatch = monitor.ErrChannelMonitorModeMismatch

type ChannelMonitorRequestTemplate = monitor.ChannelMonitorRequestTemplate

type ChannelMonitorRequestTemplateListParams = monitor.ChannelMonitorRequestTemplateListParams

type ChannelMonitorRequestTemplateCreateParams = monitor.ChannelMonitorRequestTemplateCreateParams

type ChannelMonitorRequestTemplateUpdateParams = monitor.ChannelMonitorRequestTemplateUpdateParams

var ErrChannelMonitorTemplateNotFound = monitor.ErrChannelMonitorTemplateNotFound

var ErrChannelMonitorTemplateInvalidProvider = monitor.ErrChannelMonitorTemplateInvalidProvider

var ErrChannelMonitorTemplateInvalidAPIMode = monitor.ErrChannelMonitorTemplateInvalidAPIMode

var ErrChannelMonitorTemplateMissingName = monitor.ErrChannelMonitorTemplateMissingName

var ErrChannelMonitorTemplateInvalidBodyMode = monitor.ErrChannelMonitorTemplateInvalidBodyMode

var ErrChannelMonitorTemplateBodyRequired = monitor.ErrChannelMonitorTemplateBodyRequired

var ErrChannelMonitorTemplateHeaderForbidden = monitor.ErrChannelMonitorTemplateHeaderForbidden

var ErrChannelMonitorTemplateHeaderInvalidName = monitor.ErrChannelMonitorTemplateHeaderInvalidName

var ErrChannelMonitorTemplateProviderMismatch = monitor.ErrChannelMonitorTemplateProviderMismatch

var ErrChannelMonitorTemplateAPIModeMismatch = monitor.ErrChannelMonitorTemplateAPIModeMismatch

var ErrChannelMonitorTemplateApplyEmpty = monitor.ErrChannelMonitorTemplateApplyEmpty

const MonitorBodyOverrideModeOff = monitor.MonitorBodyOverrideModeOff

const MonitorBodyOverrideModeMerge = monitor.MonitorBodyOverrideModeMerge

const MonitorBodyOverrideModeReplace = monitor.MonitorBodyOverrideModeReplace

const MonitorAPIModeChatCompletions = monitor.MonitorAPIModeChatCompletions

const MonitorAPIModeResponses = monitor.MonitorAPIModeResponses

type ChannelMonitor = monitor.ChannelMonitor

type ChannelMonitorListParams = monitor.ChannelMonitorListParams

type ChannelMonitorCreateParams = monitor.ChannelMonitorCreateParams

type ChannelMonitorUpdateParams = monitor.ChannelMonitorUpdateParams

type CheckResult = monitor.CheckResult

type UserMonitorView = monitor.UserMonitorView

type UserMonitorTimelinePoint = monitor.UserMonitorTimelinePoint

type ExtraModelStatus = monitor.ExtraModelStatus

type UserMonitorDetail = monitor.UserMonitorDetail

type ModelDetail = monitor.ModelDetail

type ChannelMonitorHistoryRow = monitor.ChannelMonitorHistoryRow

type ChannelMonitorHistoryEntry = monitor.ChannelMonitorHistoryEntry

type ChannelMonitorLatest = monitor.ChannelMonitorLatest

type ChannelMonitorAvailability = monitor.ChannelMonitorAvailability

type MonitorStatusSummary = monitor.MonitorStatusSummary

type ChannelMonitorV2Aggregator = monitor.ChannelMonitorV2Aggregator

func NewChannelMonitorV2Aggregator(repo ChannelMonitorV2Repository, db *sql.DB, settings ChannelMonitorRuntimeReader) *ChannelMonitorV2Aggregator {
	return monitor.NewChannelMonitorV2Aggregator(repo, db, settings)
}

type ChannelMonitorRequestTemplateRepository = monitor.ChannelMonitorRequestTemplateRepository

type AssociatedMonitorBrief = monitor.AssociatedMonitorBrief

type ChannelMonitorRequestTemplateService = monitor.ChannelMonitorRequestTemplateService

func NewChannelMonitorRequestTemplateService(repo ChannelMonitorRequestTemplateRepository) *ChannelMonitorRequestTemplateService {
	return monitor.NewChannelMonitorRequestTemplateService(repo)
}

func IsForbiddenHeaderName(name string) bool { return monitor.IsForbiddenHeaderName(name) }

type ChannelMonitorRepository = monitor.ChannelMonitorRepository

const ChannelMonitorDuplicateOperationIDMetadataKey = monitor.ChannelMonitorDuplicateOperationIDMetadataKey

func NewChannelMonitorService(repo ChannelMonitorRepository, encryptor svc_contracts.SecretEncryptor) *svc_contracts.ChannelMonitorService {
	return monitor.NewChannelMonitorService(repo, encryptor)
}

type CheckOptions = monitor.CheckOptions

type MonitorScheduler = monitor.MonitorScheduler
