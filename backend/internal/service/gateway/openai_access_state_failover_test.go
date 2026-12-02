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
	strings "strings"
	testing "testing"
	time "time"
)

type openAIStream403AccountRepo struct {
	svc_contracts.AccountRepository
	setErrorCalls int
}

func (r *openAIStream403AccountRepo) SetError(context.Context, int64, string) error {
	r.setErrorCalls++
	return nil
}

type openAIAuthPolicyAccountRepo struct {
	svc_contracts.AccountRepository
	tempCalls     int
	setErrorCalls int
}

func (r *openAIAuthPolicyAccountRepo) SetTempUnschedulable(context.Context, int64, time.Time, string) error {
	r.tempCalls++
	return nil
}

func (r *openAIAuthPolicyAccountRepo) SetError(context.Context, int64, string) error {
	r.setErrorCalls++
	return nil
}

type openAIAuthPolicy403Counter struct {
	counts []int64
}

func (s *openAIAuthPolicy403Counter) IncrementOpenAI403Count(context.Context, int64, int) (int64, error) {
	if len(s.counts) == 0 {
		return 1, nil
	}
	count := s.counts[0]
	s.counts = s.counts[1:]
	return count, nil
}

func (*openAIAuthPolicy403Counter) ResetOpenAI403Count(context.Context, int64) error {
	return nil
}

func TestOpenAIUpstreamAccessStateClassification(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{"workspace_code", `{"detail":{"code":"deactivated_workspace"}}`, true},
		{"disabled_account_message", `{"error":{"message":"Your account is disabled"}}`, false},
		{"suspended_workspace_message", `{"response":{"error":{"message":"This workspace has been suspended"}}}`, false},
		{"deactivated_organization_message", `{"detail":{"message":"The organization is deactivated"}}`, false},
		{"scalar_detail", `{"detail":"This workspace has been disabled"}`, false},
		{"suspended_org_code", `{"error":{"code":"org_suspended"}}`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := []byte(tt.body)
			require.Equal(t, tt.want, svc_gateway.IsOpenAIUpstreamAccessStateError("", body))
			if !tt.want {
				return
			}
			require.True(t, (&svc_gateway.OpenAIGatewayService{}).ShouldFailoverOpenAIUpstreamResponse(newOpenAIUpstreamErrorTestAccount(), http.StatusForbidden, "", body))
			require.True(t, svc_gateway.ShouldFailoverOpenAIPassthroughResponse(&svc_contracts.Account{Type: svc_contracts.AccountTypeOAuth}, http.StatusForbidden, body))

			err := svc_gateway.NewOpenAIUpstreamFailoverError(http.StatusForbidden, nil, body, "", true)
			require.True(t, err.IsCredentialFailure())
			require.Equal(t, svc_gateway.GatewayFailureScopeAccount, err.Scope)
			require.Equal(t, svc_gateway.OpenAIUpstreamAccessStateReason, err.Reason)
			require.Equal(t, svc_gateway.NextAccountRetry, err.NextAccountAction)
			require.False(t, err.RetryableOnSameAccount)
			require.False(t, err.RequestScopedTransient)
			require.Equal(t, http.StatusBadGateway, err.ClientStatusCode)
			require.Equal(t, svc_gateway.OpenAIUpstreamAccessUnavailableClientMessage, err.ClientMessage)
		})
	}
}

func TestOpenAIUpstreamAccessStateDoesNotScanEchoedJSON(t *testing.T) {
	body := []byte(`{"error":{"code":"invalid_request_error","message":"Invalid input"},"echo":{"prompt":"my account is disabled"}}`)
	require.False(t, svc_gateway.IsOpenAIUpstreamAccessStateError("", body))
	require.False(t, svc_gateway.ShouldFailoverOpenAIPassthroughResponse(&svc_contracts.Account{Type: svc_contracts.AccountTypeOAuth}, http.StatusBadRequest, body))
}

