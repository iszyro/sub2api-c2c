//go:build unit

package gateway_test

import (
	context "context"
	json "encoding/json"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_credentials "github.com/Wei-Shaw/sub2api/internal/service/credentials"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	io "io"
	http "net/http"
	strings "strings"
	testing "testing"
)

func TestGeminiNativeReasoningPricingUsesExplicitForwardedLevel(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, provider := range []string{"api_key", "oauth_ai_studio", "oauth_code_assist", "antigravity"} {
		for _, stream := range []bool{false, true} {
			for _, tc := range []struct {
				name       string
				thinking   map[string]any
				wantEffort string
				multiplier float64
			}{
				{"high", map[string]any{"thinkingLevel": "high"}, "high", 2},
				{"uppercase_high", map[string]any{"thinkingLevel": "HIGH"}, "high", 2},
				{"snake_case_high", map[string]any{"thinking_level": "high"}, "high", 2},
				{"minimal", map[string]any{"thinkingLevel": "minimal"}, "minimal", 1.1},
				{"low", map[string]any{"thinkingLevel": "low"}, "low", 1.2},
				{"medium", map[string]any{"thinkingLevel": "medium"}, "medium", 1.5},
				{"missing_level", nil, "", 1},
				{"budget_only", map[string]any{"thinkingBudget": 24576}, "", 1},
				{"unspecified_level", map[string]any{"thinkingLevel": "THINKING_LEVEL_UNSPECIFIED"}, "", 1},
			} {
				mode := "buffered"
				if stream {
					mode = "streaming"
				}
				t.Run(provider+"/"+mode+"/"+tc.name, func(t *testing.T) {
					const model = "gemini-3.1-pro-high"
					request := map[string]any{
						"contents": []any{map[string]any{"role": "user", "parts": []any{map[string]string{"text": "hello"}}}},
					}
					if tc.name == "snake_case_high" {
						request["generation_config"] = map[string]any{"thinking_config": tc.thinking}
					} else if tc.thinking != nil {
						request["generationConfig"] = map[string]any{"thinkingConfig": tc.thinking}
					}
					body, err := json.Marshal(request)
					require.NoError(t, err)
					action := "generateContent"
					if stream {
						action = "streamGenerateContent"
					}
					path := "/v1beta/models/" + model + ":" + action
					c, recorder := newAntigravityCompatContext(http.MethodPost, path, body)
					responseBody := `{"candidates":[{"content":{"parts":[{"text":"ok"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":10,"candidatesTokenCount":5}}`
					wrapped := provider == "oauth_code_assist" || provider == "antigravity"
					if wrapped {
						responseBody = `{"response":` + responseBody + `}`
					}
					contentType := "application/json"
					if stream || wrapped {
						contentType = "text/event-stream"
						responseBody = "data: " + responseBody + "\n\n"
					}
					upstream := &queuedHTTPUpstreamStub{responses: []*http.Response{{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{contentType}},
						Body:       io.NopCloser(strings.NewReader(responseBody)),
					}}}
					account := geminiSignalTestAccount()
					var result *svc_gateway.ForwardResult
					if provider == "antigravity" {
						account = newAntigravityCompatAccount(svc_contracts.AccountTypeOAuth)
						svc := newAntigravityCompatService(config.GatewayConfig{}, upstream)
						result, err = svc.ForwardGemini(context.Background(), c, account, model, action, stream, body, false)
					} else {
						if provider != "api_key" {
							account.Type = svc_contracts.AccountTypeOAuth
							account.Credentials["access_token"] = "test-token"
						}
						if provider == "oauth_code_assist" {
							account.Credentials["project_id"] = "test-project"
						}
						svc := &svc_gateway.GeminiMessagesCompatService{
							HttpUpstream: upstream, Cfg: &config.Config{}, TokenProvider: &svc_credentials.GeminiTokenProvider{},
						}
						result, err = svc.ForwardNative(context.Background(), c, account, model, action, stream, body)
					}
					require.NoError(t, err)
					require.Equal(t, http.StatusOK, recorder.Code)
					require.Len(t, upstream.requestBodies, 1)
					forwardedPath := "generationConfig.thinkingConfig.thinkingLevel"
					requestedLevel, _ := tc.thinking["thinkingLevel"].(string)
					if tc.name == "snake_case_high" {
						forwardedPath = "generation_config.thinking_config.thinking_level"
						requestedLevel, _ = tc.thinking["thinking_level"].(string)
					}
					if wrapped {
						forwardedPath = "request." + forwardedPath
					}
					require.Equal(t, requestedLevel, gjson.GetBytes(upstream.requestBodies[0], forwardedPath).String())
					require.Equal(t, tc.wantEffort, svc_gateway.OptionalStringValue(result.ReasoningEffort))
					if tc.wantEffort == "" {
						require.Nil(t, result.ReasoningEffort)
					}

					usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
					userRepo := &openAIRecordUsageUserRepoStub{}
					billing := newGatewayRecordUsageServiceForTest(usageRepo, userRepo, &openAIRecordUsageSubRepoStub{})
					billing.InternalResolver = svc_gateway.NewModelPricingResolver(nil, billing.InternalBillingService)
					groupID := int64(77)
					apiKey := &svc_contracts.APIKey{ID: 10, GroupID: &groupID, Group: &svc_contracts.Group{
						ID: groupID, Platform: account.Platform, Status: svc_contracts.StatusActive, Hydrated: true, RateMultiplier: 0.5,
						ModelPricing: []svc_contracts.ChannelModelPricing{{
							Models: []string{model}, BillingMode: svc_contracts.BillingModeToken,
							InputPrice: testPtrFloat64(0.05), OutputPrice: testPtrFloat64(0.1),
							ReasoningEffortMultipliers: map[string]float64{"minimal": 1.1, "low": 1.2, "medium": 1.5, "high": 2},
						}},
					}}
					require.NoError(t, billing.RecordUsage(context.Background(), &svc_gateway.RecordUsageInput{
						Result: result, APIKey: apiKey, User: &svc_contracts.User{ID: 20}, Account: account,
					}))
					require.NotNil(t, usageRepo.lastLog)
					require.Equal(t, tc.wantEffort, svc_gateway.OptionalStringValue(usageRepo.lastLog.ReasoningEffort))
					require.InDelta(t, tc.multiplier, usageRepo.lastLog.TotalCost, 1e-12)
					require.InDelta(t, tc.multiplier*0.5, usageRepo.lastLog.ActualCost, 1e-12)
					require.InDelta(t, tc.multiplier*0.5, userRepo.lastAmount, 1e-12)
				})
			}
		}
	}
}

