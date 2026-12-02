package orchestration_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	httptest "net/http/httptest"
	strings "strings"
	testing "testing"
)

func TestSafeUpstreamURL(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"strips query", "https://api.anthropic.com/v1/messages?beta=true", "https://api.anthropic.com/v1/messages"},
		{"strips fragment", "https://api.openai.com/v1/responses#frag", "https://api.openai.com/v1/responses"},
		{"strips both", "https://host/path?token=secret#x", "https://host/path"},
		{"no query or fragment", "https://host/path", "https://host/path"},
		{"empty string", "", ""},
		{"whitespace only", "  ", ""},
		{"query before fragment", "https://h/p?a=1#f", "https://h/p"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, svc_gateway.SafeUpstreamURL(tt.input))
		})
	}
}

func TestOpsUpstreamErrorEventKeepsExplicitProxySnapshotPerAttempt(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	oldProxyID := int64(10060)
	oldProxy := &svc_contracts.Proxy{
		ID:       oldProxyID,
		Name:     "wldsg82-ipv6-10060",
		Protocol: "socks5",
		Host:     "old-proxy.example",
		Username: "proxy-user",
		Password: "proxy-secret",
	}
	oldAccount := &svc_contracts.Account{
		ID:       11,
		Name:     "old-account",
		Platform: svc_contracts.PlatformOpenAI,
		ProxyID:  &oldProxyID,
		Proxy:    oldProxy,
	}
	svc_gateway.AppendOpsUpstreamError(c, svc_contracts.OpsUpstreamErrorEvent{
		AccountID: oldAccount.ID,
		ProxyID:   svc_gateway.OpsUpstreamProxyID(oldAccount),
		ProxyName: svc_gateway.OpsUpstreamProxyName(oldAccount),
		Kind:      "retry",
	})

	newProxyID := int64(8001)
	newAccount := &svc_contracts.Account{
		ID:       12,
		Name:     "new-account",
		Platform: svc_contracts.PlatformOpenAI,
		ProxyID:  &newProxyID,
		Proxy:    &svc_contracts.Proxy{ID: newProxyID, Name: "oxylabs-uk-8001"},
	}
	svc_gateway.AppendOpsUpstreamError(c, svc_contracts.OpsUpstreamErrorEvent{
		AccountID: newAccount.ID,
		ProxyID:   svc_gateway.OpsUpstreamProxyID(newAccount),
		ProxyName: svc_gateway.OpsUpstreamProxyName(newAccount),
		Kind:      "failover",
	})

	// Mutating the selected account after both attempts must not rewrite history.
	oldProxy.Name = "mutated-current-proxy"
	oldAccount.ProxyID = &newProxyID
	oldAccount.Proxy = newAccount.Proxy

	raw, ok := c.Get(svc_orchestration.OpsUpstreamErrorsKey)
	require.True(t, ok)
	events, ok := raw.([]*svc_contracts.OpsUpstreamErrorEvent)
	require.True(t, ok)
	require.Len(t, events, 2)

	require.Equal(t, int64(10060), *events[0].ProxyID)
	require.Equal(t, "wldsg82-ipv6-10060", events[0].ProxyName)

	require.Equal(t, int64(8001), *events[1].ProxyID)
	require.Equal(t, "oxylabs-uk-8001", events[1].ProxyName)

	encoded := svc_orchestration.MarshalOpsUpstreamErrors(events)
	require.NotNil(t, encoded)
	require.NotContains(t, *encoded, "old-proxy.example")
	require.NotContains(t, *encoded, "proxy-user")
	require.NotContains(t, *encoded, "proxy-secret")
}