func TestOpenAIHTTPAccessStateDoesNotTrustBadRequestMessage(t *testing.T) {
	body := []byte(`{"error":{"type":"invalid_request_error","code":"unknown_parameter","message":"Unknown parameter: account disabled"}}`)
	svc := &svc_gateway.OpenAIGatewayService{}

	require.False(t, svc_gateway.IsOpenAIUpstreamAccessStateError("", body), "free-form stream messages are not durable account evidence")
	require.False(t, svc_gateway.IsOpenAIHTTPUpstreamAccessStateError(http.StatusBadRequest, "", body))
	require.False(t, svc.ShouldFailoverOpenAIUpstreamResponse(newOpenAIUpstreamErrorTestAccount(), http.StatusBadRequest, "", body))
	require.False(t, svc_gateway.ShouldFailoverOpenAIPassthroughResponse(&svc_contracts.Account{Type: svc_contracts.AccountTypeOAuth}, http.StatusBadRequest, body))

	err := svc_gateway.NewOpenAIUpstreamFailoverError(http.StatusBadRequest, nil, body, "", false)
	require.False(t, err.IsCredentialFailure())
}

func TestOpenAIHTTPAccessStateBadRequestDoesNotDisableAccount(t *testing.T) {
	repo := &openAIStream403AccountRepo{}
	svc := &svc_gateway.OpenAIGatewayService{InternalRateLimitService: &svc_gateway.RateLimitService{InternalAccountRepo: repo}}
	account := &svc_contracts.Account{ID: 925, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true}
	body := []byte(`{"error":{"code":"unknown_parameter","message":"Unknown parameter: account disabled"}}`)

	disabled := svc.HandleOpenAIAccountUpstreamError(context.Background(), account, http.StatusBadRequest, nil, body)

	require.False(t, disabled)
	require.Zero(t, repo.setErrorCalls)
	require.False(t, svc.IsOpenAIAccountRuntimeBlocked(account))
}

func TestOpenAIStreamEchoedAccessStateMessageDoesNotDisableOrFailover(t *testing.T) {
	repo := &openAIStream403AccountRepo{}
	svc := &svc_gateway.OpenAIGatewayService{InternalRateLimitService: &svc_gateway.RateLimitService{InternalAccountRepo: repo}}
	account := &svc_contracts.Account{ID: 926, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true}
	payload := []byte(`{"type":"response.failed","response":{"error":{"type":"invalid_request_error","code":"unknown_parameter","message":"Unknown parameter: account disabled"}}}`)
	message := svc_gateway.ExtractOpenAISSEErrorMessage(payload)

	require.False(t, svc_gateway.IsOpenAIUpstreamAccessStateError(message, payload))
	require.False(t, svc_gateway.OpenAIStreamFailedEventShouldFailover(payload, message))
	status, disabled := svc.HandleOpenAIStreamTerminalAccountSideEffects(nil, account, payload, message, nil)
	require.Equal(t, http.StatusBadGateway, status)
	require.False(t, disabled)
	require.Zero(t, repo.setErrorCalls)
	require.False(t, svc.IsOpenAIAccountRuntimeBlocked(account))
}

func TestOpenAIHTTPAccessStateTrustsStructuredCode(t *testing.T) {
	repo := &openAIStream403AccountRepo{}
	svc := &svc_gateway.OpenAIGatewayService{InternalRateLimitService: &svc_gateway.RateLimitService{InternalAccountRepo: repo}}
	account := &svc_contracts.Account{ID: 930, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true}
	body := []byte(`{"error":{"code":"organization_deactivated","message":"request rejected"}}`)

	require.True(t, svc_gateway.IsOpenAIHTTPUpstreamAccessStateError(http.StatusBadRequest, "", body))
	require.True(t, svc.ShouldFailoverOpenAIUpstreamResponse(newOpenAIUpstreamErrorTestAccount(), http.StatusBadRequest, "", body))
	require.True(t, svc.HandleOpenAIAccountUpstreamError(context.Background(), account, http.StatusBadRequest, nil, body))
	require.Equal(t, 1, repo.setErrorCalls)
	require.True(t, svc.IsOpenAIAccountRuntimeBlocked(account))
}

