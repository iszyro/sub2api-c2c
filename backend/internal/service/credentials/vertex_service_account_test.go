package credentials_test

import (
	context "context"
	rand "crypto/rand"
	rsa "crypto/rsa"
	x509 "crypto/x509"
	json "encoding/json"
	pem "encoding/pem"
	servertiming "github.com/Wei-Shaw/sub2api/internal/pkg/servertiming"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_credentials "github.com/Wei-Shaw/sub2api/internal/service/credentials"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	http "net/http"
	httptest "net/http/httptest"
	strings "strings"
	testing "testing"
	time "time"
)

func TestBuildVertexGeminiURL(t *testing.T) {
	got, err := svc_contracts.BuildVertexGeminiURL("my-project", "us-central1", "gemini-3-pro", "streamGenerateContent", true)
	require.NoError(t, err)
	require.Equal(t, "https://us-central1-aiplatform.googleapis.com/v1/projects/my-project/locations/us-central1/publishers/google/models/gemini-3-pro:streamGenerateContent?alt=sse", got)
}

func TestBuildVertexGeminiURLUsesGlobalEndpointHost(t *testing.T) {
	got, err := svc_contracts.BuildVertexGeminiURL("my-project", "global", "gemini-3-flash-preview", "streamGenerateContent", true)
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.googleapis.com/v1/projects/my-project/locations/global/publishers/google/models/gemini-3-flash-preview:streamGenerateContent?alt=sse", got)
}

func TestIsVertexAPIKey(t *testing.T) {
	apiKeyCreds := map[string]any{"auth_mode": "apikey", "api_key": "k"}
	require.True(t, (&svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount, Credentials: apiKeyCreds}).IsVertexAPIKey())
	require.False(t, (&svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount, Credentials: map[string]any{"service_account_json": "{}"}}).IsVertexAPIKey())
	require.False(t, (&svc_contracts.Account{Platform: svc_contracts.PlatformAnthropic, Type: svc_contracts.AccountTypeServiceAccount, Credentials: apiKeyCreds}).IsVertexAPIKey())
	require.False(t, (&svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeAPIKey, Credentials: apiKeyCreds}).IsVertexAPIKey())
}

func TestBuildVertexGeminiAccountURL(t *testing.T) {
	cases := []struct {
		name        string
		credentials map[string]any
		want        string
	}{
		{
			name:        "api key without project uses express global endpoint",
			credentials: map[string]any{"auth_mode": "apikey", "api_key": "k", "location": "us-central1"},
			want:        "https://aiplatform.googleapis.com/v1/publishers/google/models/gemini-3-flash-preview:streamGenerateContent?alt=sse",
		},
		{
			name:        "api key with project uses project endpoint",
			credentials: map[string]any{"auth_mode": "apikey", "api_key": "k", "project_id": "my-project", "location": "us-central1"},
			want:        "https://us-central1-aiplatform.googleapis.com/v1/projects/my-project/locations/us-central1/publishers/google/models/gemini-3-flash-preview:streamGenerateContent?alt=sse",
		},
		{
			name:        "service account uses project endpoint",
			credentials: map[string]any{"project_id": "sa-project", "location": "global"},
			want:        "https://aiplatform.googleapis.com/v1/projects/sa-project/locations/global/publishers/google/models/gemini-3-flash-preview:streamGenerateContent?alt=sse",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			account := &svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount, Credentials: tc.credentials}
			got, err := svc_contracts.BuildVertexGeminiAccountURL(account, "gemini-3-flash-preview", "streamGenerateContent", true)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}

	account := &svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount, Credentials: map[string]any{"auth_mode": "apikey", "api_key": "k"}}
	_, err := svc_contracts.BuildVertexGeminiAccountURL(account, "gemini-3-flash-preview", "rawPredict", false)
	require.ErrorContains(t, err, "unsupported vertex gemini action")
}

func TestSetVertexGeminiAuthUsesAPIKeyHeader(t *testing.T) {
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeServiceAccount, Credentials: map[string]any{"auth_mode": "apikey", "api_key": " vertex-key "}}
	req := httptest.NewRequest(http.MethodPost, "https://aiplatform.googleapis.com/v1/publishers/google/models/gemini-3-flash-preview:generateContent", nil)

	require.NoError(t, svc_credentials.SetVertexGeminiAuth(context.Background(), req, account, nil))
	require.Equal(t, "vertex-key", req.Header.Get("x-goog-api-key"))
	require.Empty(t, req.Header.Get("Authorization"))

	account.Credentials["api_key"] = ""
	require.ErrorContains(t, svc_credentials.SetVertexGeminiAuth(context.Background(), req, account, nil), "vertex api_key not configured")
}

func TestBuildVertexAnthropicURL(t *testing.T) {
	got, err := svc_contracts.BuildVertexAnthropicURL("my-project", "us-east5", "claude-sonnet-4-5@20250929", false)
	require.NoError(t, err)
	require.Equal(t, "https://us-east5-aiplatform.googleapis.com/v1/projects/my-project/locations/us-east5/publishers/anthropic/models/claude-sonnet-4-5@20250929:rawPredict", got)
}

func TestBuildVertexAnthropicURLUsesGlobalEndpointHost(t *testing.T) {
	got, err := svc_contracts.BuildVertexAnthropicURL("my-project", "global", "claude-haiku-4-5@20251001", true)
	require.NoError(t, err)
	require.Equal(t, "https://aiplatform.googleapis.com/v1/projects/my-project/locations/global/publishers/anthropic/models/claude-haiku-4-5@20251001:streamRawPredict", got)
}

