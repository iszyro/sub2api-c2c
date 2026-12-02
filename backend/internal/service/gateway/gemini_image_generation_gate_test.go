//go:build unit

package gateway_test

import (
	bytes "bytes"
	context "context"
	json "encoding/json"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
)

func TestIsGeminiImageGenerationIntent(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		models []string
		want   bool
	}{
		{name: "pro image", models: []string{"gemini-3-pro-image"}, want: true},
		{name: "flash image preview with prefix", models: []string{"models/gemini-3.1-flash-image-preview"}, want: true},
		{name: "image generation experimental", models: []string{"gemini-2.0-flash-exp-image-generation"}, want: true},
		{name: "imageless suffix", models: []string{"gemini-3-pro-imageless"}, want: false},
		{name: "image without gemini prefix", models: []string{"unknown-image", "my-image-chat"}, want: false},
		{name: "banana alias without resolved image model", models: []string{"nano-banana-2"}, want: false},
		{name: "any resolved name", models: []string{"my-alias", "gemini-2.5-flash-image"}, want: true},
		{name: "text model", models: []string{"gemini-3.7-flash", "gemini-3.1-pro-preview"}, want: false},
		{name: "empty", models: []string{"", "  "}, want: false},
		{name: "camelCase modalities", body: `{"generationConfig":{"responseModalities":["TEXT","IMAGE"]}}`, models: []string{"gemini-3.7-flash"}, want: true},
		{name: "snake_case modalities", body: `{"generation_config":{"response_modalities":["image"]}}`, want: true},
		{name: "mixed case keys", body: `{"generationConfig":{"response_modalities":[" Image "]}}`, want: true},
		{name: "text only modalities", body: `{"generationConfig":{"responseModalities":["TEXT"]}}`, models: []string{"gemini-3.7-flash"}, want: false},
		{name: "modalities string not array", body: `{"generationConfig":{"responseModalities":"IMAGE"}}`, want: true},
		{name: "no generation config", body: `{"contents":[{"parts":[{"text":"IMAGE"}]}]}`, want: false},
		{name: "integer enum modalities", body: `{"generationConfig":{"responseModalities":[1,2]}}`, want: true},
		{name: "integer enum text only", body: `{"generationConfig":{"responseModalities":[1]}}`, want: false},
		{name: "duplicate generationConfig keys", body: `{"generationConfig":{"responseModalities":["TEXT"]},"generationConfig":{"responseModalities":["IMAGE"]}}`, want: true},
		{name: "duplicate modalities keys", body: `{"generationConfig":{"responseModalities":["TEXT"],"responseModalities":["IMAGE"]}}`, want: true},
		{name: "invalid json", body: `{"generationConfig":{"responseModalities":["IMAGE"]`, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, svc_gateway.IsGeminiImageGenerationIntent([]byte(tc.body), tc.models...))
		})
	}
}

func TestGeminiImageGenerationDenied_GroupScope(t *testing.T) {
	cases := []struct {
		name  string
		group *svc_contracts.Group
		want  bool
	}{
		{name: "ungrouped key", group: nil, want: false},
		{name: "gemini disabled", group: &svc_contracts.Group{Platform: svc_contracts.PlatformGemini}, want: true},
		{name: "antigravity disabled", group: &svc_contracts.Group{Platform: svc_contracts.PlatformAntigravity}, want: true},
		{name: "composite disabled", group: &svc_contracts.Group{Platform: svc_contracts.PlatformComposite}, want: true},
		{name: "gemini enabled", group: &svc_contracts.Group{Platform: svc_contracts.PlatformGemini, AllowImageGeneration: true}, want: false},
		{name: "anthropic group without the switch", group: &svc_contracts.Group{Platform: svc_contracts.PlatformAnthropic}, want: false},
		{name: "openai group gated elsewhere", group: &svc_contracts.Group{Platform: svc_contracts.PlatformOpenAI}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, svc_gateway.GeminiImageGenerationDenied(tc.group, nil, "gemini-3-pro-image"))
		})
	}
}

func withGeminiImageGateAPIKey(c *gin.Context, group *svc_contracts.Group) {
	c.Set("api_key", &svc_contracts.APIKey{ID: 1, Group: group})
}

func imageDisabledGroup() *svc_contracts.Group {
	return &svc_contracts.Group{ID: 10, Platform: svc_contracts.PlatformGemini, AllowImageGeneration: false}
}

