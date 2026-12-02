package gateway_test

import (
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	httptest "net/http/httptest"
	testing "testing"
)

func TestOpenAIClientTransport_SetAndGet(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	require.Equal(t, svc_gateway.OpenAIClientTransportUnknown, svc_gateway.GetOpenAIClientTransport(c))

	svc_gateway.SetOpenAIClientTransport(c, svc_gateway.OpenAIClientTransportHTTP)
	require.Equal(t, svc_gateway.OpenAIClientTransportHTTP, svc_gateway.GetOpenAIClientTransport(c))

	svc_gateway.SetOpenAIClientTransport(c, svc_gateway.OpenAIClientTransportWS)
	require.Equal(t, svc_gateway.OpenAIClientTransportWS, svc_gateway.GetOpenAIClientTransport(c))
}

func TestOpenAIClientTransport_GetNormalizesRawContextValue(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name     string
		rawValue any
		want     svc_gateway.OpenAIClientTransport
	}{
		{
			name:     "type_value_ws",
			rawValue: svc_gateway.OpenAIClientTransportWS,
			want:     svc_gateway.OpenAIClientTransportWS,
		},
		{
			name:     "http_sse_alias",
			rawValue: "http_sse",
			want:     svc_gateway.OpenAIClientTransportHTTP,
		},
		{
			name:     "sse_alias",
			rawValue: "sSe",
			want:     svc_gateway.OpenAIClientTransportHTTP,
		},
		{
			name:     "websocket_alias",
			rawValue: "WebSocket",
			want:     svc_gateway.OpenAIClientTransportWS,
		},
		{
			name:     "invalid_string",
			rawValue: "tcp",
			want:     svc_gateway.OpenAIClientTransportUnknown,
		},
		{
			name:     "invalid_type",
			rawValue: 123,
			want:     svc_gateway.OpenAIClientTransportUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Set(svc_gateway.OpenAIClientTransportContextKey, tt.rawValue)
			require.Equal(t, tt.want, svc_gateway.GetOpenAIClientTransport(c))
		})
	}
}

func TestOpenAIClientTransport_NilAndUnknownInput(t *testing.T) {
	svc_gateway.SetOpenAIClientTransport(nil, svc_gateway.OpenAIClientTransportHTTP)
	require.Equal(t, svc_gateway.OpenAIClientTransportUnknown, svc_gateway.GetOpenAIClientTransport(nil))

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	svc_gateway.SetOpenAIClientTransport(c, svc_gateway.OpenAIClientTransportUnknown)
	_, exists := c.Get(svc_gateway.OpenAIClientTransportContextKey)
	require.False(t, exists)

	svc_gateway.SetOpenAIClientTransport(c, svc_gateway.OpenAIClientTransport("   "))
	_, exists = c.Get(svc_gateway.OpenAIClientTransportContextKey)
	require.False(t, exists)
}

func TestResolveOpenAIWSDecisionByClientTransport(t *testing.T) {
	base := svc_gateway.OpenAIWSProtocolDecision{
		Transport: svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2,
		Reason:    "ws_v2_enabled",
	}

	httpDecision := svc_gateway.ResolveOpenAIWSDecisionByClientTransport(base, svc_gateway.OpenAIClientTransportHTTP)
	require.Equal(t, svc_gateway.OpenAIUpstreamTransportHTTPSSE, httpDecision.Transport)
	require.Equal(t, "client_protocol_http", httpDecision.Reason)

	wsDecision := svc_gateway.ResolveOpenAIWSDecisionByClientTransport(base, svc_gateway.OpenAIClientTransportWS)
	require.Equal(t, base, wsDecision)

	unknownDecision := svc_gateway.ResolveOpenAIWSDecisionByClientTransport(base, svc_gateway.OpenAIClientTransportUnknown)
	require.Equal(t, base, unknownDecision)
}
