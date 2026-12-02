package accounttest

import (
	context "context"
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	io "io"
	slog "log/slog"
	http "net/http"
	url "net/url"

	antigravity "github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	claude "github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	geminicli "github.com/Wei-Shaw/sub2api/internal/pkg/geminicli"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	strings "strings"
	time "time"
)

type UpstreamModelCatalog struct {
	Models               []string                                       `json:"models"`
	Metadata             map[string]svc_contracts.UpstreamModelMetadata `json:"metadata,omitempty"`
	Warnings             []UpstreamModelSyncWarning                     `json:"warnings,omitempty"`
	DiscoverySource      string                                         `json:"discovery_source,omitempty"`
	GrokModelDiagnostics *GrokModelDiagnostics                          `json:"grok_model_diagnostics,omitempty"`
}

// upstreamModelListFetchResult is the live model list plus an optional Grok
// observation. Non-Grok fetches leave the observation nil.
type UpstreamModelListFetchResult struct {
	Models          []string
	Body            []byte
	GrokObservation *svc_contracts.GrokCatalogObservation
}

type UpstreamModelSyncWarning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ModelsDevProvider struct {
	ID     string                    `json:"id"`
	Name   string                    `json:"name"`
	API    string                    `json:"api"`
	Models map[string]ModelsDevModel `json:"models"`
}

type ModelsDevModel struct {
	ID               string                     `json:"id"`
	Name             string                     `json:"name"`
	Description      string                     `json:"description"`
	Reasoning        *bool                      `json:"reasoning"`
	ReasoningOptions []ModelsDevReasoningOption `json:"reasoning_options"`
	Modalities       ModelsDevModalities        `json:"modalities"`
	Limit            ModelsDevLimit             `json:"limit"`
}

type ModelsDevReasoningOption struct {
	Type   string `json:"type"`
	Values []any  `json:"values"`
}

type ModelsDevModalities struct {
	Input  []string `json:"input"`
	Output []string `json:"output"`
}

type ModelsDevLimit struct {
	Context int64 `json:"context"`
	Output  int64 `json:"output"`
}

// FetchUpstreamSupportedModels fetches only live model IDs. The admin sync path
// uses SyncUpstreamModelCatalog so capability metadata can also be persisted.
func (s *AccountTestService) FetchUpstreamSupportedModels(ctx context.Context, account *svc_contracts.Account) ([]string, error) {
	models, _, err := s.fetchUpstreamModelList(ctx, account)
	return models, err
}

// SyncUpstreamModelCatalog fetches the account's live model list, enriches
// missing capability fields from the provider registry used by the upstream,
// and persists a normalized account snapshot when complete metadata is available.
//
// Persistence is per-model: models with complete capability fields are saved even
// when other IDs in the same sync remain incomplete. An incomplete warning is
// still returned so admins can tell ID sync succeeded without a full capability
// snapshot. When no model is complete, the existing account snapshot is left
// untouched.
func (s *AccountTestService) SyncUpstreamModelCatalog(ctx context.Context, account *svc_contracts.Account) (*UpstreamModelCatalog, error) {
	fetched, err := s.FetchUpstreamModelListWithObservation(ctx, account)
	var (
		models          []string
		body            []byte
		grokObservation *svc_contracts.GrokCatalogObservation
	)
	if fetched != nil {
		models = fetched.Models
		body = fetched.Body
		grokObservation = fetched.GrokObservation
	}
	liveListAvailable := err == nil
	if err != nil {
		configuredModels := ConfiguredUpstreamModelsForCapabilitySync(account)
		if !UpstreamModelListEndpointUnsupported(err) || len(configuredModels) == 0 {
			s.keepGrokCatalogFailure(ctx, account, grokObservation)
			return nil, err
		}
		if grokObservation != nil {
			grokObservation.Attempt.Status = svc_contracts.GrokCatalogStatusConfiguredFallback
			grokObservation.Attempt.ErrorCode = "http_error"
			grokObservation.Models = nil
		}
		if saveErr := s.saveGrokCatalogObservation(ctx, account, grokObservation); saveErr != nil {
			return nil, svc_contracts.NewUpstreamModelSyncInternalError("Failed to save upstream model catalog", saveErr)
		}
		models = configuredModels
		body = nil
		slog.Info("upstream model list endpoint unavailable; using configured models for capability sync",
			"account_id", upstreamModelSyncAccountID(account),
			"platform", upstreamModelSyncPlatform(account),
			"status_code", UpstreamModelSyncStatusCode(err),
			"model_count", len(models),
		)
	} else if saveErr := s.saveGrokCatalogObservation(ctx, account, grokObservation); saveErr != nil {
		return nil, svc_contracts.NewUpstreamModelSyncInternalError("Failed to save upstream model catalog", saveErr)
	}
	catalog := &UpstreamModelCatalog{Models: models, Metadata: make(map[string]svc_contracts.UpstreamModelMetadata)}
	if account != nil && account.IsGrok() {
		if grokObservation != nil && grokObservation.Attempt.Status == svc_contracts.GrokCatalogStatusConfiguredFallback {
			catalog.DiscoverySource = "configured_fallback"
			catalog.Warnings = append(catalog.Warnings, UpstreamModelSyncWarning{
				Code:    "grok_model_catalog_configured_fallback",
				Message: "The upstream model list was unavailable; configured IDs were used only for capability enrichment.",
			})
		} else if liveListAvailable {
			catalog.DiscoverySource = "upstream"
		}
	}
	if len(body) > 0 {
		_, directMetadata, parseErr := ExtractUpstreamModelCatalog(body, account != nil && account.IsGrok())
		if parseErr == nil {
			catalog.Metadata = directMetadata
		}
	}

	// Capability enrichment also covers concrete model_mapping targets. Admins may
	// whitelist models that the live /models list omitted; those still need registry
	// metadata so Codex catalogs can advertise reasoning and modalities.
	enrichIDs := svc_contracts.DedupeAndSortModelIDs(append(append([]string{}, models...), ConfiguredUpstreamModelsForCapabilitySync(account)...))
	// Dedicated image/video generators are not Codex agent catalog entries and often
	// omit context windows in public registries. Keep them out of completeness checks
	// so they do not mask successful agent-model capability sync.
	capabilityIDs := CapabilitySyncModelIDs(enrichIDs)

	source := "upstream"
	if UpstreamCatalogNeedsRegistry(capabilityIDs, catalog.Metadata) {
		if registryMetadata, registryErr := s.fetchModelsDevMetadata(ctx, account, enrichIDs); registryErr == nil {
			for modelID, fallback := range registryMetadata {
				current := catalog.Metadata[modelID]
				merged, changed := mergeUpstreamModelMetadata(current, fallback)
				catalog.Metadata[modelID] = merged
				if changed {
					source = "models.dev"
				}
			}
		} else {
			slog.Warn("upstream model capability metadata enrichment failed",
				"account_id", upstreamModelSyncAccountID(account),
				"platform", upstreamModelSyncPlatform(account),
				"error", registryErr,
			)
		}
	}

	completeMetadata := completeUpstreamModelMetadataSubset(capabilityIDs, catalog.Metadata)
	persistedCapabilities := false
	if len(completeMetadata) > 0 && account != nil && account.ID > 0 && s.InternalAccountRepo != nil {
		// Retain known metadata only for models still listed or explicitly mapped.
		if previous := account.GetUpstreamModelMetadataSnapshot(); previous != nil {
			retainedModels := capabilityIDs
			if !liveListAvailable {
				retainedModels = append([]string(nil), capabilityIDs...)
				for modelID := range previous.Models {
					retainedModels = append(retainedModels, modelID)
				}
			}
			for _, modelID := range retainedModels {
				old, exists := previous.Models[modelID]
				if !exists {
					continue
				}
				if entry, ok := completeMetadata[modelID]; ok {
					if entry.CodexToolCapabilities == nil {
						entry.CodexToolCapabilities = make(map[string]json.RawMessage)
					}
					svc_contracts.ApplyCodexToolCapabilities(entry.CodexToolCapabilities, old.CodexToolCapabilities, false)
					completeMetadata[modelID] = entry
				} else {
					completeMetadata[modelID] = old
				}
			}
		}
		snapshot := UpstreamModelMetadataSnapshot{
			Source:   source,
			SyncedAt: time.Now().UTC().Format(time.RFC3339),
			Models:   completeMetadata,
		}
		if err := s.InternalAccountRepo.UpdateExtra(ctx, account.ID, map[string]any{svc_contracts.UpstreamModelMetadataExtraKey: snapshot}); err != nil {
			return nil, svc_contracts.NewUpstreamModelSyncInternalError("Failed to save upstream model metadata", err)
		}
		account.SetUpstreamModelMetadataSnapshot(snapshot)
		persistedCapabilities = true
	}

	if UpstreamCatalogNeedsRegistry(capabilityIDs, catalog.Metadata) {
		if persistedCapabilities {
			catalog.Warnings = append(catalog.Warnings, UpstreamModelSyncWarning{
				Code:    UpstreamModelMetadataPartialCode,
				Message: "Some model capabilities were saved; remaining models are still incomplete.",
			})
		} else {
			catalog.Warnings = append(catalog.Warnings, UpstreamModelSyncWarning{
				Code:    UpstreamModelMetadataIncompleteCode,
				Message: "Model IDs were synced, but capability metadata is incomplete.",
			})
		}
	}
	return catalog, nil
}

