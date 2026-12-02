// Compatibility facade for the extracted settings domain.
package service

import (
	sql "database/sql"

	config "github.com/Wei-Shaw/sub2api/internal/config"

	websearch "github.com/Wei-Shaw/sub2api/internal/pkg/websearch"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"

	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"

	time "time"
)

const AdminAPIKeyPrefix = svc_settings.AdminAPIKeyPrefix

const AdminComplianceAckPhraseEN = svc_settings.AdminComplianceAckPhraseEN

const AdminComplianceAckPhraseZH = svc_settings.AdminComplianceAckPhraseZH

const AdminComplianceDocumentPathEN = svc_settings.AdminComplianceDocumentPathEN

const AdminComplianceDocumentPathZH = svc_settings.AdminComplianceDocumentPathZH

const AdminComplianceDocumentURLEN = svc_settings.AdminComplianceDocumentURLEN

const AdminComplianceDocumentURLZH = svc_settings.AdminComplianceDocumentURLZH

const AdminComplianceVersion = svc_settings.AdminComplianceVersion

const ChannelMonitorModeV1 = svc_settings.ChannelMonitorModeV1

const ClaudeResetOutcomeAlreadyUsed = svc_settings.ClaudeResetOutcomeAlreadyUsed

const ClaudeResetOutcomeCooldown = svc_settings.ClaudeResetOutcomeCooldown

const ClaudeResetOutcomeIneligible = svc_settings.ClaudeResetOutcomeIneligible

const ClaudeResetOutcomeNotLimited = svc_settings.ClaudeResetOutcomeNotLimited

const ClaudeResetOutcomeReset = svc_settings.ClaudeResetOutcomeReset

const ClaudeResetOutcomeUnknown = svc_settings.ClaudeResetOutcomeUnknown

const DefaultOpenAICodexUserAgent = svc_settings.DefaultOpenAICodexUserAgent

const GrokDefaultBaseURLModeAPI = svc_settings.GrokDefaultBaseURLModeAPI

const GrokDefaultBaseURLModeCLI = svc_settings.GrokDefaultBaseURLModeCLI

const GrokDefaultBaseURLModeEUWest1 = svc_settings.GrokDefaultBaseURLModeEUWest1

const GrokDefaultBaseURLModeUSEast1 = svc_settings.GrokDefaultBaseURLModeUSEast1

const GrokDefaultBaseURLModeUSWest2 = svc_settings.GrokDefaultBaseURLModeUSWest2

const IdempotencyStatusProcessing = svc_settings.IdempotencyStatusProcessing

const OllamaCloudUsageMinFetchInterval = svc_settings.OllamaCloudUsageMinFetchInterval

const OllamaCloudUsageModelWindowFiveHour = svc_settings.OllamaCloudUsageModelWindowFiveHour

const OllamaCloudUsageModelWindowSevenDay = svc_settings.OllamaCloudUsageModelWindowSevenDay

const OllamaCloudUsageStatusFailed = svc_settings.OllamaCloudUsageStatusFailed

const OllamaCloudUsageStatusOK = svc_settings.OllamaCloudUsageStatusOK

const OllamaCloudUsageStatusUnauthorized = svc_settings.OllamaCloudUsageStatusUnauthorized

const OpenCodeGoUsageStatusFailed = svc_settings.OpenCodeGoUsageStatusFailed

const OpenCodeGoUsageStatusOK = svc_settings.OpenCodeGoUsageStatusOK

const OpenCodeGoUsageStatusUnauthorized = svc_settings.OpenCodeGoUsageStatusUnauthorized

const SettingBalancePayDisabled = svc_settings.SettingBalancePayDisabled

const SettingKeyAPIBaseURL = svc_settings.SettingKeyAPIBaseURL

const SettingKeyAccountSchedulingThresholds = svc_settings.SettingKeyAccountSchedulingThresholds

const SettingKeyAllowUserViewErrorRequests = svc_settings.SettingKeyAllowUserViewErrorRequests

const SettingKeyDefaultPlatformQuotas = svc_settings.SettingKeyDefaultPlatformQuotas

const SettingKeyFrontendURL = svc_settings.SettingKeyFrontendURL

const SettingKeySMTPFrom = svc_settings.SettingKeySMTPFrom

const SettingKeySMTPFromName = svc_settings.SettingKeySMTPFromName

const SettingKeySMTPHost = svc_settings.SettingKeySMTPHost

const SettingKeySMTPPassword = svc_settings.SettingKeySMTPPassword

const SettingKeySMTPPort = svc_settings.SettingKeySMTPPort

const SettingKeySMTPUseTLS = svc_settings.SettingKeySMTPUseTLS

const SettingKeySMTPUsername = svc_settings.SettingKeySMTPUsername

const SettingPaymentEnabled = svc_settings.SettingPaymentEnabled

