//go:build unit

package accounttest_test

import (
	json "encoding/json"
	geminicli "github.com/Wei-Shaw/sub2api/internal/pkg/geminicli"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	strings "strings"
	testing "testing"
)

func TestCreateGeminiTestPayload_ImageModel(t *testing.T) {
	t.Parallel()

	payload := svc_accounttest.CreateGeminiTestPayload("gemini-2.5-flash-image", "draw a tiny robot")

	var parsed struct {
		Contents []struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"contents"`
		GenerationConfig struct {
			ResponseModalities []string `json:"responseModalities"`
			ImageConfig        struct {
				AspectRatio string `json:"aspectRatio"`
			} `json:"imageConfig"`
		} `json:"generationConfig"`
	}

	require.NoError(t, json.Unmarshal(payload, &parsed))
	require.Len(t, parsed.Contents, 1)
	require.Len(t, parsed.Contents[0].Parts, 1)
	require.Equal(t, "draw a tiny robot", parsed.Contents[0].Parts[0].Text)
	require.Equal(t, []string{"TEXT", "IMAGE"}, parsed.GenerationConfig.ResponseModalities)
	require.Equal(t, "1:1", parsed.GenerationConfig.ImageConfig.AspectRatio)
}

func TestProcessGeminiStream_EmitsImageEvent(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	ctx, recorder := newTestContext()
	svc := &svc_accounttest.AccountTestService{}

	stream := strings.NewReader("data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"ok\"},{\"inlineData\":{\"mimeType\":\"image/png\",\"data\":\"QUJD\"}}]}}]}\n\ndata: [DONE]\n\n")

	err := svc.ProcessGeminiStream(ctx, stream)
	require.NoError(t, err)

	body := recorder.Body.String()
	require.Contains(t, body, "\"type\":\"content\"")
	require.Contains(t, body, "\"text\":\"ok\"")
	require.Contains(t, body, "\"type\":\"image\"")
	require.Contains(t, body, "\"image_url\":\"data:image/png;base64,QUJD\"")
	require.Contains(t, body, "\"mime_type\":\"image/png\"")
}

func TestGeminiDefaultTestModel(t *testing.T) {
	t.Parallel()

	googleOne := &svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"oauth_type": "google_one"}}
	require.Equal(t, geminicli.GoogleOneModels[0].ID, svc_accounttest.GeminiDefaultTestModel(googleOne))
	require.Contains(t, googleOne.GetModelMapping(), svc_accounttest.GeminiDefaultTestModel(googleOne))

	apiKey := &svc_contracts.Account{Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeAPIKey}
	require.Equal(t, geminicli.DefaultTestModel, svc_accounttest.GeminiDefaultTestModel(apiKey))
}
