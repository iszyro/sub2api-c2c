//go:build unit

package gateway_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
)

func TestDetectGeminiResponseSignal(t *testing.T) {
	prohibited := `{"candidates":[{"content":{},"finishMessage":"The model output could not be generated. This output contains sensitive words that violate Google's [Generative AI Prohibited Use policy](https://policies.google.com/terms/generative-ai/use-policy).","finishReason":"PROHIBITED_CONTENT"}],"usageMetadata":{"candidatesTokenCount":1289,"promptTokenCount":21775}}`

	tests := []struct {
		name        string
		payload     string
		wantHit     bool
		wantKind    svc_gateway.GeminiResponseSignalKind
		wantReason  string
		wantStatus  int
		wantMessage string
	}{
		{name: "empty", payload: "", wantHit: false},
		{name: "invalid json", payload: "data: {", wantHit: false},
		{name: "streaming chunk without finishReason", payload: `{"candidates":[{"content":{"parts":[{"text":"hi"}],"role":"model"}}]}`, wantHit: false},
		{name: "text mentioning error is not an envelope", payload: `{"candidates":[{"content":{"parts":[{"text":"an \"error\" happened in the story"}]}}]}`, wantHit: false},
		{name: "STOP", payload: `{"candidates":[{"content":{"parts":[{"text":"hi"}]},"finishReason":"STOP"}]}`, wantHit: false},
		{name: "MAX_TOKENS", payload: `{"candidates":[{"content":{"parts":[{"text":"hi"}]},"finishReason":"MAX_TOKENS"}]}`, wantHit: false},
		{name: "FINISH_REASON_UNSPECIFIED", payload: `{"candidates":[{"finishReason":"FINISH_REASON_UNSPECIFIED"}]}`, wantHit: false},
		{name: "OTHER is a normal stop", payload: `{"candidates":[{"content":{"parts":[{"text":"full answer"}]},"finishReason":"OTHER"}]}`, wantHit: false},
		{name: "TOO_MANY_TOOL_CALLS is a normal stop", payload: `{"candidates":[{"finishReason":"TOO_MANY_TOOL_CALLS"}]}`, wantHit: false},
		{name: "NO_IMAGE is a normal stop", payload: `{"candidates":[{"finishReason":"NO_IMAGE"}]}`, wantHit: false},
		{name: "unknown future finishReason is a normal stop", payload: `{"candidates":[{"finishReason":"SOME_NEW_REASON"}]}`, wantHit: false},
		{name: "countTokens body", payload: `{"totalTokens":12}`, wantHit: false},
		{name: "BLOCKED_REASON_UNSPECIFIED is not a block", payload: `{"promptFeedback":{"blockReason":"BLOCKED_REASON_UNSPECIFIED"}}`, wantHit: false},
		{name: "secondary candidate is ignored", payload: `{"candidates":[{"index":1,"finishReason":"SAFETY"}]}`, wantHit: false},
		{name: "error as string is not an envelope", payload: `{"error":"plain"}`, wantHit: false},
		{name: "error as number is not an envelope", payload: `{"error":123}`, wantHit: false},
		{
			name: "code assist wrapped event is unwrapped", payload: `{"response":{"candidates":[{"content":{},"finishReason":"SAFETY"}]},"traceId":"t"}`, wantHit: true,
			wantKind: svc_gateway.GeminiSignalContentFilter, wantReason: "SAFETY", wantStatus: http.StatusBadRequest,
		},
		{
			name: "PROHIBITED_CONTENT with finishMessage", payload: prohibited, wantHit: true,
			wantKind: svc_gateway.GeminiSignalContentFilter, wantReason: "PROHIBITED_CONTENT", wantStatus: http.StatusBadRequest,
			wantMessage: "Gemini content policy stop (finishReason=PROHIBITED_CONTENT): The model output could not be generated.",
		},
		{
			name: "SAFETY without finishMessage uses fallback text", payload: `{"candidates":[{"content":{},"finishReason":"SAFETY"}]}`, wantHit: true,
			wantKind: svc_gateway.GeminiSignalContentFilter, wantReason: "SAFETY", wantStatus: http.StatusBadRequest,
			wantMessage: "Gemini content policy stop (finishReason=SAFETY): Response stopped due to safety reasons.",
		},
		{
			name: "lowercase finishReason is normalized", payload: `{"candidates":[{"finishReason":"blocklist"}]}`, wantHit: true,
			wantKind: svc_gateway.GeminiSignalContentFilter, wantReason: "BLOCKLIST", wantStatus: http.StatusBadRequest,
		},
		{
			name: "explicit index 0 candidate is primary", payload: `{"candidates":[{"index":1,"finishReason":"STOP"},{"index":0,"finishReason":"SPII"}]}`, wantHit: true,
			wantKind: svc_gateway.GeminiSignalContentFilter, wantReason: "SPII", wantStatus: http.StatusBadRequest,
		},
		{
			name: "MALFORMED_FUNCTION_CALL is not a signal", payload: `{"candidates":[{"content":{},"finishReason":"MALFORMED_FUNCTION_CALL"}]}`, wantHit: false,
		},
		{
			name: "UNEXPECTED_TOOL_CALL is not a signal", payload: `{"candidates":[{"finishReason":"UNEXPECTED_TOOL_CALL"}]}`, wantHit: false,
		},
		{
			name: "promptFeedback blockReason", payload: `{"promptFeedback":{"blockReason":"PROHIBITED_CONTENT","safetyRatings":[]},"usageMetadata":{"promptTokenCount":10,"totalTokenCount":10}}`, wantHit: true,
			wantKind: svc_gateway.GeminiSignalPromptBlocked, wantReason: "PROHIBITED_CONTENT", wantStatus: http.StatusBadRequest,
			wantMessage: "Gemini content policy block (blockReason=PROHIBITED_CONTENT): prompt was blocked before generation",
		},
		{
			name: "google error envelope with numeric code", payload: `{"error":{"code":429,"message":"Resource has been exhausted (e.g. check quota).","status":"RESOURCE_EXHAUSTED"}}`, wantHit: true,
			wantKind: svc_gateway.GeminiSignalError, wantReason: "RESOURCE_EXHAUSTED", wantStatus: http.StatusTooManyRequests,
			wantMessage: "Resource has been exhausted (e.g. check quota).",
		},
		{
			name: "google error envelope without code maps status name", payload: `{"error":{"message":"Internal error encountered.","status":"INTERNAL"}}`, wantHit: true,
			wantKind: svc_gateway.GeminiSignalError, wantReason: "INTERNAL", wantStatus: http.StatusInternalServerError,
			wantMessage: "Internal error encountered.",
		},
		{
			name: "error envelope with out-of-range code maps status name", payload: `{"error":{"code":200,"message":"weird","status":"resource_exhausted"}}`, wantHit: true,
			wantKind: svc_gateway.GeminiSignalError, wantReason: "RESOURCE_EXHAUSTED", wantStatus: http.StatusTooManyRequests,
		},
		{
			name: "error envelope without status or code falls back to 502", payload: `{"error":{"message":"boom"}}`, wantHit: true,
			wantKind: svc_gateway.GeminiSignalError, wantReason: "UPSTREAM_ERROR", wantStatus: http.StatusBadGateway, wantMessage: "boom",
		},
		{
			name: "error takes precedence over finishReason", payload: `{"error":{"code":503,"status":"UNAVAILABLE","message":"busy"},"candidates":[{"finishReason":"SAFETY"}]}`, wantHit: true,
			wantKind: svc_gateway.GeminiSignalError, wantReason: "UNAVAILABLE", wantStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sig, hit := svc_gateway.DetectGeminiResponseSignal([]byte(tt.payload))
			require.Equal(t, tt.wantHit, hit)
			if !tt.wantHit {
				require.Equal(t, svc_gateway.GeminiSignalNone, sig.Kind)
				return
			}
			require.Equal(t, tt.wantKind, sig.Kind)
			require.Equal(t, tt.wantReason, sig.Reason)
			require.Equal(t, tt.wantStatus, sig.Status)
			if tt.wantMessage != "" {
				require.Contains(t, sig.Message, tt.wantMessage)
			}
			if tt.wantKind == svc_gateway.GeminiSignalError {
				require.NotEmpty(t, sig.Detail)
			} else {
				require.Empty(t, sig.Detail)
			}
		})
	}
}