const SettingPaymentVisibleMethodAlipayEnabled = svc_settings.SettingPaymentVisibleMethodAlipayEnabled

const SettingPaymentVisibleMethodAlipaySource = svc_settings.SettingPaymentVisibleMethodAlipaySource

const SettingPaymentVisibleMethodWxpayEnabled = svc_settings.SettingPaymentVisibleMethodWxpayEnabled

const SettingPaymentVisibleMethodWxpaySource = svc_settings.SettingPaymentVisibleMethodWxpaySource

const WebSearchModeDisabled = svc_settings.WebSearchModeDisabled

const WebSearchModeEnabled = svc_settings.WebSearchModeEnabled

func CoerceDingTalkCorpPolicyForWrite(policy string) string {
	return svc_settings.CoerceDingTalkCorpPolicyForWrite(policy)
}

func DefaultBetaPolicySettings() *svc_contracts.BetaPolicySettings {
	return svc_settings.DefaultBetaPolicySettings()
}

func DefaultOpenAIAPIKeyHealthBreakerSettings() *svc_contracts.OpenAIAPIKeyHealthBreakerSettings {
	return svc_settings.DefaultOpenAIAPIKeyHealthBreakerSettings()
}

func DefaultOpenAIFastPolicySettings() *svc_contracts.OpenAIFastPolicySettings {
	return svc_settings.DefaultOpenAIFastPolicySettings()
}

func DefaultOpenAIImagesOAuthUnavailableCooldownSettings() *svc_contracts.OpenAIImagesOAuthUnavailableCooldownSettings {
	return svc_settings.DefaultOpenAIImagesOAuthUnavailableCooldownSettings()
}

func DefaultOverloadCooldownSettings() *svc_contracts.OverloadCooldownSettings {
	return svc_settings.DefaultOverloadCooldownSettings()
}

func DefaultPanelRateLimitSettings() *svc_settings.PanelRateLimitSettings {
	return svc_settings.DefaultPanelRateLimitSettings()
}

func DefaultRateLimit429CooldownSettings() *svc_contracts.RateLimit429CooldownSettings {
	return svc_settings.DefaultRateLimit429CooldownSettings()
}

func DefaultRectifierSettings() *svc_contracts.RectifierSettings {
	return svc_settings.DefaultRectifierSettings()
}

func DefaultStreamTimeoutSettings() *svc_contracts.StreamTimeoutSettings {
	return svc_settings.DefaultStreamTimeoutSettings()
}

func DefaultWeChatConnectScopesForMode(mode string) string {
	return svc_settings.DefaultWeChatConnectScopesForMode(mode)
}

func GrokBaseURLForMode(mode string) string { return svc_settings.GrokBaseURLForMode(mode) }

func HashIdempotencyKey(key string) string { return svc_settings.HashIdempotencyKey(key) }

func IsAllowedQuotaPlatform(s string) bool { return svc_settings.IsAllowedQuotaPlatform(s) }

func MarshalNotifyEmails(entries []svc_contracts.NotifyEmailEntry) string {
	return svc_settings.MarshalNotifyEmails(entries)
}

func NewChannelMonitorRunner(svc *svc_contracts.ChannelMonitorService, settings *svc_settings.SettingService) *svc_settings.ChannelMonitorRunner {
	return svc_settings.NewChannelMonitorRunner(svc, settings)
}

func NewClaudeCodeVersionSyncService(
	settingRepo svc_contracts.SettingRepository,
	settingService *svc_settings.SettingService,
	githubClient svc_contracts.GitHubReleaseClient,
	interval time.Duration,
) *svc_settings.ClaudeCodeVersionSyncService {
	return svc_settings.NewClaudeCodeVersionSyncService(settingRepo, settingService, githubClient, interval)
}

func NewOllamaCloudUsageService(
	accountRepo svc_contracts.AccountRepository,
	httpUpstream svc_contracts.HTTPUpstream,
	settingService *svc_settings.SettingService,
	encryptor svc_contracts.SecretEncryptor,
	encryptionKeyConfigured bool,
) *svc_settings.OllamaCloudUsageService {
	return svc_settings.NewOllamaCloudUsageService(accountRepo, httpUpstream, settingService, encryptor, encryptionKeyConfigured)
}

func NewOpenAICodexVersionSyncService(
	settingRepo svc_contracts.SettingRepository,
	settingService *svc_settings.SettingService,
	githubClient svc_contracts.GitHubReleaseClient,
	interval time.Duration,
) *svc_settings.OpenAICodexVersionSyncService {
	return svc_settings.NewOpenAICodexVersionSyncService(settingRepo, settingService, githubClient, interval)
}

func NewOpenCodeGoUsageService(
	accountRepo svc_contracts.AccountRepository,
	httpUpstream svc_contracts.HTTPUpstream,
	settingService *svc_settings.SettingService,
) *svc_settings.OpenCodeGoUsageService {
	return svc_settings.NewOpenCodeGoUsageService(accountRepo, httpUpstream, settingService)
}

