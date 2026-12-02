//go:build unit

package gateway_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_accountusage "github.com/Wei-Shaw/sub2api/internal/service/accountusage"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
	time "time"
)

func TestShouldFailoverGeminiUpstreamError(t *testing.T) {
	svc := &svc_gateway.GeminiMessagesCompatService{}

	tests := []struct {
		name       string
		statusCode int
		expected   bool
	}{
		{"401_failover", 401, true},
		{"403_failover", 403, true},
		{"429_failover", 429, true},
		{"529_failover", 529, true},
		{"500_failover", 500, true},
		{"502_failover", 502, true},
		{"503_failover", 503, true},
		{"400_no_failover", 400, false},
		{"404_no_failover", 404, false},
		{"422_no_failover", 422, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := svc.ShouldFailoverGeminiUpstreamError(tt.statusCode)
			require.Equal(t, tt.expected, got)
		})
	}
}

func TestCheckErrorPolicy_GeminiAccounts(t *testing.T) {
	tests := []struct {
		name       string
		account    *svc_contracts.Account
		statusCode int
		body       []byte
		expected   svc_gateway.ErrorPolicyResult
	}{
		{
			name: "gemini_apikey_custom_codes_hit",
			account: &svc_contracts.Account{
				ID:       100,
				Type:     svc_contracts.AccountTypeAPIKey,
				Platform: svc_contracts.PlatformGemini,
				Credentials: map[string]any{
					"custom_error_codes_enabled": true,
					"custom_error_codes":         []any{float64(429), float64(500)},
				},
			},
			statusCode: 429,
			body:       []byte(`{"error":"rate limited"}`),
			expected:   svc_gateway.ErrorPolicyMatched,
		},
		{
			name: "gemini_apikey_custom_codes_miss",
			account: &svc_contracts.Account{
				ID:       101,
				Type:     svc_contracts.AccountTypeAPIKey,
				Platform: svc_contracts.PlatformGemini,
				Credentials: map[string]any{
					"custom_error_codes_enabled": true,
					"custom_error_codes":         []any{float64(429)},
				},
			},
			statusCode: 500,
			body:       []byte(`{"error":"internal"}`),
			expected:   svc_gateway.ErrorPolicySkipped,
		},
		{
			name: "gemini_apikey_no_custom_codes_returns_none",
			account: &svc_contracts.Account{
				ID:       102,
				Type:     svc_contracts.AccountTypeAPIKey,
				Platform: svc_contracts.PlatformGemini,
			},
			statusCode: 500,
			body:       []byte(`{"error":"internal"}`),
			expected:   svc_gateway.ErrorPolicyNone,
		},
		{
			name: "gemini_apikey_temp_unschedulable_hit",
			account: &svc_contracts.Account{
				ID:       103,
				Type:     svc_contracts.AccountTypeAPIKey,
				Platform: svc_contracts.PlatformGemini,
				Credentials: map[string]any{
					"temp_unschedulable_enabled": true,
					"temp_unschedulable_rules": []any{
						map[string]any{
							"error_code":       float64(503),
							"keywords":         []any{"overloaded"},
							"duration_minutes": float64(10),
						},
					},
				},
			},
			statusCode: 503,
			body:       []byte(`overloaded service`),
			expected:   svc_gateway.ErrorPolicyTempUnscheduled,
		},
		{
			name: "gemini_apikey_temp_unschedulable_401_second_hit_returns_none",
			account: &svc_contracts.Account{
				ID:                      105,
				Type:                    svc_contracts.AccountTypeAPIKey,
				Platform:                svc_contracts.PlatformGemini,
				TempUnschedulableReason: `{"status_code":401,"until_unix":1735689600}`,
				Credentials: map[string]any{
					"temp_unschedulable_enabled": true,
					"temp_unschedulable_rules": []any{
						map[string]any{
							"error_code":       float64(401),
							"keywords":         []any{"unauthorized"},
							"duration_minutes": float64(10),
						},
					},
				},
			},
			statusCode: 401,
			body:       []byte(`unauthorized`),
			expected:   svc_gateway.ErrorPolicyNone,
		},
		{
			name: "gemini_custom_codes_override_temp_unschedulable",
			account: &svc_contracts.Account{
				ID:       104,
				Type:     svc_contracts.AccountTypeAPIKey,
				Platform: svc_contracts.PlatformGemini,
				Credentials: map[string]any{
					"custom_error_codes_enabled": true,
					"custom_error_codes":         []any{float64(503)},
					"temp_unschedulable_enabled": true,
					"temp_unschedulable_rules": []any{
						map[string]any{
							"error_code":       float64(503),
							"keywords":         []any{"overloaded"},
							"duration_minutes": float64(10),
						},
					},
				},
			},
			statusCode: 503,
			body:       []byte(`overloaded`),
			expected:   svc_gateway.ErrorPolicyMatched, // custom codes take precedence
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &errorPolicyRepoStub{}
			svc := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)

			result := svc.CheckErrorPolicy(context.Background(), tt.account, tt.statusCode, tt.body)
			require.Equal(t, tt.expected, result)
		})
	}
}

func TestGeminiErrorPolicyIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name                 string
		account              *svc_contracts.Account
		statusCode           int
		respBody             []byte
		expectFailover       bool // expect UpstreamFailoverError
		expectHandleError    bool // expect handleGeminiUpstreamError to be called
		expectShouldFailover bool // for None path, whether shouldFailover triggers
		expectModelScope     string
	}{
		{
			name: "custom_codes_matched_429_failover",
			account: &svc_contracts.Account{
				ID:       200,
				Type:     svc_contracts.AccountTypeAPIKey,
				Platform: svc_contracts.PlatformGemini,
				Credentials: map[string]any{
					"custom_error_codes_enabled": true,
					"custom_error_codes":         []any{float64(429)},
				},
			},
			statusCode:        429,
			respBody:          []byte(`{"error":"rate limited"}`),
			expectFailover:    true,
			expectHandleError: true,
		},
		{
			name: "custom_codes_skipped_500_failover",
			account: &svc_contracts.Account{
				ID:       201,
				Type:     svc_contracts.AccountTypeAPIKey,
				Platform: svc_contracts.PlatformGemini,
				Credentials: map[string]any{
					"custom_error_codes_enabled": true,
					"custom_error_codes":         []any{float64(429)},
				},
			},
			statusCode:        500,
			respBody:          []byte(`{"error":"internal"}`),
			expectFailover:    true,
			expectHandleError: false,
		},
		{
			name: "custom_codes_skipped_400_no_failover",
			account: &svc_contracts.Account{
				ID:       205,
				Type:     svc_contracts.AccountTypeAPIKey,
				Platform: svc_contracts.PlatformGemini,
				Credentials: map[string]any{
					"custom_error_codes_enabled": true,
					"custom_error_codes":         []any{float64(429)},
				},
			},
			statusCode:        400,
			respBody:          []byte(`{"error":"bad request"}`),
			expectFailover:    false,
			expectHandleError: false,
		},
		{
			name: "temp_unschedulable_matched_failover",
			account: &svc_contracts.Account{
				ID:       202,
				Type:     svc_contracts.AccountTypeAPIKey,
				Platform: svc_contracts.PlatformGemini,
				Credentials: map[string]any{
					"temp_unschedulable_enabled": true,
					"temp_unschedulable_rules": []any{
						map[string]any{
							"error_code":       float64(503),
							"keywords":         []any{"overloaded"},
							"duration_minutes": float64(10),
						},
					},
				},
			},
			statusCode:        503,
			respBody:          []byte(`overloaded`),
			expectFailover:    true,
			expectHandleError: false,
			expectModelScope:  "gemini-2.5-pro",
		},
		{
			name: "no_policy_429_failover_via_shouldFailover",
			account: &svc_contracts.Account{
				ID:       203,
				Type:     svc_contracts.AccountTypeAPIKey,
				Platform: svc_contracts.PlatformGemini,
			},
			statusCode:           429,
			respBody:             []byte(`{"error":"rate limited"}`),
			expectFailover:       true,
			expectHandleError:    true,
			expectShouldFailover: true,
		},
		{
			name: "no_policy_400_no_failover",
			account: &svc_contracts.Account{
				ID:       204,
				Type:     svc_contracts.AccountTypeAPIKey,
				Platform: svc_contracts.PlatformGemini,
			},
			statusCode:        400,
			respBody:          []byte(`{"error":"bad request"}`),
			expectFailover:    false,
			expectHandleError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &geminiErrorPolicyRepo{}
			rlSvc := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
			svc := &svc_gateway.GeminiMessagesCompatService{
				InternalAccountRepo:      repo,
				InternalRateLimitService: rlSvc,
			}

			writer := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(writer)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)

			// Simulate the Claude compat error handling path (same logic as native).
			// This mirrors the inline switch in handleClaudeCompat.
			var handleErrorCalled bool
			var gotFailover bool

			ctx := context.Background()
			statusCode := tt.statusCode
			respBody := tt.respBody
			account := tt.account
			headers := http.Header{}

			if svc.InternalRateLimitService != nil {
				policy := svc.InternalRateLimitService.CheckErrorPolicy(ctx, account, statusCode, respBody, "gemini-2.5-pro")
				switch policy {
				case svc_gateway.ErrorPolicySkipped:
					// Skipped → 不标记账号状态；可 failover 的状态码仍换号
					handleErrorCalled = false
					gotFailover = svc.SkippedErrorPolicyFailoverError(c, account, statusCode, respBody, "req-test") != nil
					goto verify
				case svc_gateway.ErrorPolicyMatched:
					svc.HandleGeminiUpstreamError(ctx, account, statusCode, headers, respBody)
					handleErrorCalled = true
					gotFailover = true
					goto verify
				case svc_gateway.ErrorPolicyTempUnscheduled:
					handleErrorCalled = false
					gotFailover = true
					goto verify
				}
			}

			// ErrorPolicyNone → original logic
			svc.HandleGeminiUpstreamError(ctx, account, statusCode, headers, respBody)
			handleErrorCalled = true
			if svc.ShouldFailoverGeminiUpstreamError(statusCode) {
				gotFailover = true
			}

		verify:
			require.Equal(t, tt.expectFailover, gotFailover, "failover mismatch")
			require.Equal(t, tt.expectHandleError, handleErrorCalled, "handleGeminiUpstreamError call mismatch")
			if tt.expectModelScope != "" {
				require.Equal(t, 1, repo.setModelRateLimitedCalls)
				require.Equal(t, tt.expectModelScope, repo.lastModelScope)
				require.Zero(t, repo.setTempCalls)
				require.Zero(t, repo.setRateLimitedCalls, "model temp rule must not be widened into an account rate limit")
			}

			if tt.expectShouldFailover {
				require.True(t, svc.ShouldFailoverGeminiUpstreamError(statusCode),
					"shouldFailoverGeminiUpstreamError should return true for status %d", statusCode)
			}
		})
	}
}

