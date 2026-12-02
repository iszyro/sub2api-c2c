//go:build unit

package gateway_test

import (
	context "context"
	json "encoding/json"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	io "io"
	http "net/http"
	httptest "net/http/httptest"
	strings "strings"
	testing "testing"
)

func TestGatewayAnthropicCompatReasoningPricingUsesForwardedEffort(t *testing.T) {
	gin.SetMode(gin.TestMode)
	endpoints := []struct {
		name string
		path string
		call func(*svc_gateway.GatewayService, context.Context, *gin.Context, *svc_contracts.Account, []byte) (*svc_gateway.ForwardResult, error)
	}{
		{"chat_completions", "/v1/chat/completions", func(s *svc_gateway.GatewayService, ctx context.Context, c *gin.Context, account *svc_contracts.Account, body []byte) (*svc_gateway.ForwardResult, error) {
			return s.ForwardAsChatCompletions(ctx, c, account, body, nil)
		}},
		{"responses", "/v1/responses", func(s *svc_gateway.GatewayService, ctx context.Context, c *gin.Context, account *svc_contracts.Account, body []byte) (*svc_gateway.ForwardResult, error) {
			return s.ForwardAsResponses(ctx, c, account, body, nil)
		}},
	}
	for _, endpoint := range endpoints {
		for _, stream := range []bool{false, true} {
			for _, tc := range []struct {
				name       string
				model      string
				effort     string
				thinking   string
				wantEffort string
				multiplier float64
			}{
				{"xhigh_converts_to_max", "claude-fable-5-1", "xhigh", "", "max", 3},
				{"native_max", "claude-fable-5-1", "max", "", "max", 3},
				{"missing_effort", "kimi-k3", "", "", "", 1},
				{"disabled_thinking", "kimi-k3", "", "disabled", "", 1},
				{"unforwarded_thinking", "kimi-k3", "", "enabled", "", 1},
			} {
				mode := "buffered"
				if stream {
					mode = "streaming"
				}
				t.Run(endpoint.name+"/"+mode+"/"+tc.name, func(t *testing.T) {
					request := map[string]any{"model": tc.model, "stream": stream}
					if endpoint.name == "chat_completions" {
						request["messages"] = []map[string]string{{"role": "user", "content": "hello"}}
						if tc.effort != "" {
							request["reasoning_effort"] = tc.effort
						}
					} else {
						request["input"] = "hello"
						if tc.effort != "" {
							request["reasoning"] = map[string]string{"effort": tc.effort}
						}
					}
					if tc.thinking != "" {
						request["thinking"] = map[string]string{"type": tc.thinking}
					}
					body, err := json.Marshal(request)
					require.NoError(t, err)
					upstream := &queuedHTTPUpstreamStub{responses: []*http.Response{{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
						Body:       io.NopCloser(strings.NewReader(namespaceToolAnthropicStream())),
					}}}
					svc := &svc_gateway.GatewayService{
						Cfg: &config.Config{}, HttpUpstream: upstream,
						TlsFPProfileService: &svc_contracts.TLSFingerprintProfileService{},
					}
					c, _ := gin.CreateTestContext(httptest.NewRecorder())
					c.Request = httptest.NewRequest(http.MethodPost, endpoint.path, strings.NewReader(string(body)))
					account := &svc_contracts.Account{
						ID: 1, Platform: svc_contracts.PlatformAnthropic, Type: svc_contracts.AccountTypeAPIKey,
						Credentials: map[string]any{"api_key": "test-key"},
					}
					result, err := endpoint.call(svc, context.Background(), c, account, body)
					require.NoError(t, err)
					require.Len(t, upstream.requestBodies, 1)
					require.Equal(t, tc.wantEffort, gjson.GetBytes(upstream.requestBodies[0], "output_config.effort").String())
					require.Equal(t, tc.wantEffort, svc_gateway.OptionalStringValue(result.ReasoningEffort))
					if tc.wantEffort == "" {
						require.Nil(t, result.ReasoningEffort)
						require.False(t, svc_gateway.OpenAIBodyHasThinkingEnabled(upstream.requestBodies[0]))
					}

					billing := svc_orchestration.NewBillingService(&config.Config{}, nil)
					group := &svc_contracts.Group{ID: 1, Platform: svc_contracts.PlatformAnthropic, ModelPricing: []svc_contracts.ChannelModelPricing{{
						Models: []string{tc.model}, BillingMode: svc_contracts.BillingModeToken,
						InputPrice: testPtrFloat64(1e-6), OutputPrice: testPtrFloat64(2e-6),
						ReasoningEffortMultipliers: map[string]float64{"xhigh": 2, "max": 3, "high": 1.5},
					}}}
					cost, err := billing.CalculateTokenCostForRequest(svc_gateway.TokenCostRequest{
						Ctx: context.Background(), Model: result.Model, Group: group,
						Tokens:          svc_gateway.UsageTokens{InputTokens: result.Usage.InputTokens, OutputTokens: result.Usage.OutputTokens},
						ReasoningEffort: svc_gateway.OptionalStringValue(result.ReasoningEffort), RateMultiplier: 1,
						Resolver: svc_gateway.NewModelPricingResolver(nil, billing),
					})
					require.NoError(t, err)
					require.InDelta(t, 20e-6*tc.multiplier, cost.TotalCost, 1e-12)
				})
			}
		}
	}
}