func NewSettingService(settingRepo svc_contracts.SettingRepository, cfg *config.Config) *svc_settings.SettingService {
	return svc_settings.NewSettingService(settingRepo, cfg)
}

func NormalizeClaudeCodeClientVersion(version string) string {
	return svc_settings.NormalizeClaudeCodeClientVersion(version)
}

func NormalizeRegistrationEmailBlacklist(raw []string) ([]string, error) {
	return svc_settings.NormalizeRegistrationEmailBlacklist(raw)
}

func NormalizeRegistrationEmailSuffixWhitelist(raw []string) ([]string, error) {
	return svc_settings.NormalizeRegistrationEmailSuffixWhitelist(raw)
}

func NormalizeVisibleMethodSource(method, source string) string {
	return svc_settings.NormalizeVisibleMethodSource(method, source)
}

func OllamaCloudUsageStateFromAccount(account *svc_contracts.Account) *svc_settings.OllamaCloudUsageState {
	return svc_settings.OllamaCloudUsageStateFromAccount(account)
}

func OpenCodeGoUsageStateFromAccount(account *svc_contracts.Account) *svc_settings.OpenCodeGoUsageState {
	return svc_settings.OpenCodeGoUsageStateFromAccount(account)
}

func ParseOpsQueryMode(raw string) svc_contracts.OpsQueryMode {
	return svc_settings.ParseOpsQueryMode(raw)
}

func ParseRegistrationEmailBlacklist(raw string) []string {
	return svc_settings.ParseRegistrationEmailBlacklist(raw)
}

func ParseRegistrationEmailSuffixWhitelist(raw string) []string {
	return svc_settings.ParseRegistrationEmailSuffixWhitelist(raw)
}

func ProvideOllamaCloudUsageService(
	accountRepo svc_contracts.AccountRepository,
	httpUpstream svc_contracts.HTTPUpstream,
	settingService *svc_settings.SettingService,
	encryptor svc_contracts.SecretEncryptor,
	cfg *config.Config,
	lockCache svc_contracts.LeaderLockCache,
	db *sql.DB,
) *svc_settings.OllamaCloudUsageService {
	return svc_settings.ProvideOllamaCloudUsageService(accountRepo, httpUpstream, settingService, encryptor, cfg, lockCache, db)
}

func ProvideOpenCodeGoUsageService(
	accountRepo svc_contracts.AccountRepository,
	httpUpstream svc_contracts.HTTPUpstream,
	settingService *svc_settings.SettingService,
	lockCache svc_contracts.LeaderLockCache,
	db *sql.DB,
) *svc_settings.OpenCodeGoUsageService {
	return svc_settings.ProvideOpenCodeGoUsageService(accountRepo, httpUpstream, settingService, lockCache, db)
}

func SetWebSearchManager(m *websearch.Manager) { svc_settings.SetWebSearchManager(m) }

func SettingKeyAuthSourcePlatformQuotas(source string) string {
	return svc_settings.SettingKeyAuthSourcePlatformQuotas(source)
}

func ValidateClaudeOAuthSystemPromptBlocksConfig(raw string) error {
	return svc_settings.ValidateClaudeOAuthSystemPromptBlocksConfig(raw)
}

func ValidateCodexClientEntriesJSON(raw string) error {
	return svc_settings.ValidateCodexClientEntriesJSON(raw)
}

func ValidateCodexWhitelistEntriesJSON(raw string) error {
	return svc_settings.ValidateCodexWhitelistEntriesJSON(raw)
}

func ValidateEngineFingerprintSignalsJSON(raw string) error {
	return svc_settings.ValidateEngineFingerprintSignalsJSON(raw)
}

type AdminComplianceAcceptInput = svc_settings.AdminComplianceAcceptInput

type AdminComplianceAcknowledgement = svc_settings.AdminComplianceAcknowledgement

type AdminComplianceStatus = svc_settings.AdminComplianceStatus

type AuthSourceDefaultSettings = svc_settings.AuthSourceDefaultSettings

type AvailableChannelsRuntime = svc_settings.AvailableChannelsRuntime

type ChannelMonitorRunner = svc_settings.ChannelMonitorRunner

type ChannelMonitorRuntime = svc_settings.ChannelMonitorRuntime

type ClaudeCodeVersionSyncService = svc_settings.ClaudeCodeVersionSyncService

type ClaudeResetCredit = svc_settings.ClaudeResetCredit

type ClaudeResetCreditService = svc_settings.ClaudeResetCreditService

type ClaudeResetCredits = svc_settings.ClaudeResetCredits

type ClaudeResetOutcome = svc_settings.ClaudeResetOutcome

