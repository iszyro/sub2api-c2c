package gateway_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestSelectGrokMediaVideoRequestAccountPreservesOwner(t *testing.T) {
	for _, state := range []string{"available", "full", "unavailable", "wrong group", "missing", "invalid id"} {
		t.Run(state, func(t *testing.T) {
			groupID := int64(24)
			ownerID := int64(1)
			owner := svc_contracts.Account{ID: ownerID, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeAPIKey,
				Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 50, GroupIDs: []int64{groupID}}
			other := owner
			other.ID = 2
			if state == "unavailable" {
				until := time.Now().Add(time.Minute)
				owner.TempUnschedulableUntil = &until
			}
			if state == "wrong group" {
				owner.GroupIDs = []int64{25}
			}
			accounts := []svc_contracts.Account{owner, other}
			if state == "missing" {
				accounts = []svc_contracts.Account{other}
			}
			if state == "invalid id" {
				ownerID = 0
			}
			var acquired, released []int64
			cache := &schedulerTestGatewayCache{}
			cfg := &config.Config{}
			cfg.Gateway.OpenAIScheduler.StickyEscapeEnabled = true
			cfg.Gateway.Scheduling.StickySessionWaitTimeout = time.Second
			cfg.Gateway.Scheduling.StickySessionMaxWaiting = 3
			svc := &svc_gateway.OpenAIGatewayService{
				InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: accounts}, Cache: cache, Cfg: cfg,
				InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{
					acquireResults: map[int64]bool{1: state != "full", 2: true},
					acquiredIDs:    &acquired, releasedIDs: &released,
				}),
			}
			ctx := context.Background()
			require.NoError(t, svc.BindGrokMediaVideoRequestAccount(ctx, &groupID, "task", 10, 20, 1))
			sessionHash := svc_gateway.GrokMediaVideoRequestSessionHash("task", 10, 20)
			for range 20 {
				selection, decision, err := svc.SelectGrokMediaVideoRequestAccount(ctx, &groupID, sessionHash, ownerID, "")
				switch state {
				case "available":
					require.NoError(t, err)
					require.Equal(t, int64(1), selection.Account.ID)
					require.True(t, selection.Acquired)
					require.True(t, decision.StickySessionHit)
					selection.ReleaseFunc()
				case "full":
					require.NoError(t, err)
					require.Equal(t, int64(1), selection.Account.ID)
					require.False(t, selection.Acquired)
					require.Nil(t, selection.ReleaseFunc)
					require.Equal(t, int64(1), selection.WaitPlan.AccountID)
				default:
					require.ErrorIs(t, err, svc_gateway.ErrNoAvailableAccounts)
					require.Nil(t, selection)
				}
				bound, err := svc.ResolveGrokMediaVideoRequestAccount(ctx, &groupID, "task", 10, 20)
				require.NoError(t, err)
				require.Equal(t, int64(1), bound)
			}
			require.NotContains(t, acquired, int64(2))
			require.Empty(t, cache.deletedSessions)
			if state == "available" {
				require.Len(t, released, 20)
			} else {
				require.Empty(t, released)
			}
		})
	}
}

func TestGrokVideoStickySelectionIgnoresHealthEscape(t *testing.T) {
	groupID := int64(24)
	account := svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeAPIKey,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 50, GroupIDs: []int64{groupID}}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{account}},
		Cache:               &schedulerTestGatewayCache{},
	}
	stats := svc_gateway.NewOpenAIAccountRuntimeStats()
	for range 20 {
		stats.Report(1, false, nil)
	}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: svc, InternalStats: stats}
	req := svc_gateway.OpenAIAccountScheduleRequest{GroupID: &groupID, Platform: svc_contracts.PlatformGrok,
		SessionHash: "task", StickyAccountID: 1, PreserveStickyBinding: true}
	selection, escaped, err := scheduler.SelectBySessionHash(context.Background(), req)
	require.NoError(t, err)
	require.Nil(t, selection)
	require.True(t, escaped)
	req.DisableStickyEscape = true
	selection, escaped, err = scheduler.SelectBySessionHash(context.Background(), req)
	require.NoError(t, err)
	require.False(t, escaped)
	require.True(t, selection.Acquired)
	selection.ReleaseFunc()
}