func TestSkippedErrorPolicyFailoverError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &svc_gateway.GeminiMessagesCompatService{}

	poolAccount := func(extra map[string]any) *svc_contracts.Account {
		creds := map[string]any{"pool_mode": true}
		for k, v := range extra {
			creds[k] = v
		}
		return &svc_contracts.Account{ID: 300, Type: svc_contracts.AccountTypeAPIKey, Platform: svc_contracts.PlatformGemini, Credentials: creds}
	}
	customCodesAccount := &svc_contracts.Account{
		ID: 301, Type: svc_contracts.AccountTypeAPIKey, Platform: svc_contracts.PlatformGemini,
		Credentials: map[string]any{
			"custom_error_codes_enabled": true,
			"custom_error_codes":         []any{float64(429)},
		},
	}

	tests := []struct {
		name              string
		account           *svc_contracts.Account
		statusCode        int
		expectFailover    bool
		expectSameAccount bool
	}{
		{"pool_500_failover_no_same_account_retry", poolAccount(nil), 500, true, false},
		{"pool_429_failover_with_same_account_retry", poolAccount(nil), 429, true, true},
		{"pool_custom_retry_codes_500", poolAccount(map[string]any{
			"pool_mode_retry_status_codes": []any{float64(500)},
		}), 500, true, true},
		{"pool_400_not_failover_worthy", poolAccount(nil), 400, false, false},
		{"custom_codes_miss_500_failover_no_same_account_retry", customCodesAccount, 500, true, false},
		{"custom_codes_miss_400_not_failover_worthy", customCodesAccount, 400, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(writer)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)

			body := []byte(`{"error":{"code":"bad_response_status_code","message":"openai_error"}}`)
			failoverErr := svc.SkippedErrorPolicyFailoverError(c, tt.account, tt.statusCode, body, "req-1")

			if !tt.expectFailover {
				require.Nil(t, failoverErr)
				return
			}
			require.NotNil(t, failoverErr)
			require.Equal(t, tt.statusCode, failoverErr.StatusCode)
			require.Equal(t, body, failoverErr.ResponseBody)
			require.Equal(t, tt.expectSameAccount, failoverErr.RetryableOnSameAccount)
			require.True(t, failoverErr.ShouldRetryNextAccount())
		})
	}
}

