//go:build unit

package gateway_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	http "net/http"
	httptest "net/http/httptest"
	url "net/url"
	testing "testing"
)

// 三条传输层失败处理的共同契约：请求 context 已取消（客户端断开）时不记 Ops 上游错误事件；
// 请求 context 仍存活时即便错误是 context.Canceled 也照常记录，不归为客户端断开。
func TestTransportErrorHandlers_ClientDisconnectRecordsNoOpsEvent(t *testing.T) {
	account := &svc_contracts.Account{ID: 9, Name: "acc", Platform: svc_contracts.PlatformAnthropic}
	clientErr := &url.Error{Op: "Post", URL: "https://upstream.example/v1/messages", Err: context.Canceled}
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	handlers := []struct {
		name   string
		handle func(ctx context.Context, c *gin.Context) error
	}{
		{"anthropic", func(ctx context.Context, c *gin.Context) error {
			s := &svc_gateway.GatewayService{InternalAccountRepo: &transportTempUnschedRepoStub{}}
			return s.HandleUpstreamTransportError(ctx, c, account, clientErr, svc_contracts.OpsUpstreamErrorEvent{})
		}},
		{"gemini", func(ctx context.Context, c *gin.Context) error {
			s := &svc_gateway.GeminiMessagesCompatService{InternalAccountRepo: &transportTempUnschedRepoStub{}}
			return s.HandleUpstreamTransportError(ctx, c, account, clientErr)
		}},
		{"openai", func(ctx context.Context, c *gin.Context) error {
			s := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: &openaiTransportAccountRepoStub{}}
			return s.HandleOpenAIUpstreamTransportError(ctx, c, account, clientErr, false)
		}},
	}

	for _, h := range handlers {
		t.Run(h.name+"/client disconnected", func(t *testing.T) {
			c := newTransportErrorTestGin(t)

			err := h.handle(canceledCtx, c)

			require.ErrorIs(t, err, context.Canceled)
			_, recorded := c.Get(svc_orchestration.OpsUpstreamErrorsKey)
			require.False(t, recorded, "客户端断开不是上游故障")
			_, messageSet := c.Get(svc_orchestration.OpsUpstreamErrorMessageKey)
			require.False(t, messageSet)
		})
		t.Run(h.name+"/request context alive", func(t *testing.T) {
			c := newTransportErrorTestGin(t)

			err := h.handle(context.Background(), c)

			require.ErrorIs(t, err, context.Canceled)
			raw, recorded := c.Get(svc_orchestration.OpsUpstreamErrorsKey)
			require.True(t, recorded)
			require.Len(t, raw.([]*svc_contracts.OpsUpstreamErrorEvent), 1)
		})
	}
}

func TestAntigravityCompatTransportError_ClientDisconnectWrites499(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil).WithContext(ctx)

	err := (&svc_gateway.AntigravityGatewayService{}).HandleAntigravityCompatTransportError(c, context.Canceled)

	require.Error(t, err)
	require.Equal(t, svc_gateway.AntigravityStatusClientClosed, rec.Code)
	require.Equal(t, "client_disconnected", gjson.Get(rec.Body.String(), "error.type").String())
}

func TestAntigravityWriteGoogleError_ClientClosedStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1beta/models/gemini-2.5-flash:generateContent", nil)

	_ = (&svc_gateway.AntigravityGatewayService{}).WriteGoogleError(c, svc_gateway.AntigravityStatusClientClosed, "Client disconnected before upstream response")

	require.Equal(t, svc_gateway.AntigravityStatusClientClosed, rec.Code)
	require.Equal(t, "CANCELLED", gjson.Get(rec.Body.String(), "error.status").String())
}
