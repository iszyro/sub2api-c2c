//go:build unit

package settings_test

import (
	context "context"
	websearch "github.com/Wei-Shaw/sub2api/internal/pkg/websearch"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestValidateWebSearchConfig_Nil(t *testing.T) {
	require.NoError(t, svc_settings.ValidateWebSearchConfig(nil))
}

func TestValidateWebSearchConfig_Valid(t *testing.T) {
	cfg := &svc_contracts.WebSearchEmulationConfig{
		Enabled: true,
		Providers: []svc_contracts.WebSearchProviderConfig{
			{Type: "brave", QuotaLimit: int64Ptr(1000)},
			{Type: "tavily", QuotaLimit: int64Ptr(500)},
		},
	}
	require.NoError(t, svc_settings.ValidateWebSearchConfig(cfg))
}

func TestValidateWebSearchConfig_TooManyProviders(t *testing.T) {
	cfg := &svc_contracts.WebSearchEmulationConfig{Providers: make([]svc_contracts.WebSearchProviderConfig, 11)}
	for i := range cfg.Providers {
		cfg.Providers[i] = svc_contracts.WebSearchProviderConfig{Type: "brave"}
	}
	err := svc_settings.ValidateWebSearchConfig(cfg)
	require.ErrorContains(t, err, "too many providers")
}

func TestValidateWebSearchConfig_InvalidType(t *testing.T) {
	cfg := &svc_contracts.WebSearchEmulationConfig{
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "bing"}},
	}
	require.ErrorContains(t, svc_settings.ValidateWebSearchConfig(cfg), "invalid type")
}

func TestValidateWebSearchConfig_NegativeQuotaLimit(t *testing.T) {
	cfg := &svc_contracts.WebSearchEmulationConfig{
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", QuotaLimit: int64Ptr(-1)}},
	}
	require.ErrorContains(t, svc_settings.ValidateWebSearchConfig(cfg), "quota_limit must be > 0 or null")
}

func TestValidateWebSearchConfig_DuplicateType(t *testing.T) {
	cfg := &svc_contracts.WebSearchEmulationConfig{
		Providers: []svc_contracts.WebSearchProviderConfig{
			{Type: "brave"},
			{Type: "brave"},
		},
	}
	require.ErrorContains(t, svc_settings.ValidateWebSearchConfig(cfg), "duplicate type")
}

func TestValidateWebSearchConfig_NilQuotaLimit(t *testing.T) {
	cfg := &svc_contracts.WebSearchEmulationConfig{
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", QuotaLimit: nil}},
	}
	require.NoError(t, svc_settings.ValidateWebSearchConfig(cfg))
}

func TestParseWebSearchConfigJSON_ValidJSON(t *testing.T) {
	raw := `{"enabled":true,"providers":[{"type":"brave","api_key":"sk-xxx"}]}`
	cfg := svc_settings.ParseWebSearchConfigJSON(raw)
	require.True(t, cfg.Enabled)
	require.Len(t, cfg.Providers, 1)
	require.Equal(t, "brave", cfg.Providers[0].Type)
}

func TestParseWebSearchConfigJSON_EmptyString(t *testing.T) {
	cfg := svc_settings.ParseWebSearchConfigJSON("")
	require.False(t, cfg.Enabled)
	require.Empty(t, cfg.Providers)
}

func TestParseWebSearchConfigJSON_InvalidJSON(t *testing.T) {
	cfg := svc_settings.ParseWebSearchConfigJSON("not{json")
	require.False(t, cfg.Enabled)
	require.Empty(t, cfg.Providers)
}

func TestParseWebSearchConfigJSON_BackwardCompatibility(t *testing.T) {
	// Old config with priority and quota_refresh_interval should parse without error
	raw := `{"enabled":true,"providers":[{"type":"brave","priority":1,"quota_refresh_interval":"monthly","quota_limit":1000}]}`
	cfg := svc_settings.ParseWebSearchConfigJSON(raw)
	require.True(t, cfg.Enabled)
	require.Len(t, cfg.Providers, 1)
	require.Equal(t, int64(1000), *cfg.Providers[0].QuotaLimit)
}

func TestSanitizeWebSearchConfig_MaskAPIKey(t *testing.T) {
	cfg := &svc_contracts.WebSearchEmulationConfig{
		Enabled: true,
		Providers: []svc_contracts.WebSearchProviderConfig{
			{Type: "brave", APIKey: "sk-secret-xxx"},
		},
	}
	out := svc_gateway.SanitizeWebSearchConfig(context.Background(), cfg)
	require.Equal(t, "", out.Providers[0].APIKey)
	require.True(t, out.Providers[0].APIKeyConfigured)
}

func TestSanitizeWebSearchConfig_NoAPIKey(t *testing.T) {
	cfg := &svc_contracts.WebSearchEmulationConfig{
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: ""}},
	}
	out := svc_gateway.SanitizeWebSearchConfig(context.Background(), cfg)
	require.Equal(t, "", out.Providers[0].APIKey)
	require.False(t, out.Providers[0].APIKeyConfigured)
}

func TestSanitizeWebSearchConfig_Nil(t *testing.T) {
	require.Nil(t, svc_gateway.SanitizeWebSearchConfig(context.Background(), nil))
}

func TestSanitizeWebSearchConfig_PreservesOtherFields(t *testing.T) {
	cfg := &svc_contracts.WebSearchEmulationConfig{
		Enabled: true,
		Providers: []svc_contracts.WebSearchProviderConfig{
			{Type: "brave", APIKey: "secret", QuotaLimit: int64Ptr(1000)},
		},
	}
	out := svc_gateway.SanitizeWebSearchConfig(context.Background(), cfg)
	require.True(t, out.Enabled)
	require.Equal(t, int64(1000), *out.Providers[0].QuotaLimit)
}

