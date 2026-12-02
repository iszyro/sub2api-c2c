package gateway_test

import (
	context "context"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	coderws "github.com/coder/websocket"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
	time "time"
)

func TestClassifyOpenAIWSAcquireError(t *testing.T) {
	t.Run("dial_426_upgrade_required", func(t *testing.T) {
		err := &svc_gateway.OpenAIWSDialError{StatusCode: 426, Err: errors.New("upgrade required")}
		require.Equal(t, "upgrade_required", svc_gateway.ClassifyOpenAIWSAcquireError(err))
	})

	t.Run("queue_full", func(t *testing.T) {
		require.Equal(t, "conn_queue_full", svc_gateway.ClassifyOpenAIWSAcquireError(svc_contracts.ErrOpenAIWSConnQueueFull))
	})

	t.Run("preferred_conn_unavailable", func(t *testing.T) {
		require.Equal(t, "preferred_conn_unavailable", svc_gateway.ClassifyOpenAIWSAcquireError(svc_contracts.ErrOpenAIWSPreferredConnUnavailable))
	})

	t.Run("acquire_timeout", func(t *testing.T) {
		require.Equal(t, "acquire_timeout", svc_gateway.ClassifyOpenAIWSAcquireError(context.DeadlineExceeded))
	})

	t.Run("auth_failed_401", func(t *testing.T) {
		err := &svc_gateway.OpenAIWSDialError{StatusCode: 401, Err: errors.New("unauthorized")}
		require.Equal(t, "auth_failed", svc_gateway.ClassifyOpenAIWSAcquireError(err))
	})

	t.Run("upstream_rate_limited", func(t *testing.T) {
		err := &svc_gateway.OpenAIWSDialError{StatusCode: 429, Err: errors.New("rate limited")}
		require.Equal(t, "upstream_rate_limited", svc_gateway.ClassifyOpenAIWSAcquireError(err))
	})

	t.Run("upstream_5xx", func(t *testing.T) {
		err := &svc_gateway.OpenAIWSDialError{StatusCode: 502, Err: errors.New("bad gateway")}
		require.Equal(t, "upstream_5xx", svc_gateway.ClassifyOpenAIWSAcquireError(err))
	})

	t.Run("dial_failed_other_status", func(t *testing.T) {
		err := &svc_gateway.OpenAIWSDialError{StatusCode: 418, Err: errors.New("teapot")}
		require.Equal(t, "dial_failed", svc_gateway.ClassifyOpenAIWSAcquireError(err))
	})

	t.Run("other", func(t *testing.T) {
		require.Equal(t, "acquire_conn", svc_gateway.ClassifyOpenAIWSAcquireError(errors.New("x")))
	})

	t.Run("nil", func(t *testing.T) {
		require.Equal(t, "acquire_conn", svc_gateway.ClassifyOpenAIWSAcquireError(nil))
	})
}

func TestClassifyOpenAIWSDialError(t *testing.T) {
	t.Run("handshake_not_finished", func(t *testing.T) {
		err := &svc_gateway.OpenAIWSDialError{
			StatusCode: http.StatusBadGateway,
			Err:        errors.New("WebSocket protocol error: Handshake not finished"),
		}
		require.Equal(t, "handshake_not_finished", svc_gateway.ClassifyOpenAIWSDialError(err))
	})

	t.Run("context_deadline", func(t *testing.T) {
		err := &svc_gateway.OpenAIWSDialError{
			StatusCode: 0,
			Err:        context.DeadlineExceeded,
		}
		require.Equal(t, "ctx_deadline_exceeded", svc_gateway.ClassifyOpenAIWSDialError(err))
	})
}

func TestSummarizeOpenAIWSDialError(t *testing.T) {
	err := &svc_gateway.OpenAIWSDialError{
		StatusCode: http.StatusBadGateway,
		ResponseHeaders: http.Header{
			"Server":       []string{"cloudflare"},
			"Via":          []string{"1.1 example"},
			"Cf-Ray":       []string{"abcd1234"},
			"X-Request-Id": []string{"req_123"},
		},
		Err: errors.New("WebSocket protocol error: Handshake not finished"),
	}

	status, class, closeStatus, closeReason, server, via, cfRay, reqID := svc_gateway.SummarizeOpenAIWSDialError(err)
	require.Equal(t, http.StatusBadGateway, status)
	require.Equal(t, "handshake_not_finished", class)
	require.Equal(t, "-", closeStatus)
	require.Equal(t, "-", closeReason)
	require.Equal(t, "cloudflare", server)
	require.Equal(t, "1.1 example", via)
	require.Equal(t, "abcd1234", cfRay)
	require.Equal(t, "req_123", reqID)
}