func TestOpsUpstreamProxyFieldAccessors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	boundID := int64(7)
	backupID := int64(8)
	tests := []struct {
		name     string
		account  *svc_contracts.Account
		wantID   *int64
		wantName string
	}{
		{
			name:     "actual proxy object is authoritative",
			account:  &svc_contracts.Account{ProxyID: &boundID, Proxy: &svc_contracts.Proxy{ID: backupID, Name: "backup-uk"}},
			wantID:   &backupID,
			wantName: "backup-uk",
		},
		{
			name:     "proxy object without binding id is not a configured route",
			account:  &svc_contracts.Account{Proxy: &svc_contracts.Proxy{ID: backupID, Name: "hydrated-proxy"}},
			wantName: svc_orchestration.OpsProxyNameDirect,
		},
		{
			name:     "hydrated proxy without durable id is unknown, never id=null plus a real name",
			account:  &svc_contracts.Account{ProxyID: &boundID, Proxy: &svc_contracts.Proxy{Name: "transient-proxy"}},
			wantName: svc_gateway.OpsProxyNameUnknown,
		},
		{
			name:     "blank proxy name gets the unnamed placeholder",
			account:  &svc_contracts.Account{ProxyID: &boundID, Proxy: &svc_contracts.Proxy{ID: boundID, Name: "   "}},
			wantID:   &boundID,
			wantName: svc_orchestration.OpsProxyNameUnnamed,
		},
		{
			name:     "account has no proxy",
			account:  &svc_contracts.Account{},
			wantName: svc_orchestration.OpsProxyNameDirect,
		},
		{
			name:     "configured proxy was not hydrated and transport is direct",
			account:  &svc_contracts.Account{ProxyID: &backupID},
			wantName: svc_orchestration.OpsProxyNameDirect,
		},
		{
			name:     "missing attempt account",
			account:  nil,
			wantName: svc_gateway.OpsProxyNameUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			svc_gateway.AppendOpsUpstreamError(c, svc_contracts.OpsUpstreamErrorEvent{
				ProxyID:   svc_gateway.OpsUpstreamProxyID(tt.account),
				ProxyName: svc_gateway.OpsUpstreamProxyName(tt.account),
				Kind:      "request_error",
			})
			raw, ok := c.Get(svc_orchestration.OpsUpstreamErrorsKey)
			require.True(t, ok)
			events, ok := raw.([]*svc_contracts.OpsUpstreamErrorEvent)
			require.True(t, ok)
			require.Len(t, events, 1)
			event := events[0]
			if tt.wantID == nil {
				require.Nil(t, event.ProxyID)
			} else {
				require.NotNil(t, event.ProxyID)
				require.Equal(t, *tt.wantID, *event.ProxyID)
			}
			require.Equal(t, tt.wantName, event.ProxyName)
		})
	}
}

func TestOpsUpstreamErrorEventRetryKeepsExplicitAttemptProxy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	proxyID := int64(10060)
	account := &svc_contracts.Account{ProxyID: &proxyID, Proxy: &svc_contracts.Proxy{ID: proxyID, Name: "retry-proxy"}}

	svc_gateway.AppendOpsUpstreamError(c, svc_contracts.OpsUpstreamErrorEvent{
		ProxyID:   svc_gateway.OpsUpstreamProxyID(account),
		ProxyName: svc_gateway.OpsUpstreamProxyName(account),
		Kind:      "retry",
	})
	svc_gateway.AppendOpsUpstreamError(c, svc_contracts.OpsUpstreamErrorEvent{
		ProxyID:   svc_gateway.OpsUpstreamProxyID(account),
		ProxyName: svc_gateway.OpsUpstreamProxyName(account),
		Kind:      "retry_exhausted",
	})

	raw, ok := c.Get(svc_orchestration.OpsUpstreamErrorsKey)
	require.True(t, ok)
	events, ok := raw.([]*svc_contracts.OpsUpstreamErrorEvent)
	require.True(t, ok)
	require.Len(t, events, 2)
	for _, event := range events {
		require.NotNil(t, event.ProxyID)
		require.Equal(t, proxyID, *event.ProxyID)
		require.Equal(t, "retry-proxy", event.ProxyName)
	}
}

func TestNormalizeOpsUpstreamProxyAttributionEnforcesSentinelInvariant(t *testing.T) {
	positive := int64(7)
	zero := int64(0)
	tests := []struct {
		name     string
		in       svc_contracts.OpsUpstreamErrorEvent
		wantID   *int64
		wantName string
	}{
		{name: "id with name kept", in: svc_contracts.OpsUpstreamErrorEvent{ProxyID: &positive, ProxyName: "eu-1"}, wantID: &positive, wantName: "eu-1"},
		{name: "id without name gets placeholder", in: svc_contracts.OpsUpstreamErrorEvent{ProxyID: &positive}, wantID: &positive, wantName: svc_orchestration.OpsProxyNameUnnamed},
		{name: "null id with real name collapses to unknown", in: svc_contracts.OpsUpstreamErrorEvent{ProxyName: "eu-1"}, wantName: svc_gateway.OpsProxyNameUnknown},
		{name: "zero id with real name collapses to unknown", in: svc_contracts.OpsUpstreamErrorEvent{ProxyID: &zero, ProxyName: "eu-1"}, wantName: svc_gateway.OpsProxyNameUnknown},
		{name: "explicit direct preserved", in: svc_contracts.OpsUpstreamErrorEvent{ProxyName: svc_orchestration.OpsProxyNameDirect}, wantName: svc_orchestration.OpsProxyNameDirect},
		{name: "empty is unknown", in: svc_contracts.OpsUpstreamErrorEvent{}, wantName: svc_gateway.OpsProxyNameUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ev := tt.in
			svc_orchestration.NormalizeOpsUpstreamProxyAttribution(&ev)
			if tt.wantID == nil {
				require.Nil(t, ev.ProxyID)
			} else {
				require.NotNil(t, ev.ProxyID)
				require.Equal(t, *tt.wantID, *ev.ProxyID)
			}
			require.Equal(t, tt.wantName, ev.ProxyName)
		})
	}
}

