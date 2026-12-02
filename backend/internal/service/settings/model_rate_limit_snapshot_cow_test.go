//go:build unit

package settings_test

import (
	context "context"
	fmt "fmt"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	sync "sync"
	atomic "sync/atomic"
	testing "testing"
	time "time"
)

func TestSetAccountModelRateLimitSnapshot_CopyOnWrite(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	existingLimit := map[string]any{
		"rate_limited_at":     now.Format(time.RFC3339),
		"rate_limit_reset_at": now.Add(time.Hour).Format(time.RFC3339),
	}
	limits := map[string]any{"claude-opus-5": existingLimit}
	extra := map[string]any{
		svc_contracts.ModelRateLimitsKey: limits,
		"session_window_utilization":     0.5,
	}
	account := &svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformAnthropic, Extra: extra}
	before := *account

	svc_gateway.SetAccountModelRateLimitSnapshot(account, svc_gateway.AnthropicFableRateLimitKey, now.Add(2*time.Hour), "  threshold  ", now)

	// 调用前的 Extra 与嵌套 limits 原样保留。
	require.Len(t, extra, 2)
	require.Equal(t, 0.5, extra["session_window_utilization"])
	require.Len(t, limits, 1)
	require.Equal(t, existingLimit, limits["claude-opus-5"])
	require.NotContains(t, limits, svc_gateway.AnthropicFableRateLimitKey)
	require.False(t, before.IsModelRateLimitedWithContext(ctx, "claude-fable-5"))

	// 新 Extra 同时带有旧条目与新限流，本请求后续读取结果与原地写入一致。
	require.Equal(t, 0.5, account.Extra["session_window_utilization"])
	newLimits, ok := account.Extra[svc_contracts.ModelRateLimitsKey].(map[string]any)
	require.True(t, ok)
	require.Len(t, newLimits, 2)
	require.Equal(t, existingLimit, newLimits["claude-opus-5"])
	require.Equal(t, map[string]any{
		"rate_limited_at":     now.Format(time.RFC3339),
		"rate_limit_reset_at": now.Add(2 * time.Hour).Format(time.RFC3339),
		"reason":              "threshold",
	}, newLimits[svc_gateway.AnthropicFableRateLimitKey])
	require.Equal(t, "threshold", account.ModelRateLimitReason(svc_gateway.AnthropicFableRateLimitKey))
	require.True(t, account.IsModelRateLimitedWithContext(ctx, "claude-fable-5"))
	require.True(t, account.IsModelRateLimitedWithContext(ctx, "claude-opus-5"))
	require.False(t, account.IsModelRateLimitedWithContext(ctx, "claude-sonnet-5"))
}

func TestSetAccountModelRateLimitSnapshot_InitializesMissingOrInvalidLimits(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()

	empty := &svc_contracts.Account{Platform: svc_contracts.PlatformAnthropic}
	svc_gateway.SetAccountModelRateLimitSnapshot(empty, "claude-opus-5", now.Add(time.Hour), "", now)
	require.True(t, empty.IsModelRateLimitedWithContext(ctx, "claude-opus-5"))
	require.Empty(t, empty.ModelRateLimitReason("claude-opus-5"))

	invalidExtra := map[string]any{svc_contracts.ModelRateLimitsKey: "corrupted", "keep": true}
	invalid := &svc_contracts.Account{Platform: svc_contracts.PlatformAnthropic, Extra: invalidExtra}
	svc_gateway.SetAccountModelRateLimitSnapshot(invalid, "claude-opus-5", now.Add(time.Hour), "r", now)
	require.True(t, invalid.IsModelRateLimitedWithContext(ctx, "claude-opus-5"))
	require.Equal(t, true, invalid.Extra["keep"])
	require.Equal(t, "corrupted", invalidExtra[svc_contracts.ModelRateLimitsKey])

	unchanged := &svc_contracts.Account{Platform: svc_contracts.PlatformAnthropic, Extra: map[string]any{"k": 1}}
	svc_gateway.SetAccountModelRateLimitSnapshot(unchanged, "   ", now.Add(time.Hour), "r", now)
	require.Equal(t, map[string]any{"k": 1}, unchanged.Extra)
}

