package gateway_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

type schedulerLatencyAccountRepo struct{ schedulerTestOpenAIAccountRepo }

func (r schedulerLatencyAccountRepo) ListSchedulableByPlatform(ctx context.Context, platform string) ([]svc_contracts.Account, error) {
	time.Sleep(20 * time.Millisecond)
	return r.schedulerTestOpenAIAccountRepo.ListSchedulableByPlatform(ctx, platform)
}

func (r schedulerLatencyAccountRepo) ListSchedulableUngroupedByPlatform(ctx context.Context, platform string) ([]svc_contracts.Account, error) {
	return r.ListSchedulableByPlatform(ctx, platform)
}

func TestOpenAISchedulerSelectReturnsRealLatency(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	t.Cleanup(svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest)
	for _, withAccount := range []bool{false, true} {
		name := "no_available_account"
		var accounts []svc_contracts.Account
		if withAccount {
			name = "selected_account"
			accounts = []svc_contracts.Account{{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 5}}
		}
		t.Run(name, func(t *testing.T) {
			scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{
				Service:       &svc_gateway.OpenAIGatewayService{InternalAccountRepo: schedulerLatencyAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}}},
				InternalStats: svc_gateway.NewOpenAIAccountRuntimeStats(),
			}
			selection, decision, err := scheduler.Select(context.Background(), svc_gateway.OpenAIAccountScheduleRequest{Platform: svc_contracts.PlatformOpenAI})
			if withAccount {
				require.NoError(t, err)
				require.NotNil(t, selection)
				require.Equal(t, int64(1), decision.SelectedAccountID)
				if selection.ReleaseFunc != nil {
					t.Cleanup(selection.ReleaseFunc)
				}
			} else {
				require.Error(t, err)
			}
			require.GreaterOrEqual(t, decision.LatencyMs, int64(20))
			metrics := scheduler.SnapshotMetrics()
			require.Equal(t, decision.LatencyMs, metrics.SchedulerLatencyMsTotal)
			require.Equal(t, float64(decision.LatencyMs), metrics.SchedulerLatencyMsAvg)
		})
	}
}

func TestOpenAISchedulerStickyHitRatioCountsSelectionOnce(t *testing.T) {
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{InternalStats: svc_gateway.NewOpenAIAccountRuntimeStats()}
	scheduler.Metrics.RecordSelect(svc_gateway.OpenAIAccountScheduleDecision{StickyPreviousHit: true, StickySessionHit: true})
	snapshot := scheduler.SnapshotMetrics()
	require.Equal(t, int64(1), snapshot.SelectTotal)
	require.Equal(t, int64(1), snapshot.StickyPreviousHitTotal)
	require.Equal(t, int64(1), snapshot.StickySessionHitTotal)
	require.Equal(t, 1.0, snapshot.StickyHitRatio)

	scheduler.Metrics.RecordSelect(svc_gateway.OpenAIAccountScheduleDecision{StickyPreviousHit: true})
	scheduler.Metrics.RecordSelect(svc_gateway.OpenAIAccountScheduleDecision{StickySessionHit: true})
	scheduler.Metrics.RecordSelect(svc_gateway.OpenAIAccountScheduleDecision{})
	snapshot = scheduler.SnapshotMetrics()
	require.Equal(t, int64(4), snapshot.SelectTotal)
	require.Equal(t, int64(2), snapshot.StickyPreviousHitTotal)
	require.Equal(t, int64(2), snapshot.StickySessionHitTotal)
	require.Equal(t, 0.75, snapshot.StickyHitRatio)
}
