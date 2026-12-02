//go:build unit

package gateway_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	antigravity "github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	tlsfingerprint "github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	io "io"
	http "net/http"
	strings "strings"
	testing "testing"
	time "time"
)

// epFixedUpstream returns a fixed response for every request.
type epFixedUpstream struct {
	statusCode int
	body       string
	calls      int
}

func (u *epFixedUpstream) Do(req *http.Request, proxyURL string, accountID int64, accountConcurrency int) (*http.Response, error) {
	u.calls++
	return &http.Response{
		StatusCode: u.statusCode,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(u.body)),
	}, nil
}

func (u *epFixedUpstream) DoWithTLS(req *http.Request, proxyURL string, accountID int64, accountConcurrency int, profile *tlsfingerprint.Profile) (*http.Response, error) {
	return u.Do(req, proxyURL, accountID, accountConcurrency)
}

// epAccountRepo records SetTempUnschedulable / SetError calls.
type epAccountRepo struct {
	mockAccountRepoForGemini
	tempCalls   int
	setErrCalls int
}

func (r *epAccountRepo) SetTempUnschedulable(_ context.Context, _ int64, _ time.Time, _ string) error {
	r.tempCalls++
	return nil
}

func (r *epAccountRepo) SetError(_ context.Context, _ int64, _ string) error {
	r.setErrCalls++
	return nil
}

func saveAndSetBaseURLs(t *testing.T) {
	t.Helper()
	oldBaseURLs := append([]string(nil), antigravity.BaseURLs...)
	oldAvail := antigravity.DefaultURLAvailability
	antigravity.BaseURLs = []string{"https://ep-test.example"}
	antigravity.DefaultURLAvailability = antigravity.NewURLAvailability(time.Minute)
	t.Cleanup(func() {
		antigravity.BaseURLs = oldBaseURLs
		antigravity.DefaultURLAvailability = oldAvail
	})
}

func newRetryParams(account *svc_contracts.Account, upstream svc_contracts.HTTPUpstream, handleError func(context.Context, string, *svc_contracts.Account, int, http.Header, []byte, string, int64, string, bool) *svc_contracts.HandleModelRateLimitResult) svc_settings.AntigravityRetryLoopParams {
	return svc_settings.AntigravityRetryLoopParams{
		Ctx:                    context.Background(),
		InternalPrefix:         "[ep-test]",
		InternalAccount:        account,
		InternalAccessToken:    "token",
		InternalAction:         "generateContent",
		InternalBody:           []byte(`{"input":"test"}`),
		HttpUpstream:           upstream,
		InternalRequestedModel: "claude-sonnet-4-5",
		HandleError:            handleError,
	}
}