func TestSanitizeWebSearchConfig_DoesNotMutateOriginal(t *testing.T) {
	cfg := &svc_contracts.WebSearchEmulationConfig{
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: "secret"}},
	}
	_ = svc_gateway.SanitizeWebSearchConfig(context.Background(), cfg)
	require.Equal(t, "secret", cfg.Providers[0].APIKey)
}

func TestPopulateWebSearchUsage_NilInput(t *testing.T) {
	require.Nil(t, svc_gateway.PopulateWebSearchUsage(context.Background(), nil))
}

func TestPopulateWebSearchUsage_NoManager_QuotaUsedZero(t *testing.T) {
	// Ensure no global manager is set
	svc_settings.SetWebSearchManager(nil)
	defer svc_settings.SetWebSearchManager(nil)

	cfg := &svc_contracts.WebSearchEmulationConfig{
		Enabled: true,
		Providers: []svc_contracts.WebSearchProviderConfig{
			{Type: "brave", APIKey: "sk-key", QuotaLimit: int64Ptr(1000)},
		},
	}
	out := svc_gateway.PopulateWebSearchUsage(context.Background(), cfg)
	require.NotNil(t, out)
	require.Len(t, out.Providers, 1)
	require.Equal(t, int64(0), out.Providers[0].QuotaUsed)
}

func TestPopulateWebSearchUsage_APIKeyConfigured_True(t *testing.T) {
	svc_settings.SetWebSearchManager(nil)
	defer svc_settings.SetWebSearchManager(nil)

	cfg := &svc_contracts.WebSearchEmulationConfig{
		Providers: []svc_contracts.WebSearchProviderConfig{
			{Type: "brave", APIKey: "sk-key"},
		},
	}
	out := svc_gateway.PopulateWebSearchUsage(context.Background(), cfg)
	require.True(t, out.Providers[0].APIKeyConfigured)
}

func TestPopulateWebSearchUsage_APIKeyConfigured_False(t *testing.T) {
	svc_settings.SetWebSearchManager(nil)
	defer svc_settings.SetWebSearchManager(nil)

	cfg := &svc_contracts.WebSearchEmulationConfig{
		Providers: []svc_contracts.WebSearchProviderConfig{
			{Type: "brave", APIKey: ""},
		},
	}
	out := svc_gateway.PopulateWebSearchUsage(context.Background(), cfg)
	require.False(t, out.Providers[0].APIKeyConfigured)
}

func TestPopulateWebSearchUsage_NilQuotaLimit(t *testing.T) {
	svc_settings.SetWebSearchManager(nil)
	defer svc_settings.SetWebSearchManager(nil)

	cfg := &svc_contracts.WebSearchEmulationConfig{
		Providers: []svc_contracts.WebSearchProviderConfig{
			{Type: "brave", APIKey: "sk-key", QuotaLimit: nil},
		},
	}
	out := svc_gateway.PopulateWebSearchUsage(context.Background(), cfg)
	require.Nil(t, out.Providers[0].QuotaLimit)
}

func TestPopulateWebSearchUsage_NonNilQuotaLimit(t *testing.T) {
	svc_settings.SetWebSearchManager(nil)
	defer svc_settings.SetWebSearchManager(nil)

	cfg := &svc_contracts.WebSearchEmulationConfig{
		Providers: []svc_contracts.WebSearchProviderConfig{
			{Type: "brave", APIKey: "sk-key", QuotaLimit: int64Ptr(500)},
		},
	}
	out := svc_gateway.PopulateWebSearchUsage(context.Background(), cfg)
	require.NotNil(t, out.Providers[0].QuotaLimit)
	require.Equal(t, int64(500), *out.Providers[0].QuotaLimit)
}

func TestPopulateWebSearchUsage_WithManager_NilRedis(t *testing.T) {
	// Manager with nil Redis returns 0 usage without error
	mgr := websearch.NewManager([]websearch.ProviderConfig{
		{Type: "brave", APIKey: "k"},
	}, nil)
	svc_settings.SetWebSearchManager(mgr)
	defer svc_settings.SetWebSearchManager(nil)

	cfg := &svc_contracts.WebSearchEmulationConfig{
		Providers: []svc_contracts.WebSearchProviderConfig{
			{Type: "brave", APIKey: "sk-key", QuotaLimit: int64Ptr(1000)},
		},
	}
	out := svc_gateway.PopulateWebSearchUsage(context.Background(), cfg)
	require.Equal(t, int64(0), out.Providers[0].QuotaUsed)
	require.True(t, out.Providers[0].APIKeyConfigured)
}

func TestPopulateWebSearchUsage_DoesNotMutateOriginal(t *testing.T) {
	svc_settings.SetWebSearchManager(nil)
	defer svc_settings.SetWebSearchManager(nil)

	cfg := &svc_contracts.WebSearchEmulationConfig{
		Providers: []svc_contracts.WebSearchProviderConfig{
			{Type: "brave", APIKey: "secret", QuotaLimit: int64Ptr(100)},
		},
	}
	_ = svc_gateway.PopulateWebSearchUsage(context.Background(), cfg)
	// Original should be unchanged
	require.Equal(t, "secret", cfg.Providers[0].APIKey)
	require.Equal(t, int64(0), cfg.Providers[0].QuotaUsed)
}

func TestResetWebSearchUsage_NilManager(t *testing.T) {
	svc_settings.SetWebSearchManager(nil)
	defer svc_settings.SetWebSearchManager(nil)

	err := svc_gateway.ResetWebSearchUsage(context.Background(), "brave")
	require.Error(t, err)
	require.Contains(t, err.Error(), "not initialized")
}