func TestOpenAIHTTPAuthMessagesUseExistingStatusPolicies(t *testing.T) {
	t.Run("oauth 401 remains recoverable", func(t *testing.T) {
		repo := &openAIAuthPolicyAccountRepo{}
		rateLimits := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
		svc := &svc_gateway.OpenAIGatewayService{InternalRateLimitService: rateLimits}
		account := &svc_contracts.Account{ID: 931, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true,
			Credentials: map[string]any{"refresh_token": "refreshable"}}
		body := []byte(`{"error":{"message":"account is disabled"}}`)

		require.False(t, svc_gateway.IsOpenAIHTTPUpstreamAccessStateError(http.StatusUnauthorized, "", body))
		require.True(t, svc.HandleOpenAIAccountUpstreamError(context.Background(), account, http.StatusUnauthorized, nil, body))
		require.Zero(t, repo.setErrorCalls)
		require.Equal(t, 1, repo.tempCalls)
	})

	t.Run("403 uses counter cooldown", func(t *testing.T) {
		repo := &openAIAuthPolicyAccountRepo{}
		counter := &openAIAuthPolicy403Counter{counts: []int64{1}}
		rateLimits := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
		rateLimits.InternalOpenAI403CounterCache = counter
		svc := &svc_gateway.OpenAIGatewayService{InternalRateLimitService: rateLimits}
		rateLimits.SetAccountRuntimeBlocker(svc)
		account := &svc_contracts.Account{ID: 932, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true}
		body := []byte(`{"error":{"message":"workspace has been suspended"}}`)

		require.False(t, svc_gateway.IsOpenAIHTTPUpstreamAccessStateError(http.StatusForbidden, "", body))
		require.True(t, svc.HandleOpenAIAccountUpstreamError(context.Background(), account, http.StatusForbidden, nil, body))
		require.Zero(t, repo.setErrorCalls)
		require.Equal(t, 1, repo.tempCalls)
	})
}

func TestOpenAICyberPolicyWrapped5xxNeverFailsOver(t *testing.T) {
	body := []byte(`{"error":{"code":"cyber_policy","message":"blocked"}}`)
	svc := &svc_gateway.OpenAIGatewayService{}
	require.False(t, svc.ShouldFailoverOpenAIUpstreamResponse(newOpenAIUpstreamErrorTestAccount(), http.StatusBadGateway, "wrapped upstream failure", body))
	require.False(t, svc_gateway.ShouldFailoverOpenAIPassthroughResponse(&svc_contracts.Account{Type: svc_contracts.AccountTypeOAuth}, http.StatusBadGateway, body))
}

func TestOpenAICapacityFailoverCarriesSafeTerminalResponse(t *testing.T) {
	message := "Our servers are currently overloaded. Please try again later."
	body := []byte(`{"error":{"code":"server_is_overloaded","message":"` + message + `"}}`)
	err := svc_gateway.NewOpenAIUpstreamFailoverError(http.StatusBadRequest, nil, body, message, false)

	require.True(t, err.IsOpenAICapacityShed())
	require.Equal(t, http.StatusServiceUnavailable, err.ClientStatusCode)
	require.Equal(t, message, err.ClientMessage)
	require.NotContains(t, err.ClientMessage, "server_is_overloaded")
}

func TestOpenAIStreamSemanticStatusesPreservedAcrossTerminalShapes(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		status       int
		wantFailover bool
	}{
		{"unauthorized", `{"type":"error","error":{"type":"authentication_error","code":"invalid_api_key","message":"unauthorized"}}`, http.StatusUnauthorized, true},
		{"forbidden", `{"type":"response.failed","response":{"error":{"type":"permission_error","message":"forbidden"}}}`, http.StatusForbidden, false},
		{"rate_limit", `{"error":{"type":"rate_limit_error","code":"rate_limit_exceeded","message":"slow down"}}`, http.StatusTooManyRequests, true},
		{"overload_529", `{"type":"error","error":{"status_code":529,"code":"overloaded","message":"overloaded"}}`, 529, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := []byte(tt.body)
			message := svc_gateway.ExtractOpenAISSEErrorMessage(payload)
			require.Equal(t, tt.status, svc_gateway.OpenAIStreamFailureStatus(payload, message))
			require.Equal(t, tt.wantFailover, svc_gateway.OpenAIStreamErrorEventShouldFailover(payload, message))
		})
	}
}