func UpstreamModelSyncStatusCode(err error) int {
	var syncErr *svc_contracts.UpstreamModelSyncError
	if errors.As(err, &syncErr) {
		return syncErr.StatusCode
	}
	return 0
}

func UpstreamModelListEndpointUnsupported(err error) bool {
	statusCode := UpstreamModelSyncStatusCode(err)
	return statusCode == http.StatusNotFound || statusCode == http.StatusMethodNotAllowed
}

func ConfiguredUpstreamModelsForCapabilitySync(account *svc_contracts.Account) []string {
	if account == nil {
		return nil
	}
	models := make([]string, 0)
	for requestedModel, mappedModel := range account.GetModelMapping() {
		// Antigravity 运行时补齐的默认透传不是管理员配置的目标，上游目录未列出时不应拉低能力同步完整度。
		if account.IsAntigravityInjectedDefaultPassthrough(requestedModel, mappedModel) {
			continue
		}
		mappedModel = strings.TrimSpace(mappedModel)
		if mappedModel == "" || strings.Contains(mappedModel, "*") {
			continue
		}
		models = append(models, mappedModel)
	}
	return svc_contracts.DedupeAndSortModelIDs(models)
}

func CapabilitySyncModelIDs(modelIDs []string) []string {
	filtered := make([]string, 0, len(modelIDs))
	for _, modelID := range modelIDs {
		modelID = strings.TrimSpace(modelID)
		if modelID == "" || svc_contracts.IsCodexDedicatedMediaModel(modelID) {
			continue
		}
		filtered = append(filtered, modelID)
	}
	return filtered
}

func upstreamModelSyncAccountID(account *svc_contracts.Account) int64 {
	if account == nil {
		return 0
	}
	return account.ID
}

func upstreamModelSyncPlatform(account *svc_contracts.Account) string {
	if account == nil {
		return ""
	}
	return account.Platform
}

func UpstreamCatalogNeedsRegistry(models []string, metadata map[string]svc_contracts.UpstreamModelMetadata) bool {
	for _, modelID := range models {
		modelID = strings.TrimSpace(modelID)
		model, ok := metadata[modelID]
		if !ok || !upstreamModelMetadataIsComplete(model) {
			return true
		}
	}
	return false
}

func upstreamModelMetadataIsUseful(metadata svc_contracts.UpstreamModelMetadata) bool {
	return strings.TrimSpace(metadata.DisplayName) != "" ||
		strings.TrimSpace(metadata.Description) != "" ||
		metadata.Reasoning != nil ||
		len(metadata.SupportedReasoningLevels) > 0 ||
		len(metadata.InputModalities) > 0 ||
		len(metadata.CodexToolCapabilities) > 0 ||
		metadata.ContextWindow > 0 ||
		metadata.MaxContextWindow > 0 ||
		metadata.MaxOutputTokens > 0
}

// upstreamModelMetadataIsComplete reports whether a snapshot entry is safe to
// persist and later prefer over local Codex name-based fallbacks.
func upstreamModelMetadataIsComplete(metadata svc_contracts.UpstreamModelMetadata) bool {
	if metadata.Reasoning == nil {
		return false
	}
	if len(svc_contracts.NormalizeCodexInputModalities(metadata.InputModalities)) == 0 {
		return false
	}
	if metadata.ContextWindow <= 0 {
		return false
	}
	if *metadata.Reasoning && len(svc_contracts.NormalizeReasoningLevels(metadata.SupportedReasoningLevels)) == 0 {
		return false
	}
	return true
}

func completeUpstreamModelMetadataSubset(
	modelIDs []string,
	metadata map[string]svc_contracts.UpstreamModelMetadata,
) map[string]svc_contracts.UpstreamModelMetadata {
	if len(metadata) == 0 {
		return nil
	}
	complete := make(map[string]svc_contracts.UpstreamModelMetadata)
	for _, modelID := range modelIDs {
		modelID = strings.TrimSpace(modelID)
		if modelID == "" {
			continue
		}
		entry, ok := metadata[modelID]
		if !ok || !upstreamModelMetadataIsComplete(entry) {
			continue
		}
		if strings.TrimSpace(entry.ID) == "" {
			entry.ID = modelID
		}
		complete[modelID] = entry
	}
	if len(complete) == 0 {
		return nil
	}
	return complete
}

