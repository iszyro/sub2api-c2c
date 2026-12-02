//go:build unit

package settings_test

import (
	context "context"
	ctxkey "github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	http "net/http"
	testing "testing"
	time "time"
)

func TestIsSingleAccountRetry_ProbeEvaluatedLazilyOnce(t *testing.T) {
	calls := 0
	ctx := svc_gateway.WithSingleAccountRetryProbe(context.Background(), func(context.Context) bool {
		calls++
		return true
	})
	require.Zero(t, calls, "挂载时不应判定")

	require.True(t, svc_gateway.IsSingleAccountRetry(ctx))
	require.True(t, svc_gateway.IsSingleAccountRetry(ctx))
	require.Equal(t, 1, calls, "同一请求内只判定一次")
}

func TestIsSingleAccountRetry_ProbeFalse(t *testing.T) {
	ctx := svc_gateway.WithSingleAccountRetryProbe(context.Background(), func(context.Context) bool { return false })
	require.False(t, svc_gateway.IsSingleAccountRetry(ctx))
}

func TestIsSingleAccountRetry_ExplicitFlagOverridesProbe(t *testing.T) {
	calls := 0
	probe := func(context.Context) bool {
		calls++
		return false
	}

	ctx := svc_gateway.WithSingleAccountRetryProbe(context.Background(), probe)
	ctx = svc_orchestration.WithSingleAccountRetry(ctx, true, false)
	require.True(t, svc_gateway.IsSingleAccountRetry(ctx))

	legacy := context.WithValue(svc_gateway.WithSingleAccountRetryProbe(context.Background(), probe), ctxkey.SingleAccountRetry, true)
	require.True(t, svc_gateway.IsSingleAccountRetry(legacy))

	explicitFalse := svc_orchestration.WithSingleAccountRetry(svc_gateway.WithSingleAccountRetryProbe(context.Background(), func(context.Context) bool {
		calls++
		return true
	}), false, false)
	require.False(t, svc_gateway.IsSingleAccountRetry(explicitFalse))

	require.Zero(t, calls, "显式标记存在时不应触发判定")
}

func TestIsSingleAccountRetry_ProbeIgnoresCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(svc_gateway.WithSingleAccountRetryProbe(context.Background(), func(probeCtx context.Context) bool {
		return probeCtx.Err() == nil
	}))
	cancel()
	require.True(t, svc_gateway.IsSingleAccountRetry(ctx))
}

func TestIsSingleAccountRetry_ProbeSurvivesMetadataUpdates(t *testing.T) {
	ctx := svc_gateway.WithSingleAccountRetryProbe(context.Background(), func(context.Context) bool { return true })
	ctx = svc_orchestration.WithAccountSwitchCount(ctx, 1, false)
	ctx = svc_orchestration.WithThinkingEnabled(ctx, true, false)
	require.True(t, svc_gateway.IsSingleAccountRetry(ctx))
}

// groupRecordingAccountRepo 记录单平台分组查询的分组与平台。
type groupRecordingAccountRepo struct {
	*mockAccountRepoForPlatform
	groupIDs  []int64
	platforms []string
}

func (r *groupRecordingAccountRepo) ListSchedulableByGroupIDAndPlatform(ctx context.Context, groupID int64, platform string) ([]svc_contracts.Account, error) {
	r.groupIDs = append(r.groupIDs, groupID)
	r.platforms = append(r.platforms, platform)
	return r.mockAccountRepoForPlatform.ListSchedulableByGroupIDAndPlatform(ctx, groupID, platform)
}

func newSingleAntigravityProbeTestService(accounts ...svc_contracts.Account) (*svc_gateway.GatewayService, *groupRecordingAccountRepo) {
	repo := &groupRecordingAccountRepo{mockAccountRepoForPlatform: &mockAccountRepoForPlatform{accounts: accounts}}
	return &svc_gateway.GatewayService{InternalAccountRepo: repo}, repo
}

func probeTestAccount(id int64, platform string) svc_contracts.Account {
	return svc_contracts.Account{ID: id, Platform: platform, Status: svc_contracts.StatusActive, Schedulable: true}
}

func TestWithSingleAntigravityAccountGroupProbe_QueriesOnlyWhenRead(t *testing.T) {
	svc, repo := newSingleAntigravityProbeTestService(probeTestAccount(1, svc_contracts.PlatformAntigravity))
	groupID := int64(42)

	ctx := svc.WithSingleAntigravityAccountGroupProbe(context.Background(), &groupID)
	require.Empty(t, repo.groupIDs, "挂载时不应查询账号")

	require.True(t, svc_gateway.IsSingleAccountRetry(ctx))
	require.True(t, svc_gateway.IsSingleAccountRetry(ctx))
	require.Equal(t, []int64{42}, repo.groupIDs)
	require.Equal(t, []string{svc_contracts.PlatformAntigravity}, repo.platforms)
}

