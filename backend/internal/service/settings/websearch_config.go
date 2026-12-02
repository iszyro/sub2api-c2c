package settings

import (
	context "context"
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	websearch "github.com/Wei-Shaw/sub2api/internal/pkg/websearch"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	singleflight "golang.org/x/sync/singleflight"
	slog "log/slog"
	atomic "sync/atomic"
	time "time"
)

const maxWebSearchProviders = 10

var validProviderTypes = map[string]bool{
	websearch.ProviderTypeBrave:  true,
	websearch.ProviderTypeTavily: true,
}

func ValidateWebSearchConfig(cfg *svc_contracts.WebSearchEmulationConfig) error {
	if cfg == nil {
		return nil
	}
	if len(cfg.Providers) > maxWebSearchProviders {
		return fmt.Errorf("too many providers (max %d)", maxWebSearchProviders)
	}
	seen := make(map[string]bool, len(cfg.Providers))
	for i, p := range cfg.Providers {
		if !validProviderTypes[p.Type] {
			return fmt.Errorf("provider[%d]: invalid type %q", i, p.Type)
		}
		if p.QuotaLimit != nil && *p.QuotaLimit < 0 {
			return fmt.Errorf("provider[%d]: quota_limit must be > 0 or null", i)
		}
		if seen[p.Type] {
			return fmt.Errorf("provider[%d]: duplicate type %q", i, p.Type)
		}
		seen[p.Type] = true
	}
	return nil
}

const sfKeyWebSearchConfig = "web_search_emulation_config"

type CachedWebSearchEmulationConfig struct {
	InternalConfig    *svc_contracts.WebSearchEmulationConfig `json:"-" yaml:"-" xml:"-"`
	InternalExpiresAt int64                                   `json:"-" yaml:"-" xml:"-"` // unix nano
}

var WebSearchEmulationCache atomic.Value

var webSearchEmulationSF singleflight.Group

const (
	webSearchEmulationCacheTTL  = 60 * time.Second
	webSearchEmulationErrorTTL  = 5 * time.Second
	webSearchEmulationDBTimeout = 5 * time.Second
)

// GetWebSearchEmulationConfig returns the configuration with in-process cache + singleflight.
func (s *SettingService) GetWebSearchEmulationConfig(ctx context.Context) (*svc_contracts.WebSearchEmulationConfig, error) {
	if cached := WebSearchEmulationCache.Load(); cached != nil {
		if c, ok := cached.(*CachedWebSearchEmulationConfig); ok && time.Now().UnixNano() < c.InternalExpiresAt {
			return c.InternalConfig, nil
		}
	}
	result, err, _ := webSearchEmulationSF.Do(sfKeyWebSearchConfig, func() (any, error) {
		return s.loadWebSearchConfigFromDB()
	})
	if err != nil {
		return &svc_contracts.WebSearchEmulationConfig{}, err
	}
	if cfg, ok := result.(*svc_contracts.WebSearchEmulationConfig); ok {
		return cfg, nil
	}
	return &svc_contracts.WebSearchEmulationConfig{}, nil
}

func (s *SettingService) loadWebSearchConfigFromDB() (*svc_contracts.WebSearchEmulationConfig, error) {
	dbCtx, cancel := context.WithTimeout(context.Background(), webSearchEmulationDBTimeout)
	defer cancel()

	raw, err := s.SettingRepo.GetValue(dbCtx, svc_contracts.SettingKeyWebSearchEmulationConfig)
	if err != nil {
		// Missing key is the normal first-boot state: return empty disabled config.
		if errors.Is(err, svc_contracts.ErrSettingNotFound) {
			cfg := &svc_contracts.WebSearchEmulationConfig{}
			WebSearchEmulationCache.Store(&CachedWebSearchEmulationConfig{
				InternalConfig:    cfg,
				InternalExpiresAt: time.Now().Add(webSearchEmulationCacheTTL).UnixNano(),
			})
			return cfg, nil
		}
		WebSearchEmulationCache.Store(&CachedWebSearchEmulationConfig{
			InternalConfig:    &svc_contracts.WebSearchEmulationConfig{},
			InternalExpiresAt: time.Now().Add(webSearchEmulationErrorTTL).UnixNano(),
		})
		return &svc_contracts.WebSearchEmulationConfig{}, err
	}
	cfg := ParseWebSearchConfigJSON(raw)
	WebSearchEmulationCache.Store(&CachedWebSearchEmulationConfig{
		InternalConfig:    cfg,
		InternalExpiresAt: time.Now().Add(webSearchEmulationCacheTTL).UnixNano(),
	})
	return cfg, nil
}

func ParseWebSearchConfigJSON(raw string) *svc_contracts.WebSearchEmulationConfig {
	cfg := &svc_contracts.WebSearchEmulationConfig{}
	if raw == "" {
		return cfg
	}
	if err := json.Unmarshal([]byte(raw), cfg); err != nil {
		slog.Warn("websearch: failed to parse config JSON", "error", err)
		return &svc_contracts.WebSearchEmulationConfig{}
	}
	return cfg
}