func mergeUpstreamModelMetadata(primary, fallback svc_contracts.UpstreamModelMetadata) (svc_contracts.UpstreamModelMetadata, bool) {
	merged := primary
	changed := false
	if strings.TrimSpace(merged.ID) == "" && strings.TrimSpace(fallback.ID) != "" {
		merged.ID = strings.TrimSpace(fallback.ID)
		changed = true
	}
	if strings.TrimSpace(merged.DisplayName) == "" && strings.TrimSpace(fallback.DisplayName) != "" {
		merged.DisplayName = strings.TrimSpace(fallback.DisplayName)
		changed = true
	}
	if strings.TrimSpace(merged.Description) == "" && strings.TrimSpace(fallback.Description) != "" {
		merged.Description = strings.TrimSpace(fallback.Description)
		changed = true
	}
	if merged.Reasoning == nil && fallback.Reasoning != nil {
		reasoning := *fallback.Reasoning
		merged.Reasoning = &reasoning
		changed = true
	}
	if strings.TrimSpace(merged.DefaultReasoningLevel) == "" && strings.TrimSpace(fallback.DefaultReasoningLevel) != "" {
		merged.DefaultReasoningLevel = strings.TrimSpace(fallback.DefaultReasoningLevel)
		changed = true
	}
	if len(merged.SupportedReasoningLevels) == 0 && len(fallback.SupportedReasoningLevels) > 0 {
		merged.SupportedReasoningLevels = append([]string(nil), fallback.SupportedReasoningLevels...)
		changed = true
	}
	if len(merged.InputModalities) == 0 && len(fallback.InputModalities) > 0 {
		merged.InputModalities = append([]string(nil), fallback.InputModalities...)
		changed = true
	}
	if merged.ContextWindow <= 0 && fallback.ContextWindow > 0 {
		merged.ContextWindow = fallback.ContextWindow
		// Keep the registry's context limits together. A direct upstream default
		// without an explicit maximum remains the conservative ceiling.
		if merged.MaxContextWindow <= 0 {
			merged.MaxContextWindow = fallback.MaxContextWindow
		}
		changed = true
	}
	if merged.MaxOutputTokens <= 0 && fallback.MaxOutputTokens > 0 {
		merged.MaxOutputTokens = fallback.MaxOutputTokens
		changed = true
	}
	return merged, changed
}

func (s *AccountTestService) fetchModelsDevMetadata(
	ctx context.Context,
	account *svc_contracts.Account,
	modelIDs []string,
) (map[string]svc_contracts.UpstreamModelMetadata, error) {
	if s == nil || s.HttpUpstream == nil || account == nil {
		return nil, fmt.Errorf("model metadata registry is not configured")
	}
	registry, err := s.fetchModelsDevRegistry(ctx, account)
	if err != nil {
		return nil, err
	}
	provider, ok := MatchModelsDevProvider(registry, UpstreamModelRegistryBaseURL(account))
	if !ok {
		return nil, fmt.Errorf("no model metadata provider matches account base URL")
	}

	metadata := make(map[string]svc_contracts.UpstreamModelMetadata)
	for _, modelID := range modelIDs {
		modelID = strings.TrimSpace(modelID)
		model, found := provider.Models[modelID]
		if !found {
			for candidateID, candidate := range provider.Models {
				if strings.EqualFold(strings.TrimSpace(candidateID), modelID) || strings.EqualFold(strings.TrimSpace(candidate.ID), modelID) {
					model = candidate
					found = true
					break
				}
			}
		}
		if !found {
			continue
		}
		entry := upstreamMetadataFromModelsDevModel(modelID, model)
		if upstreamModelMetadataIsUseful(entry) {
			metadata[modelID] = entry
		}
	}
	return metadata, nil
}

func (s *AccountTestService) fetchModelsDevRegistry(ctx context.Context, account *svc_contracts.Account) (map[string]ModelsDevProvider, error) {
	now := time.Now()
	s.modelMetadataRegistryMu.Lock()
	if len(s.modelMetadataRegistry) > 0 && now.Sub(s.modelMetadataRegistryAt) < modelsDevRegistryTTL {
		cached := s.modelMetadataRegistry
		s.modelMetadataRegistryMu.Unlock()
		return cached, nil
	}
	s.modelMetadataRegistryMu.Unlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ModelsDevRegistryURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := s.doUpstreamModelsRequest(req, svc_contracts.UpstreamModelsProxyURL(account), account)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("model metadata registry returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, upstreamModelsBodyLimit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > upstreamModelsBodyLimit {
		return nil, fmt.Errorf("model metadata registry response exceeds %d bytes", upstreamModelsBodyLimit)
	}
	var registry map[string]ModelsDevProvider
	if err := json.Unmarshal(body, &registry); err != nil {
		return nil, fmt.Errorf("parse model metadata registry: %w", err)
	}
	if len(registry) == 0 {
		return nil, fmt.Errorf("model metadata registry is empty")
	}

	s.modelMetadataRegistryMu.Lock()
	s.modelMetadataRegistry = registry
	s.modelMetadataRegistryAt = now
	s.modelMetadataRegistryMu.Unlock()
	return registry, nil
}

func upstreamMetadataFromModelsDevModel(modelID string, model ModelsDevModel) svc_contracts.UpstreamModelMetadata {
	levels := reasoningLevelsFromModelsDevOptions(model.ReasoningOptions)
	reasoning := model.Reasoning
	if reasoning == nil && len(levels) > 0 {
		inferred := true
		reasoning = &inferred
	}
	metadata := svc_contracts.UpstreamModelMetadata{
		ID:                       strings.TrimSpace(modelID),
		DisplayName:              strings.TrimSpace(model.Name),
		Description:              strings.TrimSpace(model.Description),
		Reasoning:                reasoning,
		SupportedReasoningLevels: levels,
		InputModalities:          svc_contracts.NormalizeCodexInputModalities(model.Modalities.Input),
		ContextWindow:            model.Limit.Context,
		MaxContextWindow:         model.Limit.Context,
		MaxOutputTokens:          model.Limit.Output,
	}
	if len(levels) > 0 {
		metadata.DefaultReasoningLevel = levels[0]
	}
	if strings.TrimSpace(model.ID) != "" {
		metadata.ID = strings.TrimSpace(model.ID)
	}
	return metadata
}

func reasoningLevelsFromModelsDevOptions(options []ModelsDevReasoningOption) []string {
	levels := make([]string, 0)
	for _, option := range options {
		if !strings.EqualFold(strings.TrimSpace(option.Type), "effort") {
			continue
		}
		for _, value := range option.Values {
			if value == nil {
				levels = append(levels, "none")
				continue
			}
			if effort, ok := value.(string); ok {
				levels = append(levels, effort)
			}
		}
	}
	return svc_contracts.NormalizeReasoningLevels(levels)
}

func UpstreamModelRegistryBaseURL(account *svc_contracts.Account) string {
	if account == nil {
		return ""
	}
	switch {
	case account.IsOpenAI() || account.IsMultiProtocolAPIKey():
		return account.GetOpenAIFormatBaseURL()
	case account.IsGrok():
		return account.GetGrokBaseURL()
	case account.IsGemini():
		return account.GetGeminiBaseURL(geminicli.AIStudioBaseURL)
	case account.IsAnthropic():
		return account.GetBaseURL()
	case account.Platform == svc_contracts.PlatformAntigravity:
		return account.GetGeminiBaseURL(geminicli.AIStudioBaseURL)
	default:
		return strings.TrimSpace(account.GetCredential("base_url"))
	}
}

func MatchModelsDevProvider(registry map[string]ModelsDevProvider, accountBaseURL string) (ModelsDevProvider, bool) {
	if provider, ok := matchModelsDevProviderByAPIURL(registry, accountBaseURL); ok {
		return provider, true
	}
	return matchModelsDevProviderByKnownHost(registry, accountBaseURL)
}

