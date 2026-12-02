package gateway_test

import (
	bytes "bytes"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	multipart "mime/multipart"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
)

func buildImagesEditMultipartBody(t *testing.T, imageSize int) ([]byte, string, []byte) {
	t.Helper()
	image := bytes.Repeat([]byte{0xAB}, imageSize)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	require.NoError(t, writer.WriteField("model", "gpt-image-2"))
	require.NoError(t, writer.WriteField("prompt", "replace background"))
	part, err := writer.CreateFormFile("image", "source.png")
	require.NoError(t, err)
	_, err = part.Write(image)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	return body.Bytes(), writer.FormDataContentType(), image
}

func parseImagesEditMultipart(t *testing.T, body []byte, contentType string) (*svc_contracts.OpenAIImagesRequest, error) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	req := httptest.NewRequest(http.MethodPost, "/v1/images/edits", bytes.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = req
	svc := &svc_gateway.OpenAIGatewayService{}
	return svc.ParseOpenAIImagesRequest(c, body)
}

func TestParseOpenAIImagesRequest_MultipartKeepsUploadAbove20MB(t *testing.T) {
	body, contentType, image := buildImagesEditMultipartBody(t, 21<<20)

	parsed, err := parseImagesEditMultipart(t, body, contentType)
	require.NoError(t, err)
	require.Len(t, parsed.Uploads, 1)
	require.Equal(t, len(image), len(parsed.Uploads[0].Data))
	require.True(t, bytes.Equal(image, parsed.Uploads[0].Data))
}

func TestParseOpenAIImagesRequest_MultipartRejectsUploadAbovePartLimit(t *testing.T) {
	body, contentType, _ := buildImagesEditMultipartBody(t, svc_contracts.OpenAIImageMaxUploadPartSize+1)

	parsed, err := parseImagesEditMultipart(t, body, contentType)
	require.Nil(t, parsed)
	require.ErrorContains(t, err, `multipart field "image" exceeds the 50 MB per-part limit`)
}

func TestParseGrokMediaRequest_MultipartKeepsUploadAbove20MB(t *testing.T) {
	body, contentType, image := buildImagesEditMultipartBody(t, 21<<20)

	info := svc_gateway.ParseGrokMediaRequest(contentType, body)
	require.Len(t, info.Uploads, 1)
	require.Equal(t, len(image), len(info.Uploads[0].Data))
}
