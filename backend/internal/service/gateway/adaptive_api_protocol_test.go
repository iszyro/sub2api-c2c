//go:build unit

package gateway_test

import (
	bytes "bytes"
	context "context"
	errors "errors"
	openai_compat "github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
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

func adaptiveProtocolTestAccount(platform string, baseURLs map[string]any) *svc_contracts.Account {
	return &svc_contracts.Account{
		ID:          701,
		Name:        "adaptive-cn",
		Platform:    platform,
		Type:        svc_contracts.AccountTypeAPIKey,
		Concurrency: 1,
		Credentials: map[string]any{
			"api_key":       "sk-test",
			"api_protocol":  svc_contracts.APIProtocolAdaptive,
			"account_mode":  svc_orchestration.AccountModePayG,
			"api_base_urls": baseURLs,
		},
	}
}

func adaptiveProtocolTestContext(path string, body []byte) *gin.Context {
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	return c
}

type cnProtocolIngressCase struct {
	name    string
	path    string
	body    []byte
	forward func(*svc_gateway.OpenAIGatewayService, *gin.Context, *svc_contracts.Account, []byte) error
}

func cnProtocolIngressCases() []cnProtocolIngressCase {
	return []cnProtocolIngressCase{
		{
			name: "chat completions",
			path: "/v1/chat/completions",
			body: []byte(`{"model":"deepseek-chat","messages":[{"role":"user","content":"hello"}],"stream":false}`),
			forward: func(svc *svc_gateway.OpenAIGatewayService, c *gin.Context, account *svc_contracts.Account, body []byte) error {
				_, err := svc.ForwardAsChatCompletions(context.Background(), c, account, body, "", "")
				return err
			},
		},
		{
			name: "messages",
			path: "/v1/messages",
			body: []byte(`{"model":"deepseek-chat","max_tokens":32,"messages":[{"role":"user","content":"hello"}],"stream":false}`),
			forward: func(svc *svc_gateway.OpenAIGatewayService, c *gin.Context, account *svc_contracts.Account, body []byte) error {
				_, err := svc.ForwardAsAnthropic(context.Background(), c, account, body, "", "")
				return err
			},
		},
		{
			name: "responses",
			path: "/v1/responses",
			body: []byte(`{"model":"deepseek-chat","input":"hello","stream":false}`),
			forward: func(svc *svc_gateway.OpenAIGatewayService, c *gin.Context, account *svc_contracts.Account, body []byte) error {
				_, err := svc.Forward(context.Background(), c, account, body)
				return err
			},
		},
	}
}

func TestAdaptiveProtocolRoutesChatCompletionsToNativeChat(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{"model":"glm-4.7","messages":[{"role":"user","content":"hello"}],"stream":false}`)
	upstream := &httpUpstreamRecorder{err: errors.New("stop after capture")}
	svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
	account := adaptiveProtocolTestAccount(svc_contracts.PlatformZhipu, map[string]any{
		svc_contracts.APIProtocolChatCompletions: "http://chat.example",
		svc_contracts.APIProtocolAnthropic:       "http://anthropic.example",
	})

	_, err := svc.ForwardAsChatCompletions(context.Background(), adaptiveProtocolTestContext("/v1/chat/completions", body), account, body, "", "")
	require.Error(t, err)
	require.Equal(t, "http://chat.example/v1/chat/completions", upstream.lastReq.URL.String())
	require.True(t, gjson.GetBytes(upstream.lastBody, "messages").IsArray())
	require.False(t, gjson.GetBytes(upstream.lastBody, "input").Exists())
}

func TestAdaptiveProtocolRoutesResponsesShapedChatToNativeResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{"model":"deepseek-v4","input":"hello","max_output_tokens":32,"stream":false}`)
	upstream := &httpUpstreamRecorder{err: errors.New("stop after capture")}
	svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
	account := adaptiveProtocolTestAccount(svc_contracts.PlatformDeepseek, map[string]any{
		svc_contracts.APIProtocolChatCompletions: "http://chat.example",
		svc_contracts.APIProtocolAnthropic:       "http://anthropic.example",
		svc_contracts.APIProtocolResponses:       "http://responses.example",
	})

	_, err := svc.ForwardAsChatCompletions(context.Background(), adaptiveProtocolTestContext("/v1/chat/completions", body), account, body, "", "")
	require.Error(t, err)
	require.Equal(t, "http://responses.example/responses", upstream.lastReq.URL.String())
	require.True(t, gjson.GetBytes(upstream.lastBody, "input").Exists())
	require.False(t, gjson.GetBytes(upstream.lastBody, "messages").Exists())
}