func matchModelsDevProviderByAPIURL(registry map[string]ModelsDevProvider, accountBaseURL string) (ModelsDevProvider, bool) {
	accountBaseURL = normalizeModelRegistryBaseURL(accountBaseURL)
	if accountBaseURL == "" {
		return ModelsDevProvider{}, false
	}
	var best ModelsDevProvider
	bestScore := -1
	for _, provider := range registry {
		providerBaseURL := normalizeModelRegistryBaseURL(provider.API)
		if providerBaseURL == "" {
			continue
		}
		if accountBaseURL != providerBaseURL &&
			!strings.HasPrefix(accountBaseURL, providerBaseURL+"/") &&
			!strings.HasPrefix(providerBaseURL, accountBaseURL+"/") {
			continue
		}
		if len(providerBaseURL) > bestScore {
			best = provider
			bestScore = len(providerBaseURL)
		}
	}
	return best, bestScore >= 0
}

// matchModelsDevProviderByKnownHost covers first-party hosts whose models.dev
// entries omit the `api` field (notably the official OpenAI provider). Custom
// compatible gateways must still match by API URL so same-named models are not
// cross-attributed across vendors.
func matchModelsDevProviderByKnownHost(registry map[string]ModelsDevProvider, accountBaseURL string) (ModelsDevProvider, bool) {
	host := modelRegistryHostname(accountBaseURL)
	if host == "" {
		return ModelsDevProvider{}, false
	}
	providerID := ""
	switch host {
	case "api.openai.com", "chatgpt.com":
		providerID = "openai"
	case "opencode.ai":
		providerID = "opencode-go"
	default:
		return ModelsDevProvider{}, false
	}
	provider, ok := registry[providerID]
	if !ok || len(provider.Models) == 0 {
		return ModelsDevProvider{}, false
	}
	if strings.TrimSpace(provider.ID) == "" {
		provider.ID = providerID
	}
	return provider, true
}

func modelRegistryHostname(raw string) string {
	normalized := normalizeModelRegistryBaseURL(raw)
	if normalized == "" {
		return ""
	}
	parsed, err := url.Parse(normalized)
	if err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(parsed.Hostname()))
}

func normalizeModelRegistryBaseURL(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	path := strings.TrimRight(parsed.Path, "/")
	if strings.HasSuffix(strings.ToLower(path), "/models") {
		path = strings.TrimRight(path[:len(path)-len("/models")], "/")
	}
	return strings.ToLower(parsed.Scheme) + "://" + strings.ToLower(parsed.Host) + path
}

func (s *AccountTestService) fetchUpstreamModelList(ctx context.Context, account *svc_contracts.Account) ([]string, []byte, error) {
	result, err := s.FetchUpstreamModelListWithObservation(ctx, account)
	if result == nil {
		return nil, nil, err
	}
	return result.Models, result.Body, err
}

func (s *AccountTestService) FetchUpstreamModelListWithObservation(ctx context.Context, account *svc_contracts.Account) (*UpstreamModelListFetchResult, error) {
	started := time.Now().UTC()
	models, body, req, err := s.fetchUpstreamModelListRequest(ctx, account)
	result := &UpstreamModelListFetchResult{Models: models, Body: body}
	if account != nil && account.IsGrok() {
		observation := svc_contracts.BuildGrokCatalogObservation(account, req, started, models, err)
		result.GrokObservation = &observation
	}
	return result, err
}

func (s *AccountTestService) fetchUpstreamModelListRequest(ctx context.Context, account *svc_contracts.Account) ([]string, []byte, *http.Request, error) {
	if s == nil {
		return nil, nil, nil, svc_contracts.NewUpstreamModelSyncConfigError("Account test service is not configured", nil)
	}
	if account == nil {
		return nil, nil, nil, svc_contracts.NewUpstreamModelSyncConfigError("Account is required", nil)
	}

	if account.Platform == svc_contracts.PlatformAntigravity && account.Type != svc_contracts.AccountTypeAPIKey {
		models, body, err := s.fetchAntigravityOAuthUpstreamModels(ctx, account)
		return models, body, nil, err
	}

	if s.HttpUpstream == nil {
		return nil, nil, nil, svc_contracts.NewUpstreamModelSyncConfigError("Upstream HTTP client is not configured", nil)
	}

	if account.IsGemini() && account.IsVertexServiceAccount() {
		models, err := s.fetchVertexGeminiUpstreamModels(ctx, account)
		return models, nil, nil, err
	}

	req, err := s.BuildUpstreamModelsRequest(ctx, account)
	if err != nil {
		return nil, nil, nil, err
	}

	body, err := s.readUpstreamModelsResponse(req, account)
	if err != nil {
		return nil, nil, req, err
	}

	extractModels := ExtractUpstreamModelIDs
	if account.IsGrok() {
		extractModels = ExtractGrokUpstreamModelIDs
	}
	models, err := extractModels(body)
	if err != nil {
		if account.IsGrok() && errors.Is(err, svc_contracts.ErrGrokCatalogEmpty) {
			return nil, nil, req, svc_contracts.NewUpstreamModelSyncUpstreamError("Upstream returned no supported models", err)
		}
		return nil, nil, req, svc_contracts.NewUpstreamModelSyncUpstreamError("Upstream model list response was not valid JSON", err)
	}
	if len(models) == 0 {
		return nil, nil, req, svc_contracts.NewUpstreamModelSyncUpstreamError("Upstream returned no supported models", nil)
	}

	return models, body, req, nil
}

func (s *AccountTestService) saveGrokCatalogObservation(ctx context.Context, account *svc_contracts.Account, observation *svc_contracts.GrokCatalogObservation) error {
	if s == nil || account == nil || !account.IsGrok() || account.ID <= 0 || observation == nil {
		return nil
	}
	snap, err := svc_contracts.PersistGrokCatalogObservation(ctx, s.InternalAccountRepo, account.ID, *observation)
	if err != nil {
		return err
	}
	svc_contracts.RememberGrokObservedSnapshot(account, snap)
	return nil
}

func (s *AccountTestService) keepGrokCatalogFailure(ctx context.Context, account *svc_contracts.Account, observation *svc_contracts.GrokCatalogObservation) {
	if err := s.saveGrokCatalogObservation(ctx, account, observation); err != nil {
		slog.Warn("grok model catalog observation was not saved",
			"account_id", upstreamModelSyncAccountID(account),
			"platform", upstreamModelSyncPlatform(account),
			"error", err,
		)
	}
}

// readUpstreamModelsResponse 发送模型列表请求并读取受限大小的响应体；非 2xx 返回带状态码的同步错误。
func (s *AccountTestService) readUpstreamModelsResponse(req *http.Request, account *svc_contracts.Account) ([]byte, error) {
	resp, err := s.doUpstreamModelsRequest(req, svc_contracts.UpstreamModelsProxyURL(account), account)
	if err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncUpstreamError("Failed to request upstream model list", err)
	}
	defer func() { _ = resp.Body.Close() }()

	bodyLimit := svc_contracts.ResolveModelsListReadLimit(s.Cfg)
	body, err := io.ReadAll(io.LimitReader(resp.Body, bodyLimit+1))
	if err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncUpstreamError("Failed to read upstream model list", err)
	}
	if int64(len(body)) > bodyLimit {
		return nil, svc_contracts.NewUpstreamModelSyncUpstreamError("Upstream model list response is too large", fmt.Errorf("response exceeds %d bytes", bodyLimit))
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, &svc_contracts.UpstreamModelSyncError{
			Kind:       svc_contracts.UpstreamModelSyncErrorUpstream,
			Message:    fmt.Sprintf("Upstream model list request failed with HTTP %d", resp.StatusCode),
			StatusCode: resp.StatusCode,
			Err:        fmt.Errorf("upstream model list returned HTTP %d", resp.StatusCode),
		}
	}
	return body, nil
}