func TestNormalizeVertexAnthropicModelID(t *testing.T) {
	require.Equal(t, "claude-sonnet-4-5@20250929", svc_contracts.NormalizeVertexAnthropicModelID("claude-sonnet-4-5-20250929"))
	require.Equal(t, "claude-sonnet-4-5@20250929", svc_contracts.NormalizeVertexAnthropicModelID("claude-sonnet-4-5@20250929"))
	require.Equal(t, "claude-sonnet-4-6", svc_contracts.NormalizeVertexAnthropicModelID("claude-sonnet-4-6"))
}

func TestBuildVertexAnthropicRequestBody(t *testing.T) {
	got, err := svc_contracts.BuildVertexAnthropicRequestBody([]byte(`{"model":"claude-sonnet-4-5","anthropic_version":"2023-06-01","max_tokens":64,"messages":[{"role":"user","content":"hi"}]}`))
	require.NoError(t, err)
	require.Equal(t, "", gjson.GetBytes(got, "model").String())
	require.Equal(t, svc_contracts.VertexAnthropicVersion, gjson.GetBytes(got, "anthropic_version").String())
	require.Equal(t, int64(64), gjson.GetBytes(got, "max_tokens").Int())
	require.Equal(t, "hi", gjson.GetBytes(got, "messages.0.content").String())
}

func TestBuildVertexGeminiURLRejectsInvalidLocation(t *testing.T) {
	_, err := svc_contracts.BuildVertexGeminiURL("my-project", "us-central1/path", "gemini-3-pro", "generateContent", false)
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid vertex location")
}

func TestParseVertexServiceAccountKey(t *testing.T) {
	raw := `{
		"type": "service_account",
		"project_id": "vertex-proj",
		"private_key_id": "kid",
		"private_key": "-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----\n",
		"client_email": "svc@vertex-proj.iam.gserviceaccount.com"
	}`
	account := &svc_contracts.Account{
		Type:     svc_contracts.AccountTypeServiceAccount,
		Platform: svc_contracts.PlatformGemini,
		Credentials: map[string]any{
			"service_account_json": raw,
		},
	}
	key, err := svc_contracts.ParseVertexServiceAccountKey(account)
	require.NoError(t, err)
	require.Equal(t, "vertex-proj", key.ProjectID)
	require.Equal(t, "svc@vertex-proj.iam.gserviceaccount.com", key.ClientEmail)
	require.Equal(t, svc_contracts.VertexDefaultTokenURL, key.TokenURI)
	require.True(t, strings.Contains(key.PrivateKey, "BEGIN PRIVATE KEY"))
}

func TestVertexServiceAccountProxyURL(t *testing.T) {
	proxyID := int64(7)
	account := &svc_contracts.Account{
		ProxyID: &proxyID,
		Proxy: &svc_contracts.Proxy{
			Protocol: "http",
			Host:     "proxy.example.com",
			Port:     8080,
		},
	}

	require.Equal(t, "http://proxy.example.com:8080", svc_contracts.VertexServiceAccountProxyURL(account))
	require.Empty(t, svc_contracts.VertexServiceAccountProxyURL(&svc_contracts.Account{Proxy: account.Proxy}))
	require.Empty(t, svc_contracts.VertexServiceAccountProxyURL(&svc_contracts.Account{ProxyID: &proxyID}))
}

func TestVertexServiceAccountHTTPClientRecordsDependency(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := svc_contracts.NewVertexServiceAccountHTTPClient("")
	require.NoError(t, err)
	collector := servertiming.New(time.Now())
	ctx := servertiming.WithCollector(context.Background(), collector)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	require.NoError(t, err)
	response, err := client.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	require.Contains(t, collector.HeaderValue(time.Now(), "bypass"), "dep_http;dur=")
}

func TestExchangeVertexServiceAccountTokenUsesProxy(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	seenProxyRequest := make(chan string, 1)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenProxyRequest <- r.URL.String()
		require.Equal(t, "oauth2.googleapis.com", r.URL.Host)
		require.Equal(t, "/token", r.URL.Path)
		require.NoError(t, r.ParseForm())
		require.Equal(t, "urn:ietf:params:oauth:grant-type:jwt-bearer", r.PostForm.Get("grant_type"))

		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(svc_contracts.VertexTokenResponse{
			AccessToken: "proxied-token",
			TokenType:   "Bearer",
			ExpiresIn:   3600,
		}))
	}))
	defer proxy.Close()

	key := &svc_contracts.VertexServiceAccountKey{
		ClientEmail: "svc@example.iam.gserviceaccount.com",
		PrivateKey:  string(pemBytes),
		TokenURI:    "http://oauth2.googleapis.com/token",
	}

	token, ttl, err := svc_contracts.ExchangeVertexServiceAccountToken(contextWithTestTimeout(t), key, proxy.URL)
	require.NoError(t, err)
	require.Equal(t, "proxied-token", token)
	require.Equal(t, 55*time.Minute, ttl)

	select {
	case got := <-seenProxyRequest:
		require.Equal(t, "http://oauth2.googleapis.com/token", got)
	default:
		t.Fatal("token request did not reach proxy")
	}
}

func contextWithTestTimeout(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}