func TestRetryLoop_ErrorPolicy_CustomErrorCodes(t *testing.T) {
	tests := []struct {
		name              string
		upstreamStatus    int
		upstreamBody      string
		customCodes       []any
		expectHandleError int
		expectUpstream    int
		expectStatusCode  int
	}{
		{
			name:              "429_in_custom_codes_matched",
			upstreamStatus:    429,
			upstreamBody:      `{"error":"rate limited"}`,
			customCodes:       []any{float64(429)},
			expectHandleError: 1,
			expectUpstream:    1,
			expectStatusCode:  429,
		},
		{
			name:              "429_not_in_custom_codes_skipped",
			upstreamStatus:    429,
			upstreamBody:      `{"error":"rate limited"}`,
			customCodes:       []any{float64(500)},
			expectHandleError: 0,
			expectUpstream:    1,
			expectStatusCode:  500,
		},
		{
			name:              "500_in_custom_codes_matched",
			upstreamStatus:    500,
			upstreamBody:      `{"error":"internal"}`,
			customCodes:       []any{float64(500)},
			expectHandleError: 1,
			expectUpstream:    1,
			expectStatusCode:  500,
		},
		{
			name:              "500_not_in_custom_codes_skipped",
			upstreamStatus:    500,
			upstreamBody:      `{"error":"internal"}`,
			customCodes:       []any{float64(429)},
			expectHandleError: 0,
			expectUpstream:    1,
			expectStatusCode:  500,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			saveAndSetBaseURLs(t)

			upstream := &epFixedUpstream{statusCode: tt.upstreamStatus, body: tt.upstreamBody}
			repo := &epAccountRepo{}
			rlSvc := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)

			account := &svc_contracts.Account{
				ID:          100,
				Type:        svc_contracts.AccountTypeAPIKey,
				Platform:    svc_contracts.PlatformAntigravity,
				Schedulable: true,
				Status:      svc_contracts.StatusActive,
				Concurrency: 1,
				Credentials: map[string]any{
					"custom_error_codes_enabled": true,
					"custom_error_codes":         tt.customCodes,
				},
			}

			svc := &svc_gateway.AntigravityGatewayService{InternalRateLimitService: rlSvc}

			var handleErrorCount int
			p := newRetryParams(account, upstream, func(_ context.Context, _ string, _ *svc_contracts.Account, _ int, _ http.Header, _ []byte, _ string, _ int64, _ string, _ bool) *svc_contracts.HandleModelRateLimitResult {
				handleErrorCount++
				return nil
			})

			result, err := svc.AntigravityRetryLoop(p)

			require.NoError(t, err)
			require.NotNil(t, result)
			require.NotNil(t, result.Resp)
			defer func() { _ = result.Resp.Body.Close() }()

			require.Equal(t, tt.expectStatusCode, result.Resp.StatusCode)
			require.Equal(t, tt.expectHandleError, handleErrorCount, "handleError call count")
			require.Equal(t, tt.expectUpstream, upstream.calls, "upstream call count")
		})
	}
}

func TestRetryLoop_ErrorPolicy_TempUnschedulable(t *testing.T) {
	tempRulesAccount := func(rules []any) *svc_contracts.Account {
		return &svc_contracts.Account{
			ID:          200,
			Type:        svc_contracts.AccountTypeOAuth,
			Platform:    svc_contracts.PlatformAntigravity,
			Schedulable: true,
			Status:      svc_contracts.StatusActive,
			Concurrency: 1,
			Credentials: map[string]any{
				"temp_unschedulable_enabled": true,
				"temp_unschedulable_rules":   rules,
			},
		}
	}

	overloadedRule := map[string]any{
		"error_code":       float64(503),
		"keywords":         []any{"overloaded"},
		"duration_minutes": float64(10),
	}

	rateLimitRule := map[string]any{
		"error_code":       float64(429),
		"keywords":         []any{"rate limited keyword"},
		"duration_minutes": float64(5),
	}

	t.Run("503_overloaded_matches_rule", func(t *testing.T) {
		saveAndSetBaseURLs(t)

		upstream := &epFixedUpstream{statusCode: 503, body: `overloaded`}
		repo := &epAccountRepo{}
		rlSvc := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
		svc := &svc_gateway.AntigravityGatewayService{InternalRateLimitService: rlSvc}

		account := tempRulesAccount([]any{overloadedRule})
		p := newRetryParams(account, upstream, func(_ context.Context, _ string, _ *svc_contracts.Account, _ int, _ http.Header, _ []byte, _ string, _ int64, _ string, _ bool) *svc_contracts.HandleModelRateLimitResult {
			t.Error("handleError should not be called for temp unschedulable")
			return nil
		})

		result, err := svc.AntigravityRetryLoop(p)

		require.Nil(t, result)
		var switchErr *svc_contracts.AntigravityAccountSwitchError
		require.ErrorAs(t, err, &switchErr)
		require.Equal(t, account.ID, switchErr.OriginalAccountID)
		require.Equal(t, 1, upstream.calls, "should not retry")
	})

	t.Run("429_rate_limited_keyword_matches_rule", func(t *testing.T) {
		saveAndSetBaseURLs(t)

		upstream := &epFixedUpstream{statusCode: 429, body: `rate limited keyword`}
		repo := &epAccountRepo{}
		rlSvc := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
		svc := &svc_gateway.AntigravityGatewayService{InternalRateLimitService: rlSvc}

		account := tempRulesAccount([]any{rateLimitRule})
		p := newRetryParams(account, upstream, func(_ context.Context, _ string, _ *svc_contracts.Account, _ int, _ http.Header, _ []byte, _ string, _ int64, _ string, _ bool) *svc_contracts.HandleModelRateLimitResult {
			t.Error("handleError should not be called for temp unschedulable")
			return nil
		})

		result, err := svc.AntigravityRetryLoop(p)

		require.Nil(t, result)
		var switchErr *svc_contracts.AntigravityAccountSwitchError
		require.ErrorAs(t, err, &switchErr)
		require.Equal(t, account.ID, switchErr.OriginalAccountID)
		require.Equal(t, 1, upstream.calls, "should not retry")
	})

	t.Run("503_body_no_match_continues_default_retry", func(t *testing.T) {
		saveAndSetBaseURLs(t)

		upstream := &epFixedUpstream{statusCode: 503, body: `random`}
		repo := &epAccountRepo{}
		rlSvc := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
		svc := &svc_gateway.AntigravityGatewayService{InternalRateLimitService: rlSvc}

		account := tempRulesAccount([]any{overloadedRule})

		// Use a short-lived context: the backoff sleep (~1s) will be
		// interrupted, proving the code entered the default retry path
		// instead of breaking early via error policy.
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		p := newRetryParams(account, upstream, func(_ context.Context, _ string, _ *svc_contracts.Account, _ int, _ http.Header, _ []byte, _ string, _ int64, _ string, _ bool) *svc_contracts.HandleModelRateLimitResult {
			return nil
		})
		p.Ctx = ctx

		result, err := svc.AntigravityRetryLoop(p)

		// Context cancellation during backoff proves default retry was entered
		require.Nil(t, result)
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.GreaterOrEqual(t, upstream.calls, 1, "should have called upstream at least once")
	})
}

