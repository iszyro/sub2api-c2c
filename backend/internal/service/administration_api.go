// Compatibility facade for the extracted administration domain.
package service

import (
	context "context"

	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

const AccountListGroupUngrouped = svc_administration.AccountListGroupUngrouped

const AdjustmentTypeAdminBalance = svc_administration.AdjustmentTypeAdminBalance

const AdjustmentTypeAdminConcurrency = svc_administration.AdjustmentTypeAdminConcurrency

const AdminGroupOperationBasic = svc_administration.AdminGroupOperationBasic

const AdminGroupOperationCompositeRoute = svc_administration.AdminGroupOperationCompositeRoute

const AdminGroupOperationDuplicate = svc_administration.AdminGroupOperationDuplicate

const AdminGroupOperationMultiplier = svc_administration.AdminGroupOperationMultiplier

const AdminGroupOperationRPMOverride = svc_administration.AdminGroupOperationRPMOverride

const AdminGroupOperationSort = svc_administration.AdminGroupOperationSort

const FallbackModeNone = svc_administration.FallbackModeNone

const FallbackModeProxy = svc_administration.FallbackModeProxy

const GrokMediaEligibleExtraKey = svc_administration.GrokMediaEligibleExtraKey

const MaxBatchDisableUsers = svc_administration.MaxBatchDisableUsers

const OpenAIEndpointCapabilityChatCompletions = svc_administration.OpenAIEndpointCapabilityChatCompletions

const OpenAIEndpointCapabilityEmbeddings = svc_administration.OpenAIEndpointCapabilityEmbeddings

const QuotaDimensionGlobal = svc_administration.QuotaDimensionGlobal

const QuotaDimensionSpark = svc_administration.QuotaDimensionSpark

const SubscriptionTypeStandard = svc_administration.SubscriptionTypeStandard

const SubscriptionTypeSubscription = svc_administration.SubscriptionTypeSubscription

func AfterAccountCommit(ctx context.Context, run func(context.Context)) {
	svc_administration.AfterAccountCommit(ctx, run)
}

func DefaultAllowImageGenerationForPlatform(platform string) bool {
	return svc_administration.DefaultAllowImageGenerationForPlatform(platform)
}

func DefaultOpenCodeGoModelIDs() []string { return svc_administration.DefaultOpenCodeGoModelIDs() }

func EmailAliasDedupProbes(email string) []svc_administration.EmailAliasProbe {
	return svc_administration.EmailAliasDedupProbes(email)
}

func EmailAliasProbeKey(probe svc_administration.EmailAliasProbe) string {
	return svc_administration.EmailAliasProbeKey(probe)
}

func GenerateRedeemCode() (string, error) { return svc_administration.GenerateRedeemCode() }

func IsGroupBindableInSimpleMode(group *svc_contracts.Group) bool {
	return svc_administration.IsGroupBindableInSimpleMode(group)
}

func MergePreservingSensitiveCreds(existing, incoming map[string]any) map[string]any {
	return svc_administration.MergePreservingSensitiveCreds(existing, incoming)
}

func NewCompositeRouteResolver(repo svc_contracts.CompositeModelRouteRepository) *svc_contracts.CompositeRouteResolver {
	return svc_administration.NewCompositeRouteResolver(repo)
}

func NormalizeAccountProxyMode(mode string, id *int64, random bool) (string, error) {
	return svc_administration.NormalizeAccountProxyMode(mode, id, random)
}

func NormalizeGroupPlatform(platform string) string {
	return svc_administration.NormalizeGroupPlatform(platform)
}

func NormalizeHeaderOverrideCredentials(credentials map[string]any) error {
	return svc_administration.NormalizeHeaderOverrideCredentials(credentials)
}

func NormalizePeakRateConfig(subscriptionType string, enabled bool, start, end string, multiplier float64) (bool, string, string, float64) {
	return svc_administration.NormalizePeakRateConfig(subscriptionType, enabled, start, end, multiplier)
}

func NormalizeProfitControlConfig(platform string, enabled bool, minMargin, safetyBuffer float64) (bool, float64, float64) {
	return svc_administration.NormalizeProfitControlConfig(platform, enabled, minMargin, safetyBuffer)
}

func NormalizeProtocolRulesCredentials(credentials map[string]any) error {
	return svc_administration.NormalizeProtocolRulesCredentials(credentials)
}

func NormalizeReasoningEffortMappings(platform string, raw []svc_contracts.ReasoningEffortMapping) ([]svc_contracts.ReasoningEffortMapping, error) {
	return svc_administration.NormalizeReasoningEffortMappings(platform, raw)
}

func ShouldEnsureCodexFingerprintSeedForExtraUpdates(updates map[string]any) bool {
	return svc_administration.ShouldEnsureCodexFingerprintSeedForExtraUpdates(updates)
}

func ValidateGrokMediaEligibilityExtra(platform string, extra map[string]any) error {
	return svc_administration.ValidateGrokMediaEligibilityExtra(platform, extra)
}

func ValidatePeakRateConfig(subscriptionType string, enabled bool, start, end string, multiplier float64) error {
	return svc_administration.ValidatePeakRateConfig(subscriptionType, enabled, start, end, multiplier)
}

func ValidateProfitControlConfig(platform string, enabled bool, minMargin, safetyBuffer float64) error {
	return svc_administration.ValidateProfitControlConfig(platform, enabled, minMargin, safetyBuffer)
}

func ValidateSimpleModeGroupOperation(cfg *config.Config, operation svc_administration.AdminGroupOperation) error {
	return svc_administration.ValidateSimpleModeGroupOperation(cfg, operation)
}

func ValidateUpstreamRequestIDHeaderExtra(extra map[string]any) error {
	return svc_administration.ValidateUpstreamRequestIDHeaderExtra(extra)
}

type AccountBillingSettingsRepository = svc_administration.AccountBillingSettingsRepository

type AccountDuplicateRepository = svc_administration.AccountDuplicateRepository

type AccountGroup = svc_administration.AccountGroup

type AdminGroupOperation = svc_administration.AdminGroupOperation

type EmailAliasProbe = svc_administration.EmailAliasProbe

type EmptyGroupDeleteRepository = svc_administration.EmptyGroupDeleteRepository

type GroupDuplicateRepository = svc_administration.GroupDuplicateRepository

type GroupLocaleText = svc_administration.GroupLocaleText

type MixedChannelError = svc_administration.MixedChannelError

type ProxyLatencyInfo = svc_administration.ProxyLatencyInfo

type ScopedAdminAccounts = svc_administration.ScopedAdminAccounts

type ScopedAdminCodexAccounts = svc_administration.ScopedAdminCodexAccounts

type ScopedCodexIdentity = svc_administration.ScopedCodexIdentity

type UserEmailBlacklistRepository = svc_administration.UserEmailBlacklistRepository

var ErrCompositeRouteNotFound = svc_administration.ErrCompositeRouteNotFound

var ErrGroupExists = svc_administration.ErrGroupExists

var ErrProxyInUse = svc_administration.ErrProxyInUse

var ErrRPMStatusUnavailable = svc_administration.ErrRPMStatusUnavailable