func TestNormalizeOpsUpstreamErrorsJSONPreservesUnknownKeysAndOrder(t *testing.T) {
	// A legacy row written by an older struct version: it carries a key the
	// current struct no longer has, and mixes explicit/legacy attribution.
	raw := `[` +
		`{"at_unix_ms":1,"account_id":42,"upstream_request_body":"legacy-only-key","kind":"http_error"},` +
		`{"at_unix_ms":2,"proxy_id":null,"proxy_name":"direct/no_proxy","kind":"request_error"},` +
		`{"at_unix_ms":3,"proxy_id":9,"proxy_name":"eu-9","kind":"failover"},` +
		`{"at_unix_ms":4,"proxy_id":0,"proxy_name":"stale-name","kind":"retry"},` +
		`{"at_unix_ms":5,"proxy_id":11,"proxy_name":"","kind":"retry"}` +
		`]`

	out, err := svc_orchestration.NormalizeOpsUpstreamErrorsJSON(raw)
	require.NoError(t, err)

	// Legacy-only key and original key order survive.
	require.Contains(t, out, `"upstream_request_body":"legacy-only-key"`)
	require.True(t, strings.Index(out, `"at_unix_ms":1`) < strings.Index(out, `"account_id":42`))

	events, err := svc_orchestration.ParseOpsUpstreamErrors(out)
	require.NoError(t, err)
	require.Len(t, events, 5)
	require.Nil(t, events[0].ProxyID)
	require.Equal(t, svc_gateway.OpsProxyNameUnknown, events[0].ProxyName)
	require.Nil(t, events[1].ProxyID)
	require.Equal(t, svc_orchestration.OpsProxyNameDirect, events[1].ProxyName)
	require.NotNil(t, events[2].ProxyID)
	require.Equal(t, int64(9), *events[2].ProxyID)
	require.Equal(t, "eu-9", events[2].ProxyName)
	require.Nil(t, events[3].ProxyID)
	require.Equal(t, svc_gateway.OpsProxyNameUnknown, events[3].ProxyName)
	require.NotNil(t, events[4].ProxyID)
	require.Equal(t, svc_orchestration.OpsProxyNameUnnamed, events[4].ProxyName)

	// Already-normalized input is returned byte-for-byte.
	again, err := svc_orchestration.NormalizeOpsUpstreamErrorsJSON(out)
	require.NoError(t, err)
	require.Equal(t, out, again)

	_, err = svc_orchestration.NormalizeOpsUpstreamErrorsJSON(`{"not":"an array"}`)
	require.Error(t, err)
	_, err = svc_orchestration.NormalizeOpsUpstreamErrorsJSON(`[not json`)
	require.Error(t, err)
}

func TestParseOpsUpstreamErrorsMarksLegacyProxyAttributionUnknown(t *testing.T) {
	events, err := svc_orchestration.ParseOpsUpstreamErrors(`[{"account_id":42,"account_name":"legacy","kind":"http_error"}]`)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Nil(t, events[0].ProxyID)
	require.Equal(t, svc_gateway.OpsProxyNameUnknown, events[0].ProxyName)
}

func TestParseOpsUpstreamErrorsPreservesExplicitDirectAttribution(t *testing.T) {
	events, err := svc_orchestration.ParseOpsUpstreamErrors(`[{"proxy_id":null,"proxy_name":"direct/no_proxy","kind":"request_error"}]`)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Nil(t, events[0].ProxyID)
	require.Equal(t, svc_orchestration.OpsProxyNameDirect, events[0].ProxyName)
}

func TestOpsServiceGetErrorLogByIDNormalizesLegacyProxyAttribution(t *testing.T) {
	repo := &opsRepoMock{
		GetErrorLogByIDFn: func(context.Context, int64) (*svc_orchestration.OpsErrorLogDetail, error) {
			return &svc_orchestration.OpsErrorLogDetail{UpstreamErrors: `[{"account_id":42,"kind":"http_error"}]`}, nil
		},
	}
	svc := svc_gateway.NewOpsService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)

	detail, err := svc.GetErrorLogByID(context.Background(), 1)
	require.NoError(t, err)
	require.NotNil(t, detail)
	require.Contains(t, detail.UpstreamErrors, `"proxy_name":"unknown"`)
	require.Contains(t, detail.UpstreamErrors, `"proxy_id":null`)
	require.NotContains(t, detail.UpstreamErrors, `"proxy_mode"`)
	require.NotContains(t, detail.UpstreamErrors, `"proxy_source"`)
	require.NotContains(t, detail.UpstreamErrors, `"proxy_fallback"`)
}