func TestRetryLoop_ErrorPolicy_NilRateLimitService(t *testing.T) {
	saveAndSetBaseURLs(t)

	upstream := &epFixedUpstream{statusCode: 429, body: `{"error":"rate limited"}`}
	// rateLimitService is nil — must not panic
	svc := &svc_gateway.AntigravityGatewayService{InternalRateLimitService: nil}

	account := &svc_contracts.Account{
		ID:          300,
		Type:        svc_contracts.AccountTypeOAuth,
		Platform:    svc_contracts.PlatformAntigravity,
		Schedulable: true,
		Status:      svc_contracts.StatusActive,
		Concurrency: 1,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	p := newRetryParams(account, upstream, func(_ context.Context, _ string, _ *svc_contracts.Account, _ int, _ http.Header, _ []byte, _ string, _ int64, _ string, _ bool) *svc_contracts.HandleModelRateLimitResult {
		return nil
	})
	p.Ctx = ctx

	// Should not panic; enters the default retry path (eventually times out)
	result, err := svc.AntigravityRetryLoop(p)

	require.Nil(t, result)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.GreaterOrEqual(t, upstream.calls, 1)
}

func TestRetryLoop_ErrorPolicy_NoPolicy_OriginalBehavior(t *testing.T) {
	saveAndSetBaseURLs(t)

	upstream := &epFixedUpstream{statusCode: 429, body: `{"error":"rate limited"}`}
	repo := &epAccountRepo{}
	rlSvc := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	svc := &svc_gateway.AntigravityGatewayService{InternalRateLimitService: rlSvc}

	// Plain OAuth account with no error policy configured
	account := &svc_contracts.Account{
		ID:          400,
		Type:        svc_contracts.AccountTypeOAuth,
		Platform:    svc_contracts.PlatformAntigravity,
		Schedulable: true,
		Status:      svc_contracts.StatusActive,
		Concurrency: 1,
	}

	var handleErrorCount int
	p := newRetryParams(account, upstream, func(_ context.Context, _ string, _ *svc_contracts.Account, _ int, _ http.Header, _ []byte, _ string, _ int64, _ string, _ bool) *svc_contracts.HandleModelRateLimitResult {
		handleErrorCount++
		return nil
	})

	result, err := svc.AntigravityRetryLoop(p)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.Resp)
	defer func() { _ = result.Resp.Body.Close() }()

	require.Equal(t, http.StatusTooManyRequests, result.Resp.StatusCode)
	require.Equal(t, svc_gateway.AntigravityMaxRetries, upstream.calls, "should exhaust all retries")
	require.Equal(t, 1, handleErrorCount, "handleError should be called once after retries exhausted")
}

