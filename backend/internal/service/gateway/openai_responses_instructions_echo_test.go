package gateway_test

import (
	bytes "bytes"
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	io "io"
	http "net/http"
	httptest "net/http/httptest"
	strings "strings"
	testing "testing"
)

const instructionsEchoMarker = "UPSTREAM-ECHOED-INSTRUCTIONS"

func instructionsEchoUpstreamSSE(echo string) string {
	return strings.Join([]string{
		`data: {"type":"response.created","response":{"id":"resp_echo","status":"in_progress","instructions":` + echo + `}}`,
		"",
		`data: {"type":"response.output_text.delta","delta":"OK"}`,
		"",
		`data: {"type":"response.completed","response":{"id":"resp_echo","status":"completed","instructions":` + echo + `,"output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"OK"}]}],"usage":{"input_tokens":11,"output_tokens":5,"total_tokens":16}}}`,
		"",
		"data: [DONE]",
		"",
	}, "\n")
}

func instructionsEchoUpstream(echo string) *httpUpstreamRecorder {
	return &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}, "x-request-id": []string{"rid_echo"}},
		Body:       io.NopCloser(strings.NewReader(instructionsEchoUpstreamSSE(echo))),
	}}
}

func instructionsEchoOAuthAccount(passthrough bool) *svc_contracts.Account {
	account := &svc_contracts.Account{
		ID: 501, Name: "oauth", Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Concurrency: 1,
		Credentials: map[string]any{"access_token": "oauth-token", "chatgpt_account_id": "chatgpt-acc"},
		Status:      svc_contracts.StatusActive, Schedulable: true, RateMultiplier: f64p(1),
	}
	if passthrough {
		account.Extra = map[string]any{"openai_passthrough": true}
	}
	return account
}

func instructionsEchoForward(t *testing.T, account *svc_contracts.Account, upstream *httpUpstreamRecorder, body string) (*svc_gateway.OpenAIForwardResult, *httptest.ResponseRecorder, error) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(nil))
	c.Request.Header.Set("User-Agent", "OpenAI/Python 2.8.0")
	svc_gateway.SetOpenAIClientTransport(c, svc_gateway.OpenAIClientTransportHTTP)
	svc := &svc_gateway.OpenAIGatewayService{Cfg: &config.Config{}, HttpUpstream: upstream}
	result, err := svc.Forward(context.Background(), c, account, []byte(body))
	return result, rec, err
}

func sseResponseInstructions(t *testing.T, body, eventType string) gjson.Result {
	t.Helper()
	for _, line := range strings.Split(body, "\n") {
		data, ok := svc_contracts.ExtractOpenAISSEDataLine(line)
		if !ok || gjson.Get(data, "type").String() != eventType {
			continue
		}
		return gjson.Get(data, "response.instructions")
	}
	t.Fatalf("event %s not found in body: %s", eventType, body)
	return gjson.Result{}
}