func requireGeminiImagePermissionError(t *testing.T, rec *httptest.ResponseRecorder, wantGoogleStatus string) {
	t.Helper()
	require.Equal(t, http.StatusBadRequest, rec.Code)
	var payload map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
	errObj, ok := payload["error"].(map[string]any)
	require.True(t, ok, "error object: %s", rec.Body.String())
	require.Equal(t, svc_gateway.ImageGenerationPermissionMessage(), errObj["message"])
	if wantGoogleStatus != "" {
		require.Equal(t, wantGoogleStatus, errObj["status"])
	} else {
		require.Equal(t, "invalid_request_error", errObj["type"])
	}
}

func TestGeminiForwardNative_ImageGenerationDisabledGroupRejectsBeforeUpstream(t *testing.T) {
	gin.SetMode(gin.TestMode)
	textBody := []byte(`{"contents":[{"role":"user","parts":[{"text":"draw a cat"}]}]}`)
	imageModalityBody := []byte(`{"contents":[{"role":"user","parts":[{"text":"draw a cat"}]}],"generationConfig":{"responseModalities":["TEXT","IMAGE"]}}`)

	cases := []struct {
		name    string
		model   string
		mapping map[string]any
		body    []byte
	}{
		{name: "image model", model: "gemini-3-pro-image", body: textBody},
		{name: "account mapping alias to image model", model: "my-draw", mapping: map[string]any{"my-draw": "gemini-3.1-flash-image"}, body: textBody},
		{name: "text model asking for image modality", model: "gemini-3.7-flash", body: imageModalityBody},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, httpStub := newGeminiVertexAPIKeyTestService()
			c, rec := newGeminiNativeTestContext(t)
			withGeminiImageGateAPIKey(c, imageDisabledGroup())
			account := geminiVertexAPIKeyTestAccount("")
			if tc.mapping != nil {
				account.Credentials["model_mapping"] = tc.mapping
			}

			result, err := svc.ForwardNative(context.Background(), c, account, tc.model, "generateContent", false, tc.body)
			require.Error(t, err)
			require.Nil(t, result)
			require.Zero(t, httpStub.calls)
			requireGeminiImagePermissionError(t, rec, "INVALID_ARGUMENT")
		})
	}
}

