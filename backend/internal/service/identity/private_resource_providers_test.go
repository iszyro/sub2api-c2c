package identity_test

import (
	context "context"
	json "encoding/json"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	domain "github.com/Wei-Shaw/sub2api/internal/domain"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_credentials "github.com/Wei-Shaw/sub2api/internal/service/credentials"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestPrivateResourceSharedCatalogCoversExistingPlatforms(t *testing.T) {
	catalog := svc_identity.ResourcePlatforms()
	require.Len(t, catalog, len(domain.Platforms()))
	for _, spec := range catalog {
		t.Run(spec.ID, func(t *testing.T) {
			repo := &privateResourceTestRepo{}
			s := newResourceServiceForTest(repo, privateResourceTestEncryptor{}, &config.Config{Totp: config.TotpConfig{EncryptionKeyConfigured: true}})
			calls := 0
			s.VerifyAccount = func(_ context.Context, a *svc_contracts.Account, model string) error {
				calls++
				require.Equal(t, spec.ID, a.Platform)
				require.EqualValues(t, 7, *a.OwnerUserID)
				require.Equal(t, 1.0, a.BillingRateMultiplier())
				require.Empty(t, a.GroupIDs)
				require.Equal(t, "chosen-model", model)
				return nil
			}
			in := svc_identity.ResourceCreateInput{Name: "private", Platform: spec.ID, Type: spec.Types[0], TestModel: "chosen-model", APIKey: "private-key", AccountMode: spec.DefaultMode}
			if spec.ID == svc_contracts.PlatformAntigravity {
				in.APIKey = ""
				in.Credentials = map[string]any{"access_token": "access", "refresh_token": "refresh", "project_id": "project-test"}
			}
			a, err := s.CreateWithInput(context.Background(), 7, in)
			require.NoError(t, err)
			require.Equal(t, 1, calls)
			require.Contains(t, a.Credentials, svc_identity.PrivateResourceCredentialsKey)
			credentials, err := svc_identity.DecodePrivateResourceCredentials(privateResourceTestEncryptor{}, a.Credentials)
			require.NoError(t, err)
			a.Credentials = credentials
			if spec.ID == svc_contracts.PlatformDeepseek {
				require.Equal(t, svc_contracts.DefaultDeepseekBaseURL, a.GetOpenAIBaseURL())
			}
			if spec.ID == svc_contracts.PlatformKimi {
				require.Equal(t, svc_contracts.DefaultKimiPayGBaseURL, a.GetOpenAIBaseURL())
			}
		})
	}
}

func TestPrivateResourceRejectsPrivilegeFieldsAndUnsafeEndpoints(t *testing.T) {
	s := newResourceServiceForTest(&privateResourceTestRepo{}, privateResourceTestEncryptor{}, &config.Config{})
	for _, in := range []svc_identity.ResourceCreateInput{
		{Name: "x", Platform: "unknown", APIKey: "key"},
		{Name: "x", Platform: svc_contracts.PlatformDeepseek, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"access_token": "token"}},
		{Name: "x", Platform: svc_contracts.PlatformOpenAI, APIKey: "key", Credentials: map[string]any{svc_identity.PrivateResourceStoredCredentialsKey: "forged"}},
		{Name: "x", Platform: svc_contracts.PlatformOpenAI, APIKey: "key", Credentials: map[string]any{"proxy_id": 1}},
		{Name: "x", Platform: svc_contracts.PlatformOpenAI, APIKey: "key", BaseURL: "http://127.0.0.1"},
		{Name: "x", Platform: svc_contracts.PlatformOpenAI, APIKey: "key", BaseURL: "https://unapproved.example"},
		{Name: "x", Platform: svc_contracts.PlatformDeepseek, APIKey: "key", AccountMode: "unknown"},
		{Name: "x", Platform: svc_contracts.PlatformGemini, Type: "service_account", Credentials: map[string]any{"service_account_json": `{"type":"external_account","private_key":"x","client_email":"x","token_uri":"https://127.0.0.1"}`}},
	} {
		_, err := s.BuildResource(7, in)
		require.ErrorIs(t, err, svc_contracts.ErrResourceInvalid, "%+v", in)
	}
}

func TestPrivateResourceExistingCredentialTypesUseSharedAccountBuilder(t *testing.T) {
	s := newResourceServiceForTest(&privateResourceTestRepo{}, privateResourceTestEncryptor{}, &config.Config{})
	for _, in := range []svc_identity.ResourceCreateInput{
		{Name: "x", Platform: svc_contracts.PlatformAnthropic, Type: "setup-token", Credentials: map[string]any{"access_token": "setup"}},
		{Name: "x", Platform: svc_contracts.PlatformAnthropic, Type: "bedrock", Credentials: map[string]any{"aws_access_key_id": "id", "aws_secret_access_key": "secret", "aws_region": "us-east-1"}},
		{Name: "x", Platform: svc_contracts.PlatformAnthropic, Type: "bedrock", Credentials: map[string]any{"auth_mode": "apikey", "api_key": "bedrock-key"}},
		{Name: "x", Platform: svc_contracts.PlatformGemini, Type: "service_account", Credentials: map[string]any{"service_account_json": `{"type":"service_account","private_key":"key","project_id":"project-test","client_email":"client@example.com","token_uri":"https://oauth2.googleapis.com/token"}`}},
		{Name: "x", Platform: svc_contracts.PlatformAnthropic, Type: "service_account", Credentials: map[string]any{"service_account_json": `{"type":"service_account","private_key":"key","project_id":"project-test","client_email":"client@example.com"}`}},
	} {
		a, err := s.BuildResource(7, in)
		require.NoError(t, err, in.Type)
		require.Equal(t, in.Type, a.Type)
		require.Equal(t, 1.0, a.BillingRateMultiplier())
	}
}

