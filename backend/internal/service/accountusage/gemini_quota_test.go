//go:build unit

package accountusage_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_accountusage "github.com/Wei-Shaw/sub2api/internal/service/accountusage"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestAccountIsGeminiThirdPartyAPIKey(t *testing.T) {
	tests := []struct {
		name     string
		account  *svc_contracts.Account
		expected bool
	}{
		{"nil_account", nil, false},
		{"empty_base_url_is_official", geminiQuotaAPIKeyAccount(""), false},
		{"official_base_url", geminiQuotaAPIKeyAccount("https://generativelanguage.googleapis.com"), false},
		{"official_base_url_trailing_slash", geminiQuotaAPIKeyAccount("https://generativelanguage.googleapis.com/"), false},
		{"official_host_over_http", geminiQuotaAPIKeyAccount("http://generativelanguage.googleapis.com"), true},
		{"official_host_with_path_prefix", geminiQuotaAPIKeyAccount("https://generativelanguage.googleapis.com/proxy"), true},
		{"relay_base_url", geminiQuotaAPIKeyAccount("https://relay.example.com"), true},
		{"oauth_account", &svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"base_url": "https://relay.example.com"}}, false},
		{"vertex_service_account", &svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount}, false},
		{"non_gemini_platform", &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{"base_url": "https://relay.example.com"}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, tt.account.IsGeminiThirdPartyAPIKey())
		})
	}
}

func TestGeminiQuotaService_QuotaForAccountSkipsThirdPartyAndVertex(t *testing.T) {
	svc := svc_accountusage.NewGeminiQuotaService(&config.Config{}, nil)
	ctx := context.Background()

	quota, ok := svc.QuotaForAccount(ctx, geminiQuotaAPIKeyAccount(""))
	require.True(t, ok)
	require.Equal(t, int64(50), quota.ProRPD)

	paid := geminiQuotaAPIKeyAccount("https://generativelanguage.googleapis.com")
	paid.Credentials["tier_id"] = svc_contracts.GeminiTierAIStudioPaid
	quota, ok = svc.QuotaForAccount(ctx, paid)
	require.True(t, ok)
	require.Equal(t, int64(-1), quota.ProRPD)

	relay := geminiQuotaAPIKeyAccount("https://relay.example.com")
	relay.Credentials["tier_id"] = svc_contracts.GeminiTierAIStudioFree
	_, ok = svc.QuotaForAccount(ctx, relay)
	require.False(t, ok, "第三方上游不套用 AI Studio 模拟配额")

	vertex := &svc_contracts.Account{
		Platform:    svc_contracts.PlatformGemini,
		Type:        svc_contracts.AccountTypeServiceAccount,
		Credentials: map[string]any{"project_id": "my-project", "tier_id": "vertex"},
	}
	_, ok = svc.QuotaForAccount(ctx, vertex)
	require.False(t, ok, "Vertex 按量付费不套用模拟配额")

	googleOne := &svc_contracts.Account{
		Platform:    svc_contracts.PlatformGemini,
		Type:        svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{"oauth_type": "google_one", "tier_id": svc_contracts.GeminiTierGoogleOneFree},
	}
	quota, ok = svc.QuotaForAccount(ctx, googleOne)
	require.True(t, ok)
	require.Positive(t, quota.SharedRPD)
}

func geminiQuotaAPIKeyAccount(baseURL string) *svc_contracts.Account {
	credentials := map[string]any{}
	if baseURL != "" {
		credentials["base_url"] = baseURL
	}
	return &svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeAPIKey, Credentials: credentials}
}
