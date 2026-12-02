//go:build unit

package contracts_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestNormalizeAccountConcurrencyDefaultsInvalidGrokOAuthToOne(t *testing.T) {
	require.Equal(t, 1, svc_contracts.NormalizeAccountConcurrency(svc_contracts.PlatformGrok, svc_contracts.AccountTypeOAuth, 0))
	require.Equal(t, 1, svc_contracts.NormalizeAccountConcurrency(svc_contracts.PlatformGrok, svc_contracts.AccountTypeOAuth, -5))
}

func TestNormalizeAccountConcurrencyPreservesExplicitValues(t *testing.T) {
	require.Equal(t, 50, svc_contracts.NormalizeAccountConcurrency(svc_contracts.PlatformGrok, svc_contracts.AccountTypeOAuth, 50))
	require.Equal(t, 2, svc_contracts.NormalizeAccountConcurrency(svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeOAuth, 2))
	require.Equal(t, 2, svc_contracts.NormalizeAccountConcurrency(svc_contracts.PlatformGrok, svc_contracts.AccountTypeAPIKey, 2))
}