// fetchVertexGeminiUpstreamModels 按账号默认区域读取 Vertex 上可用的 Gemini 模型。列表接口不接受 API Key。
func (s *AccountTestService) fetchVertexGeminiUpstreamModels(ctx context.Context, account *svc_contracts.Account) ([]string, error) {
	if account.IsVertexAPIKey() {
		return nil, svc_contracts.NewUpstreamModelSyncUnsupportedError("Vertex API key accounts do not support upstream model listing", nil)
	}
	if _, err := svc_contracts.ParseVertexServiceAccountKey(account); err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid Vertex service account credentials", err)
	}
	location := account.VertexLocation("")
	if _, err := svc_contracts.BuildVertexPublisherModelsURL(location, ""); err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid Vertex location", err)
	}
	if s.InternalGeminiTokenProvider == nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Gemini token provider is not configured", nil)
	}
	accessToken, err := s.InternalGeminiTokenProvider.GetAccessToken(ctx, account)
	if err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncUpstreamError("Failed to get Vertex access token", err)
	}
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("No Vertex access token is available", nil)
	}

	return svc_contracts.ListVertexGeminiPublisherModels(location, func(page int, listURL string) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, listURL, nil)
		if err != nil {
			return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid Vertex model list URL", err)
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Authorization", "Bearer "+accessToken)

		body, err := s.readUpstreamModelsResponse(req, account)
		if err != nil {
			// 只有首页的 404/405 表示列表端点不可用；翻页途中的失败不触发配置模型回退。
			var syncErr *svc_contracts.UpstreamModelSyncError
			if page > 0 && errors.As(err, &syncErr) {
				syncErr.StatusCode = 0
			}
			return nil, err
		}
		return body, nil
	})
}

func (s *AccountTestService) BuildUpstreamModelsRequest(ctx context.Context, account *svc_contracts.Account) (*http.Request, error) {
	switch {
	case account.Platform == svc_contracts.PlatformAntigravity:
		return s.BuildAntigravityAPIKeyModelsRequest(ctx, account)
	case account.IsGrok():
		return s.buildGrokUpstreamModelsRequest(ctx, account)
	case account.IsOpenAI() || account.IsMultiProtocolAPIKey():
		// 多协议 API Key 供应商（国产厂商与聚合平台）复用 OpenAI /v1/models 探测。
		return s.BuildOpenAIUpstreamModelsRequest(ctx, account)
	case account.IsGemini():
		return s.BuildGeminiUpstreamModelsRequest(ctx, account)
	case account.IsAnthropic():
		return s.BuildAnthropicUpstreamModelsRequest(ctx, account)
	default:
		return nil, svc_contracts.NewUpstreamModelSyncUnsupportedError(
			fmt.Sprintf("Unsupported platform for upstream model sync: %s", account.Platform), nil,
		)
	}
}

func (s *AccountTestService) buildGrokUpstreamModelsRequest(ctx context.Context, account *svc_contracts.Account) (*http.Request, error) {
	if account == nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Account is required", nil)
	}

	var (
		authToken         string
		normalizedBaseURL string
		isOAuth           = account.IsGrokOAuth()
	)
	switch account.Type {
	case svc_contracts.AccountTypeAPIKey:
		authToken = strings.TrimSpace(account.GetCredential("api_key"))
		if authToken == "" {
			return nil, svc_contracts.NewUpstreamModelSyncConfigError("No Grok API key is available", nil)
		}

		baseURL := strings.TrimSpace(account.GetCredential("base_url"))
		if baseURL == "" {
			baseURL = "https://api.x.ai"
		}
		validatedBaseURL, err := s.ValidateUpstreamBaseURL(baseURL)
		if err != nil {
			return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid Grok base URL", err)
		}
		normalizedBaseURL = validatedBaseURL
	case svc_contracts.AccountTypeOAuth:
		if s.InternalGrokTokenProvider == nil {
			return nil, svc_contracts.NewUpstreamModelSyncConfigError("Grok token provider is not configured", nil)
		}
		accessToken, err := s.InternalGrokTokenProvider.GetAccessTokenForManualTest(ctx, account)
		if err != nil {
			return nil, svc_contracts.NewUpstreamModelSyncUpstreamError("Failed to get Grok access token", err)
		}
		authToken = strings.TrimSpace(accessToken)
		if authToken == "" {
			return nil, svc_contracts.NewUpstreamModelSyncConfigError("No Grok access token is available", nil)
		}

		validator, err := svc_contracts.GrokBaseURLValidator(account, s.Cfg)
		if err != nil {
			return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid Grok base URL", err)
		}
		baseURL := account.GetGrokBaseURL()
		if s.InternalSettingService != nil {
			baseURL = s.InternalSettingService.ResolveGrokBaseURL(ctx, account)
		}
		validatedBaseURL, err := validator(baseURL)
		if err != nil {
			return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid Grok base URL", err)
		}
		normalizedBaseURL = validatedBaseURL
	default:
		return nil, svc_contracts.NewUpstreamModelSyncUnsupportedError(
			fmt.Sprintf("Unsupported Grok account type for upstream model sync: %s", account.Type), nil,
		)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, svc_contracts.BuildOpenAIModelsURL(normalizedBaseURL), nil)
	if err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid Grok model list URL", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+authToken)
	if isOAuth {
		// The shared HTTP transport adds the official CLI marker/version for the
		// exact proxy host. Keep the request builder aligned with the other Grok
		// probes and only forward account identity headers to that trusted host.
		svc_contracts.ApplyGrokCLIHeaders(req.Header)
		if svc_contracts.IsGrokCLIProxyTarget(req.URL.String()) {
			if userID := strings.TrimSpace(account.GetCredential("sub")); userID != "" {
				req.Header.Set("X-UserID", userID)
			}
			if email := strings.TrimSpace(account.GetCredential("email")); email != "" {
				req.Header.Set("X-Email", email)
			}
		}
	}
	account.ApplyHeaderOverrides(req.Header)
	return req, nil
}

