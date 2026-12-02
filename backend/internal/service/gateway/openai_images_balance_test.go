//go:build unit

package gateway_test

import (
	bytes "bytes"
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
	time "time"
)

type openAIImagesBalanceRepo struct {
	svc_contracts.AccountRepository
	scope  string
	reason string
	until  time.Time
}

func (r *openAIImagesBalanceRepo) SetModelRateLimit(_ context.Context, _ int64, scope string, resetAt time.Time, reason ...string) error {
	r.scope = scope
	r.until = resetAt
	if len(reason) > 0 {
		r.reason = reason[0]
	}
	return nil
}

type openAIImagesBalanceUpstream struct{ svc_contracts.HTTPUpstream }

func (openAIImagesBalanceUpstream) Do(*http.Request, string, int64, int) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusBadGateway,
		Header: http.Header{
			"X-Request-Id": []string{"req-images-balance"},
			"Retry-After":  []string{"23"},
		},
		Body: io.NopCloser(bytes.NewBufferString(
			`{"error":{"message":"upstream request failed","cause":{"errorKey":"insufficient_balance","errorMessage":"Insufficient credit balance"}}}`,
		)),
	}, nil
}

func TestForwardOpenAIImagesAPIKey_ClassifiesWrappedBalanceBeforeTransientFailover(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name     string
		endpoint string
		stream   bool
	}{
		{name: "non-stream generation", endpoint: svc_contracts.OpenAIImagesGenerationsEndpoint},
		{name: "stream edit", endpoint: svc_contracts.OpenAIImagesEditsEndpoint, stream: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &openAIImagesBalanceRepo{}
			svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: repo, HttpUpstream: openAIImagesBalanceUpstream{}, Cfg: &config.Config{}}
			account := &svc_contracts.Account{
				ID: 7, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
				Status: svc_contracts.StatusActive, Schedulable: true,
				Credentials: map[string]any{"api_key": "test-key", "base_url": "https://images.example.test"},
			}
			body := []byte(`{"model":"gpt-image-1","prompt":"cat"}`)
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/images/"+tc.endpoint, bytes.NewReader(body))
			parsed := &svc_contracts.OpenAIImagesRequest{Model: "gpt-image-1", Endpoint: tc.endpoint, ContentType: "application/json", Stream: tc.stream, N: 1}

			_, err := svc.ForwardImages(context.Background(), c, account, body, parsed, "")
			var failoverErr *svc_gateway.UpstreamFailoverError
			require.ErrorAs(t, err, &failoverErr)
			require.Equal(t, "req-images-balance", failoverErr.ResponseHeaders.Get("X-Request-Id"))
			require.Equal(t, "23", failoverErr.ResponseHeaders.Get("Retry-After"))
			require.Equal(t, svc_gateway.OpenAIImagesInsufficientBalanceReason, failoverErr.Reason)
			require.True(t, failoverErr.ShouldRetryNextAccount())
			require.Equal(t, svc_gateway.OpenAIImagesInsufficientBalanceCode, string(failoverErr.Reason)[len("openai_images_"):])
			require.Equal(t, svc_gateway.OpenAIImageGenerationRateLimitKey, repo.scope)
			require.Equal(t, svc_gateway.OpenAIImagesBalanceRateLimitReason, repo.reason)
			require.WithinDuration(t, time.Now().Add(svc_gateway.OpenAIImagesBalanceCooldown), repo.until, 2*time.Second)
			require.True(t, account.IsRateLimitActiveForKey(svc_gateway.OpenAIImageGenerationRateLimitKey))
			require.False(t, account.IsModelRateLimitedWithContext(context.Background(), "gpt-5.5"), "text requests must remain schedulable")
		})
	}
}

func TestOpenAIImagesInsufficientBalanceDetectionRejectsUnstructuredAndEchoedText(t *testing.T) {
	require.True(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"errorKey":"insufficient_balance"}`)))
	require.True(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"error":{"cause":{"errorKey":"insufficient_balance"}}}`)))
	require.True(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"error":{"details":[{"code":"insufficient_balance"}]}}`)))
	require.True(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"error":{"inner_error":{"error_key":" INSUFFICIENT_BALANCE. "}}}`)))
	require.False(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"message":"Insufficient credit balance"}`)))
	require.False(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"detail":"Insufficient credit"}`)))
	require.False(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"error":{"message":"Insufficient credit balance"}}`)))
	require.False(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"error":{"details":[{"detail":"Insufficient credit"}]}}`)))
	require.False(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"error":{"errorMessage":"Insufficient credit balance"}}`)))
	require.False(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"error":{"message":"{\"errorKey\":\"insufficient_balance\"}"}}`)))
	require.False(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"error":{"detail":"upstream returned 400 {\"errorKey\":\"insufficient_balance\"}"}}`)))
	require.False(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`gateway says insufficient_balance`)))
	require.False(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"request":{"prompt":"show the words insufficient_balance"}}`)))
	require.False(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"request":{"errorKey":"insufficient_balance"}}`)))
	require.False(t, svc_gateway.IsOpenAIImagesInsufficientBalance([]byte(`{"message":"the prompt mentioned insufficient credit balance yesterday"}`)))
}
