//go:build unit

package gateway_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	http "net/http"
	httptest "net/http/httptest"
	strings "strings"
	testing "testing"
)

func TestBuildUpstreamRequestToolChangeBetas(t *testing.T) {
	const mid = "mid-conversation-tool-changes-2026-07-01"
	const inline = "inline-tools-2026-09-15"
	for _, tc := range []struct {
		name, header        string
		drop                map[string]struct{}
		wantMid, wantInline bool
	}{
		{"both", mid + "," + inline, nil, true, true},
		{"mid only", mid, nil, true, false},
		{"inline only", inline, nil, false, true},
		{"absent", "", nil, false, false},
		{"unknown", inline + "-other", nil, false, false},
		{"duplicate", inline + ", " + inline + "," + mid, nil, true, true},
		{"filter inline", mid + "," + inline, map[string]struct{}{inline: {}}, true, false},
		{"filter mid", mid + "," + inline, map[string]struct{}{mid: {}}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
			c.Request.Header.Set("anthropic-beta", tc.header+",unrelated-beta")
			if tc.drop != nil {
				c.Set(svc_gateway.BetaPolicyFilterSetKey, tc.drop)
			}
			account := &svc_contracts.Account{ID: 701, Platform: svc_contracts.PlatformAnthropic, Type: svc_contracts.AccountTypeOAuth,
				Credentials: map[string]any{"access_token": "test-token"}, Status: svc_contracts.StatusActive, Schedulable: true}
			body := []byte(`{"model":"claude-opus-5-5","max_tokens":1024,"messages":[{"role":"user","content":[{"type":"tool_addition","tool":{"type":"tool_reference","tool_name":"lookup"}},{"type":"text","text":"Use lookup"}]}]}`)
			svc := &svc_gateway.GatewayService{Cfg: &config.Config{}}
			req, _, err := svc.BuildUpstreamRequest(context.Background(), c, account, body,
				"test-token", "oauth", "claude-opus-5-5", false, true)
			require.NoError(t, err)
			out := readUpstreamBodyForTest(t, req)
			require.JSONEq(t, gjson.GetBytes(body, "messages").Raw, gjson.GetBytes(out, "messages").Raw)
			header := svc_gateway.GetHeaderRaw(req.Header, "anthropic-beta")
			require.Equal(t, tc.wantMid, svc_gateway.ContainsBetaToken(header, mid))
			require.Equal(t, tc.wantInline, svc_gateway.ContainsBetaToken(header, inline))
			require.False(t, svc_gateway.ContainsBetaToken(header, "unrelated-beta"))
			require.False(t, svc_gateway.ContainsBetaToken(header, inline+"-other"))
			require.True(t, svc_gateway.ContainsBetaToken(header, "oauth-2025-04-20"))
			if tc.wantInline {
				require.Equal(t, 1, strings.Count(header, inline))
			}
		})
	}
}