func TestWithSingleAntigravityAccountGroupProbe_UsesGroupAtMountTime(t *testing.T) {
	svc, repo := newSingleAntigravityProbeTestService(probeTestAccount(1, svc_contracts.PlatformAntigravity))
	groupID := int64(42)

	ctx := svc.WithSingleAntigravityAccountGroupProbe(context.Background(), &groupID)
	groupID = 99

	require.True(t, svc_gateway.IsSingleAccountRetry(ctx))
	require.Equal(t, []int64{42}, repo.groupIDs)
}

func TestWithSingleAntigravityAccountGroupProbe_CountsOnlyAntigravityAccounts(t *testing.T) {
	groupID := int64(42)
	tests := []struct {
		name     string
		accounts []svc_contracts.Account
		want     bool
	}{
		{name: "no antigravity accounts", accounts: []svc_contracts.Account{probeTestAccount(1, svc_contracts.PlatformGemini)}, want: false},
		{name: "single antigravity account", accounts: []svc_contracts.Account{probeTestAccount(1, svc_contracts.PlatformAntigravity), probeTestAccount(2, svc_contracts.PlatformGemini)}, want: true},
		{name: "two antigravity accounts", accounts: []svc_contracts.Account{probeTestAccount(1, svc_contracts.PlatformAntigravity), probeTestAccount(2, svc_contracts.PlatformAntigravity)}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := newSingleAntigravityProbeTestService(tt.accounts...)
			ctx := svc.WithSingleAntigravityAccountGroupProbe(context.Background(), &groupID)
			require.Equal(t, tt.want, svc_gateway.IsSingleAccountRetry(ctx))
		})
	}
}

func runRateLimitedPreCheckWithProbe(t *testing.T, single bool) (*svc_gateway.AntigravityRetryLoopResult, *recordingOKUpstream, error) {
	t.Helper()
	upstream := &recordingOKUpstream{}
	account := &svc_contracts.Account{
		ID:          30,
		Type:        svc_contracts.AccountTypeOAuth,
		Platform:    svc_contracts.PlatformAntigravity,
		Schedulable: true,
		Status:      svc_contracts.StatusActive,
		Concurrency: 1,
		Extra: map[string]any{
			svc_contracts.ModelRateLimitsKey: map[string]any{
				"claude-sonnet-4-5": map[string]any{
					"rate_limit_reset_at": time.Now().Add(30 * time.Second).Format(time.RFC3339),
				},
			},
		},
	}
	ctx := svc_gateway.WithSingleAccountRetryProbe(context.Background(), func(context.Context) bool { return single })
	svc := &svc_gateway.AntigravityGatewayService{}
	result, err := svc.AntigravityRetryLoop(svc_settings.AntigravityRetryLoopParams{
		Ctx:                    ctx,
		InternalPrefix:         "[test]",
		InternalAccount:        account,
		InternalAccessToken:    "token",
		InternalAction:         "generateContent",
		InternalBody:           []byte(`{"input":"test"}`),
		HttpUpstream:           upstream,
		InternalRequestedModel: "claude-sonnet-4-5",
		HandleError: func(ctx context.Context, prefix string, account *svc_contracts.Account, statusCode int, headers http.Header, body []byte, requestedModel string, groupID int64, sessionHash string, isStickySession bool) *svc_contracts.HandleModelRateLimitResult {
			return nil
		},
	})
	return result, upstream, err
}

func TestAntigravityRetryLoop_PreCheck_ProbeSingleAccount_SkipsRateLimit(t *testing.T) {
	result, upstream, err := runRateLimitedPreCheckWithProbe(t, true)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.Resp)
	require.Equal(t, http.StatusOK, result.Resp.StatusCode)
	require.Equal(t, 1, upstream.calls)
}

func TestAntigravityRetryLoop_PreCheck_ProbeMultiAccount_SwitchesOnRateLimit(t *testing.T) {
	result, upstream, err := runRateLimitedPreCheckWithProbe(t, false)

	require.Nil(t, result)
	var switchErr *svc_contracts.AntigravityAccountSwitchError
	require.ErrorAs(t, err, &switchErr)
	require.Equal(t, "claude-sonnet-4-5", switchErr.RateLimitedModel)
	require.Zero(t, upstream.calls)
}