func TestPrivateResourceOAuthCredentialsSurviveRefreshPersistence(t *testing.T) {
	crypt := privateResourceTestEncryptor{}
	stored, err := svc_identity.EncodePrivateResourceCredentials(crypt, map[string]any{"access_token": "old-access", "refresh_token": "old-refresh", "project_id": "project"})
	require.NoError(t, err)
	require.Equal(t, "encrypted", stored["refresh_token"])
	decoded, err := svc_identity.DecodePrivateResourceCredentials(crypt, stored)
	require.NoError(t, err)
	expected, err := svc_identity.MarshalExpectedAccountCredentials(decoded)
	require.NoError(t, err)
	var same map[string]any
	require.NoError(t, json.Unmarshal(expected, &same))
	require.Equal(t, stored, same)
	owner := int64(7)
	a := &svc_contracts.Account{ID: 42, OwnerUserID: &owner, Credentials: decoded}
	repo := &privateRefreshCaptureRepo{}
	require.NoError(t, svc_contracts.PersistAccountCredentials(context.Background(), repo, a, map[string]any{"access_token": "new-access", "refresh_token": "new-refresh"}))
	require.Contains(t, repo.credentials, svc_identity.PrivateResourceStoredCredentialsKey)
	reencoded, err := svc_identity.EncodePrivateResourceCredentials(crypt, repo.credentials)
	require.NoError(t, err)
	newCredentials, err := svc_identity.DecodePrivateResourceCredentials(crypt, reencoded)
	require.NoError(t, err)
	require.Equal(t, "new-refresh", newCredentials["refresh_token"])
	require.NotEqual(t, stored[svc_identity.PrivateResourceCredentialsKey], reencoded[svc_identity.PrivateResourceCredentialsKey])
}

type privateRefreshCaptureRepo struct {
	svc_contracts.AccountRepository
	credentials map[string]any
}

func (r *privateRefreshCaptureRepo) UpdateCredentials(_ context.Context, _ int64, credentials map[string]any) error {
	r.credentials = credentials
	return nil
}

type privateForbiddenTokenCache struct{ svc_contracts.GeminiTokenCache }

func (privateForbiddenTokenCache) GetAccessToken(context.Context, string) (string, error) {
	panic("private token must not be read from Redis")
}

func (privateForbiddenTokenCache) SetAccessToken(context.Context, string, string, time.Duration) error {
	panic("private token must not be stored in Redis")
}

func TestPrivateResourceTokenProvidersSkipPlaintextSharedCache(t *testing.T) {
	owner := int64(7)
	cache := privateForbiddenTokenCache{}
	for _, platform := range []string{svc_contracts.PlatformOpenAI, svc_contracts.PlatformAnthropic, svc_contracts.PlatformGemini, svc_contracts.PlatformAntigravity, svc_contracts.PlatformGrok} {
		t.Run(platform, func(t *testing.T) {
			a := &svc_contracts.Account{ID: 42, OwnerUserID: &owner, Platform: platform, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Credentials: map[string]any{"access_token": "private-token", "refresh_token": "private-refresh", "expires_at": time.Now().Add(4 * time.Hour).Format(time.RFC3339), "project_id": "project", "plan_type": "free", "oauth_type": "code_assist"}}
			var token string
			var err error
			switch platform {
			case svc_contracts.PlatformOpenAI:
				token, err = svc_credentials.NewOpenAITokenProvider(nil, cache, nil).GetAccessToken(context.Background(), a)
			case svc_contracts.PlatformAnthropic:
				token, err = svc_credentials.NewClaudeTokenProvider(nil, cache, nil).GetAccessToken(context.Background(), a)
			case svc_contracts.PlatformGemini:
				token, err = svc_credentials.NewGeminiTokenProvider(nil, cache, nil).GetAccessToken(context.Background(), a)
			case svc_contracts.PlatformAntigravity:
				token, err = svc_credentials.NewAntigravityTokenProvider(nil, cache, nil).GetAccessToken(context.Background(), a)
			case svc_contracts.PlatformGrok:
				token, err = svc_credentials.NewGrokTokenProvider(nil, cache).GetAccessToken(context.Background(), a)
			}
			require.NoError(t, err)
			require.Equal(t, "private-token", token)
		})
	}
}

func TestPrivateResourceVerificationDelegatesToSharedAccountTester(t *testing.T) {
	s := newResourceServiceForTest(&privateResourceTestRepo{}, privateResourceTestEncryptor{}, &config.Config{})
	s.SetAccountTester(&svc_accounttest.AccountTestService{})
	owner := int64(7)
	a := &svc_contracts.Account{ID: 42, OwnerUserID: &owner, Platform: svc_contracts.PlatformAnthropic, Type: svc_contracts.AccountTypeOAuth, Extra: map[string]any{"synthetic_ui_test": true}}
	require.NoError(t, s.VerifyResource(context.Background(), a, "test-model"))
}