type epTrackingRepo struct {
	mockAccountRepoForGemini
	rateLimitedCalls int
	rateLimitedID    int64
	setErrCalls      int
	setErrID         int64
	tempCalls        int
}

func (r *epTrackingRepo) SetRateLimited(_ context.Context, id int64, _ time.Time) error {
	r.rateLimitedCalls++
	r.rateLimitedID = id
	return nil
}

func (r *epTrackingRepo) SetError(_ context.Context, id int64, _ string) error {
	r.setErrCalls++
	r.setErrID = id
	return nil
}

func (r *epTrackingRepo) SetTempUnschedulable(_ context.Context, _ int64, _ time.Time, _ string) error {
	r.tempCalls++
	return nil
}

func TestCustomErrorCode599_SkippedErrors_Return500_NoRateLimit(t *testing.T) {
	errorCodes := []int{429, 500, 503, 401, 403}

	for _, upstreamStatus := range errorCodes {
		t.Run(http.StatusText(upstreamStatus), func(t *testing.T) {
			saveAndSetBaseURLs(t)

			upstream := &epFixedUpstream{
				statusCode: upstreamStatus,
				body:       `{"error":"some upstream error"}`,
			}
			repo := &epTrackingRepo{}
			rlSvc := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
			svc := &svc_gateway.AntigravityGatewayService{InternalRateLimitService: rlSvc}

			account := &svc_contracts.Account{
				ID:          500,
				Type:        svc_contracts.AccountTypeAPIKey,
				Platform:    svc_contracts.PlatformAntigravity,
				Schedulable: true,
				Status:      svc_contracts.StatusActive,
				Concurrency: 1,
				Credentials: map[string]any{
					"custom_error_codes_enabled": true,
					"custom_error_codes":         []any{float64(599)},
				},
			}

			var handleErrorCount int
			p := newRetryParams(account, upstream, func(_ context.Context, _ string, _ *svc_contracts.Account, _ int, _ http.Header, _ []byte, _ string, _ int64, _ string, _ bool) *svc_contracts.HandleModelRateLimitResult {
				handleErrorCount++
				return nil
			})

			result, err := svc.AntigravityRetryLoop(p)

			// 不应返回 error（Skipped 不触发账号切换）
			require.NoError(t, err, "should not return error")
			require.NotNil(t, result, "result should not be nil")
			require.NotNil(t, result.Resp, "response should not be nil")
			defer func() { _ = result.Resp.Body.Close() }()

			// 状态码必须是 500（不透传原始状态码）
			require.Equal(t, http.StatusInternalServerError, result.Resp.StatusCode,
				"skipped error should return 500, not %d", upstreamStatus)

			// 不调用 handleError
			require.Equal(t, 0, handleErrorCount,
				"handleError should NOT be called for skipped errors")

			// 不标记限流
			require.Equal(t, 0, repo.rateLimitedCalls,
				"SetRateLimited should NOT be called for skipped errors")

			// 不停止调度
			require.Equal(t, 0, repo.setErrCalls,
				"SetError should NOT be called for skipped errors")

			// 只调用一次上游（不重试）
			require.Equal(t, 1, upstream.calls,
				"should call upstream exactly once (no retry)")
		})
	}
}