func TestOpenAIResponsesInstructionsEchoRestoreHelpers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tt := range []struct {
		name        string
		clientBody  string
		upstream    string
		wantRestore string
	}{
		{name: "missing then injected restores null", clientBody: `{"model":"m"}`, upstream: `{"instructions":"injected"}`, wantRestore: "null"},
		{name: "blank then injected restores blank", clientBody: `{"instructions":" "}`, upstream: `{"instructions":"injected"}`, wantRestore: `" "`},
		{name: "client text appended restores client text", clientBody: `{"instructions":"mine"}`, upstream: `{"instructions":"mine\n\nbridge"}`, wantRestore: `"mine"`},
		{name: "unchanged text keeps upstream echo", clientBody: `{"instructions":"mine"}`, upstream: `{"instructions":"mine"}`, wantRestore: ""},
		{name: "escaped spelling of same text keeps upstream echo", clientBody: `{"instructions":"a\/b"}`, upstream: `{"instructions":"a/b"}`, wantRestore: ""},
		{name: "reformatted object keeps upstream echo", clientBody: "{\"instructions\": {\n  \"k\": [1, 2]\n}}", upstream: `{"instructions":{"k":[1,2]}}`, wantRestore: ""},
		{name: "multi-line object then injected restores single line", clientBody: "{\"instructions\": [\n  {\"role\": \"developer\", \"content\": \"x\"}\n]}", upstream: `{"instructions":"injected"}`, wantRestore: `[{"role":"developer","content":"x"}]`},
		{name: "missing on both sides keeps upstream echo", clientBody: `{"model":"m"}`, upstream: `{"model":"m"}`, wantRestore: ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			svc_gateway.RememberOpenAIResponsesClientInstructions(c, []byte(tt.clientBody))
			svc_gateway.SyncOpenAIResponsesInstructionsEcho(c, []byte(tt.upstream))
			require.Equal(t, tt.wantRestore, svc_gateway.OpenAIResponsesInstructionsEchoRestoreValue(c))
		})
	}

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	event := []byte(`{"type":"response.created","response":{"id":"r","instructions":"injected"}}`)
	delta := []byte(`{"type":"response.output_text.delta","delta":"the word \"instructions\" in text"}`)
	require.Equal(t, event, svc_gateway.RestoreOpenAIResponsesInstructionsEchoInEvent(c, event), "unregistered context must not rewrite")

	svc_gateway.RememberOpenAIResponsesClientInstructions(c, []byte(`{"model":"m"}`))
	svc_gateway.SyncOpenAIResponsesInstructionsEcho(c, []byte(`{"instructions":"injected"}`))
	require.JSONEq(t, `{"type":"response.created","response":{"id":"r","instructions":null}}`, string(svc_gateway.RestoreOpenAIResponsesInstructionsEchoInEvent(c, event)))
	require.Equal(t, delta, svc_gateway.RestoreOpenAIResponsesInstructionsEchoInEvent(c, delta))
	require.JSONEq(t, `{"id":"r","instructions":null}`, string(svc_gateway.RestoreOpenAIResponsesInstructionsEchoInResponse(c, []byte(`{"id":"r","instructions":"injected"}`))))
	sseBody := "event: response.created\ndata: " + string(event) + "\n\ndata: " + string(delta) + "\n"
	restoredSSE := svc_gateway.RestoreOpenAIResponsesInstructionsEchoInSSEBody(c, sseBody)
	require.NotContains(t, restoredSSE, `"instructions":"injected"`)
	require.Contains(t, restoredSSE, `"instructions":null`)
	require.Contains(t, restoredSSE, string(delta))

	svc_gateway.RememberOpenAIResponsesClientInstructions(c, []byte(`{"model":"m"}`))
	require.Equal(t, event, svc_gateway.RestoreOpenAIResponsesInstructionsEchoInEvent(c, event), "a new attempt clears the previous restore value")
}

func TestOpenAIGatewayService_OAuthPassthrough_CodexBlankInstructionsForwardedAsIs(t *testing.T) {
	for _, raw := range []string{`""`, `" "`, `{"text":"x"}`} {
		t.Run(raw, func(t *testing.T) {
			upstream := instructionsEchoUpstream(raw)
			result, rec, err := instructionsEchoForward(t, instructionsEchoOAuthAccount(true), upstream,
				`{"model":"gpt-5.3-codex","stream":true,"instructions":`+raw+`,"input":[{"type":"message","role":"user","content":"Hi"}]}`)
			require.NoError(t, err)
			require.NotNil(t, result)
			require.Equal(t, http.StatusOK, rec.Code)
			require.JSONEq(t, raw, gjson.GetBytes(upstream.lastBody, "instructions").Raw)
			require.JSONEq(t, raw, sseResponseInstructions(t, rec.Body.String(), "response.completed").Raw)
		})
	}
}

func TestOpenAIGatewayService_OAuthPassthrough_MissingInstructionsForwardedWithoutField(t *testing.T) {
	upstream := instructionsEchoUpstream("null")
	result, rec, err := instructionsEchoForward(t, instructionsEchoOAuthAccount(true), upstream,
		`{"model":"gpt-6.1-sol","stream":true,"input":[{"type":"message","role":"user","content":"Hi"}]}`)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.False(t, gjson.GetBytes(upstream.lastBody, "instructions").Exists())
	require.Equal(t, gjson.Null, sseResponseInstructions(t, rec.Body.String(), "response.created").Type)
	require.Equal(t, gjson.Null, sseResponseInstructions(t, rec.Body.String(), "response.completed").Type)
}