func (s *AccountTestService) BuildAnthropicUpstreamModelsRequest(ctx context.Context, account *svc_contracts.Account) (*http.Request, error) {
	if account.IsBedrock() || account.Type == svc_contracts.AccountTypeServiceAccount {
		return nil, svc_contracts.NewUpstreamModelSyncUnsupportedError(
			fmt.Sprintf("Unsupported Anthropic account type for upstream model sync: %s", account.Type), nil,
		)
	}

	baseURL := "https://api.anthropic.com"
	authHeaderName := ""
	authHeaderValue := ""
	apiKeyAuthToken := ""
	betaHeader := ""

	if account.IsOAuth() {
		accessToken := strings.TrimSpace(account.GetCredential("access_token"))
		if accessToken == "" && s.claudeTokenProvider != nil {
			token, tokenErr := s.claudeTokenProvider.GetAccessToken(ctx, account)
			if tokenErr != nil {
				return nil, svc_contracts.NewUpstreamModelSyncUpstreamError("Failed to get Anthropic access token", tokenErr)
			}
			accessToken = strings.TrimSpace(token)
		}
		if accessToken == "" {
			return nil, svc_contracts.NewUpstreamModelSyncConfigError("No Anthropic access token is available", nil)
		}
		authHeaderName = "Authorization"
		authHeaderValue = "Bearer " + accessToken
		betaHeader = claude.DefaultBetaHeader
	} else if account.Type == svc_contracts.AccountTypeAPIKey {
		apiKey := strings.TrimSpace(account.GetCredential("api_key"))
		if apiKey == "" {
			return nil, svc_contracts.NewUpstreamModelSyncConfigError("No Anthropic API key is available", nil)
		}
		baseURL = account.GetBaseURL()
		if strings.TrimSpace(baseURL) == "" {
			baseURL = "https://api.anthropic.com"
		}
		apiKeyAuthToken = apiKey
		betaHeader = claude.APIKeyBetaHeader
	} else {
		return nil, svc_contracts.NewUpstreamModelSyncUnsupportedError(
			fmt.Sprintf("Unsupported Anthropic account type for upstream model sync: %s", account.Type), nil,
		)
	}

	normalizedBaseURL, err := s.ValidateUpstreamBaseURL(baseURL)
	if err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid Anthropic base URL", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, BuildV1ModelsURL(normalizedBaseURL), nil)
	if err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid Anthropic model list URL", err)
	}
	for key, value := range claude.DefaultHeaders() {
		req.Header.Set(key, value)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("anthropic-beta", betaHeader)
	if authHeaderName != "" {
		req.Header.Set(authHeaderName, authHeaderValue)
	} else {
		// Ollama Cloud Anthropic 兼容端点按实际 base_url 强制 Bearer，其余保持
		// extra/default 行为。
		svc_contracts.SetAnthropicAPIKeyAuthHeader(req.Header, account, apiKeyAuthToken, normalizedBaseURL)
	}
	// 账号级请求头覆写：模型列表探测与真实转发保持一致的最终头
	account.ApplyHeaderOverrides(req.Header)
	return req, nil
}

func (s *AccountTestService) BuildAntigravityAPIKeyModelsRequest(ctx context.Context, account *svc_contracts.Account) (*http.Request, error) {
	if account.Type != svc_contracts.AccountTypeAPIKey {
		return nil, svc_contracts.NewUpstreamModelSyncUnsupportedError(
			fmt.Sprintf("Unsupported Antigravity account type for upstream model sync: %s", account.Type), nil,
		)
	}
	apiKey := strings.TrimSpace(account.GetCredential("api_key"))
	if apiKey == "" {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("No Antigravity API key is available", nil)
	}

	baseURL := strings.TrimRight(strings.TrimSpace(account.GetCredential("base_url")), "/")
	if baseURL == "" {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Antigravity API-key base URL is required for upstream model sync", nil)
	}
	if !strings.HasSuffix(strings.ToLower(baseURL), "/antigravity") {
		return nil, svc_contracts.NewUpstreamModelSyncUnsupportedError(
			"Antigravity API-key upstream model sync requires a compatible gateway base URL ending in /antigravity; use Antigravity OAuth for official Cloud Code upstreams",
			nil,
		)
	}
	normalizedBaseURL, err := s.ValidateUpstreamBaseURL(baseURL)
	if err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid Antigravity base URL", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, BuildV1ModelsURL(normalizedBaseURL), nil)
	if err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid Antigravity model list URL", err)
	}
	for key, value := range claude.DefaultHeaders() {
		req.Header.Set(key, value)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("anthropic-beta", claude.APIKeyBetaHeader)
	req.Header.Set("x-api-key", apiKey)
	return req, nil
}

func (s *AccountTestService) BuildOpenAIUpstreamModelsRequest(ctx context.Context, account *svc_contracts.Account) (*http.Request, error) {
	if account.IsOpenAIOAuth() {
		return s.buildOpenAIOAuthUpstreamModelsRequest(ctx, account)
	}
	return svc_contracts.BuildOpenAIAPIKeyModelsRequest(ctx, account, s.ValidateUpstreamBaseURL)
}

// buildOpenAIOAuthUpstreamModelsRequest uses ChatGPT's Codex model manifest.
// OAuth subscriptions do not expose the public Platform API /v1/models endpoint,
// so treating them like API-key accounts makes the admin sync button fail locally.
func (s *AccountTestService) buildOpenAIOAuthUpstreamModelsRequest(ctx context.Context, account *svc_contracts.Account) (*http.Request, error) {
	credentialAccount, err := svc_contracts.ResolveCredentialAccount(ctx, s.InternalAccountRepo, account)
	if err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Failed to resolve OpenAI account credentials", err)
	}
	if !credentialAccount.IsOpenAIOAuth() {
		return nil, svc_contracts.NewUpstreamModelSyncUnsupportedError(
			fmt.Sprintf("Unsupported OpenAI account type for upstream model sync: %s", credentialAccount.Type), nil,
		)
	}

	modelsURL, err := svc_contracts.BuildCodexModelsManifestURL(
		svc_contracts.ChatgptCodexModelsURL,
		false,
		svc_contracts.CodexCanonicalClientVersion(),
	)
	if err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid OpenAI Codex model list URL", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsURL.String(), nil)
	if err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid OpenAI Codex model list request", err)
	}

	if credentialAccount.IsOpenAIAgentIdentity() {
		authHeaders, authErr := svc_contracts.BuildAgentIdentityAuthenticationHeaders(
			ctx,
			s.InternalAccountRepo,
			s.AgentIdentityWS,
			&s.agentIdentityTaskMu,
			credentialAccount,
		)
		if authErr != nil {
			return nil, svc_contracts.NewUpstreamModelSyncUpstreamError("Failed to build OpenAI Agent Identity authentication", authErr)
		}
		for key, values := range authHeaders {
			for _, value := range values {
				req.Header.Add(key, value)
			}
		}
	} else {
		accessToken := strings.TrimSpace(credentialAccount.GetOpenAIAccessToken())
		if accessToken == "" {
			return nil, svc_contracts.NewUpstreamModelSyncConfigError("No OpenAI access token is available", nil)
		}
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}

	identity := svc_contracts.ResolveCodexOutboundIdentity(credentialAccount.GetOpenAIUserAgent())
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Originator", identity.InternalOriginator)
	req.Header.Set("User-Agent", identity.InternalUserAgent)
	req.Header.Set("Version", identity.InternalVersion)
	svc_contracts.SetOpenAIChatGPTAccountHeaders(req.Header, credentialAccount)
	credentialAccount.ApplyHeaderOverrides(req.Header)
	svc_contracts.EnforceCodexIdentityHeadersWithUA(req.Header, credentialAccount.GetOpenAIUserAgent())
	return req, nil
}

