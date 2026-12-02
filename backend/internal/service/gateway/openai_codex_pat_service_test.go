package gateway_test

import (
	context "context"
	openai "github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
)

func TestOpenAIOAuthService_ValidateCodexPersonalAccessToken(t *testing.T) {
	var gotAuthorization string
	var gotOriginator string
	var gotUserAgent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuthorization = r.Header.Get("authorization")
		gotOriginator = r.Header.Get("originator")
		gotUserAgent = r.Header.Get("user-agent")
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{
			"email":"user@example.com",
			"chatgpt_user_id":"user-123",
			"chatgpt_account_id":"acct-123",
			"chatgpt_plan_type":"plus",
			"chatgpt_account_is_fedramp":true
		}`))
	}))
	defer server.Close()

	originalURL := svc_gateway.OpenAICodexPATWhoamiURL
	svc_gateway.OpenAICodexPATWhoamiURL = server.URL
	defer func() { svc_gateway.OpenAICodexPATWhoamiURL = originalURL }()

	svc := svc_gateway.NewOpenAIOAuthService(nil, nil)
	defer svc.Stop()

	info, err := svc.ValidateCodexPersonalAccessToken(context.Background(), " at-test-token ", "")
	require.NoError(t, err)
	require.Equal(t, "Bearer at-test-token", gotAuthorization)
	require.Equal(t, openai.CodexDefaultOriginator, gotOriginator)
	require.Equal(t, svc_contracts.CodexCanonicalUserAgent(), gotUserAgent)
	require.Equal(t, svc_orchestration.OpenAIAuthModePersonalAccessToken, info.AuthMode)
	require.Equal(t, "user@example.com", info.Email)
	require.Equal(t, "user-123", info.ChatGPTUserID)
	require.Equal(t, "acct-123", info.ChatGPTAccountID)
	require.Equal(t, "plus", info.PlanType)
	require.True(t, info.ChatGPTAccountFedRAMP)
	require.Zero(t, info.ExpiresAt)
	require.Empty(t, info.RefreshToken)
}

func TestOpenAIOAuthService_ValidateCodexPersonalAccessTokenRequiresATPrefix(t *testing.T) {
	svc := svc_gateway.NewOpenAIOAuthService(nil, nil)
	defer svc.Stop()

	_, err := svc.ValidateCodexPersonalAccessToken(context.Background(), "eyJ.jwt", "")
	require.Error(t, err)
	require.Contains(t, err.Error(), "at-")
}

func TestOpenAIOAuthService_BuildAccountCredentialsForPAT(t *testing.T) {
	svc := svc_gateway.NewOpenAIOAuthService(nil, nil)
	defer svc.Stop()

	credentials := svc.BuildAccountCredentials(&svc_contracts.OpenAITokenInfo{
		AccessToken:           "at-test-token",
		AuthMode:              svc_orchestration.OpenAIAuthModePersonalAccessToken,
		Email:                 "user@example.com",
		ChatGPTAccountID:      "acct-123",
		ChatGPTUserID:         "user-123",
		ChatGPTAccountFedRAMP: true,
		PlanType:              "plus",
	})

	require.Equal(t, "at-test-token", credentials["access_token"])
	require.Equal(t, svc_orchestration.OpenAIAuthModePersonalAccessToken, credentials["auth_mode"])
	require.Equal(t, "personal_access_token", credentials["openai_auth_mode"])
	require.Equal(t, "Bearer", credentials["token_type"])
	require.Equal(t, true, credentials["chatgpt_account_is_fedramp"])
	require.NotContains(t, credentials, "expires_at")
	require.NotContains(t, credentials, "refresh_token")
	require.NotContains(t, credentials, "id_token")
}

func TestNormalizeOpenAIPersonalAccessTokenCredentialsRemovesOAuthFields(t *testing.T) {
	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{
			"auth_mode": "personal_access_token",
		},
	}
	credentials := map[string]any{
		"access_token":                "at-test-token",
		"refresh_token":               "stale-refresh-token",
		"id_token":                    "stale-id-token",
		"expires_at":                  "2026-01-01T00:00:00Z",
		"expires_in":                  3600,
		"client_id":                   "stale-client",
		"model_mapping":               map[string]any{"gpt-5": "gpt-5-codex"},
		"chatgpt_account_is_fedramp":  true,
		"subscription_expires_at":     "2026-12-31T00:00:00Z",
		"openai_usage_channel_fields": []any{"custom"},
	}

	got := svc_contracts.NormalizeOpenAIPersonalAccessTokenCredentials(account, nil, credentials)

	require.Equal(t, "at-test-token", got["access_token"])
	require.Equal(t, svc_orchestration.OpenAIAuthModePersonalAccessToken, got["auth_mode"])
	require.Equal(t, "personal_access_token", got["openai_auth_mode"])
	require.Equal(t, "Bearer", got["token_type"])
	require.NotContains(t, got, "refresh_token")
	require.NotContains(t, got, "id_token")
	require.NotContains(t, got, "expires_at")
	require.NotContains(t, got, "expires_in")
	require.NotContains(t, got, "client_id")
	require.Equal(t, map[string]any{"gpt-5": "gpt-5-codex"}, got["model_mapping"])
	require.Equal(t, true, got["chatgpt_account_is_fedramp"])
	require.Equal(t, "2026-12-31T00:00:00Z", got["subscription_expires_at"])
	require.Equal(t, []any{"custom"}, got["openai_usage_channel_fields"])
}

func TestOpenAICodexSubscriptionSKUsSurviveCredentialBuild(t *testing.T) {
	svc := &svc_contracts.OpenAIOAuthService{}
	for _, plan := range []string{"prolite", "pro", "promax", "ent26", "enterprise_cbp_automation", "enterprise_cbp_usage_based", "edu_plus", "edu_pro", "future_sku"} {
		for _, mode := range []string{"", svc_orchestration.OpenAIAuthModePersonalAccessToken} {
			creds := svc.BuildAccountCredentials(&svc_contracts.OpenAITokenInfo{AccessToken: "fixture", PlanType: plan, AuthMode: mode})
			require.Equal(t, plan, creds["plan_type"])
		}
	}
}

// An existing OAuth service must observe subsequent runtime identity and trusted endpoint changes.
func TestOpenAIOAuthService_PATUsesLiveRuntimeIdentityAndEndpoint(t *testing.T) {
	svc_contracts.CodexCanonicalUAMu.RLock()
	previousResolver := svc_contracts.CodexCanonicalUAResolver
	svc_contracts.CodexCanonicalUAMu.RUnlock()
	previousURL := svc_gateway.OpenAICodexPATWhoamiURL
	t.Cleanup(func() {
		svc_gateway.SetCodexCanonicalUserAgentResolver(previousResolver)
		svc_gateway.OpenAICodexPATWhoamiURL = previousURL
	})
	type observedRequest struct{ userAgent, path string }
	observed := make(chan observedRequest, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		observed <- observedRequest{r.Header.Get("user-agent"), r.URL.Path}
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"email":"user@example.com","chatgpt_user_id":"user-123","chatgpt_account_id":"acct-123","chatgpt_plan_type":"plus","chatgpt_account_is_fedramp":true}`))
	}))
	defer server.Close()
	svc := svc_gateway.NewOpenAIOAuthService(nil, nil)
	defer svc.Stop()
	for _, entry := range []struct{ ua, path string }{
		{"codex_cli_rs/0.150.0 (Linux 6.1.0; x86_64) terminal/0.1", "/first"},
		{"codex_cli_rs/0.151.0 (Linux 6.1.0; x86_64) terminal/0.1", "/second"},
	} {
		ua := entry.ua
		svc_gateway.SetCodexCanonicalUserAgentResolver(func() string { return ua })
		svc_gateway.OpenAICodexPATWhoamiURL = server.URL + entry.path
		_, err := svc.ValidateCodexPersonalAccessToken(context.Background(), "at-test-token", "")
		require.NoError(t, err)
		got := <-observed
		require.Equal(t, svc_contracts.CodexCanonicalUserAgent(), got.userAgent)
		require.Contains(t, got.userAgent, ua[:len("codex_cli_rs/0.150.0")])
		require.Equal(t, entry.path, got.path)
	}
}
