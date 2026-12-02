package entitlement_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	atomic "sync/atomic"
	testing "testing"
	time "time"
)

func TestUsageNotificationsBoundWorkAndCancelOnStop(t *testing.T) {
	w := svc_entitlement.NewUsageNotificationWorker()
	t.Cleanup(w.InternalStop)
	started := make(chan context.Context, svc_entitlement.UsageNotificationWorkers)
	var running, queuedRan atomic.Int64
	for range svc_entitlement.UsageNotificationWorkers {
		require.True(t, w.InternalSubmit(func(ctx context.Context) {
			running.Add(1)
			defer running.Add(-1)
			started <- ctx
			<-ctx.Done()
		}))
	}
	for range svc_entitlement.UsageNotificationWorkers {
		select {
		case ctx := <-started:
			deadline, ok := ctx.Deadline()
			require.True(t, ok)
			require.InDelta(t, svc_entitlement.UsageNotificationTimeout.Seconds(), time.Until(deadline).Seconds(), 2)
		case <-time.After(2 * time.Second):
			t.Fatal("notification worker did not start")
		}
	}
	for range svc_entitlement.UsageNotificationQueueSize {
		require.True(t, w.InternalSubmit(func(context.Context) { queuedRan.Add(1) }))
	}
	require.False(t, w.InternalSubmit(func(context.Context) { queuedRan.Add(1) }))
	require.Equal(t, int64(svc_entitlement.UsageNotificationWorkers), running.Load())
	require.Equal(t, uint64(1), w.InternalDropped.Load())

	w.InternalStop()
	w.InternalStop()
	require.Zero(t, running.Load())
	require.Zero(t, queuedRan.Load(), "shutdown must not start queued settings reads or email deliveries")
	require.False(t, w.InternalSubmit(func(context.Context) { t.Error("stopped worker accepted work") }))
}

type notificationCancellationSettings struct {
	svc_contracts.SettingRepository
	started chan context.Context
}

func (s *notificationCancellationSettings) GetMultiple(ctx context.Context, _ []string) (map[string]string, error) {
	s.started <- ctx
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestBalanceNotifyStopCancelsSettingsReads(t *testing.T) {
	settings := &notificationCancellationSettings{started: make(chan context.Context, 1)}
	s := svc_entitlement.NewBalanceNotifyService(svc_orchestration.NewEmailService(settings, nil), settings, nil)
	t.Cleanup(s.Stop)
	s.SubmitUsageNotifications(&svc_contracts.PostUsageBillingParams{
		Cost: &svc_contracts.CostBreakdown{ActualCost: 1},
		User: &svc_contracts.User{ID: 1, BalanceNotifyEnabled: true},
	}, &svc_entitlement.BillingDeps{InternalBalanceNotifyService: s}, nil)
	select {
	case ctx := <-settings.started:
		_, ok := ctx.Deadline()
		require.True(t, ok)
	case <-time.After(2 * time.Second):
		t.Fatal("notification settings read did not start")
	}
	s.Stop()
}
