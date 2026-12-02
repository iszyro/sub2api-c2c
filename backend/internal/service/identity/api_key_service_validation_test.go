//go:build unit

package identity_test

import (
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	require "github.com/stretchr/testify/require"
	math "math"
	testing "testing"
)

func TestValidateCreateAPIKeyRequestNumericLimits(t *testing.T) {
	positiveExpiry := 1
	require.NoError(t, svc_identity.ValidateCreateAPIKeyRequest(svc_identity.CreateAPIKeyRequest{
		Quota: 1e100, RateLimit5h: 1e100, ExpiresInDays: &positiveExpiry,
	}))
	require.NoError(t, svc_identity.ValidateCreateAPIKeyRequest(svc_identity.CreateAPIKeyRequest{}))

	invalidExpiry := 0
	tests := []svc_identity.CreateAPIKeyRequest{
		{Quota: -1},
		{Quota: math.NaN()},
		{Quota: math.Inf(1)},
		{RateLimit5h: -1},
		{RateLimit1d: math.NaN()},
		{RateLimit7d: math.Inf(-1)},
		{ExpiresInDays: &invalidExpiry},
	}
	for _, req := range tests {
		require.Error(t, svc_identity.ValidateCreateAPIKeyRequest(req))
	}
}

func TestValidateUpdateAPIKeyRequestNumericLimits(t *testing.T) {
	zero, large, negative, nan, inf := 0.0, 1e100, -1.0, math.NaN(), math.Inf(1)
	require.NoError(t, svc_identity.ValidateUpdateAPIKeyRequest(svc_identity.UpdateAPIKeyRequest{Quota: &zero, RateLimit7d: &large}))

	for _, req := range []svc_identity.UpdateAPIKeyRequest{
		{Quota: &negative},
		{RateLimit5h: &nan},
		{RateLimit1d: &inf},
		{RateLimit7d: &negative},
	} {
		require.Error(t, svc_identity.ValidateUpdateAPIKeyRequest(req))
	}
}