func (s *AccountTestService) BuildGeminiUpstreamModelsRequest(ctx context.Context, account *svc_contracts.Account) (*http.Request, error) {
	baseURL := account.GetGeminiBaseURL(geminicli.AIStudioBaseURL)
	if strings.TrimSpace(baseURL) == "" {
		baseURL = geminicli.AIStudioBaseURL
	}
	normalizedBaseURL, err := s.ValidateUpstreamBaseURL(baseURL)
	if err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid Gemini base URL", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, BuildGeminiModelsURL(normalizedBaseURL), nil)
	if err != nil {
		return nil, svc_contracts.NewUpstreamModelSyncConfigError("Invalid Gemini model list URL", err)
	}
	req.Header.Set("Accept", "application/json")

	switch account.Type {
	case svc_contracts.AccountTypeAPIKey:
		apiKey := strings.TrimSpace(account.GetCredential("api_key"))
		if apiKey == "" {
			return nil, svc_contracts.NewUpstreamModelSyncConfigError("No Gemini API key is available", nil)
		}
		req.Header.Set("x-goog-api-key", apiKey)
	case svc_contracts.AccountTypeOAuth:
		if strings.TrimSpace(account.GetCredential("project_id")) != "" {
			return nil, svc_contracts.NewUpstreamModelSyncUnsupportedError("Gemini Code Assist model listing is not supported by this sync button", nil)
		}
		if s.InternalGeminiTokenProvider == nil {
			return nil, svc_contracts.NewUpstreamModelSyncConfigError("Gemini token provider is not configured", nil)
		}
		accessToken, tokenErr := s.InternalGeminiTokenProvider.GetAccessToken(ctx, account)
		if tokenErr != nil {
			return nil, svc_contracts.NewUpstreamModelSyncUpstreamError("Failed to get Gemini access token", tokenErr)
		}
		accessToken = strings.TrimSpace(accessToken)
		if accessToken == "" {
			return nil, svc_contracts.NewUpstreamModelSyncConfigError("No Gemini access token is available", nil)
		}
		req.Header.Set("Authorization", "Bearer "+accessToken)
	default:
		return nil, svc_contracts.NewUpstreamModelSyncUnsupportedError(
			fmt.Sprintf("Unsupported Gemini account type for upstream model sync: %s", account.Type), nil,
		)
	}

	return req, nil
}

func (s *AccountTestService) fetchAntigravityOAuthUpstreamModels(ctx context.Context, account *svc_contracts.Account) ([]string, []byte, error) {
	if s.InternalAntigravityGatewayService == nil || s.InternalAntigravityGatewayService.GetTokenProvider() == nil {
		return nil, nil, svc_contracts.NewUpstreamModelSyncConfigError("Antigravity token provider is not configured", nil)
	}

	accessToken, err := s.InternalAntigravityGatewayService.GetTokenProvider().GetAccessToken(ctx, account)
	if err != nil {
		return nil, nil, svc_contracts.NewUpstreamModelSyncUpstreamError("Failed to get Antigravity access token", err)
	}
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return nil, nil, svc_contracts.NewUpstreamModelSyncConfigError("No Antigravity access token is available", nil)
	}

	client, err := antigravity.NewClient(svc_contracts.UpstreamModelsProxyURL(account))
	if err != nil {
		return nil, nil, svc_contracts.NewUpstreamModelSyncConfigError("Failed to configure Antigravity client", err)
	}
	modelsResp, raw, err := client.FetchAvailableModelsFromURL(
		ctx,
		svc_contracts.ResolveAntigravityForwardBaseURL(account),
		accessToken,
		strings.TrimSpace(account.GetCredential("project_id")),
		svc_contracts.ResolveModelsListReadLimit(s.Cfg),
	)
	if err != nil {
		return nil, nil, svc_contracts.NewUpstreamModelSyncUpstreamError("Failed to fetch Antigravity available models", err)
	}
	if modelsResp == nil || len(modelsResp.Models) == 0 {
		return nil, nil, svc_contracts.NewUpstreamModelSyncUpstreamError("Upstream returned no supported models", nil)
	}

	models := make([]string, 0, len(modelsResp.Models))
	for modelID := range modelsResp.Models {
		models = append(models, strings.TrimSpace(modelID))
	}
	body, err := json.Marshal(raw)
	if err != nil {
		return nil, nil, svc_contracts.NewUpstreamModelSyncUpstreamError("Failed to read Antigravity model metadata", err)
	}
	return svc_contracts.DedupeAndSortModelIDs(models), body, nil
}

func (s *AccountTestService) doUpstreamModelsRequest(req *http.Request, proxyURL string, account *svc_contracts.Account) (*http.Response, error) {
	if s.tlsFPProfileService == nil {
		return s.HttpUpstream.DoWithTLS(req, proxyURL, account.ID, account.Concurrency, nil)
	}
	return s.HttpUpstream.DoWithTLS(req, proxyURL, account.ID, account.Concurrency, s.tlsFPProfileService.ResolveTLSProfile(account))
}

func BuildV1ModelsURL(base string) string {
	normalized := strings.TrimRight(strings.TrimSpace(base), "/")
	if strings.HasSuffix(normalized, "/v1/models") {
		return normalized
	}
	if strings.HasSuffix(normalized, "/v1") {
		return normalized + "/models"
	}
	return normalized + "/v1/models"
}

func BuildGeminiModelsURL(base string) string {
	normalized := strings.TrimRight(strings.TrimSpace(base), "/")
	if strings.HasSuffix(normalized, "/v1beta/models") {
		return normalized
	}
	if strings.HasSuffix(normalized, "/v1beta") {
		return normalized + "/models"
	}
	return normalized + "/v1beta/models"
}

type UpstreamModelCapabilityEntry struct {
	svc_contracts.UpstreamModelEntry
	DisplayName              string                     `json:"display_name"`
	Description              string                     `json:"description"`
	Reasoning                *bool                      `json:"reasoning"`
	DefaultReasoningLevel    string                     `json:"default_reasoning_level"`
	SupportedReasoningLevels []json.RawMessage          `json:"supported_reasoning_levels"`
	ReasoningOptions         []ModelsDevReasoningOption `json:"reasoning_options"`
	InputModalities          []string                   `json:"input_modalities"`
	Modalities               ModelsDevModalities        `json:"modalities"`
	ContextWindow            int64                      `json:"context_window"`
	MaxContextWindow         int64                      `json:"max_context_window"`
	MaxOutputTokens          int64                      `json:"max_output_tokens"`
	Limit                    ModelsDevLimit             `json:"limit"`
	DisplayNameCamel         string                     `json:"displayName"`
	SupportsImages           *bool                      `json:"supportsImages"`
	SupportsThinking         *bool                      `json:"supportsThinking"`
	ThinkingBudget           *int64                     `json:"thinkingBudget"`
	MaxTokens                int64                      `json:"maxTokens"`
	MaxOutputTokensCamel     int64                      `json:"maxOutputTokens"`
}

func ExtractUpstreamModelIDs(body []byte) ([]string, error) {
	return extractUpstreamModelIDsWithSelector(body, upstreamModelEntryID)
}

func ExtractGrokUpstreamModelIDs(body []byte) ([]string, error) {
	return svc_contracts.ParseGrokCatalogModelIDs(body)
}

