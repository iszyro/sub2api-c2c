package credentials

import (
	context "context"

	errors "errors"

	http "net/http"

	strings "strings"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// setVertexGeminiAuth 给 Vertex Gemini 请求设置认证头：API Key 账号用 x-goog-api-key，
// Service Account JSON 账号用换取的 Bearer access token。
func SetVertexGeminiAuth(ctx context.Context, req *http.Request, account *svc_contracts.Account, tokenProvider *GeminiTokenProvider) error {
	if account.IsVertexAPIKey() {
		apiKey := strings.TrimSpace(account.GetCredential("api_key"))
		if apiKey == "" {
			return errors.New("vertex api_key not configured")
		}
		req.Header.Set("x-goog-api-key", apiKey)
		return nil
	}
	if tokenProvider == nil {
		return errors.New("gemini token provider not configured")
	}
	accessToken, err := tokenProvider.GetAccessToken(ctx, account)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	return nil
}
