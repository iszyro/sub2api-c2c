package gateway_test

import (
	bytes "bytes"
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	openai_compat "github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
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

func openaiPlatformDeepSeekAccount() *svc_contracts.Account {
	return &svc_contracts.Account{
		ID:       18,
		Name:     "openai-deepseek-apikey",
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Extra: map[string]any{
			openai_compat.ExtraKeyResponsesMode: string(openai_compat.ResponsesSupportModeForceChatCompletions),
		},
		Credentials: map[string]any{
			"api_key":  "sk-test",
			"base_url": svc_contracts.DefaultDeepseekBaseURL,
		},
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
	}
}

func deepSeekChatFallbackTestConfig() *config.Config {
	return &config.Config{
		Security: config.SecurityConfig{
			URLAllowlist: config.URLAllowlistConfig{
				Enabled:           false,
				AllowInsecureHTTP: true,
			},
		},
	}
}

func TestEnsureDeepSeekChatReasoningPlaceholders(t *testing.T) {
	deepSeekAccount := openaiPlatformDeepSeekAccount()
	nativeDeepSeek := &svc_contracts.Account{Platform: svc_contracts.PlatformDeepseek, Type: svc_contracts.AccountTypeAPIKey}
	otherOpenAI := &svc_contracts.Account{
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "sk-test", "base_url": "http://upstream.example"},
	}

	missing := []byte(`{"model":"deepseek-chat","messages":[{"role":"user","content":"hi"},{"role":"assistant","content":"","tool_calls":[{"id":"call_1","type":"function","function":{"name":"exec","arguments":"{}"}}]},{"role":"tool","tool_call_id":"call_1","content":"ok"}]}`)
	withPlain := []byte(`{"model":"deepseek-chat","messages":[{"role":"assistant","reasoning_content":"real thinking","content":"ok"}]}`)

	t.Run("openai_platform_deepseek_fills_empty_assistant", func(t *testing.T) {
		got := svc_gateway.EnsureDeepSeekChatReasoningPlaceholders(deepSeekAccount, missing)
		require.Equal(t, svc_gateway.DeepSeekChatReasoningPlaceholderText, gjson.GetBytes(got, "messages.1.reasoning_content").String())
		require.False(t, gjson.GetBytes(got, "messages.0.reasoning_content").Exists())
		require.False(t, gjson.GetBytes(got, "messages.2.reasoning_content").Exists())
	})

	t.Run("native_deepseek_platform_fills_empty_assistant", func(t *testing.T) {
		got := svc_gateway.EnsureDeepSeekChatReasoningPlaceholders(nativeDeepSeek, missing)
		require.Equal(t, svc_gateway.DeepSeekChatReasoningPlaceholderText, gjson.GetBytes(got, "messages.1.reasoning_content").String())
	})

	t.Run("does_not_overwrite_plaintext", func(t *testing.T) {
		got := svc_gateway.EnsureDeepSeekChatReasoningPlaceholders(deepSeekAccount, withPlain)
		require.Equal(t, "real thinking", gjson.GetBytes(got, "messages.0.reasoning_content").String())
		require.Equal(t, string(withPlain), string(got), "已有明文时必须原样返回")
	})

	t.Run("non_deepseek_upstream_unchanged", func(t *testing.T) {
		got := svc_gateway.EnsureDeepSeekChatReasoningPlaceholders(otherOpenAI, missing)
		require.Equal(t, string(missing), string(got))
		require.False(t, gjson.GetBytes(got, "messages.1.reasoning_content").Exists())
	})

	t.Run("nil_account_unchanged", func(t *testing.T) {
		got := svc_gateway.EnsureDeepSeekChatReasoningPlaceholders(nil, missing)
		require.Equal(t, string(missing), string(got))
	})
}

// OpenCode Zen / Go 把 deepseek-* 模型转发给 DeepSeek，同一条 thinking-mode 400
// 会原样回吐，占位注入必须覆盖这条链路；同账号下的非 DeepSeek 模型不受影响。
func TestEnsureDeepSeekChatReasoningPlaceholders_OpenCodeZenUpstream(t *testing.T) {
	openCodeGo := &svc_contracts.Account{
		ID:          24,
		Name:        "opencode-go",
		Platform:    svc_contracts.PlatformOpenCodeGo,
		Type:        svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "sk-test", "base_url": svc_contracts.DefaultOpenCodeGoBaseURL},
	}
	openAIViaZen := &svc_contracts.Account{
		ID:          25,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "sk-test", "base_url": svc_contracts.DefaultOpenCodeZenBaseURL},
	}
	thirdPartyDeepSeekName := &svc_contracts.Account{
		ID:          26,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "sk-test", "base_url": "http://upstream.example"},
	}

	missingFor := func(model string) []byte {
		return []byte(`{"model":"` + model + `","messages":[{"role":"user","content":"hi"},{"role":"assistant","content":"","tool_calls":[{"id":"call_1","type":"function","function":{"name":"exec","arguments":"{}"}}]},{"role":"tool","tool_call_id":"call_1","content":"ok"}]}`)
	}

	t.Run("opencode_go_deepseek_model_fills_empty_assistant", func(t *testing.T) {
		body := missingFor("deepseek-v4.1-flash")
		got := svc_gateway.EnsureDeepSeekChatReasoningPlaceholders(openCodeGo, body)
		require.Equal(t, svc_gateway.DeepSeekChatReasoningPlaceholderText, gjson.GetBytes(got, "messages.1.reasoning_content").String())
		require.False(t, gjson.GetBytes(got, "messages.0.reasoning_content").Exists())
		require.False(t, gjson.GetBytes(got, "messages.2.reasoning_content").Exists())
	})

	t.Run("opencode_go_non_deepseek_model_unchanged", func(t *testing.T) {
		body := missingFor("glm-5.3")
		got := svc_gateway.EnsureDeepSeekChatReasoningPlaceholders(openCodeGo, body)
		require.Equal(t, string(body), string(got))
	})

	t.Run("opencode_prefixed_model_id_fills_empty_assistant", func(t *testing.T) {
		body := missingFor("opencode-go/DeepSeek-V4-Pro")
		got := svc_gateway.EnsureDeepSeekChatReasoningPlaceholders(openCodeGo, body)
		require.Equal(t, svc_gateway.DeepSeekChatReasoningPlaceholderText, gjson.GetBytes(got, "messages.1.reasoning_content").String())
	})

	t.Run("openai_platform_pointed_at_zen_host_fills_empty_assistant", func(t *testing.T) {
		body := missingFor("deepseek-v4-flash")
		got := svc_gateway.EnsureDeepSeekChatReasoningPlaceholders(openAIViaZen, body)
		require.Equal(t, svc_gateway.DeepSeekChatReasoningPlaceholderText, gjson.GetBytes(got, "messages.1.reasoning_content").String())
	})

	t.Run("unrelated_upstream_with_deepseek_model_name_unchanged", func(t *testing.T) {
		body := missingFor("deepseek-v4.1-flash")
		got := svc_gateway.EnsureDeepSeekChatReasoningPlaceholders(thirdPartyDeepSeekName, body)
		require.Equal(t, string(body), string(got))
	})
}