func TestAdaptiveProtocolConvertsResponsesShapedChatForChatOnlyProvider(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{"model":"glm-4.7","input":"hello","max_output_tokens":32,"stream":false}`)
	upstream := &httpUpstreamRecorder{err: errors.New("stop after capture")}
	svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
	account := adaptiveProtocolTestAccount(svc_contracts.PlatformZhipu, map[string]any{
		svc_contracts.APIProtocolChatCompletions: "http://chat.example",
		svc_contracts.APIProtocolAnthropic:       "http://anthropic.example",
	})

	_, err := svc.ForwardAsChatCompletions(context.Background(), adaptiveProtocolTestContext("/v1/chat/completions", body), account, body, "", "")
	require.Error(t, err)
	require.Equal(t, "http://chat.example/v1/chat/completions", upstream.lastReq.URL.String())
	require.True(t, gjson.GetBytes(upstream.lastBody, "messages").IsArray())
	require.False(t, gjson.GetBytes(upstream.lastBody, "input").Exists())
}

func TestAdaptiveProtocolRoutesKimiResponsesShapedChatToNativeResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{"model":"k3-256k","input":"hello","max_output_tokens":32,"stream":false}`)
	upstream := &httpUpstreamRecorder{err: errors.New("stop after capture")}
	svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
	account := adaptiveProtocolTestAccount(svc_contracts.PlatformKimi, map[string]any{
		svc_contracts.APIProtocolChatCompletions: "http://chat.example",
		svc_contracts.APIProtocolAnthropic:       "http://anthropic.example",
		svc_contracts.APIProtocolResponses:       "http://responses.example/v1",
	})

	_, err := svc.ForwardAsChatCompletions(context.Background(), adaptiveProtocolTestContext("/v1/chat/completions", body), account, body, "", "")
	require.Error(t, err)
	require.Equal(t, "http://responses.example/v1/responses", upstream.lastReq.URL.String())
	require.True(t, gjson.GetBytes(upstream.lastBody, "input").Exists())
	require.False(t, gjson.GetBytes(upstream.lastBody, "messages").Exists())
}

func TestAdaptiveProtocolRoutesMessagesToNativeAnthropic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{"model":"glm-4.7","max_tokens":32,"messages":[{"role":"user","content":"hello"}],"stream":false}`)
	upstream := &httpUpstreamRecorder{err: errors.New("stop after capture")}
	svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
	account := adaptiveProtocolTestAccount(svc_contracts.PlatformZhipu, map[string]any{
		svc_contracts.APIProtocolChatCompletions: "http://chat.example",
		svc_contracts.APIProtocolAnthropic:       "http://anthropic.example",
	})

	_, err := svc.ForwardAsAnthropic(context.Background(), adaptiveProtocolTestContext("/v1/messages", body), account, body, "", "")
	require.Error(t, err)
	require.Equal(t, "http://anthropic.example/v1/messages", upstream.lastReq.URL.String())
	require.Equal(t, "glm-4.7", gjson.GetBytes(upstream.lastBody, "model").String())
}

func TestAdaptiveProtocolRoutesKimiResponsesToNativeResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{"model":"k3-256k","input":"hello","store":true,"previous_response_id":"resp_old","stream":false}`)
	upstream := &httpUpstreamRecorder{err: errors.New("stop after capture")}
	svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
	account := adaptiveProtocolTestAccount(svc_contracts.PlatformKimi, map[string]any{
		svc_contracts.APIProtocolChatCompletions: "http://chat.example",
		svc_contracts.APIProtocolAnthropic:       "http://anthropic.example",
		svc_contracts.APIProtocolResponses:       "http://responses.example/v1",
	})

	_, err := svc.Forward(context.Background(), adaptiveProtocolTestContext("/v1/responses", body), account, body)
	require.Error(t, err)
	require.Equal(t, "http://responses.example/v1/responses", upstream.lastReq.URL.String())
	require.True(t, gjson.GetBytes(upstream.lastBody, "input").Exists())
	require.False(t, gjson.GetBytes(upstream.lastBody, "messages").Exists())
	require.False(t, gjson.GetBytes(upstream.lastBody, "store").Bool())
	require.False(t, gjson.GetBytes(upstream.lastBody, "previous_response_id").Exists())
}