func TestGeminiErrorPolicy_NilRateLimitService(t *testing.T) {
	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalRateLimitService: nil,
	}

	// When rateLimitService is nil, error policy is skipped → falls through to
	// shouldFailoverGeminiUpstreamError (original logic).
	// Verify this doesn't panic and follows expected behavior.

	ctx := context.Background()
	account := &svc_contracts.Account{
		ID:       300,
		Type:     svc_contracts.AccountTypeAPIKey,
		Platform: svc_contracts.PlatformGemini,
		Credentials: map[string]any{
			"custom_error_codes_enabled": true,
			"custom_error_codes":         []any{float64(429)},
		},
	}

	// The nil check should prevent CheckErrorPolicy from being called
	if svc.InternalRateLimitService != nil {
		t.Fatal("rateLimitService should be nil for this test")
	}

	// shouldFailoverGeminiUpstreamError still works
	require.True(t, svc.ShouldFailoverGeminiUpstreamError(429))
	require.False(t, svc.ShouldFailoverGeminiUpstreamError(400))

	// handleGeminiUpstreamError should not panic with nil rateLimitService
	require.NotPanics(t, func() {
		svc.HandleGeminiUpstreamError(ctx, account, 500, http.Header{}, []byte(`error`))
	})
}

func TestHandleGeminiUpstreamError_GoogleOneCapacityExhaustedUsesTierCooldown(t *testing.T) {
	repo := &rateLimit429AccountRepoStub{}
	quotaSvc := svc_accountusage.NewGeminiQuotaService(&config.Config{}, nil)
	rlSvc := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, quotaSvc, nil)
	svc := &svc_gateway.GeminiMessagesCompatService{
		InternalAccountRepo:      repo,
		InternalRateLimitService: rlSvc,
	}

	account := &svc_contracts.Account{
		ID:       511,
		Platform: svc_contracts.PlatformGemini,
		Type:     svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{
			"oauth_type": "google_one",
			"tier_id":    "google_ai_pro",
		},
	}
	body := []byte(`{"error":{"code":429,"details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","domain":"cloudcode-pa.googleapis.com","metadata":{"model":"gemini-3.1-pro-preview"},"reason":"MODEL_CAPACITY_EXHAUSTED"}],"message":"No capacity available for model gemini-3.1-pro-preview on the server","status":"RESOURCE_EXHAUSTED"}}`)

	before := time.Now()
	svc.HandleGeminiUpstreamError(context.Background(), account, http.StatusTooManyRequests, http.Header{}, body)
	after := time.Now()

	require.Equal(t, 1, repo.rateLimitCalls)
	require.Equal(t, int64(511), repo.lastRateLimitID)
	require.WithinDuration(t, before.Add(5*time.Minute), repo.lastRateLimitReset, 2*time.Second)
	require.True(t, repo.lastRateLimitReset.After(before))
	require.True(t, repo.lastRateLimitReset.Before(after.Add(5*time.Minute).Add(2*time.Second)))
}