func TestGeminiForwardNative_ImageGenerationGateAllowsPermittedRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{"contents":[{"role":"user","parts":[{"text":"draw a cat"}]}]}`)

	cases := []struct {
		name   string
		group  *svc_contracts.Group
		model  string
		action string
	}{
		{name: "group allows image generation", group: &svc_contracts.Group{ID: 34, Platform: svc_contracts.PlatformGemini, AllowImageGeneration: true}, model: "gemini-3-pro-image", action: "generateContent"},
		{name: "ungrouped key", group: nil, model: "gemini-3-pro-image", action: "generateContent"},
		{name: "text model in disabled group", group: imageDisabledGroup(), model: "gemini-3.7-flash", action: "generateContent"},
		{name: "countTokens on image model", group: imageDisabledGroup(), model: "gemini-3-pro-image", action: "countTokens"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, httpStub := newGeminiVertexAPIKeyTestService()
			c, rec := newGeminiNativeTestContext(t)
			withGeminiImageGateAPIKey(c, tc.group)

			_, _ = svc.ForwardNative(context.Background(), c, geminiVertexAPIKeyTestAccount(""), tc.model, tc.action, false, body)
			require.Equal(t, 1, httpStub.calls)
			require.NotEqual(t, http.StatusBadRequest, rec.Code)
		})
	}
}

func TestGeminiCompatForward_ImageGenerationDisabledGroupRejectsBeforeUpstream(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, httpStub := newGeminiVertexAPIKeyTestService()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	withGeminiImageGateAPIKey(c, imageDisabledGroup())
	body := []byte(`{"model":"gemini-3-pro-image","max_tokens":16,"messages":[{"role":"user","content":"draw a cat"}]}`)

	result, err := svc.Forward(context.Background(), c, geminiVertexAPIKeyTestAccount(""), body)
	require.Error(t, err)
	require.Nil(t, result)
	require.Zero(t, httpStub.calls)
	requireGeminiImagePermissionError(t, rec, "")
}

func TestGeminiForwardAsChatCompletions_ImageGenerationDisabledGroupRejectsBeforeUpstream(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc, httpStub := newGeminiVertexAPIKeyTestService()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	body := []byte(`{"model":"gemini-3.1-flash-image","messages":[{"role":"user","content":"draw a cat"}]}`)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
	withGeminiImageGateAPIKey(c, imageDisabledGroup())

	result, err := svc.ForwardAsChatCompletions(context.Background(), c, geminiVertexAPIKeyTestAccount(""), body)
	require.Error(t, err)
	require.Nil(t, result)
	require.Zero(t, httpStub.calls)
	requireGeminiImagePermissionError(t, rec, "")
}

func newAntigravityImageGateAccount() *svc_contracts.Account {
	account := newAntigravityCompatAccount(svc_contracts.AccountTypeOAuth)
	account.Credentials["model_mapping"] = map[string]any{
		"gemini-3-pro-image": "gemini-3-pro-image",
		"my-draw":            "gemini-3.1-flash-image",
	}
	return account
}

func TestAntigravityForwards_ImageGenerationGate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	geminiBody := []byte(`{"contents":[{"role":"user","parts":[{"text":"draw a cat"}]}]}`)
	claudeBody := []byte(`{"model":"my-draw","max_tokens":16,"stream":true,"messages":[{"role":"user","content":"draw a cat"}]}`)
	chatBody := []byte(`{"model":"gemini-3-pro-image","stream":true,"messages":[{"role":"user","content":"draw a cat"}]}`)

	forwards := []struct {
		name             string
		path             string
		body             []byte
		wantGoogleStatus string
		forward          func(*svc_gateway.AntigravityGatewayService, *gin.Context, *svc_contracts.Account) (*svc_gateway.ForwardResult, error)
	}{
		{
			name:             "ForwardGemini",
			path:             "/v1beta/models/gemini-3-pro-image:streamGenerateContent",
			body:             geminiBody,
			wantGoogleStatus: "INVALID_ARGUMENT",
			forward: func(svc *svc_gateway.AntigravityGatewayService, c *gin.Context, account *svc_contracts.Account) (*svc_gateway.ForwardResult, error) {
				return svc.ForwardGemini(context.Background(), c, account, "gemini-3-pro-image", "streamGenerateContent", true, geminiBody, false)
			},
		},
		{
			name: "Forward",
			path: "/v1/messages",
			body: claudeBody,
			forward: func(svc *svc_gateway.AntigravityGatewayService, c *gin.Context, account *svc_contracts.Account) (*svc_gateway.ForwardResult, error) {
				return svc.Forward(context.Background(), c, account, claudeBody, false)
			},
		},
		{
			name: "ForwardAsChatCompletions",
			path: "/v1/chat/completions",
			body: chatBody,
			forward: func(svc *svc_gateway.AntigravityGatewayService, c *gin.Context, account *svc_contracts.Account) (*svc_gateway.ForwardResult, error) {
				return svc.ForwardAsChatCompletions(context.Background(), c, account, chatBody, nil)
			},
		},
	}
	for _, fw := range forwards {
		t.Run(fw.name+"/disabled group rejects", func(t *testing.T) {
			upstream := &queuedHTTPUpstreamStub{}
			svc := newAntigravityCompatService(config.GatewayConfig{MaxLineSize: svc_contracts.DefaultMaxLineSize}, upstream)
			c, rec := newAntigravityCompatContext(http.MethodPost, fw.path, fw.body)
			withGeminiImageGateAPIKey(c, &svc_contracts.Group{ID: 20, Platform: svc_contracts.PlatformAntigravity, AllowImageGeneration: false})

			result, err := fw.forward(svc, c, newAntigravityImageGateAccount())
			require.Error(t, err)
			require.Nil(t, result)
			require.Zero(t, upstream.callCount)
			requireGeminiImagePermissionError(t, rec, fw.wantGoogleStatus)
		})
		t.Run(fw.name+"/enabled group reaches upstream", func(t *testing.T) {
			upstream := &queuedHTTPUpstreamStub{responses: []*http.Response{antigravityCompatSuccessResponse()}}
			svc := newAntigravityCompatService(config.GatewayConfig{MaxLineSize: svc_contracts.DefaultMaxLineSize}, upstream)
			c, rec := newAntigravityCompatContext(http.MethodPost, fw.path, fw.body)
			withGeminiImageGateAPIKey(c, &svc_contracts.Group{ID: 21, Platform: svc_contracts.PlatformAntigravity, AllowImageGeneration: true})

			_, _ = fw.forward(svc, c, newAntigravityImageGateAccount())
			require.Equal(t, 1, upstream.callCount)
			require.NotEqual(t, http.StatusBadRequest, rec.Code)
		})
	}
}