func TestAdaptiveProtocolRoutesKimiCodingResponsesToNativeResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{"model":"k3-256k","input":"hello","stream":false}`)
	upstream := &httpUpstreamRecorder{err: errors.New("stop after capture")}
	svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
	account := adaptiveProtocolTestAccount(svc_contracts.PlatformKimi, map[string]any{
		svc_contracts.APIProtocolChatCompletions: "https://api.kimi.com/coding/v1",
		svc_contracts.APIProtocolAnthropic:       "https://api.kimi.com/coding",
		svc_contracts.APIProtocolResponses:       "https://api.kimi.com/coding/v1",
	})
	account.Credentials["account_mode"] = svc_orchestration.AccountModeCoding

	_, err := svc.Forward(context.Background(), adaptiveProtocolTestContext("/v1/responses", body), account, body)
	require.Error(t, err)
	require.Equal(t, "https://api.kimi.com/coding/v1/responses", upstream.lastReq.URL.String())
	require.True(t, gjson.GetBytes(upstream.lastBody, "input").Exists())
}

func TestAdaptiveProtocolRoutesDeepSeekResponsesToNativeResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{"model":"deepseek-v4","input":"hello","max_output_tokens":32,"store":true,"previous_response_id":"resp_old","stream":false}`)
	upstream := &httpUpstreamRecorder{err: errors.New("stop after capture")}
	svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
	account := adaptiveProtocolTestAccount(svc_contracts.PlatformDeepseek, map[string]any{
		svc_contracts.APIProtocolChatCompletions: "http://chat.example",
		svc_contracts.APIProtocolAnthropic:       "http://anthropic.example",
		svc_contracts.APIProtocolResponses:       "http://responses.example",
	})

	_, err := svc.Forward(context.Background(), adaptiveProtocolTestContext("/v1/responses", body), account, body)
	require.Error(t, err)
	require.Equal(t, "http://responses.example/responses", upstream.lastReq.URL.String())
	require.False(t, gjson.GetBytes(upstream.lastBody, "store").Bool())
	require.False(t, gjson.GetBytes(upstream.lastBody, "previous_response_id").Exists())
	require.Equal(t, int64(32), gjson.GetBytes(upstream.lastBody, "max_output_tokens").Int())
	require.False(t, gjson.GetBytes(upstream.lastBody, "instructions").Exists())
}

func TestFixedCNChatProtocolOverridesStaleResponsesMode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range cnProtocolIngressCases() {
		t.Run(tc.name, func(t *testing.T) {
			upstream := &httpUpstreamRecorder{err: errors.New("stop after capture")}
			svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
			account := adaptiveProtocolTestAccount(svc_contracts.PlatformDeepseek, nil)
			account.Credentials["api_protocol"] = svc_contracts.APIProtocolChatCompletions
			account.Credentials["base_url"] = "http://chat.example"
			account.Extra = map[string]any{
				openai_compat.ExtraKeyResponsesMode: string(openai_compat.ResponsesSupportModeForceResponses),
			}

			err := tc.forward(svc, adaptiveProtocolTestContext(tc.path, tc.body), account, tc.body)

			require.Error(t, err)
			require.Equal(t, "http://chat.example/v1/chat/completions", upstream.lastReq.URL.String())
		})
	}
}

func TestFixedCNResponsesProtocolOverridesStaleChatMode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range cnProtocolIngressCases() {
		t.Run(tc.name, func(t *testing.T) {
			upstream := &httpUpstreamRecorder{err: errors.New("stop after capture")}
			svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
			account := adaptiveProtocolTestAccount(svc_contracts.PlatformDeepseek, nil)
			account.Credentials["api_protocol"] = svc_contracts.APIProtocolResponses
			account.Credentials["base_url"] = "http://responses.example"
			account.Extra = map[string]any{
				openai_compat.ExtraKeyResponsesMode: string(openai_compat.ResponsesSupportModeForceChatCompletions),
			}

			err := tc.forward(svc, adaptiveProtocolTestContext(tc.path, tc.body), account, tc.body)

			require.Error(t, err)
			require.Equal(t, "http://responses.example/responses", upstream.lastReq.URL.String())
		})
	}
}