func TestHandleGeminiUpstreamError_PoolMode429(t *testing.T) {
	// 中转上游的真实 429 文案：不含 "per day"，也没有 quotaResetDelay，
	// 解析失败后 apikey 账号会落到 PST 午夜兜底。
	body := []byte(`{"error":{"code":429,"message":"You have exhausted your capacity on this model. Your quota will reset after 6h53m10s."}}`)

	tests := []struct {
		name              string
		account           *svc_contracts.Account
		expectRateLimited bool
	}{
		{
			name: "pool_mode_apikey_stays_in_pool",
			account: &svc_contracts.Account{
				ID:          600,
				Platform:    svc_contracts.PlatformGemini,
				Type:        svc_contracts.AccountTypeAPIKey,
				Credentials: map[string]any{"pool_mode": true},
			},
			expectRateLimited: false,
		},
		{
			name: "custom_error_codes_hit_overrides_pool_mode",
			account: &svc_contracts.Account{
				ID:       601,
				Platform: svc_contracts.PlatformGemini,
				Type:     svc_contracts.AccountTypeAPIKey,
				Credentials: map[string]any{
					"pool_mode":                  true,
					"custom_error_codes_enabled": true,
					"custom_error_codes":         []any{float64(429)},
				},
			},
			expectRateLimited: true,
		},
		{
			name: "custom_error_codes_miss_skips",
			account: &svc_contracts.Account{
				ID:       602,
				Platform: svc_contracts.PlatformGemini,
				Type:     svc_contracts.AccountTypeAPIKey,
				Credentials: map[string]any{
					"pool_mode":                  true,
					"custom_error_codes_enabled": true,
					"custom_error_codes":         []any{float64(500)},
				},
			},
			expectRateLimited: false,
		},
		{
			name: "non_pool_apikey_still_rate_limited",
			account: &svc_contracts.Account{
				ID:       603,
				Platform: svc_contracts.PlatformGemini,
				Type:     svc_contracts.AccountTypeAPIKey,
			},
			expectRateLimited: true,
		},
		{
			name: "oauth_account_ignores_pool_mode_flag",
			account: &svc_contracts.Account{
				ID:          604,
				Platform:    svc_contracts.PlatformGemini,
				Type:        svc_contracts.AccountTypeOAuth,
				Credentials: map[string]any{"pool_mode": true},
			},
			expectRateLimited: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &rateLimit429AccountRepoStub{}
			svc := &svc_gateway.GeminiMessagesCompatService{
				InternalAccountRepo:      repo,
				InternalRateLimitService: svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil),
			}

			svc.HandleGeminiUpstreamError(context.Background(), tt.account, http.StatusTooManyRequests, http.Header{}, body)

			if !tt.expectRateLimited {
				require.Zero(t, repo.rateLimitCalls, "池模式账号不应被标记账号级限流")
				return
			}
			require.Equal(t, 1, repo.rateLimitCalls)
			require.Equal(t, tt.account.ID, repo.lastRateLimitID)
			require.True(t, repo.lastRateLimitReset.After(time.Now()))
		})
	}
}

// Vertex（service_account）429 响应带 google.rpc.RetryInfo 时，应按 retryDelay 冷却，
// 而不是回退到 PST 午夜。
func TestHandleGeminiUpstreamError_VertexRetryInfoUsesParsedDelay(t *testing.T) {
	repo := &rateLimit429AccountRepoStub{}
	svc := &svc_gateway.GeminiMessagesCompatService{InternalAccountRepo: repo}

	account := &svc_contracts.Account{
		ID:       601,
		Platform: svc_contracts.PlatformGemini,
		Type:     svc_contracts.AccountTypeServiceAccount,
		Credentials: map[string]any{
			"project_id": "my-vertex-project",
			"location":   "global",
		},
	}
	body := []byte(`{"error":{"code":429,"message":"Resource exhausted. Please try again later.","status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.RetryInfo","retryDelay":"39s"}]}}`)

	before := time.Now()
	svc.HandleGeminiUpstreamError(context.Background(), account, http.StatusTooManyRequests, http.Header{}, body)

	require.Equal(t, 1, repo.rateLimitCalls)
	require.Equal(t, int64(601), repo.lastRateLimitID)
	require.WithinDuration(t, before.Add(39*time.Second), repo.lastRateLimitReset, 2*time.Second)
}

