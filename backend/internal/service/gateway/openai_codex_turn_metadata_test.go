package gateway_test

import (
	json "encoding/json"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	http "net/http"
	testing "testing"
)

func TestCodexTurnMetadataRewritePreservesHeaderSafeJSON(t *testing.T) {
	account := newTestOAuthAccount(1, map[string]any{svc_orchestration.CodexFingerprintModeExtraKey: "session"})
	account.Credentials = map[string]any{"chatgpt_account_id": "test-account"}
	ids := svc_contracts.ResolveCodexFingerprintIDsFromRequest(account, http.Header{})
	require.NotNil(t, ids)

	rewriters := map[string]func(*testing.T, string) string{
		"account_header": func(t *testing.T, raw string) string {
			h := make(http.Header)
			h.Set(svc_gateway.OpenAIWSTurnMetadataHeader, raw)
			svc_gateway.ApplyCodexAccountIdentityHeaders(h, account, 77)
			return h.Get(svc_gateway.OpenAIWSTurnMetadataHeader)
		},
		"account_body_map": func(t *testing.T, raw string) string {
			cm := map[string]any{svc_gateway.OpenAIWSTurnMetadataHeader: raw}
			require.True(t, svc_gateway.ApplyCodexAccountIdentityClientMetadataMap(map[string]any{"client_metadata": cm}, account, 77))
			value, ok := cm[svc_gateway.OpenAIWSTurnMetadataHeader].(string)
			require.True(t, ok)
			return value
		},
		"account_body_raw": func(t *testing.T, raw string) string {
			body, err := json.Marshal(map[string]any{"client_metadata": map[string]any{svc_gateway.OpenAIWSTurnMetadataHeader: raw}})
			require.NoError(t, err)
			updated, changed, err := svc_gateway.ApplyCodexAccountIdentityClientMetadataRaw(body, account, 77)
			require.NoError(t, err)
			require.True(t, changed)
			return gjson.GetBytes(updated, "client_metadata."+svc_gateway.OpenAIWSTurnMetadataHeader).String()
		},
		"fingerprint_header": func(t *testing.T, raw string) string {
			h := make(http.Header)
			h.Set(svc_gateway.OpenAIWSTurnMetadataHeader, raw)
			svc_contracts.ApplyCodexFingerprintHeaders(h, ids)
			return h.Get(svc_gateway.OpenAIWSTurnMetadataHeader)
		},
		"fingerprint_body_map": func(t *testing.T, raw string) string {
			cm := map[string]any{svc_gateway.OpenAIWSTurnMetadataHeader: raw}
			require.True(t, svc_gateway.ApplyCodexFingerprintClientMetadata(map[string]any{"client_metadata": cm}, ids))
			value, ok := cm[svc_gateway.OpenAIWSTurnMetadataHeader].(string)
			require.True(t, ok)
			return value
		},
		"fingerprint_body_raw": func(t *testing.T, raw string) string {
			body, err := json.Marshal(map[string]any{"client_metadata": map[string]any{svc_gateway.OpenAIWSTurnMetadataHeader: raw}})
			require.NoError(t, err)
			updated, changed, err := svc_gateway.ApplyCodexFingerprintClientMetadataRaw(body, ids)
			require.NoError(t, err)
			require.True(t, changed)
			return gjson.GetBytes(updated, "client_metadata."+svc_gateway.OpenAIWSTurnMetadataHeader).String()
		},
	}

	for _, raw := range []string{
		`{"installation_id":"client-install","workspaces":{"C:\\work\\中文🚀":{}}}`,
		`{"installation_id":"client-install","workspaces":{"C:\\work\\中文🚀":{"label":"café"}},"literal":"\\u4e2d","quote":"\"\\","controls":"\b\f\n\r\t\u0000\u007f","timestamp":1789302780858,"enabled":true}`,
		`{"installation_id":"client-install","workspaces":{"C:\\work\\\u4e2d\u6587\ud83d\ude80":{"label":"caf\u00e9"}},"literal":"\\u4e2d","quote":"\"\\","controls":"\b\f\n\r\t\u0000\u007f","timestamp":1789302780858,"enabled":true}`,
		`{"installation_id":"client-install","workspaces":{"C:\\work\\ascii":{}},"literal":"\\u4e2d"}`,
	} {
		var original map[string]any
		require.NoError(t, json.Unmarshal([]byte(raw), &original))
		for name, rewrite := range rewriters {
			t.Run(name, func(t *testing.T) {
				updated := rewrite(t, raw)
				var decoded map[string]any
				require.NoError(t, json.Unmarshal([]byte(updated), &decoded))
				for key, value := range original {
					if key != "installation_id" {
						require.Equal(t, value, decoded[key], key)
					}
				}
				require.NotEqual(t, original["installation_id"], decoded["installation_id"])
				for _, b := range []byte(updated) {
					require.True(t, b >= 0x20 && b < 0x7f, "non-printable ASCII header byte: 0x%02x", b)
				}
			})
		}
	}
}