func ExtractUpstreamModelCatalog(body []byte, grok bool) ([]string, map[string]svc_contracts.UpstreamModelMetadata, error) {
	entries, err := svc_contracts.ExtractUpstreamModelRawEntries(body)
	if err != nil {
		return nil, nil, err
	}
	selectID := upstreamModelEntryID
	if grok {
		selectID = svc_contracts.GrokUpstreamModelEntryID
	}

	models := make([]string, 0, len(entries))
	metadata := make(map[string]svc_contracts.UpstreamModelMetadata)
	for _, raw := range entries {
		var capability UpstreamModelCapabilityEntry
		if err := json.Unmarshal(raw, &capability); err != nil {
			continue
		}
		modelID := strings.TrimSpace(selectID(capability.UpstreamModelEntry))
		if modelID == "" {
			continue
		}
		models = append(models, modelID)
		entry := upstreamMetadataFromCapabilityEntry(modelID, capability)
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err == nil {
			entry.CodexToolCapabilities = make(map[string]json.RawMessage)
			svc_contracts.ApplyCodexToolCapabilities(entry.CodexToolCapabilities, fields, true)
		}
		if upstreamModelMetadataIsUseful(entry) {
			metadata[modelID] = entry
		}
	}
	return svc_contracts.DedupeAndSortModelIDs(models), metadata, nil
}

func upstreamMetadataFromCapabilityEntry(modelID string, entry UpstreamModelCapabilityEntry) svc_contracts.UpstreamModelMetadata {
	levels := reasoningLevelsFromRawEntries(entry.SupportedReasoningLevels)
	if len(levels) == 0 {
		levels = reasoningLevelsFromModelsDevOptions(entry.ReasoningOptions)
	}
	reasoning := entry.Reasoning
	if reasoning == nil {
		reasoning = entry.SupportsThinking
	}
	if len(levels) == 0 && entry.SupportsThinking != nil && *entry.SupportsThinking {
		level := "high"
		fixedLevel := svc_contracts.NormalizeReasoningLevel(modelID[strings.LastIndex(modelID, "-")+1:])
		if fixedLevel != "" && fixedLevel != "none" {
			level = fixedLevel
		} else if entry.ThinkingBudget != nil {
			switch budget := *entry.ThinkingBudget; {
			case budget < 0:
			case budget <= svc_contracts.GeminiThinkingBudgetLowMax:
				level = "low"
			case budget <= svc_contracts.GeminiThinkingBudgetMediumMax:
				level = "medium"
			}
		}
		if fixedLevel == "" || fixedLevel == "none" {
			// Bare and tiered AGY models accept configurable budgets. The fetched
			// thinkingBudget is their default, not the only supported budget.
			levels = []string{"low", "medium", "high"}
			if entry.DefaultReasoningLevel == "" {
				entry.DefaultReasoningLevel = level
			}
		} else {
			levels = []string{level}
		}
	}
	if reasoning == nil && len(levels) > 0 {
		inferred := len(levels) != 1 || levels[0] != "none"
		reasoning = &inferred
	}
	modalities := entry.InputModalities
	if len(modalities) == 0 {
		modalities = entry.Modalities.Input
	}
	if len(modalities) == 0 && (entry.SupportsImages != nil || entry.SupportsThinking != nil || entry.MaxTokens > 0) {
		// AGY models accept text; image input requires an explicit capability.
		modalities = []string{"text"}
		if entry.SupportsImages != nil && *entry.SupportsImages {
			modalities = append(modalities, "image")
		}
	}
	contextWindow := entry.ContextWindow
	if contextWindow <= 0 {
		contextWindow = entry.MaxContextWindow
	}
	if contextWindow <= 0 {
		contextWindow = entry.Limit.Context
	}
	if contextWindow <= 0 {
		contextWindow = entry.MaxTokens
	}
	maxOutputTokens := entry.MaxOutputTokens
	if maxOutputTokens <= 0 {
		maxOutputTokens = entry.Limit.Output
	}
	if maxOutputTokens <= 0 {
		maxOutputTokens = entry.MaxOutputTokensCamel
	}
	defaultReasoningLevel := svc_contracts.NormalizeReasoningLevel(entry.DefaultReasoningLevel)
	if defaultReasoningLevel == "" && len(levels) > 0 {
		defaultReasoningLevel = levels[0]
	}
	displayName := strings.TrimSpace(entry.DisplayName)
	if displayName == "" {
		displayName = strings.TrimSpace(entry.DisplayNameCamel)
	}
	if displayName == "" && strings.TrimSpace(entry.Name) != "" && strings.TrimSpace(entry.Name) != modelID {
		displayName = strings.TrimSpace(entry.Name)
	}
	return svc_contracts.UpstreamModelMetadata{
		ID:                       modelID,
		DisplayName:              displayName,
		Description:              strings.TrimSpace(entry.Description),
		Reasoning:                reasoning,
		DefaultReasoningLevel:    defaultReasoningLevel,
		SupportedReasoningLevels: levels,
		InputModalities:          svc_contracts.NormalizeCodexInputModalities(modalities),
		ContextWindow:            contextWindow,
		MaxContextWindow:         entry.MaxContextWindow,
		MaxOutputTokens:          maxOutputTokens,
	}
}

func reasoningLevelsFromRawEntries(entries []json.RawMessage) []string {
	levels := make([]string, 0, len(entries))
	for _, raw := range entries {
		var effort string
		if err := json.Unmarshal(raw, &effort); err == nil {
			levels = append(levels, effort)
			continue
		}
		var level struct {
			Effort string `json:"effort"`
		}
		if err := json.Unmarshal(raw, &level); err == nil {
			levels = append(levels, level.Effort)
		}
	}
	return svc_contracts.NormalizeReasoningLevels(levels)
}

func extractUpstreamModelIDsWithSelector(body []byte, selectID func(svc_contracts.UpstreamModelEntry) string) ([]string, error) {
	var response struct {
		Data   []svc_contracts.UpstreamModelEntry `json:"data"`
		Models []svc_contracts.UpstreamModelEntry `json:"models"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		var arrayResponse []svc_contracts.UpstreamModelEntry
		if arrayErr := json.Unmarshal(body, &arrayResponse); arrayErr != nil {
			return nil, fmt.Errorf("parse upstream model list: %w", err)
		}

		models := make([]string, 0, len(arrayResponse))
		for _, entry := range arrayResponse {
			models = append(models, selectID(entry))
		}
		return svc_contracts.DedupeAndSortModelIDs(models), nil
	}

	models := make([]string, 0, len(response.Data)+len(response.Models))
	for _, entry := range response.Data {
		models = append(models, selectID(entry))
	}
	for _, entry := range response.Models {
		models = append(models, selectID(entry))
	}

	if len(models) == 0 {
		var arrayResponse []svc_contracts.UpstreamModelEntry
		if err := json.Unmarshal(body, &arrayResponse); err == nil {
			for _, entry := range arrayResponse {
				models = append(models, selectID(entry))
			}
		}
	}

	return svc_contracts.DedupeAndSortModelIDs(models), nil
}

func upstreamModelEntryID(entry svc_contracts.UpstreamModelEntry) string {
	modelID := strings.TrimSpace(entry.ID)
	if modelID == "" {
		modelID = strings.TrimSpace(entry.Slug)
	}
	if modelID == "" {
		modelID = strings.TrimSpace(entry.Name)
	}
	return strings.TrimPrefix(modelID, "models/")
}