type DefaultSubscriptionGroupReader = svc_settings.DefaultSubscriptionGroupReader

type GitHubRelease = svc_settings.GitHubRelease

type IdempotencyRecord = svc_settings.IdempotencyRecord

type LoginAgreementDocument = svc_settings.LoginAgreementDocument

type ModelPlazaRuntime = svc_settings.ModelPlazaRuntime

type OllamaCloudUsageData = svc_settings.OllamaCloudUsageData

type OllamaCloudUsageModel = svc_settings.OllamaCloudUsageModel

type OllamaCloudUsageModelWindow = svc_settings.OllamaCloudUsageModelWindow

type OllamaCloudUsageService = svc_settings.OllamaCloudUsageService

type OllamaCloudUsageSettings = svc_settings.OllamaCloudUsageSettings

type OllamaCloudUsageSnapshot = svc_settings.OllamaCloudUsageSnapshot

type OllamaCloudUsageState = svc_settings.OllamaCloudUsageState

type OllamaCloudUsageWindow = svc_settings.OllamaCloudUsageWindow

type OmittedSettingKeys = svc_settings.OmittedSettingKeys

type OpenAICodexVersionSyncService = svc_settings.OpenAICodexVersionSyncService

type OpenCodeGoUsageData = svc_settings.OpenCodeGoUsageData

type OpenCodeGoUsageService = svc_settings.OpenCodeGoUsageService

type OpenCodeGoUsageSettings = svc_settings.OpenCodeGoUsageSettings

type OpenCodeGoUsageSnapshot = svc_settings.OpenCodeGoUsageSnapshot

type OpenCodeGoUsageState = svc_settings.OpenCodeGoUsageState

type OpenCodeGoUsageWindow = svc_settings.OpenCodeGoUsageWindow

type PanelRateLimitSettings = svc_settings.PanelRateLimitSettings

type PublicSettings = svc_settings.PublicSettings

type PublicSettingsInjectionPayload = svc_settings.PublicSettingsInjectionPayload

type ScopedAdminKey = svc_settings.ScopedAdminKey

type ScopedAdminKeyInput = svc_settings.ScopedAdminKeyInput

type ScopedAdminKeyRepository = svc_settings.ScopedAdminKeyRepository

type Setting = svc_settings.Setting

type SettingService = svc_settings.SettingService

type SystemSettings = svc_settings.SystemSettings

type WebSearchManagerBuilder = svc_settings.WebSearchManagerBuilder

var AllowedQuotaPlatforms = svc_settings.AllowedQuotaPlatforms

var AllowedSchedulingThresholdPlatforms = svc_settings.AllowedSchedulingThresholdPlatforms

var ErrAdminComplianceAcknowledgementRequired = svc_settings.ErrAdminComplianceAcknowledgementRequired

var ErrAdminComplianceInvalidPhrase = svc_settings.ErrAdminComplianceInvalidPhrase

var ErrDefaultSubGroupDuplicate = svc_settings.ErrDefaultSubGroupDuplicate

var ErrDefaultSubGroupInvalid = svc_settings.ErrDefaultSubGroupInvalid

var ErrIdempotencyStoreUnavail = svc_settings.ErrIdempotencyStoreUnavail

var ErrOllamaCloudUsageAccountInvalid = svc_settings.ErrOllamaCloudUsageAccountInvalid

var ErrOllamaCloudUsageEncryptionKey = svc_settings.ErrOllamaCloudUsageEncryptionKey

var ErrOllamaCloudUsageIdentityChanged = svc_settings.ErrOllamaCloudUsageIdentityChanged

var ErrOllamaCloudUsageRefreshRateLimited = svc_settings.ErrOllamaCloudUsageRefreshRateLimited

var ErrOllamaCloudUsageSessionRequired = svc_settings.ErrOllamaCloudUsageSessionRequired

var ErrOllamaCloudUsageUnavailable = svc_settings.ErrOllamaCloudUsageUnavailable

var ErrOpenCodeGoUsageAccountInvalid = svc_settings.ErrOpenCodeGoUsageAccountInvalid

var ErrOpenCodeGoUsageIdentityChanged = svc_settings.ErrOpenCodeGoUsageIdentityChanged

var ErrOpenCodeGoUsageRefreshRateLimited = svc_settings.ErrOpenCodeGoUsageRefreshRateLimited

var ErrOpenCodeGoUsageUnavailable = svc_settings.ErrOpenCodeGoUsageUnavailable

var ErrRegistrationDisabled = svc_settings.ErrRegistrationDisabled

var ErrScopedAdminKeyConflict = svc_settings.ErrScopedAdminKeyConflict

var ErrScopedAdminKeyInvalid = svc_settings.ErrScopedAdminKeyInvalid

var ErrScopedAdminKeyNotFound = svc_settings.ErrScopedAdminKeyNotFound
