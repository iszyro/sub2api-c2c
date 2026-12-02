package gateway_test

import (
	bytes "bytes"
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
)

func TestForwardOpenCodeUnsupportedModels_ChatCompletionsReturns400(t *testing.T) {
	gin.SetMode(gin.TestMode)

	account := &svc_contracts.Account{
		ID:       101,
		Platform: svc_contracts.PlatformOpenCodeGo,
		Type:     svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":      "test-key",
			"account_mode": svc_orchestration.AccountModeZen,
		},
	}

	svc := &svc_gateway.OpenAIGatewayService{
		Cfg: &config.Config{},
	}

	for _, model := range []string{"gemini-3.8-flash", "jev-1.13", "opencode/gemini-3.7-flash", "opencode-go/jev-1.13-free"} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		body := []byte(`{"model":"` + model + `","messages":[{"role":"user","content":"hello"}]}`)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))

		result, err := svc.ForwardAsChatCompletions(context.Background(), c, account, body, "", "")
		require.Nil(t, result)
		require.Error(t, err)
		require.Contains(t, err.Error(), "opencode unsupported model")

		require.Equal(t, http.StatusBadRequest, rec.Code)
		respBody := rec.Body.String()
		require.Equal(t, "invalid_request_error", gjson.Get(respBody, "error.type").String())
		require.Equal(t, "model_not_supported", gjson.Get(respBody, "error.code").String())
		require.Contains(t, gjson.Get(respBody, "error.message").String(), "not supported on OpenCode standard gateway")
	}
}

func TestForwardOpenCodeUnsupportedModels_ResponsesReturns400(t *testing.T) {
	gin.SetMode(gin.TestMode)

	account := &svc_contracts.Account{
		ID:       102,
		Platform: svc_contracts.PlatformOpenCodeGo,
		Type:     svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":      "test-key",
			"account_mode": svc_orchestration.AccountModeZen,
		},
	}

	svc := &svc_gateway.OpenAIGatewayService{
		Cfg: &config.Config{},
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	body := []byte(`{"model":"gemini-3.8-flash","input":[{"role":"user","content":"hello"}]}`)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(body))

	result, err := svc.Forward(context.Background(), c, account, body)
	require.Nil(t, result)
	require.Error(t, err)
	require.Contains(t, err.Error(), "opencode unsupported model")

	require.Equal(t, http.StatusBadRequest, rec.Code)
	respBody := rec.Body.String()
	require.Equal(t, "invalid_request_error", gjson.Get(respBody, "error.type").String())
	require.Equal(t, "model_not_supported", gjson.Get(respBody, "error.code").String())
}

func TestForwardOpenCodeUnsupportedModels_MessagesReturns400(t *testing.T) {
	gin.SetMode(gin.TestMode)

	account := &svc_contracts.Account{
		ID:       103,
		Platform: svc_contracts.PlatformOpenCodeGo,
		Type:     svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":      "test-key",
			"account_mode": svc_orchestration.AccountModeZen,
		},
	}

	svc := &svc_gateway.OpenAIGatewayService{
		Cfg: &config.Config{},
	}

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	body := []byte(`{"model":"gemini-3.8-flash","messages":[{"role":"user","content":"hello"}]}`)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(body))

	result, err := svc.ForwardAsAnthropic(context.Background(), c, account, body, "", "")
	require.Nil(t, result)
	require.Error(t, err)
	require.Contains(t, err.Error(), "opencode unsupported model")

	require.Equal(t, http.StatusBadRequest, rec.Code)
	respBody := rec.Body.String()
	require.Equal(t, "invalid_request_error", gjson.Get(respBody, "error.type").String())
	require.Contains(t, gjson.Get(respBody, "error.message").String(), "not supported on OpenCode standard gateway")
}

func TestAccountTestService_OpenCodeUnsupportedModelReturnsError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/test", nil)

	account := &svc_contracts.Account{
		ID:       104,
		Platform: svc_contracts.PlatformOpenCodeGo,
		Type:     svc_contracts.AccountTypeAPIKey,
	}

	svc := &svc_accounttest.AccountTestService{}
	err := svc.TestModelRoutedAccountConnection(c, account, "gemini-3.8-flash", "hi")
	require.Error(t, err)
	require.Contains(t, err.Error(), "not supported on OpenCode standard gateway")

	err = svc.TestModelRoutedAccountConnection(c, account, "jev-1.13", "hi")
	require.Error(t, err)
	require.Contains(t, err.Error(), "not supported on OpenCode standard gateway")
}