func TestOpenAIGatewayService_OAuthPassthrough_InjectedCodexInstructionsEchoRestored(t *testing.T) {
	upstream := instructionsEchoUpstream(`"` + instructionsEchoMarker + `"`)
	result, rec, err := instructionsEchoForward(t, instructionsEchoOAuthAccount(true), upstream,
		`{"model":"gpt-5.3-codex","stream":true,"input":[{"type":"message","role":"user","content":"Hi"}]}`)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotEmpty(t, gjson.GetBytes(upstream.lastBody, "instructions").String())
	require.NotContains(t, rec.Body.String(), instructionsEchoMarker)
	require.Equal(t, gjson.Null, sseResponseInstructions(t, rec.Body.String(), "response.created").Type)
	require.Equal(t, gjson.Null, sseResponseInstructions(t, rec.Body.String(), "response.completed").Type)

	nonStreamUpstream := instructionsEchoUpstream(`"` + instructionsEchoMarker + `"`)
	result, rec, err = instructionsEchoForward(t, instructionsEchoOAuthAccount(true), nonStreamUpstream,
		`{"model":"gpt-5.3-codex","stream":false,"input":[{"type":"message","role":"user","content":"Hi"}]}`)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotContains(t, rec.Body.String(), instructionsEchoMarker)
	instructions := gjson.Get(rec.Body.String(), "instructions")
	require.True(t, instructions.Exists())
	require.Equal(t, gjson.Null, instructions.Type)
}

func TestOpenAIGatewayService_OAuthResponses_MultiLineInstructionsEchoKeepsSSEFraming(t *testing.T) {
	upstream := instructionsEchoUpstream(`"` + instructionsEchoMarker + `"`)
	result, rec, err := instructionsEchoForward(t, instructionsEchoOAuthAccount(false), upstream,
		"{\"model\":\"gpt-6.1-sol\",\"stream\":true,\"instructions\": [\n  {\"role\": \"developer\", \"content\": \"x\"}\n],\"input\":[{\"type\":\"message\",\"role\":\"user\",\"content\":\"Hi\"}]}")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotContains(t, rec.Body.String(), instructionsEchoMarker)
	for _, line := range strings.Split(rec.Body.String(), "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "event:") || strings.HasPrefix(line, ":") {
			continue
		}
		data, ok := svc_contracts.ExtractOpenAISSEDataLine(line)
		require.True(t, ok, "unexpected non-data line %q", line)
		if data == "[DONE]" {
			continue
		}
		require.True(t, gjson.Valid(data), "data line must stay a complete JSON document: %q", data)
	}
	require.JSONEq(t, `[{"role":"developer","content":"x"}]`, sseResponseInstructions(t, rec.Body.String(), "response.completed").Raw)
}

func TestOpenAIGatewayService_OAuthResponses_InjectedInstructionsEchoRestored(t *testing.T) {
	t.Run("stream", func(t *testing.T) {
		upstream := instructionsEchoUpstream(`"` + instructionsEchoMarker + `"`)
		result, rec, err := instructionsEchoForward(t, instructionsEchoOAuthAccount(false), upstream,
			`{"model":"gpt-6.1-sol","stream":true,"input":[{"type":"message","role":"user","content":"Hi"}]}`)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.NotEmpty(t, gjson.GetBytes(upstream.lastBody, "instructions").String())
		require.NotContains(t, rec.Body.String(), instructionsEchoMarker)
		require.Equal(t, gjson.Null, sseResponseInstructions(t, rec.Body.String(), "response.created").Type)
		require.Equal(t, gjson.Null, sseResponseInstructions(t, rec.Body.String(), "response.completed").Type)
	})

	t.Run("non-stream", func(t *testing.T) {
		upstream := instructionsEchoUpstream(`"` + instructionsEchoMarker + `"`)
		result, rec, err := instructionsEchoForward(t, instructionsEchoOAuthAccount(false), upstream,
			`{"model":"gpt-6.1-sol","stream":false,"input":[{"type":"message","role":"user","content":"Hi"}]}`)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.NotContains(t, rec.Body.String(), instructionsEchoMarker)
		instructions := gjson.Get(rec.Body.String(), "instructions")
		require.True(t, instructions.Exists())
		require.Equal(t, gjson.Null, instructions.Type)
	})

	t.Run("client instructions kept", func(t *testing.T) {
		upstream := instructionsEchoUpstream(`"client rule"`)
		result, rec, err := instructionsEchoForward(t, instructionsEchoOAuthAccount(false), upstream,
			`{"model":"gpt-6.1-sol","stream":true,"instructions":"client rule","input":[{"type":"message","role":"user","content":"Hi"}]}`)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, "client rule", gjson.GetBytes(upstream.lastBody, "instructions").String())
		require.Equal(t, "client rule", sseResponseInstructions(t, rec.Body.String(), "response.completed").String())
	})
}
