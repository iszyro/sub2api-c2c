package administration

import (
	accountdomain "github.com/Wei-Shaw/sub2api/internal/service/account"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

const OpenAIEndpointCapabilityChatCompletions = accountdomain.OpenAIEndpointCapabilityChatCompletions

const OpenAIEndpointCapabilityEmbeddings = accountdomain.OpenAIEndpointCapabilityEmbeddings

const OpenAIEndpointCapabilitiesCredentialKey = accountdomain.OpenAIEndpointCapabilitiesCredentialKey

const GrokMediaEligibleExtraKey = accountdomain.GrokMediaEligibleExtraKey

func isAllowedSparkShadowCredentialsUpdate(credentials map[string]any) bool {
	return accountdomain.IsAllowedSparkShadowCredentialsUpdate(credentials)
}

func sanitizeSparkShadowCredentials(credentials map[string]any) map[string]any {
	return accountdomain.SanitizeSparkShadowCredentials(credentials)
}

func MergePreservingSensitiveCreds(existing, incoming map[string]any) map[string]any {
	return accountdomain.MergePreservingSensitiveCreds(existing, incoming)
}

func ValidateGrokMediaEligibilityExtra(platform string, extra map[string]any) error {
	return accountdomain.ValidateGrokMediaEligibilityExtra(platform, extra)
}

func NormalizeGrokMediaEligibilityExtra(platform string, extra map[string]any) (map[string]any, error) {
	return accountdomain.NormalizeGrokMediaEligibilityExtra(platform, extra)
}

type AccountGroup = accountdomain.AccountGroup

func NormalizeHeaderOverrideCredentials(credentials map[string]any) error {
	return accountdomain.NormalizeHeaderOverrideCredentials(credentials)
}

const AccountListGroupUngrouped = accountdomain.AccountListGroupUngrouped

type AccountDuplicateRepository = accountdomain.AccountDuplicateRepository

type AccountBillingSettingsRepository = accountdomain.AccountBillingSettingsRepository

func IsGroupBindableInSimpleMode(group *svc_contracts.Group) bool {
	return accountdomain.IsGroupBindableInSimpleMode(group)
}

func ValidatePeakRateConfig(subscriptionType string, enabled bool, start, end string, multiplier float64) error {
	return accountdomain.ValidatePeakRateConfig(subscriptionType, enabled, start, end, multiplier)
}

func NormalizePeakRateConfig(subscriptionType string, enabled bool, start, end string, multiplier float64) (bool, string, string, float64) {
	return accountdomain.NormalizePeakRateConfig(subscriptionType, enabled, start, end, multiplier)
}

func NormalizeGroupPlatform(platform string) string {
	return accountdomain.NormalizeGroupPlatform(platform)
}

func ValidateProfitControlConfig(platform string, enabled bool, minMargin, safetyBuffer float64) error {
	return accountdomain.ValidateProfitControlConfig(platform, enabled, minMargin, safetyBuffer)
}

func NormalizeProfitControlConfig(platform string, enabled bool, minMargin, safetyBuffer float64) (bool, float64, float64) {
	return accountdomain.NormalizeProfitControlConfig(platform, enabled, minMargin, safetyBuffer)
}

var ErrGroupExists = accountdomain.ErrGroupExists

const CodexFingerprintSeedExtraKey = accountdomain.CodexFingerprintSeedExtraKey

func CodexFingerprintModeFromExtra(extra map[string]any) svc_contracts.CodexFingerprintMode {
	return accountdomain.CodexFingerprintModeFromExtra(extra)
}

func CodexFingerprintModeRequiresSeed(mode svc_contracts.CodexFingerprintMode) bool {
	return accountdomain.CodexFingerprintModeRequiresSeed(mode)
}

func prepareCodexFingerprintExtraForUpdate(account *svc_contracts.Account, extra map[string]any) map[string]any {
	return accountdomain.PrepareCodexFingerprintExtraForUpdate(account, extra)
}

func NormalizeOpenAIMessagesDispatchModelConfig(cfg svc_contracts.OpenAIMessagesDispatchModelConfig) svc_contracts.OpenAIMessagesDispatchModelConfig {
	return accountdomain.NormalizeOpenAIMessagesDispatchModelConfig(cfg)
}

const ProtocolRulesCredentialKey = accountdomain.ProtocolRulesCredentialKey

func ParseProtocolRules(raw any) ([]svc_contracts.ProtocolRule, error) {
	return accountdomain.ParseProtocolRules(raw)
}

const FallbackModeNone = accountdomain.FallbackModeNone

const FallbackModeProxy = accountdomain.FallbackModeProxy