// 不少 OpenAI 兼容上游在流内错误对象里用 status 而不是 status_code 报告状态码。
// 只认 status_code 会把它们降级成通用 502，账号健康与 failover 判定随之失效。
func TestOpenAIStreamSemanticStatusHonorsErrorStatusAlias(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		status       int
		wantFailover bool
	}{
		{
			name:         "response.error.status unauthorized",
			body:         `{"type":"response.failed","response":{"error":{"code":"server_error","status":401,"message":"upstream rejected the key"}}}`,
			status:       http.StatusUnauthorized,
			wantFailover: true,
		},
		{
			name:         "error.status rate limited",
			body:         `{"type":"error","error":{"code":"server_error","status":429,"message":"upstream is busy"}}`,
			status:       http.StatusTooManyRequests,
			wantFailover: true,
		},
		{
			name:         "error.status overloaded",
			body:         `{"type":"error","error":{"code":"server_error","status":529,"message":"upstream is overloaded"}}`,
			status:       529,
			wantFailover: true,
		},
		{
			name:   "response.error.status forbidden without account signal",
			body:   `{"type":"response.failed","response":{"error":{"code":"server_error","status":403,"message":"request was rejected"}}}`,
			status: http.StatusForbidden,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := []byte(tt.body)
			message := svc_gateway.ExtractOpenAISSEErrorMessage(payload)
			require.Equal(t, tt.status, svc_gateway.OpenAIStreamFailureStatus(payload, message))
			require.Equal(t, tt.wantFailover, svc_gateway.OpenAIStreamErrorEventShouldFailover(payload, message))
			require.Equal(t, tt.wantFailover, svc_gateway.OpenAIStreamFailedEventShouldFailover(payload, message))
		})
	}
}

func TestOpenAIStreamCredentialFailureHonorsErrorStatusAlias(t *testing.T) {
	require.True(t, svc_gateway.OpenAIStreamCredentialAuthFailure([]byte(`{"type":"error","error":{"code":"server_error","status":401,"message":"credential rejected"}}`)))
	require.True(t, svc_gateway.OpenAIStreamCredentialAuthFailure([]byte(`{"type":"response.failed","response":{"error":{"code":"server_error","status":401,"message":"credential rejected"}}}`)))
	require.False(t, svc_gateway.OpenAIStreamCredentialAuthFailure([]byte(`{"type":"response.failed","response":{"error":{"code":"server_error","status":500,"message":"transient upstream failure"}}}`)))
}

// 上游把 status 报成 5xx 时仍然是通用上游故障：既不改账号状态，也不冒充认证/限流。
func TestOpenAIStreamErrorStatusAliasKeepsGeneric5xxUnclassified(t *testing.T) {
	payload := []byte(`{"type":"response.failed","response":{"error":{"code":"server_error","status":500,"type":"server_error","message":"rv_shape_invalid: temporary response validation failure after partial output; retry your request if your client can recover partial output."},"id":"resp_0","object":"response","status":"failed"},"sequence_number":80}`)
	message := svc_gateway.ExtractOpenAISSEErrorMessage(payload)

	require.Equal(t, http.StatusBadGateway, svc_gateway.OpenAIStreamFailureStatus(payload, message))
	require.False(t, svc_gateway.OpenAIStreamCredentialAuthFailure(payload))
	require.True(t, svc_gateway.OpenAIStreamFailedEventShouldFailover(payload, message))
}

func TestOpenAIStreamBareErrorUsesSemanticFailover(t *testing.T) {
	payload := []byte(`{"error":{"type":"rate_limit_error","code":"rate_limit_exceeded","message":"slow down"}}`)
	require.True(t, svc_gateway.OpenAIStreamErrorEventShouldFailover(payload, "slow down"))
}

func TestOpenAIStream403FailoverRequiresStructuredAccountCredentialSignal(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    bool
	}{
		{
			name:    "ordinary permission error",
			payload: `{"type":"response.failed","response":{"error":{"type":"permission_error","code":"forbidden","message":"access denied for this request"}}}`,
		},
		{
			name:    "explicit 403 request status",
			payload: `{"type":"error","error":{"type":"permission_error","code":"forbidden","status_code":403,"message":"forbidden content"}}`,
		},
		{
			name:    "structured access state",
			payload: `{"type":"response.failed","response":{"error":{"code":"workspace_suspended","message":"workspace is suspended"}}}`,
			want:    true,
		},
		{
			name:    "explicit credential auth code",
			payload: `{"type":"error","error":{"type":"permission_error","code":"invalid_api_key","status_code":403,"message":"credential rejected"}}`,
			want:    true,
		},
		{
			name:    "explicit authentication type",
			payload: `{"type":"error","error":{"type":"authentication_error","status_code":403,"message":"credential rejected"}}`,
			want:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := []byte(tt.payload)
			message := svc_gateway.ExtractOpenAISSEErrorMessage(payload)
			require.Equal(t, http.StatusForbidden, svc_gateway.OpenAIStreamFailureStatus(payload, message))
			require.Equal(t, tt.want, svc_gateway.OpenAIStreamFailedEventShouldFailover(payload, message))
			require.Equal(t, tt.want, svc_gateway.OpenAIStreamErrorEventShouldFailover(payload, message))
		})
	}
}