func TestClassifyOpenAIWSErrorEvent(t *testing.T) {
	reason, recoverable := svc_gateway.ClassifyOpenAIWSErrorEvent([]byte(`{"type":"error","error":{"code":"upgrade_required","message":"Upgrade required"}}`))
	require.Equal(t, "upgrade_required", reason)
	require.True(t, recoverable)

	reason, recoverable = svc_gateway.ClassifyOpenAIWSErrorEvent([]byte(`{"type":"error","error":{"code":"previous_response_not_found","message":"not found"}}`))
	require.Equal(t, "previous_response_not_found", reason)
	require.True(t, recoverable)
}

func TestClassifyOpenAIWSReconnectReason(t *testing.T) {
	reason, retryable := svc_gateway.ClassifyOpenAIWSReconnectReason(svc_gateway.WrapOpenAIWSFallback("policy_violation", errors.New("policy")))
	require.Equal(t, "policy_violation", reason)
	require.False(t, retryable)

	reason, retryable = svc_gateway.ClassifyOpenAIWSReconnectReason(svc_gateway.WrapOpenAIWSFallback("read_event", errors.New("io")))
	require.Equal(t, "read_event", reason)
	require.True(t, retryable)
}

func TestOpenAIWSErrorHTTPStatus(t *testing.T) {
	require.Equal(t, http.StatusBadRequest, svc_gateway.OpenAIWSErrorHTTPStatus([]byte(`{"type":"error","error":{"type":"invalid_request_error","code":"invalid_request","message":"invalid input"}}`)))
	require.Equal(t, http.StatusUnauthorized, svc_gateway.OpenAIWSErrorHTTPStatus([]byte(`{"type":"error","error":{"type":"authentication_error","code":"invalid_api_key","message":"auth failed"}}`)))
	require.Equal(t, http.StatusForbidden, svc_gateway.OpenAIWSErrorHTTPStatus([]byte(`{"type":"error","error":{"type":"permission_error","code":"forbidden","message":"forbidden"}}`)))
	require.Equal(t, http.StatusTooManyRequests, svc_gateway.OpenAIWSErrorHTTPStatus([]byte(`{"type":"error","error":{"type":"rate_limit_error","code":"rate_limit_exceeded","message":"rate limited"}}`)))
	require.Equal(t, http.StatusBadGateway, svc_gateway.OpenAIWSErrorHTTPStatus([]byte(`{"type":"error","error":{"type":"server_error","code":"server_error","message":"server"}}`)))
}

func TestResolveOpenAIWSFallbackErrorResponse(t *testing.T) {
	t.Run("previous_response_not_found", func(t *testing.T) {
		statusCode, errType, clientMessage, upstreamMessage, ok := svc_gateway.ResolveOpenAIWSFallbackErrorResponse(
			svc_gateway.WrapOpenAIWSFallback("previous_response_not_found", errors.New("previous response not found")),
		)
		require.True(t, ok)
		require.Equal(t, http.StatusBadRequest, statusCode)
		require.Equal(t, "invalid_request_error", errType)
		require.Equal(t, "previous response not found", clientMessage)
		require.Equal(t, "previous response not found", upstreamMessage)
	})

	t.Run("auth_failed_uses_dial_status", func(t *testing.T) {
		statusCode, errType, clientMessage, upstreamMessage, ok := svc_gateway.ResolveOpenAIWSFallbackErrorResponse(
			svc_gateway.WrapOpenAIWSFallback("auth_failed", &svc_gateway.OpenAIWSDialError{
				StatusCode: http.StatusForbidden,
				Err:        errors.New("forbidden"),
			}),
		)
		require.True(t, ok)
		require.Equal(t, http.StatusForbidden, statusCode)
		require.Equal(t, "upstream_error", errType)
		require.Equal(t, "forbidden", clientMessage)
		require.Equal(t, "forbidden", upstreamMessage)
	})

	t.Run("non_fallback_error_not_resolved", func(t *testing.T) {
		_, _, _, _, ok := svc_gateway.ResolveOpenAIWSFallbackErrorResponse(errors.New("plain error"))
		require.False(t, ok)
	})
}