// Vertex（service_account）共享容量不足的 429 不写账号级限流：账号保持可调度，
// 由请求内的同号退避重试与换号消化。
func TestHandleGeminiUpstreamError_VertexSharedCapacityKeepsAccountSchedulable(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "object",
			body: `{"error":{"code":429,"message":"Resource exhausted. Please try again later. Please refer to https://cloud.google.com/vertex-ai/generative-ai/docs/error-code-429 for more details.","status":"RESOURCE_EXHAUSTED"}}`,
		},
		{
			name: "array_wrapped",
			body: `[{"error":{"code":429,"message":"Resource exhausted. Please try again later.","status":"RESOURCE_EXHAUSTED"}}]`,
		},
		{
			name: "empty_details",
			body: `{"error":{"code":429,"message":"Resource exhausted. Please try again later.","status":"RESOURCE_EXHAUSTED","details":[]}}`,
		},
		{
			name: "documented_comma_wording",
			body: `{"error":{"code":429,"message":"Resource exhausted, please try again later.","status":"RESOURCE_EXHAUSTED"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &rateLimit429AccountRepoStub{}
			svc := &svc_gateway.GeminiMessagesCompatService{InternalAccountRepo: repo}
			account := &svc_contracts.Account{
				ID:       602,
				Platform: svc_contracts.PlatformGemini,
				Type:     svc_contracts.AccountTypeServiceAccount,
				Credentials: map[string]any{
					"project_id": "my-vertex-project",
				},
			}

			svc.HandleGeminiUpstreamError(context.Background(), account, http.StatusTooManyRequests, http.Header{}, []byte(tt.body))

			require.Zero(t, repo.rateLimitCalls)
		})
	}
}

// Vertex（service_account）项目配额、预留吞吐等账号自身的 429 不带可解析的重置时间时，
// 走短冷却兜底，不冷却到 PST 午夜（按量付费没有每日配额，长冷却会导致整组不可用）。
func TestHandleGeminiUpstreamError_VertexAccountScoped429UsesShortCooldown(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "project_quota",
			body: `{"error":{"code":429,"message":"Quota exceeded for aiplatform.googleapis.com/generate_content_requests_per_minute_per_project_per_base_model with base model: gemini-2.5-pro. Please submit a quota increase request.","status":"RESOURCE_EXHAUSTED"}}`,
		},
		{
			name: "provisioned_throughput",
			body: `{"error":{"code":429,"message":"Too many requests. Exceeded the Provisioned Throughput.","status":"RESOURCE_EXHAUSTED"}}`,
		},
		{
			name: "quota_failure_details",
			body: `{"error":{"code":429,"message":"Resource exhausted. Please try again later.","status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.QuotaFailure","violations":[{"subject":"project"}]}]}}`,
		},
		{
			name: "other_status",
			body: `{"error":{"code":429,"message":"Too many requests.","status":"UNAVAILABLE"}}`,
		},
		{
			name: "unknown_wording",
			body: `{"error":{"code":429,"message":"Rate limit exceeded for requests per minute per project.","status":"RESOURCE_EXHAUSTED"}}`,
		},
		{
			name: "missing_message",
			body: `{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &rateLimit429AccountRepoStub{}
			svc := &svc_gateway.GeminiMessagesCompatService{InternalAccountRepo: repo}
			account := &svc_contracts.Account{
				ID:       604,
				Platform: svc_contracts.PlatformGemini,
				Type:     svc_contracts.AccountTypeServiceAccount,
				Credentials: map[string]any{
					"project_id": "my-vertex-project",
				},
			}

			before := time.Now()
			svc.HandleGeminiUpstreamError(context.Background(), account, http.StatusTooManyRequests, http.Header{}, []byte(tt.body))

			require.Equal(t, 1, repo.rateLimitCalls)
			require.Equal(t, int64(604), repo.lastRateLimitID)
			require.WithinDuration(t, before.Add(svc_gateway.GeminiVertexFallbackCooldown), repo.lastRateLimitReset, 2*time.Second)
			// 显式守护：不应被冷却超过 15 分钟（更不应到次日 PST 午夜）
			require.True(t, repo.lastRateLimitReset.Before(before.Add(15*time.Minute)))
		})
	}
}

