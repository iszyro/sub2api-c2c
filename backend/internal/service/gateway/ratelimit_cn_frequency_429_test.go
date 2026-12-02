//go:build unit

package gateway_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	http "net/http"
	testing "testing"
	time "time"
)

// 智谱 GLM Coding Plan 实测 429 文案：额度充裕时的「限频」。
const zhipuFrequencyLimitedBody = `{"error":{"code":"1302","message":"您的账户已达到速率限制，请您控制请求频率"}}`

// newZhipuCodingPlanAccount 构造一个智谱 Coding Plan 账号，Extra 带 5h/weekly
// 用量与重置快照（与 CNProviderQuotaService 写入的键一致）。
func newZhipuCodingPlanAccount(h5Used, weeklyUsed float64, resetIn time.Duration) *svc_contracts.Account {
	extra := map[string]any{
		svc_gateway.CnExtraKey(svc_contracts.PlatformZhipu, svc_orchestration.CnExtraSuffix5hUsed):     h5Used,
		svc_gateway.CnExtraKey(svc_contracts.PlatformZhipu, svc_orchestration.CnExtraSuffixWeeklyUsed): weeklyUsed,
	}
	if resetIn > 0 {
		extra[svc_gateway.CnExtraKey(svc_contracts.PlatformZhipu, svc_gateway.CnExtraSuffix5hReset)] = time.Now().Add(resetIn).UTC().Format(time.RFC3339)
		extra[svc_gateway.CnExtraKey(svc_contracts.PlatformZhipu, svc_gateway.CnExtraSuffixWeeklyReset)] = time.Now().Add(4 * 24 * time.Hour).UTC().Format(time.RFC3339)
	}
	return &svc_contracts.Account{
		ID:          701,
		Platform:    svc_contracts.PlatformZhipu,
		Type:        svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"account_mode": svc_orchestration.AccountModeCoding},
		Extra:       extra,
	}
}

func runZhipu429(service *svc_gateway.RateLimitService, account *svc_contracts.Account, body string) bool {
	return service.HandleUpstreamError(
		context.Background(),
		account,
		http.StatusTooManyRequests,
		http.Header{},
		[]byte(body),
	)
}

// 额度充裕 + 限频文案 → 走秒级 429 兜底，而不是冷却到 5h 窗口结束。
func TestHandleUpstreamError_ZhipuFrequency429UsesShortCooldown(t *testing.T) {
	repo := &rateLimitAccountRepoStub{}
	service := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	account := newZhipuCodingPlanAccount(12, 4, 4*time.Hour)

	runZhipu429(service, account, zhipuFrequencyLimitedBody)

	require.Equal(t, 0, repo.setErrorCalls, "a frequency 429 must never SetError")
	require.Equal(t, 1, repo.rateLimitedCalls)
	require.Equal(t, account.ID, repo.lastRateLimitedID)
	require.WithinDuration(t, time.Now().Add(svc_gateway.DefaultRateLimit429CooldownSeconds*time.Second),
		repo.lastRateLimitedAt, 30*time.Second,
		"frequency 429 must cool down seconds, not to the 5h window reset")
}

// 快照显示窗口已耗尽时，即使文案是限频，也仍然冷却到窗口重置点（护栏）。
func TestHandleUpstreamError_ZhipuFrequency429WithExhaustedSnapshotKeepsWindowCooldown(t *testing.T) {
	repo := &rateLimitAccountRepoStub{}
	service := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	account := newZhipuCodingPlanAccount(100, 40, 2*time.Hour)

	runZhipu429(service, account, zhipuFrequencyLimitedBody)

	require.Equal(t, 0, repo.setErrorCalls)
	require.Equal(t, 1, repo.rateLimitedCalls)
	require.True(t, repo.lastRateLimitedAt.After(time.Now().Add(time.Hour)),
		"exhausted snapshot must keep cooling down to the window reset")
}

// 额度类文案（即使同时出现"速率限制"字样）不降级，仍按窗口冷却。
func TestHandleUpstreamError_ZhipuQuotaWorded429KeepsWindowCooldown(t *testing.T) {
	repo := &rateLimitAccountRepoStub{}
	service := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	account := newZhipuCodingPlanAccount(12, 4, 2*time.Hour)
	body := `{"error":{"message":"已达速率限制：本月额度已用尽，请升级套餐"}}`

	runZhipu429(service, account, body)

	require.Equal(t, 1, repo.rateLimitedCalls)
	require.True(t, repo.lastRateLimitedAt.After(time.Now().Add(time.Hour)),
		"quota wording must not be downgraded to the short 429 cooldown")
}

// 余额不足文案仍走原有的临时停调路径，不受本次改动影响。
func TestHandleUpstreamError_ZhipuInsufficientBalance429StillTempUnschedulable(t *testing.T) {
	repo := &rateLimitAccountRepoStub{}
	service := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	account := newZhipuCodingPlanAccount(12, 4, 4*time.Hour)

	runZhipu429(service, account, `{"error":{"message":"余额不足，请充值"}}`)

	require.Equal(t, 0, repo.rateLimitedCalls)
	require.Equal(t, 1, repo.tempCalls)
	require.Contains(t, repo.lastTempReason, svc_gateway.CnBalanceLowReasonPrefix)
}

func TestCNProviderResponseIndicatesFrequencyLimit(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{
		{"zhipu frequency wording", zhipuFrequencyLimitedBody, true},
		{"generic too many requests", `{"error":{"message":"Too many requests, please slow down"}}`, true},
		{"openai style rate limit", `{"error":{"code":"rate_limit_exceeded","message":"Rate limit exceeded"}}`, true},
		{"quota wording wins", `{"error":{"message":"已达到速率限制，但本月额度已用尽"}}`, false},
		{"usage limit wording wins", `{"error":{"message":"You've reached your weekly usage limit"}}`, false},
		{"insufficient balance wins", `{"error":{"message":"insufficient balance"}}`, false},
		{"unrelated error", `{"error":{"message":"model not found"}}`, false},
		{"empty body", ``, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, svc_gateway.CnProviderResponseIndicatesFrequencyLimit([]byte(tc.body)))
		})
	}
}

func TestCNProviderQuotaSnapshotNearExhausted(t *testing.T) {
	require.False(t, svc_gateway.CnProviderQuotaSnapshotNearExhausted(
		newZhipuCodingPlanAccount(12, 4, time.Hour), svc_gateway.CnFrequencyLimitQuotaGuardPercent))
	require.True(t, svc_gateway.CnProviderQuotaSnapshotNearExhausted(
		newZhipuCodingPlanAccount(90, 4, time.Hour), svc_gateway.CnFrequencyLimitQuotaGuardPercent))
	require.True(t, svc_gateway.CnProviderQuotaSnapshotNearExhausted(
		newZhipuCodingPlanAccount(12, 95, time.Hour), svc_gateway.CnFrequencyLimitQuotaGuardPercent))

	// 快照缺失：无法证明与额度无关 → 保守视为接近耗尽（沿用窗口冷却）。
	require.True(t, svc_gateway.CnProviderQuotaSnapshotNearExhausted(
		&svc_contracts.Account{ID: 702, Platform: svc_contracts.PlatformZhipu}, svc_gateway.CnFrequencyLimitQuotaGuardPercent))
	require.True(t, svc_gateway.CnProviderQuotaSnapshotNearExhausted(nil, svc_gateway.CnFrequencyLimitQuotaGuardPercent))
}
