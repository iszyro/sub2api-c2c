package gateway_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	io "io"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
)

func TestGatewayCompatPoolMode429AllowsSameAccountRetry(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name string
		path string
		body []byte
		call func(*svc_gateway.GatewayService, context.Context, *gin.Context, *svc_contracts.Account, []byte) (*svc_gateway.ForwardResult, error)
	}{
		{
			name: "chat completions",
			path: "/v1/chat/completions",
			body: []byte(`{"model":"claude-sonnet-4-5","messages":[{"role":"user","content":"hello"}]}`),
			call: func(svc *svc_gateway.GatewayService, ctx context.Context, c *gin.Context, account *svc_contracts.Account, body []byte) (*svc_gateway.ForwardResult, error) {
				return svc.ForwardAsChatCompletions(ctx, c, account, body, nil)
			},
		},
		{
			name: "responses",
			path: "/v1/responses",
			body: []byte(`{"model":"claude-sonnet-4-5","input":"hello"}`),
			call: func(svc *svc_gateway.GatewayService, ctx context.Context, c *gin.Context, account *svc_contracts.Account, body []byte) (*svc_gateway.ForwardResult, error) {
				return svc.ForwardAsResponses(ctx, c, account, body, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			upstream := &queuedHTTPUpstreamStub{responses: []*http.Response{{
				StatusCode: http.StatusTooManyRequests,
				Header:     http.Header{"X-Request-Id": []string{"pool-429"}},
				Body:       io.NopCloser(http.NoBody),
			}}}
			svc := &svc_gateway.GatewayService{
				Cfg:                 &config.Config{},
				HttpUpstream:        upstream,
				TlsFPProfileService: &svc_contracts.TLSFingerprintProfileService{},
			}
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodPost, tt.path, nil)
			account := &svc_contracts.Account{
				ID:       1,
				Name:     "pool-account",
				Platform: svc_contracts.PlatformAnthropic,
				Type:     svc_contracts.AccountTypeAPIKey,
				Credentials: map[string]any{
					"api_key":   "test-key",
					"pool_mode": true,
				},
			}

			result, err := tt.call(svc, context.Background(), c, account, tt.body)
			require.Nil(t, result)
			var failoverErr *svc_gateway.UpstreamFailoverError
			require.ErrorAs(t, err, &failoverErr)
			require.Equal(t, http.StatusTooManyRequests, failoverErr.StatusCode)
			require.True(t, failoverErr.RetryableOnSameAccount)
			require.Equal(t, 1, upstream.callCount)
			require.Empty(t, recorder.Body.String())
		})
	}
}