// SaveWebSearchEmulationConfig validates and persists the configuration.
// Empty API keys in the input are preserved from the existing config.
func (s *SettingService) SaveWebSearchEmulationConfig(ctx context.Context, cfg *svc_contracts.WebSearchEmulationConfig) error {
	if err := ValidateWebSearchConfig(cfg); err != nil {
		return infraerrors.BadRequest("INVALID_WEB_SEARCH_CONFIG", err.Error())
	}
	s.mergeExistingAPIKeys(ctx, cfg)

	// After merge, validate all enabled providers have API keys
	if cfg.Enabled {
		for _, p := range cfg.Providers {
			if p.APIKey == "" {
				return infraerrors.BadRequest("MISSING_API_KEY",
					fmt.Sprintf("provider %s has no API key configured", p.Type))
			}
		}
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("websearch: marshal config: %w", err)
	}
	if err := s.SettingRepo.Set(ctx, svc_contracts.SettingKeyWebSearchEmulationConfig, string(data)); err != nil {
		return fmt.Errorf("websearch: save config: %w", err)
	}
	// Invalidate: forget singleflight first, then store new value
	webSearchEmulationSF.Forget(sfKeyWebSearchConfig)
	WebSearchEmulationCache.Store(&CachedWebSearchEmulationConfig{
		InternalConfig:    cfg,
		InternalExpiresAt: time.Now().Add(webSearchEmulationCacheTTL).UnixNano(),
	})

	// Hot-reload: rebuild the global Manager with new config
	s.rebuildWebSearchManager(ctx)
	return nil
}

// mergeExistingAPIKeys preserves API keys from the current config when incoming value is empty.
func (s *SettingService) mergeExistingAPIKeys(ctx context.Context, cfg *svc_contracts.WebSearchEmulationConfig) {
	existing, _ := s.getWebSearchEmulationConfigRaw(ctx)
	if existing == nil || cfg == nil {
		return
	}
	existingByType := make(map[string]string, len(existing.Providers))
	for _, p := range existing.Providers {
		if p.APIKey != "" {
			existingByType[p.Type] = p.APIKey
		}
	}
	for i := range cfg.Providers {
		if cfg.Providers[i].APIKey == "" {
			if key, ok := existingByType[cfg.Providers[i].Type]; ok {
				cfg.Providers[i].APIKey = key
			}
		}
	}
}

func (s *SettingService) getWebSearchEmulationConfigRaw(ctx context.Context) (*svc_contracts.WebSearchEmulationConfig, error) {
	raw, err := s.SettingRepo.GetValue(ctx, svc_contracts.SettingKeyWebSearchEmulationConfig)
	if err != nil {
		return nil, err
	}
	return ParseWebSearchConfigJSON(raw), nil
}

// IsWebSearchEmulationEnabled is a quick check for whether the global switch is on.
func (s *SettingService) IsWebSearchEmulationEnabled(ctx context.Context) bool {
	cfg, err := s.GetWebSearchEmulationConfig(ctx)
	if err != nil {
		return false
	}
	return cfg.Enabled && len(cfg.Providers) > 0
}

// SetWebSearchManagerBuilder injects a callback that creates and wires a websearch.Manager.
// The infra layer (main/wire) provides this builder, keeping redis out of the service layer.
// Triggers initial build.
func (s *SettingService) SetWebSearchManagerBuilder(ctx context.Context, builder WebSearchManagerBuilder) {
	s.webSearchManagerBuilder = builder
	s.rebuildWebSearchManager(ctx)
}

// rebuildWebSearchManager reads the current config, resolves proxy URLs, and invokes the builder.
func (s *SettingService) rebuildWebSearchManager(ctx context.Context) {
	if s.webSearchManagerBuilder == nil {
		return
	}
	cfg, err := s.GetWebSearchEmulationConfig(ctx)
	if err != nil {
		SetWebSearchManager(nil)
		return
	}
	proxyURLs := s.resolveProviderProxyURLs(ctx, cfg)
	s.webSearchManagerBuilder(cfg, proxyURLs)
}

// resolveProviderProxyURLs collects proxy IDs from providers and resolves them to URLs.
func (s *SettingService) resolveProviderProxyURLs(ctx context.Context, cfg *svc_contracts.WebSearchEmulationConfig) map[int64]string {
	if cfg == nil || s.proxyRepo == nil {
		return nil
	}
	var ids []int64
	for _, p := range cfg.Providers {
		if p.ProxyID != nil && *p.ProxyID > 0 {
			ids = append(ids, *p.ProxyID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	proxies, err := s.proxyRepo.ListByIDs(ctx, ids)
	if err != nil {
		slog.Warn("websearch: failed to resolve proxy URLs", "error", err)
		return nil
	}
	result := make(map[int64]string, len(proxies))
	for _, px := range proxies {
		result[px.ID] = px.URL()
	}
	return result
}