func TestOpenAIStream403PostOutputAccountSideEffectsIgnoreRequestPermissionErrors(t *testing.T) {
	repo := &openAIStream403AccountRepo{}
	rateLimits := &svc_gateway.RateLimitService{InternalAccountRepo: repo}
	svc := &svc_gateway.OpenAIGatewayService{InternalRateLimitService: rateLimits}
	account := &svc_contracts.Account{ID: 918, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	payload := []byte(`{"type":"error","error":{"type":"permission_error","code":"forbidden","status_code":403,"message":"access denied for this request"}}`)

	status, disabled := svc.HandleOpenAIStreamTerminalAccountSideEffects(nil, account, payload, "access denied for this request", nil)

	require.Equal(t, http.StatusForbidden, status)
	require.False(t, disabled)
	require.Zero(t, repo.setErrorCalls)
	require.False(t, svc.IsOpenAIAccountRuntimeBlocked(account))
}

func TestOpenAIStream403ExplicitCredentialAuthAppliesAccountSideEffects(t *testing.T) {
	repo := &openAIStream403AccountRepo{}
	rateLimits := &svc_gateway.RateLimitService{InternalAccountRepo: repo}
	svc := &svc_gateway.OpenAIGatewayService{InternalRateLimitService: rateLimits}
	account := &svc_contracts.Account{ID: 917, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	payload := []byte(`{"type":"error","error":{"type":"permission_error","code":"invalid_api_key","status_code":403,"message":"credential rejected"}}`)

	status, disabled := svc.HandleOpenAIStreamTerminalAccountSideEffects(nil, account, payload, "credential rejected", nil)

	require.Equal(t, http.StatusForbidden, status)
	require.True(t, disabled)
	require.Equal(t, 1, repo.setErrorCalls)
	require.True(t, svc.IsOpenAIAccountRuntimeBlocked(account))
}

func TestOpenAIWSStandaloneFailedStructured403AppliesAccountSideEffectsOnce(t *testing.T) {
	repo := &openAIStream403AccountRepo{}
	svc := &svc_gateway.OpenAIGatewayService{InternalRateLimitService: &svc_gateway.RateLimitService{InternalAccountRepo: repo}}
	account := &svc_contracts.Account{ID: 923, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	failed := []byte(`{"type":"response.failed","response":{"error":{"type":"permission_error","code":"invalid_api_key","status_code":403,"message":"credential rejected"}}}`)

	require.True(t, svc.HandleOpenAIWSFailureAccountSideEffects(context.Background(), account, "gpt-5", nil, failed))
	require.Equal(t, 1, repo.setErrorCalls)
	require.True(t, svc.IsOpenAIAccountRuntimeBlocked(account))
}

func TestOpenAIWSPairedStructured403SideEffectsCanBeDeduplicated(t *testing.T) {
	repo := &openAIStream403AccountRepo{}
	svc := &svc_gateway.OpenAIGatewayService{InternalRateLimitService: &svc_gateway.RateLimitService{InternalAccountRepo: repo}}
	account := &svc_contracts.Account{ID: 924, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	errorEvent := []byte(`{"type":"error","error":{"code":"workspace_suspended","status_code":403,"message":"workspace is suspended"}}`)
	failedEvent := []byte(`{"type":"response.failed","response":{"error":{"code":"workspace_suspended","status_code":403,"message":"workspace is suspended"}}}`)

	applied := svc.HandleOpenAIWSFailureAccountSideEffects(context.Background(), account, "gpt-5", nil, errorEvent)
	if !applied {
		applied = svc.HandleOpenAIWSFailureAccountSideEffects(context.Background(), account, "gpt-5", nil, failedEvent)
	}

	require.True(t, applied)
	require.Equal(t, 1, repo.setErrorCalls)
}

func TestOpenAIStreamAccessStateAppliesAccountHealthBeforeFailover(t *testing.T) {
	svc := &svc_gateway.OpenAIGatewayService{}
	account := &svc_contracts.Account{ID: 919, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeSetupToken}
	payload := []byte(`{"type":"response.failed","response":{"error":{"code":"workspace_suspended","message":"workspace is suspended"}}}`)

	status, disabled := svc.HandleOpenAIStreamTerminalAccountSideEffects(nil, account, payload, "workspace is suspended", nil)

	require.Equal(t, http.StatusForbidden, status)
	require.True(t, disabled)
	require.True(t, svc.IsOpenAIAccountRuntimeBlocked(account))
}

func TestOpenAIStreamPairedFailureAppliesAccountSideEffectsOnce(t *testing.T) {
	const upstream = "data: {\"type\":\"response.output_text.delta\",\"delta\":\"partial\"}\n\n" +
		"data: {\"type\":\"error\",\"error\":{\"status_code\":403,\"code\":\"workspace_suspended\",\"message\":\"workspace is suspended\"}}\n\n" +
		"data: {\"type\":\"response.failed\",\"response\":{\"id\":\"resp_failed\",\"error\":{\"status_code\":403,\"code\":\"workspace_suspended\",\"message\":\"workspace is suspended\"}}}\n\n"

	t.Run("native", func(t *testing.T) {
		gin.SetMode(gin.TestMode)
		repo := &openAIStream403AccountRepo{}
		svc := &svc_gateway.OpenAIGatewayService{
			Cfg:                      &config.Config{},
			ToolCorrector:            svc_gateway.NewCodexToolCorrector(),
			InternalRateLimitService: &svc_gateway.RateLimitService{InternalAccountRepo: repo},
		}
		account := &svc_contracts.Account{ID: 921, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
		recorder := newOpenAIResponseFlushRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
		resp := &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
			Body:       io.NopCloser(strings.NewReader(upstream)),
		}

		result, err := svc.HandleStreamingResponse(context.Background(), resp, c, account, time.Now(), "gpt-5", "gpt-5")

		require.Error(t, err)
		require.NotNil(t, result)
		require.Equal(t, 1, repo.setErrorCalls)
	})

	t.Run("passthrough", func(t *testing.T) {
		gin.SetMode(gin.TestMode)
		repo := &openAIStream403AccountRepo{}
		svc := &svc_gateway.OpenAIGatewayService{
			Cfg:                      &config.Config{},
			InternalRateLimitService: &svc_gateway.RateLimitService{InternalAccountRepo: repo},
		}
		account := &svc_contracts.Account{ID: 922, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
		writer := &passthroughFlushTestWriter{
			ResponseWriter:  c.Writer,
			recorder:        recorder,
			failAfterWrites: -1,
		}
		c.Writer = writer
		resp := &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
			Body:       io.NopCloser(strings.NewReader(upstream)),
		}

		result, err := svc.HandleStreamingResponsePassthrough(
			context.Background(), resp, c, account, time.Now(), "gpt-5", "gpt-5",
		)

		require.Error(t, err)
		require.NotNil(t, result)
		require.Equal(t, 1, repo.setErrorCalls)
	})
}

func TestOpenAIStreamOAuthLike429GetsDeadlineWithoutImmediateRuntimeBlock(t *testing.T) {
	for _, accountType := range []string{svc_contracts.AccountTypeOAuth, svc_contracts.AccountTypeSetupToken} {
		t.Run(accountType, func(t *testing.T) {
			svc := &svc_gateway.OpenAIGatewayService{}
			account := &svc_contracts.Account{ID: 920, Platform: svc_contracts.PlatformOpenAI, Type: accountType}
			payload := []byte(`{"type":"error","error":{"type":"rate_limit_error","code":"rate_limit_exceeded","message":"slow down"}}`)
			status, disabled := svc.HandleOpenAIStreamTerminalAccountSideEffects(nil, account, payload, "slow down", nil)
			err := svc.NewOpenAIAccountFailoverError(account, status, nil, payload, "slow down", disabled, false)

			require.Equal(t, http.StatusTooManyRequests, status)
			require.False(t, disabled)
			require.True(t, err.RetryableOnSameAccount)
			require.False(t, err.SameAccountRetryDeadline.IsZero())
			require.False(t, svc.IsOpenAIAccountRuntimeBlocked(account))
		})
	}
}
