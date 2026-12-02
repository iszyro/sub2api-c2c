package identity_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	require "github.com/stretchr/testify/require"
	io "io"
	http "net/http"
	strings "strings"
	testing "testing"
)

type privateResourceTestRepo struct {
	svc_contracts.AccountRepository
	account *svc_contracts.Account
	gets    int
}

func (r *privateResourceTestRepo) GetByID(_ context.Context, id int64) (*svc_contracts.Account, error) {
	r.gets++
	if r.account == nil || r.account.ID != id {
		return nil, svc_contracts.ErrAccountNotFound
	}
	a := *r.account
	return &a, nil
}

func (r *privateResourceTestRepo) Create(_ context.Context, a *svc_contracts.Account) error {
	a.ID = 42
	r.account = a
	return nil
}

type privateResourceTestEncryptor struct{}

func (privateResourceTestEncryptor) Encrypt(value string) (string, error) {
	return "cipher:" + value, nil
}

func (privateResourceTestEncryptor) Decrypt(value string) (string, error) {
	return strings.TrimPrefix(value, "cipher:"), nil
}

type privateResourceRoundTrip func(*http.Request) (*http.Response, error)

func (f privateResourceRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPrivateResourceCreateVerifiesAndStoresOnlyEncryptedCredential(t *testing.T) {
	repo := &privateResourceTestRepo{}
	s := newResourceServiceForTest(repo, privateResourceTestEncryptor{}, &config.Config{Totp: config.TotpConfig{EncryptionKeyConfigured: true}})
	s.Client.Transport = privateResourceRoundTrip(func(r *http.Request) (*http.Response, error) {
		require.Equal(t, "https://api.openai.com/v1/models", r.URL.String())
		require.Equal(t, "Bearer sk-private-test", r.Header.Get("Authorization"))
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"data":[{"id":"model"}]}`))}, nil
	})
	a, err := s.Create(context.Background(), 7, "My resource", "sk-private-test")
	require.NoError(t, err)
	require.EqualValues(t, 7, *a.OwnerUserID)
	require.Equal(t, []int64{11}, a.GroupIDs)
	require.NotContains(t, a.Credentials, "api_key")
	require.Contains(t, a.Credentials, svc_identity.PrivateResourceCredentialsKey)
	decoded, decodeErr := svc_identity.DecodePrivateResourceCredentials(privateResourceTestEncryptor{}, a.Credentials)
	require.NoError(t, decodeErr)
	require.Equal(t, "sk-private-test", decoded["api_key"])
	require.Equal(t, "user", a.Extra["resource_source"])
}

func TestPrivateResourceFailedVerificationDoesNotPersistOrExposeUpstreamBody(t *testing.T) {
	repo := &privateResourceTestRepo{}
	s := newResourceServiceForTest(repo, privateResourceTestEncryptor{}, &config.Config{Totp: config.TotpConfig{EncryptionKeyConfigured: true}})
	s.Client.Transport = privateResourceRoundTrip(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 401, Body: io.NopCloser(strings.NewReader("secret diagnostic"))}, nil
	})
	_, err := s.Create(context.Background(), 7, "My resource", "sk-private-test")
	require.ErrorIs(t, err, svc_contracts.ErrResourceVerification)
	require.NotContains(t, err.Error(), "secret diagnostic")
	require.Nil(t, repo.account)
}
