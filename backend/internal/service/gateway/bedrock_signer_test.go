package gateway_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestNewBedrockSignerFromAccount_DefaultRegion(t *testing.T) {
	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformAnthropic,
		Type:     svc_contracts.AccountTypeBedrock,
		Credentials: map[string]any{
			"aws_access_key_id":     "test-akid",
			"aws_secret_access_key": "test-secret",
		},
	}

	signer, err := svc_contracts.NewBedrockSignerFromAccount(account)
	require.NoError(t, err)
	require.NotNil(t, signer)
	assert.Equal(t, svc_contracts.DefaultBedrockRegion, signer.InternalRegion)
}

func TestFilterBetaTokens(t *testing.T) {
	tokens := []string{"interleaved-thinking-2025-05-14", "tool-search-tool-2025-10-19"}
	filterSet := map[string]struct{}{
		"tool-search-tool-2025-10-19": {},
	}

	assert.Equal(t, []string{"interleaved-thinking-2025-05-14"}, svc_gateway.FilterBetaTokens(tokens, filterSet))
	assert.Equal(t, tokens, svc_gateway.FilterBetaTokens(tokens, nil))
	assert.Nil(t, svc_gateway.FilterBetaTokens(nil, filterSet))
}
