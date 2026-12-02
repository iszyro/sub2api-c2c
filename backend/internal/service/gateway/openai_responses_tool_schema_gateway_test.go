package gateway_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	testing "testing"
)

func TestOpenAIResponsesToolSchemaPlatformGate_APIKeyAndOAuth(t *testing.T) {
	body := []byte(`{"tools":[{"type":"function","parameters":{"type":null,"pattern":"(?=drop)"}}]}`)
	for _, accountType := range []string{svc_contracts.AccountTypeAPIKey, svc_contracts.AccountTypeOAuth} {
		t.Run(accountType, func(t *testing.T) {
			normalized, changed, err := svc_gateway.NormalizeOpenAIResponsesWebSocketCompatibilityBody(body, &svc_contracts.Account{
				Platform: svc_contracts.PlatformOpenAI,
				Type:     accountType,
			}, false)
			require.NoError(t, err)
			require.True(t, changed)
			require.Equal(t, "object", gjson.GetBytes(normalized, "tools.0.parameters.type").String())
			require.False(t, gjson.GetBytes(normalized, "tools.0.parameters.pattern").Exists())
		})
	}

	normalized, changed, err := svc_gateway.NormalizeOpenAIResponsesWebSocketCompatibilityBody(body, &svc_contracts.Account{
		Platform: svc_contracts.PlatformGrok,
		Type:     svc_contracts.AccountTypeAPIKey,
	}, false)
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, string(body), string(normalized))
}
