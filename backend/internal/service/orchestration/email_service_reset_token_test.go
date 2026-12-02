//go:build unit

package orchestration_test

import (
	context "context"
	sha256 "crypto/sha256"
	hex "encoding/hex"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

type resetTokenCacheStub struct {
	emailCacheStub
	stored       *svc_orchestration.PasswordResetTokenData
	consumedHash string
}

func (s *resetTokenCacheStub) GetPasswordResetToken(context.Context, string) (*svc_orchestration.PasswordResetTokenData, error) {
	return s.stored, nil
}

func (s *resetTokenCacheStub) ConsumePasswordResetToken(_ context.Context, _ string, tokenHash string) (bool, error) {
	s.consumedHash = tokenHash
	if s.stored == nil || s.stored.Token != tokenHash {
		return false, nil
	}
	s.stored = nil
	return true, nil
}

func TestConsumePasswordResetToken_ComparesHashNotPlaintext(t *testing.T) {
	token := "deadbeef"
	sum := sha256.Sum256([]byte(token))
	hash := hex.EncodeToString(sum[:])
	require.Equal(t, hash, svc_orchestration.HashPasswordResetToken(token))
	require.NotEqual(t, token, svc_orchestration.HashPasswordResetToken(token))

	cache := &resetTokenCacheStub{stored: &svc_orchestration.PasswordResetTokenData{Token: hash}}
	svc := svc_orchestration.NewEmailService(nil, cache)

	require.NoError(t, svc.ConsumePasswordResetToken(context.Background(), "a@b.c", token))
	require.Equal(t, hash, cache.consumedHash)
	require.ErrorIs(t, svc.ConsumePasswordResetToken(context.Background(), "a@b.c", token), svc_identity.ErrInvalidResetToken)

	// A legacy plaintext value (issued before upgrade) no longer validates.
	cache.stored = &svc_orchestration.PasswordResetTokenData{Token: token}
	require.ErrorIs(t, svc.ConsumePasswordResetToken(context.Background(), "a@b.c", token), svc_identity.ErrInvalidResetToken)
}
