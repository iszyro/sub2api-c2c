package gateway_test

import (
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	http "net/http"
	strings "strings"
	testing "testing"
)

func TestUpstreamRequestIDFromHeaders_UnconfiguredAccountRecordsNothing(t *testing.T) {
	h := http.Header{}
	h.Set("X-Client-Request-ID", "sub2api-client")
	h.Set("X-Request-ID", "sub2api-local")
	h.Set("X-Oneapi-Request-Id", "oneapi-1")
	h.Set("Request-Id", "req_official")
	h.Set("xai-request-id", "xai-1")
	h.Set("x-goog-request-id", "goog-1")

	require.Equal(t, "", svc_gateway.UpstreamRequestIDFromHeaders(nil, h))
	for _, platform := range []string{svc_contracts.PlatformAnthropic, svc_contracts.PlatformOpenAI, svc_contracts.PlatformGemini, svc_contracts.PlatformAntigravity, svc_contracts.PlatformGrok} {
		require.Equal(t, "", svc_gateway.UpstreamRequestIDFromHeaders(&svc_contracts.Account{Platform: platform}, h), platform)
	}
	blank := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Extra: map[string]any{svc_contracts.AccountExtraUpstreamRequestIDHeader: "   "}}
	require.Equal(t, "", svc_gateway.UpstreamRequestIDFromHeaders(blank, h))
}

func TestUpstreamRequestIDFromHeaders_ReadsOnlyConfiguredHeader(t *testing.T) {
	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenAI,
		Extra:    map[string]any{svc_contracts.AccountExtraUpstreamRequestIDHeader: " x-oneapi-request-id "},
	}
	h := http.Header{}
	h.Set("X-Request-ID", "passthrough-from-real-upstream")
	require.Equal(t, "", svc_gateway.UpstreamRequestIDFromHeaders(account, h))

	h.Set("X-Oneapi-Request-Id", " oneapi-2 ")
	require.Equal(t, "oneapi-2", svc_gateway.UpstreamRequestIDFromHeaders(account, h))
	require.Equal(t, "", svc_gateway.UpstreamRequestIDFromHeaders(account, nil))

	official := &svc_contracts.Account{Platform: svc_contracts.PlatformAnthropic, Extra: map[string]any{svc_contracts.AccountExtraUpstreamRequestIDHeader: "request-id"}}
	only := http.Header{}
	only.Set("Request-Id", "req_official")
	require.Equal(t, "req_official", svc_gateway.UpstreamRequestIDFromHeaders(official, only))
}

func TestUsageUpstreamRequestIDPtr(t *testing.T) {
	account := &svc_contracts.Account{Extra: map[string]any{svc_contracts.AccountExtraUpstreamRequestIDHeader: "X-Request-ID"}}
	h := http.Header{}
	h.Set("X-Request-ID", strings.Repeat("a", 200))
	require.Nil(t, svc_gateway.UsageUpstreamRequestIDPtr(account, h, true))
	require.Nil(t, svc_gateway.UsageUpstreamRequestIDPtr(account, http.Header{}, false))
	require.Nil(t, svc_gateway.UsageUpstreamRequestIDPtr(nil, h, false))
	require.Nil(t, svc_gateway.UsageUpstreamRequestIDPtr(&svc_contracts.Account{}, h, false))

	got := svc_gateway.UsageUpstreamRequestIDPtr(account, h, false)
	require.NotNil(t, got)
	require.Len(t, *got, svc_contracts.MaxUsageUpstreamRequestIDLen)
}

func TestValidateUpstreamRequestIDHeaderExtra(t *testing.T) {
	require.NoError(t, svc_administration.ValidateUpstreamRequestIDHeaderExtra(nil))
	require.NoError(t, svc_administration.ValidateUpstreamRequestIDHeaderExtra(map[string]any{}))

	blank := map[string]any{svc_contracts.AccountExtraUpstreamRequestIDHeader: "   "}
	require.NoError(t, svc_administration.ValidateUpstreamRequestIDHeaderExtra(blank))
	_, present := blank[svc_contracts.AccountExtraUpstreamRequestIDHeader]
	require.False(t, present, "blank header name must be removed")

	valid := map[string]any{svc_contracts.AccountExtraUpstreamRequestIDHeader: " X-Oneapi-Request-Id "}
	require.NoError(t, svc_administration.ValidateUpstreamRequestIDHeaderExtra(valid))
	require.Equal(t, "X-Oneapi-Request-Id", valid[svc_contracts.AccountExtraUpstreamRequestIDHeader])

	require.Error(t, svc_administration.ValidateUpstreamRequestIDHeaderExtra(map[string]any{svc_contracts.AccountExtraUpstreamRequestIDHeader: 1}))
	require.Error(t, svc_administration.ValidateUpstreamRequestIDHeaderExtra(map[string]any{svc_contracts.AccountExtraUpstreamRequestIDHeader: "X Request Id"}))
	require.Error(t, svc_administration.ValidateUpstreamRequestIDHeaderExtra(map[string]any{svc_contracts.AccountExtraUpstreamRequestIDHeader: "X-Request-Id:"}))
	require.Error(t, svc_administration.ValidateUpstreamRequestIDHeaderExtra(map[string]any{svc_contracts.AccountExtraUpstreamRequestIDHeader: strings.Repeat("x", 65)}))
}