func TestGeminiChatCompatReasoningPricingUsesForwardedEffort(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, stream := range []bool{false, true} {
		mode := "buffered"
		if stream {
			mode = "streaming"
		}
		t.Run(mode, func(t *testing.T) {
			const model = "gemini-3.1-pro"
			body, err := json.Marshal(map[string]any{
				"model": model, "stream": stream, "reasoning_effort": "high",
				"messages": []map[string]string{{"role": "user", "content": "hello"}},
			})
			require.NoError(t, err)
			responseBody := `{"candidates":[{"content":{"parts":[{"text":"ok"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":10,"candidatesTokenCount":5}}`
			contentType := "application/json"
			if stream {
				contentType = "text/event-stream"
				responseBody = "data: " + responseBody + "\n\n"
			}
			upstream := &queuedHTTPUpstreamStub{responses: []*http.Response{{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{contentType}},
				Body:       io.NopCloser(strings.NewReader(responseBody)),
			}}}
			svc := &svc_gateway.GeminiMessagesCompatService{HttpUpstream: upstream, Cfg: &config.Config{}}
			c, recorder := newAntigravityCompatContext(http.MethodPost, "/v1/chat/completions", body)
			result, err := svc.ForwardAsChatCompletions(context.Background(), c, geminiSignalTestAccount(), body)
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, recorder.Code)
			require.Len(t, upstream.requestBodies, 1)
			require.Equal(t, "high", gjson.GetBytes(upstream.requestBodies[0], "generationConfig.thinkingConfig.thinkingLevel").String())
			require.Equal(t, stream, gjson.GetBytes(upstream.requestBodies[0], "generationConfig.thinkingConfig.includeThoughts").Bool())
			require.Equal(t, "high", svc_gateway.OptionalStringValue(result.ReasoningEffort))

			billing := svc_orchestration.NewBillingService(&config.Config{}, nil)
			cost, err := billing.CalculateTokenCostForRequest(svc_gateway.TokenCostRequest{
				Ctx: context.Background(), Model: model,
				Group: &svc_contracts.Group{ID: 77, Platform: svc_contracts.PlatformGemini, ModelPricing: []svc_contracts.ChannelModelPricing{{
					Models: []string{model}, BillingMode: svc_contracts.BillingModeToken,
					InputPrice: testPtrFloat64(0.05), OutputPrice: testPtrFloat64(0.1),
					ReasoningEffortMultipliers: map[string]float64{"high": 2},
				}}},
				Tokens:          svc_gateway.UsageTokens{InputTokens: result.Usage.InputTokens, OutputTokens: result.Usage.OutputTokens},
				ReasoningEffort: svc_gateway.OptionalStringValue(result.ReasoningEffort), RateMultiplier: 1,
				Resolver: svc_gateway.NewModelPricingResolver(nil, billing),
			})
			require.NoError(t, err)
			require.InDelta(t, 2, cost.TotalCost, 1e-12)
		})
	}
}