func TestGeminiResponseSignalKindPrecedence(t *testing.T) {
	require.Greater(t, svc_gateway.GeminiSignalError, svc_gateway.GeminiSignalAbnormalStop)
	require.Greater(t, svc_gateway.GeminiSignalAbnormalStop, svc_gateway.GeminiSignalContentFilter)
	require.Greater(t, svc_gateway.GeminiSignalContentFilter, svc_gateway.GeminiSignalPromptBlocked)
	require.Greater(t, svc_gateway.GeminiSignalPromptBlocked, svc_gateway.GeminiSignalNone)
}

func TestDetectGeminiResponseSignalInBody(t *testing.T) {
	t.Run("json array picks the most severe element", func(t *testing.T) {
		body := `[{"candidates":[{"content":{"parts":[{"text":"a"}]}}]}
,
{"candidates":[{"content":{},"finishReason":"SAFETY"}]}
,
{"error":{"code":503,"status":"UNAVAILABLE","message":"busy"}}
]`
		sig, ok := svc_gateway.DetectGeminiResponseSignalInBody([]byte(body))
		require.True(t, ok)
		require.Equal(t, svc_gateway.GeminiSignalError, sig.Kind)
		require.Equal(t, "UNAVAILABLE", sig.Reason)
	})
	t.Run("json array without signal", func(t *testing.T) {
		_, ok := svc_gateway.DetectGeminiResponseSignalInBody([]byte(`[{"candidates":[{"content":{"parts":[{"text":"a"}]},"finishReason":"STOP"}]}]`))
		require.False(t, ok)
	})
	t.Run("code assist wrapped object is unwrapped", func(t *testing.T) {
		sig, ok := svc_gateway.DetectGeminiResponseSignalInBody([]byte(`{"response":{"candidates":[{"content":{},"finishReason":"PROHIBITED_CONTENT"}]},"traceId":"t"}`))
		require.True(t, ok)
		require.Equal(t, svc_gateway.GeminiSignalContentFilter, sig.Kind)
		require.Equal(t, "PROHIBITED_CONTENT", sig.Reason)
	})
	t.Run("plain object", func(t *testing.T) {
		sig, ok := svc_gateway.DetectGeminiResponseSignalInBody([]byte(`{"promptFeedback":{"blockReason":"SAFETY"}}`))
		require.True(t, ok)
		require.Equal(t, svc_gateway.GeminiSignalPromptBlocked, sig.Kind)
	})
	t.Run("non json", func(t *testing.T) {
		_, ok := svc_gateway.DetectGeminiResponseSignalInBody([]byte(`<html>error</html>`))
		require.False(t, ok)
	})
}

