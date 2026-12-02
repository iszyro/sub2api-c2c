//go:build unit

package gateway_test

import (
	context "context"
	errors "errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
)

// Scenario: OAuth / setup-token 凭据只能走签发方协议，API Key 与其他凭据类型不受限
func TestAnthropicMessagesCredentialAllowed(t *testing.T) {
	cases := []struct {
		platform string
		typ      string
		allowed  bool
	}{
		{svc_contracts.PlatformAnthropic, svc_contracts.AccountTypeOAuth, true},
		{svc_contracts.PlatformAnthropic, svc_contracts.AccountTypeSetupToken, true},
		{svc_contracts.PlatformAnthropic, svc_contracts.AccountTypeServiceAccount, true},
		{svc_contracts.PlatformAnthropic, svc_contracts.AccountTypeBedrock, true},
		{svc_contracts.PlatformTypeSafe, svc_contracts.AccountTypeOAuth, true},
		{svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeAPIKey, true},
		{svc_contracts.PlatformDeepseek, svc_contracts.AccountTypeAPIKey, true},
		{svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeOAuth, false},
		{svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeSetupToken, false},
		{svc_contracts.PlatformGrok, svc_contracts.AccountTypeOAuth, false},
		{svc_contracts.PlatformGemini, svc_contracts.AccountTypeOAuth, false},
		{svc_contracts.PlatformAntigravity, svc_contracts.AccountTypeOAuth, false},
	}
	for _, tc := range cases {
		allowed := svc_gateway.AnthropicMessagesCredentialAllowed(&svc_contracts.Account{ID: 1, Platform: tc.platform, Type: tc.typ})
		require.Equal(t, tc.allowed, allowed, "%s/%s", tc.platform, tc.typ)
	}
}

// Scenario: 回归 —— OpenAI OAuth 账号误入 Anthropic 管线时，在构建请求前即被拒绝
// （ChatGPT token 不会发往 api.anthropic.com），且只让 handler 换号、不处罚账号
func TestGatewayBuildUpstreamRequestRejectsForeignOAuthWithoutPenalty(t *testing.T) {
	account := &svc_contracts.Account{ID: 25, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	body := []byte(`{"model":"gpt-6-astra","messages":[]}`)

	req, _, err := (&svc_gateway.GatewayService{}).BuildUpstreamRequest(context.Background(), nil, account, body, "chatgpt-token", "oauth", "gpt-6-astra", true, false)
	require.Nil(t, req)

	var failoverErr *svc_gateway.UpstreamFailoverError
	require.True(t, errors.As(err, &failoverErr))
	require.True(t, failoverErr.ShouldRetryNextAccount())
	require.False(t, failoverErr.RetryableOnSameAccount, "same-account retry would end in temp-unschedulable")
	require.False(t, failoverErr.IsCredentialFailure())
	require.Equal(t, svc_gateway.AnthropicMessagesForeignOAuthReason, failoverErr.Reason)
}

// Scenario: count_tokens 对不匹配凭据按「平台不支持」返回 404，不取 token、不出站
func TestForwardCountTokensRejectsForeignOAuthAsUnsupported(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages/count_tokens", nil)

	account := &svc_contracts.Account{ID: 25, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	parsed := &svc_contracts.ParsedRequest{Model: "gpt-6-astra", Body: svc_gateway.NewRequestBodyRef([]byte(`{"model":"gpt-6-astra","messages":[]}`))}

	err := (&svc_gateway.GatewayService{}).ForwardCountTokens(context.Background(), c, account, parsed)

	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, w.Code)
}
