//go:build unit

package identity_test

import (
	context "context"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestAuthService_Register_BlacklistedEmailAliasRejected(t *testing.T) {
	repo := &userRepoStub{nextID: 9}
	svc := newAuthService(repo, map[string]string{
		svc_contracts.SettingKeyRegistrationEnabled:        "true",
		svc_contracts.SettingKeyRegistrationEmailBlacklist: `["spam.user@gmail.com"]`,
	}, nil, nil)

	_, _, err := svc.Register(context.Background(), "SpamUser+1@googlemail.com", "password")
	require.ErrorIs(t, err, svc_identity.ErrEmailBlocked)
	require.Equal(t, "EMAIL_BLOCKED", infraerrors.FromError(err).Reason)
	require.Empty(t, repo.created)
}

func TestAuthService_Register_BlacklistOverridesSuffixWhitelist(t *testing.T) {
	repo := &userRepoStub{nextID: 9}
	svc := newAuthService(repo, map[string]string{
		svc_contracts.SettingKeyRegistrationEnabled:              "true",
		svc_contracts.SettingKeyRegistrationEmailSuffixWhitelist: `["@gmail.com"]`,
		svc_contracts.SettingKeyRegistrationEmailBlacklist:       `["blocked@gmail.com"]`,
	}, nil, nil)

	_, _, err := svc.Register(context.Background(), "blocked@gmail.com", "password")
	require.ErrorIs(t, err, svc_identity.ErrEmailBlocked)
	require.Empty(t, repo.created)

	_, user, err := svc.Register(context.Background(), "allowed@gmail.com", "password")
	require.NoError(t, err)
	require.Equal(t, "allowed@gmail.com", user.Email)
}

func TestAuthService_SendVerifyCode_BlacklistedEmailRejected(t *testing.T) {
	svc := newAuthService(&userRepoStub{}, map[string]string{
		svc_contracts.SettingKeyRegistrationEnabled:        "true",
		svc_contracts.SettingKeyEmailVerifyEnabled:         "true",
		svc_contracts.SettingKeyRegistrationEmailBlacklist: `["blocked@example.com"]`,
	}, nil, nil)

	require.ErrorIs(t, svc.SendVerifyCode(context.Background(), "blocked+x@example.com"), svc_identity.ErrEmailBlocked)
	_, err := svc.SendVerifyCodeAsync(context.Background(), "blocked@example.com")
	require.ErrorIs(t, err, svc_identity.ErrEmailBlocked)
}

func TestAuthService_ValidateRegistrationEmailPolicy_BlacklistedEmailRejected(t *testing.T) {
	svc := newAuthService(&userRepoStub{}, map[string]string{
		svc_contracts.SettingKeyRegistrationEmailBlacklist: `["bind.target@gmail.com"]`,
	}, nil, nil)

	require.ErrorIs(t, svc.ValidateRegistrationEmailPolicy(context.Background(), "bindtarget@gmail.com"), svc_identity.ErrEmailBlocked)
	require.NoError(t, svc.ValidateRegistrationEmailPolicy(context.Background(), "someone@gmail.com"))
}