func TestIsGeminiEmptyResponseBody(t *testing.T) {
	require.True(t, svc_gateway.IsGeminiEmptyResponseBody(nil))
	require.True(t, svc_gateway.IsGeminiEmptyResponseBody([]byte("  \n")))
	require.True(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`{}`)))
	require.True(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`{"candidates":[]}`)))
	require.True(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`{"candidates":[],"usageMetadata":{"promptTokenCount":3}}`)))
	require.False(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`{"candidates":[],"promptFeedback":{"safetyRatings":[]}}`)))
	require.False(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`{"totalTokens":12}`)))
	require.False(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`{"candidates":[{"content":{"parts":[{"text":"hi"}]}}]}`)))
	require.True(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`[]`)))
	require.True(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`[{}]`)))
	require.True(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`[{"candidates":[]},{}]`)))
	require.False(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`[{"candidates":[]},{"candidates":[{"content":{}}]}]`)))
	require.False(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`[1]`)))
	require.True(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`{"response":{}}`)))
	require.True(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`{"response":{"candidates":[]},"traceId":"t"}`)))
	require.False(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`{"response":{"totalTokens":3}}`)))
	require.False(t, svc_gateway.IsGeminiEmptyResponseBody([]byte(`not json`)))
}

func TestMarkOpsStreamErrorValue_RequestScopedSkipsUpstreamSnapshot(t *testing.T) {
	gin.SetMode(gin.TestMode)
	newCtx := func() *gin.Context {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/v1beta/models/gemini-3.7-flash:generateContent", nil)
		svc_gateway.InternalSetOpsUpstreamError(c, http.StatusTooManyRequests, "earlier attempt was rate limited", "detail")
		svc_gateway.AppendOpsUpstreamError(c, svc_contracts.OpsUpstreamErrorEvent{UpstreamStatusCode: http.StatusTooManyRequests, Message: "earlier attempt was rate limited", SkipMonitoring: true})
		return c
	}

	scoped := newCtx()
	svc_gateway.MarkOpsStreamErrorValue(scoped, svc_contracts.OpsStreamError{ErrType: "invalid_request_error", Code: "SAFETY", Message: "m", IntendedStatus: http.StatusBadRequest, RequestScoped: true})
	got, ok := svc_orchestration.GetOpsStreamError(scoped)
	require.True(t, ok)
	require.Zero(t, got.UpstreamStatus)
	require.Empty(t, got.UpstreamMessage)
	require.Empty(t, got.UpstreamDetail)
	require.Nil(t, got.UpstreamErrors)
	require.False(t, got.SkipMonitoring)

	plain := newCtx()
	svc_gateway.MarkOpsStreamErrorValue(plain, svc_contracts.OpsStreamError{ErrType: "rate_limit_error", Code: "RESOURCE_EXHAUSTED", Message: "m", IntendedStatus: http.StatusTooManyRequests, CountTowardsSLA: true})
	got, ok = svc_orchestration.GetOpsStreamError(plain)
	require.True(t, ok)
	require.Equal(t, http.StatusTooManyRequests, got.UpstreamStatus)
	require.Equal(t, "earlier attempt was rate limited", got.UpstreamMessage)
	require.Len(t, got.UpstreamErrors, 1)
	require.True(t, got.SkipMonitoring)
}

func TestGeminiSSEFallbackBody(t *testing.T) {
	var fb svc_gateway.GeminiSSEFallbackBody
	fb.AddLine("")
	fb.AddLine("   ")
	fb.AddLine(": keepalive")
	require.Empty(t, fb.Bytes())
	fb.AddLine(`{"a":1}`)
	fb.AddLine("event: ping")
	require.Equal(t, "{\"a\":1}\nevent: ping\n", string(fb.Bytes()))
	require.False(t, fb.Truncated())

	var big svc_gateway.GeminiSSEFallbackBody
	big.AddLine(string(make([]byte, svc_gateway.GeminiSSEFallbackBodyLimit)))
	require.True(t, big.Truncated())
	require.Empty(t, big.Bytes())
	var nilBody *svc_gateway.GeminiSSEFallbackBody
	nilBody.AddLine("x")
	require.Nil(t, nilBody.Bytes())
	require.False(t, nilBody.Truncated())
}