func TestWriteOpenAIWSFallbackErrorResponseMarksDefaultClientRouteUnknown(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	svc := &svc_gateway.OpenAIGatewayService{}
	account := &svc_contracts.Account{ID: 42, Name: "default-client", Platform: svc_contracts.PlatformOpenAI}

	written := svc.WriteOpenAIWSFallbackErrorResponse(
		c,
		account,
		svc_gateway.WrapOpenAIWSFallback("auth_failed", errors.New("unauthorized")),
	)
	require.True(t, written)

	raw, ok := c.Get(svc_orchestration.OpsUpstreamErrorsKey)
	require.True(t, ok)
	events, ok := raw.([]*svc_contracts.OpsUpstreamErrorEvent)
	require.True(t, ok)
	require.Len(t, events, 1)
	require.Nil(t, events[0].ProxyID)
	require.Equal(t, svc_gateway.OpsProxyNameUnknown, events[0].ProxyName)
}

func TestWriteOpenAIWSFallbackErrorResponseKeepsManagedProxy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	svc := &svc_gateway.OpenAIGatewayService{}
	proxyID := int64(10060)
	account := &svc_contracts.Account{ID: 42, Name: "proxied", Platform: svc_contracts.PlatformOpenAI, ProxyID: &proxyID, Proxy: &svc_contracts.Proxy{ID: proxyID, Name: "ws-proxy"}}

	require.True(t, svc.WriteOpenAIWSFallbackErrorResponse(c, account, svc_gateway.WrapOpenAIWSFallback("auth_failed", errors.New("unauthorized"))))

	raw, ok := c.Get(svc_orchestration.OpsUpstreamErrorsKey)
	require.True(t, ok)
	events, ok := raw.([]*svc_contracts.OpsUpstreamErrorEvent)
	require.True(t, ok)
	require.Len(t, events, 1)
	require.NotNil(t, events[0].ProxyID)
	require.Equal(t, proxyID, *events[0].ProxyID)
	require.Equal(t, "ws-proxy", events[0].ProxyName)
}

func TestOpsUpstreamWSProxyAttributionNeverReportsDirect(t *testing.T) {
	proxyID := int64(7)
	id, name := svc_gateway.OpsUpstreamWSProxyAttribution(nil)
	require.Nil(t, id)
	require.Equal(t, svc_gateway.OpsProxyNameUnknown, name)

	id, name = svc_gateway.OpsUpstreamWSProxyAttribution(&svc_contracts.Account{})
	require.Nil(t, id)
	require.Equal(t, svc_gateway.OpsProxyNameUnknown, name, "no managed proxy => http.DefaultClient => unknown, never direct")

	id, name = svc_gateway.OpsUpstreamWSProxyAttribution(&svc_contracts.Account{ProxyID: &proxyID, Proxy: &svc_contracts.Proxy{ID: proxyID, Name: "ws-proxy"}})
	require.NotNil(t, id)
	require.Equal(t, proxyID, *id)
	require.Equal(t, "ws-proxy", name)
}

func TestOpenAIWSFallbackCooling(t *testing.T) {
	svc := &svc_gateway.OpenAIGatewayService{Cfg: &config.Config{}}
	svc.Cfg.Gateway.OpenAIWS.FallbackCooldownSeconds = 1

	require.False(t, svc.IsOpenAIWSFallbackCooling(1))
	svc.MarkOpenAIWSFallbackCooling(1, "upgrade_required")
	require.True(t, svc.IsOpenAIWSFallbackCooling(1))

	svc.ClearOpenAIWSFallbackCooling(1)
	require.False(t, svc.IsOpenAIWSFallbackCooling(1))

	svc.MarkOpenAIWSFallbackCooling(2, "x")
	time.Sleep(1200 * time.Millisecond)
	require.False(t, svc.IsOpenAIWSFallbackCooling(2))
}

func TestOpenAIWSRetryBackoff(t *testing.T) {
	svc := &svc_gateway.OpenAIGatewayService{Cfg: &config.Config{}}
	svc.Cfg.Gateway.OpenAIWS.RetryBackoffInitialMS = 100
	svc.Cfg.Gateway.OpenAIWS.RetryBackoffMaxMS = 400
	svc.Cfg.Gateway.OpenAIWS.RetryJitterRatio = 0

	require.Equal(t, time.Duration(100)*time.Millisecond, svc.OpenAIWSRetryBackoff(1))
	require.Equal(t, time.Duration(200)*time.Millisecond, svc.OpenAIWSRetryBackoff(2))
	require.Equal(t, time.Duration(400)*time.Millisecond, svc.OpenAIWSRetryBackoff(3))
	require.Equal(t, time.Duration(400)*time.Millisecond, svc.OpenAIWSRetryBackoff(4))
}