// Vertex 共享容量形态的 429 只对 Vertex 账号豁免冷却：AI Studio 官方 API Key 与 Code Assist OAuth
// 收到同样的响应体仍按各自语义冷却。
func TestHandleGeminiUpstreamError_SharedCapacityBodyStillCoolsNonVertexAccounts(t *testing.T) {
	body := []byte(`{"error":{"code":429,"message":"Resource exhausted. Please try again later. Please refer to https://cloud.google.com/vertex-ai/generative-ai/docs/error-code-429 for more details.","status":"RESOURCE_EXHAUSTED"}}`)
	tests := []struct {
		name    string
		account *svc_contracts.Account
	}{
		{
			name:    "ai_studio_api_key",
			account: &svc_contracts.Account{ID: 605, Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{"api_key": "k"}},
		},
		{
			name: "code_assist_oauth",
			account: &svc_contracts.Account{ID: 606, Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{
				"oauth_type": "code_assist", "project_id": "my-code-assist-project",
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &rateLimit429AccountRepoStub{}
			svc := &svc_gateway.GeminiMessagesCompatService{InternalAccountRepo: repo}

			svc.HandleGeminiUpstreamError(context.Background(), tt.account, http.StatusTooManyRequests, http.Header{}, body)

			require.Equal(t, 1, repo.rateLimitCalls)
			require.Equal(t, tt.account.ID, repo.lastRateLimitID)
		})
	}
}

// Vertex 429 文案里给出了重试时长时按该时长冷却，不归为共享容量不足。
func TestHandleGeminiUpstreamError_VertexMessageRetryHintUsesParsedDelay(t *testing.T) {
	repo := &rateLimit429AccountRepoStub{}
	svc := &svc_gateway.GeminiMessagesCompatService{InternalAccountRepo: repo}
	account := &svc_contracts.Account{
		ID:       607,
		Platform: svc_contracts.PlatformGemini,
		Type:     svc_contracts.AccountTypeServiceAccount,
		Credentials: map[string]any{
			"project_id": "my-vertex-project",
		},
	}
	body := []byte(`{"error":{"code":429,"message":"Resource exhausted. Please retry in 5s","status":"RESOURCE_EXHAUSTED"}}`)

	before := time.Now()
	svc.HandleGeminiUpstreamError(context.Background(), account, http.StatusTooManyRequests, http.Header{}, body)

	require.Equal(t, 1, repo.rateLimitCalls)
	require.Equal(t, int64(607), repo.lastRateLimitID)
	require.WithinDuration(t, before.Add(5*time.Second), repo.lastRateLimitReset, 2*time.Second)
}

// API Key（AI Studio）无法解析重置时间时仍冷却到 PST 午夜，行为保持不变。
func TestHandleGeminiUpstreamError_APIKeyFallbackStillPSTMidnight(t *testing.T) {
	repo := &rateLimit429AccountRepoStub{}
	svc := &svc_gateway.GeminiMessagesCompatService{InternalAccountRepo: repo}

	account := &svc_contracts.Account{
		ID:       603,
		Platform: svc_contracts.PlatformGemini,
		Type:     svc_contracts.AccountTypeAPIKey,
	}
	body := []byte(`{"error":{"code":429,"message":"rate limit"}}`)

	svc.HandleGeminiUpstreamError(context.Background(), account, http.StatusTooManyRequests, http.Header{}, body)

	require.Equal(t, 1, repo.rateLimitCalls)
	require.Equal(t, int64(603), repo.lastRateLimitID)
	expected := time.Unix(*svc_gateway.NextGeminiDailyResetUnix(), 0)
	require.WithinDuration(t, expected, repo.lastRateLimitReset, 5*time.Second)
}

// 第三方上游 API Key 的 429 不套用 AI Studio 每日配额语义：只认显式重试时长，
// 否则走全局 429 兜底冷却（未配置时默认 5 秒）。
func TestHandleGeminiUpstreamError_ThirdPartyAPIKey429(t *testing.T) {
	const relayBaseURL = "https://relay.example.com"
	tests := []struct {
		name       string
		baseURL    string
		body       string
		expectWait time.Duration
		pstNight   bool
	}{
		{
			name:       "no_reset_time_uses_global_fallback",
			baseURL:    relayBaseURL,
			body:       `{"error":{"code":429,"message":"You have exhausted your capacity on this model. Your quota will reset after 6h53m10s."}}`,
			expectWait: svc_gateway.DefaultRateLimit429CooldownSeconds * time.Second,
		},
		{
			name:       "daily_quota_message_not_treated_as_pst_midnight",
			baseURL:    relayBaseURL,
			body:       `{"error":{"code":429,"message":"Quota exceeded for metric: generate_content_free_tier_requests, limit: 50 per day"}}`,
			expectWait: svc_gateway.DefaultRateLimit429CooldownSeconds * time.Second,
		},
		{
			name:       "explicit_quota_reset_delay_respected",
			baseURL:    relayBaseURL,
			body:       `{"error":{"code":429,"message":"rate limit","details":[{"metadata":{"quotaResetDelay":"42s"}}]}}`,
			expectWait: 42 * time.Second,
		},
		{
			name:     "official_base_url_keeps_pst_midnight",
			baseURL:  "https://generativelanguage.googleapis.com/",
			body:     `{"error":{"code":429,"message":"rate limit"}}`,
			pstNight: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &rateLimit429AccountRepoStub{}
			svc := &svc_gateway.GeminiMessagesCompatService{
				InternalAccountRepo:      repo,
				InternalRateLimitService: svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil),
			}
			account := &svc_contracts.Account{
				ID:          700,
				Platform:    svc_contracts.PlatformGemini,
				Type:        svc_contracts.AccountTypeAPIKey,
				Credentials: map[string]any{"base_url": tt.baseURL},
			}

			before := time.Now()
			svc.HandleGeminiUpstreamError(context.Background(), account, http.StatusTooManyRequests, http.Header{}, []byte(tt.body))

			require.Equal(t, 1, repo.rateLimitCalls)
			require.Equal(t, int64(700), repo.lastRateLimitID)
			if tt.pstNight {
				expected := time.Unix(*svc_gateway.NextGeminiDailyResetUnix(), 0)
				require.WithinDuration(t, expected, repo.lastRateLimitReset, 5*time.Second)
				return
			}
			require.WithinDuration(t, before.Add(tt.expectWait), repo.lastRateLimitReset, 2*time.Second)
		})
	}
}

type geminiErrorPolicyRepo struct {
	mockAccountRepoForGemini
	setErrorCalls            int
	setRateLimitedCalls      int
	setTempCalls             int
	setModelRateLimitedCalls int
	lastModelScope           string
}

func (r *geminiErrorPolicyRepo) SetError(_ context.Context, _ int64, _ string) error {
	r.setErrorCalls++
	return nil
}

func (r *geminiErrorPolicyRepo) SetRateLimited(_ context.Context, _ int64, _ time.Time) error {
	r.setRateLimitedCalls++
	return nil
}

func (r *geminiErrorPolicyRepo) SetTempUnschedulable(_ context.Context, _ int64, _ time.Time, _ string) error {
	r.setTempCalls++
	return nil
}

func (r *geminiErrorPolicyRepo) SetModelRateLimit(_ context.Context, _ int64, scope string, _ time.Time, _ ...string) error {
	r.setModelRateLimitedCalls++
	r.lastModelScope = scope
	return nil
}