// 同一母本的浅拷贝并发写各自的限流快照：-race 下不得出现竞争，母本与其它副本都看不到这些写入。
func TestSetAccountModelRateLimitSnapshot_ConcurrentCopiesOfSharedMaster(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	master := &svc_contracts.Account{
		ID:       7,
		Platform: svc_contracts.PlatformAnthropic,
		Extra: map[string]any{
			svc_contracts.ModelRateLimitsKey: map[string]any{
				"claude-opus-5": map[string]any{"rate_limit_reset_at": now.Add(time.Hour).Format(time.RFC3339)},
			},
			"session_window_utilization": 0.2,
		},
	}
	master.PrepareSharedSnapshot()

	const workers = 16
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			own := fmt.Sprintf("model-%d", worker)
			other := fmt.Sprintf("model-%d", (worker+1)%workers)
			for i := 0; i < 50; i++ {
				replica := *master
				svc_gateway.SetAccountModelRateLimitSnapshot(&replica, own, now.Add(time.Hour), "r", now)
				if !replica.IsModelRateLimitedWithContext(ctx, own) {
					t.Errorf("worker %d: own limit missing", worker)
					return
				}
				if !replica.IsModelRateLimitedWithContext(ctx, "claude-opus-5") {
					t.Errorf("worker %d: inherited limit missing", worker)
					return
				}
				if replica.IsModelRateLimitedWithContext(ctx, other) {
					t.Errorf("worker %d: saw another replica's limit", worker)
					return
				}
				probe := *master
				if probe.IsModelRateLimitedWithContext(ctx, own) {
					t.Errorf("worker %d: master was mutated", worker)
					return
				}
			}
		}(worker)
	}
	wg.Wait()

	limits, ok := master.Extra[svc_contracts.ModelRateLimitsKey].(map[string]any)
	require.True(t, ok)
	require.Len(t, limits, 1)
	require.Len(t, master.Extra, 2)
}

type sharedSnapshotFableRepoStub struct {
	svc_contracts.AccountRepository
	modelCalls atomic.Int64
}

func (r *sharedSnapshotFableRepoStub) SetModelRateLimit(_ context.Context, _ int64, _ string, _ time.Time, _ ...string) error {
	r.modelCalls.Add(1)
	return nil
}

// Fable 阈值在选号阶段写入候选对象：同一母本的其它副本（包括并发读取的副本）与母本本身都不得出现该限流。
func TestApplyAccountSchedulingThreshold_FableLimitStaysOnOwnSnapshotCopy(t *testing.T) {
	svc_settings.AccountSchedulingThresholdsSF.Forget(svc_settings.SettingKeyAccountSchedulingThresholds)
	svc_settings.AccountSchedulingThresholdsCache.Store(&svc_settings.CachedAccountSchedulingThresholds{})
	t.Cleanup(func() {
		svc_settings.AccountSchedulingThresholdsSF.Forget(svc_settings.SettingKeyAccountSchedulingThresholds)
		svc_settings.AccountSchedulingThresholdsCache.Store(&svc_settings.CachedAccountSchedulingThresholds{})
	})

	settingsRepo := newMockSettingRepo()
	settingsRepo.data[svc_settings.SettingKeyAccountSchedulingThresholds] = `{"anthropic":100}`
	repo := &sharedSnapshotFableRepoStub{}
	limiter := svc_gateway.NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	limiter.SetSettingService(svc_settings.NewSettingService(settingsRepo, &config.Config{}))

	now := time.Now().UTC()
	master := &svc_contracts.Account{
		ID:          1006,
		Platform:    svc_contracts.PlatformAnthropic,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Credentials: map[string]any{"account_scheduling_threshold": 60},
		Extra: map[string]any{
			"passive_usage_7d_utilization":    0.40,
			"passive_usage_7d_reset":          float64(now.Add(3 * 24 * time.Hour).Unix()),
			"passive_usage_7d_oi_utilization": 0.61,
			"passive_usage_7d_oi_reset":       float64(now.Add(4 * 24 * time.Hour).Unix()),
		},
	}
	master.PrepareSharedSnapshot()

	const pairs = 8
	var wg sync.WaitGroup
	for i := 0; i < pairs; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			candidate := *master
			if limiter.ApplyAccountSchedulingThreshold(context.Background(), &candidate) {
				t.Error("the Fable-only window must not pause the whole account")
			}
			if candidate.IsSchedulableForModel("claude-fable-5") {
				t.Error("the candidate that crossed the threshold must stop scheduling Fable")
			}
			if !candidate.IsSchedulableForModel("claude-opus-5") {
				t.Error("non-Fable models must stay schedulable")
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				reader := *master
				if !reader.IsSchedulableForModel("claude-fable-5") {
					t.Error("a sibling copy must not see the Fable limit")
					return
				}
			}
		}()
	}
	wg.Wait()

	require.Equal(t, int64(pairs), repo.modelCalls.Load())
	require.NotContains(t, master.Extra, svc_contracts.ModelRateLimitsKey)
	require.True(t, master.IsSchedulableForModel("claude-fable-5"))
}