type reasoningHitCache struct {
	stubGatewayCache
	values map[string]string
}

func (c *reasoningHitCache) GetReasoningContent(_ context.Context, itemID string) (string, error) {
	if v, ok := c.values[itemID]; ok {
		return v, nil
	}
	return "", svc_gateway.ErrReasoningContentNotFound
}

func deepSeekChatHistoryWithEncryptedReasoning() []byte {
	return []byte(`{
		"model":"gpt-5.6-sol",
		"stream":false,
		"input":[
			{"type":"reasoning","id":"item_enc1","summary":[],"encrypted_content":"opaque"},
			{"type":"function_call","call_id":"call_1","name":"exec","arguments":"{}"},
			{"type":"function_call_output","call_id":"call_1","output":"ok"},
			{"type":"message","role":"user","content":[{"type":"input_text","text":"go on"}]}
		]
	}`)
}

func newDeepSeekChatFallbackContext(t *testing.T, body []byte) *gin.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	return c
}

func newOKChatCompletionsUpstream(requestID, body string) *httpUpstreamRecorder {
	return &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}, "x-request-id": []string{requestID}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}}
}

const deepSeekChatFallbackOKBody = `{"id":"chatcmpl_ph","object":"chat.completion","model":"deepseek-chat","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":2,"total_tokens":5}}`

func TestForwardResponses_DeepSeekChatFallbackInjectsReasoningPlaceholderOnCacheMiss(t *testing.T) {
	body := deepSeekChatHistoryWithEncryptedReasoning()
	c := newDeepSeekChatFallbackContext(t, body)
	upstream := newOKChatCompletionsUpstream("rid_ds_rc_placeholder", deepSeekChatFallbackOKBody)
	svc := &svc_gateway.OpenAIGatewayService{
		Cfg:          deepSeekChatFallbackTestConfig(),
		HttpUpstream: upstream,
	}

	result, err := svc.Forward(context.Background(), c, openaiPlatformDeepSeekAccount(), body)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Contains(t, upstream.lastReq.URL.String(), "/chat/completions")
	require.Equal(t, svc_gateway.DeepSeekChatReasoningPlaceholderText, gjson.GetBytes(upstream.lastBody, "messages.0.reasoning_content").String())
	require.Equal(t, "call_1", gjson.GetBytes(upstream.lastBody, "messages.0.tool_calls.0.id").String())
}

func TestForwardResponses_DeepSeekChatFallbackKeepsCachedReasoningContent(t *testing.T) {
	body := deepSeekChatHistoryWithEncryptedReasoning()
	c := newDeepSeekChatFallbackContext(t, body)
	upstream := newOKChatCompletionsUpstream("rid_ds_rc_cached", deepSeekChatFallbackOKBody)
	svc := &svc_gateway.OpenAIGatewayService{
		Cfg:          deepSeekChatFallbackTestConfig(),
		HttpUpstream: upstream,
		Cache:        &reasoningHitCache{values: map[string]string{"item_enc1": "cached thinking"}},
	}

	result, err := svc.Forward(context.Background(), c, openaiPlatformDeepSeekAccount(), body)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, "cached thinking", gjson.GetBytes(upstream.lastBody, "messages.0.reasoning_content").String())
}

func TestForwardResponses_NonDeepSeekChatFallbackDoesNotInjectReasoningPlaceholder(t *testing.T) {
	body := deepSeekChatHistoryWithEncryptedReasoning()
	c := newDeepSeekChatFallbackContext(t, body)
	upstream := newOKChatCompletionsUpstream("rid_other_rc", deepSeekChatFallbackOKBody)
	account := &svc_contracts.Account{
		ID:       99,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Extra: map[string]any{
			openai_compat.ExtraKeyResponsesMode: string(openai_compat.ResponsesSupportModeForceChatCompletions),
		},
		Credentials: map[string]any{
			"api_key":  "sk-test",
			"base_url": "http://upstream.example",
		},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		Cfg:          deepSeekChatFallbackTestConfig(),
		HttpUpstream: upstream,
	}

	result, err := svc.Forward(context.Background(), c, account, body)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.False(t, gjson.GetBytes(upstream.lastBody, "messages.0.reasoning_content").Exists())
}