func TestOpenAIWSRetryTotalBudget(t *testing.T) {
	svc := &svc_gateway.OpenAIGatewayService{Cfg: &config.Config{}}
	svc.Cfg.Gateway.OpenAIWS.RetryTotalBudgetMS = 1200
	require.Equal(t, 1200*time.Millisecond, svc.OpenAIWSRetryTotalBudget())

	svc.Cfg.Gateway.OpenAIWS.RetryTotalBudgetMS = 0
	require.Equal(t, time.Duration(0), svc.OpenAIWSRetryTotalBudget())
}

func TestClassifyOpenAIWSReadFallbackReason(t *testing.T) {
	require.Equal(t, "policy_violation", svc_gateway.ClassifyOpenAIWSReadFallbackReason(coderws.CloseError{Code: coderws.StatusPolicyViolation}))
	require.Equal(t, "message_too_big", svc_gateway.ClassifyOpenAIWSReadFallbackReason(coderws.CloseError{Code: coderws.StatusMessageTooBig}))
	require.Equal(t, "read_event", svc_gateway.ClassifyOpenAIWSReadFallbackReason(errors.New("io")))
}

func TestOpenAIWSStoreDisabledConnMode(t *testing.T) {
	svc := &svc_gateway.OpenAIGatewayService{Cfg: &config.Config{}}
	svc.Cfg.Gateway.OpenAIWS.StoreDisabledForceNewConn = true
	require.Equal(t, svc_gateway.OpenAIWSStoreDisabledConnModeStrict, svc.OpenAIWSStoreDisabledConnMode())

	svc.Cfg.Gateway.OpenAIWS.StoreDisabledConnMode = "adaptive"
	require.Equal(t, svc_gateway.OpenAIWSStoreDisabledConnModeAdaptive, svc.OpenAIWSStoreDisabledConnMode())

	svc.Cfg.Gateway.OpenAIWS.StoreDisabledConnMode = ""
	svc.Cfg.Gateway.OpenAIWS.StoreDisabledForceNewConn = false
	require.Equal(t, svc_gateway.OpenAIWSStoreDisabledConnModeOff, svc.OpenAIWSStoreDisabledConnMode())
}

func TestShouldForceNewConnOnStoreDisabled(t *testing.T) {
	require.True(t, svc_gateway.ShouldForceNewConnOnStoreDisabled(svc_gateway.OpenAIWSStoreDisabledConnModeStrict, ""))
	require.False(t, svc_gateway.ShouldForceNewConnOnStoreDisabled(svc_gateway.OpenAIWSStoreDisabledConnModeOff, "policy_violation"))

	require.True(t, svc_gateway.ShouldForceNewConnOnStoreDisabled(svc_gateway.OpenAIWSStoreDisabledConnModeAdaptive, "policy_violation"))
	require.True(t, svc_gateway.ShouldForceNewConnOnStoreDisabled(svc_gateway.OpenAIWSStoreDisabledConnModeAdaptive, "prewarm_message_too_big"))
	require.False(t, svc_gateway.ShouldForceNewConnOnStoreDisabled(svc_gateway.OpenAIWSStoreDisabledConnModeAdaptive, "read_event"))
}

func TestOpenAIWSRetryMetricsSnapshot(t *testing.T) {
	svc := &svc_gateway.OpenAIGatewayService{}
	svc.RecordOpenAIWSRetryAttempt(150 * time.Millisecond)
	svc.RecordOpenAIWSRetryAttempt(0)
	svc.RecordOpenAIWSRetryExhausted()
	svc.RecordOpenAIWSNonRetryableFastFallback()

	snapshot := svc.SnapshotOpenAIWSRetryMetrics()
	require.Equal(t, int64(2), snapshot.RetryAttemptsTotal)
	require.Equal(t, int64(150), snapshot.RetryBackoffMsTotal)
	require.Equal(t, int64(1), snapshot.RetryExhaustedTotal)
	require.Equal(t, int64(1), snapshot.NonRetryableFastFallbackTotal)
}

func TestShouldLogOpenAIWSPayloadSchema(t *testing.T) {
	svc := &svc_gateway.OpenAIGatewayService{Cfg: &config.Config{}}

	svc.Cfg.Gateway.OpenAIWS.PayloadLogSampleRate = 0
	require.True(t, svc.ShouldLogOpenAIWSPayloadSchema(1), "首次尝试应始终记录 payload_schema")
	require.False(t, svc.ShouldLogOpenAIWSPayloadSchema(2))

	svc.Cfg.Gateway.OpenAIWS.PayloadLogSampleRate = 1
	require.True(t, svc.ShouldLogOpenAIWSPayloadSchema(2))
}
