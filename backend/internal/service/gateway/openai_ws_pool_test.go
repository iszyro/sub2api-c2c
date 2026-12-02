package gateway_test

import (
	context "context"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	http "net/http"
	strings "strings"
	sync "sync"
	atomic "sync/atomic"
	testing "testing"
	time "time"
)

func TestOpenAIWSConnPool_CleanupStaleAndTrimIdle(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)

	accountID := int64(10)
	ap := pool.GetOrCreateAccountPool(accountID)

	stale := svc_gateway.NewOpenAIWSConn("stale", accountID, nil, nil)
	stale.CreatedAtNano.Store(time.Now().Add(-2 * time.Hour).UnixNano())
	stale.LastUsedNano.Store(time.Now().Add(-2 * time.Hour).UnixNano())

	idleOld := svc_gateway.NewOpenAIWSConn("idle_old", accountID, nil, nil)
	idleOld.LastUsedNano.Store(time.Now().Add(-10 * time.Minute).UnixNano())

	idleNew := svc_gateway.NewOpenAIWSConn("idle_new", accountID, nil, nil)
	idleNew.LastUsedNano.Store(time.Now().Add(-1 * time.Minute).UnixNano())

	ap.Conns[stale.Id] = stale
	ap.Conns[idleOld.Id] = idleOld
	ap.Conns[idleNew.Id] = idleNew

	evicted := pool.CleanupAccountLocked(ap, time.Now(), pool.MaxConnsHardCap())
	svc_gateway.CloseOpenAIWSConns(evicted)

	require.Nil(t, ap.Conns["stale"], "stale connection should be rotated")
	require.Nil(t, ap.Conns["idle_old"], "old idle should be trimmed by max_idle")
	require.NotNil(t, ap.Conns["idle_new"], "newer idle should be kept")
}

func TestOpenAIWSConnPool_NextConnIDFormat(t *testing.T) {
	pool := svc_gateway.NewOpenAIWSConnPool(&config.Config{})
	id1 := pool.NextConnID(42)
	id2 := pool.NextConnID(42)

	require.True(t, strings.HasPrefix(id1, "oa_ws_42_"))
	require.True(t, strings.HasPrefix(id2, "oa_ws_42_"))
	require.NotEqual(t, id1, id2)
	require.Equal(t, "oa_ws_42_1", id1)
	require.Equal(t, "oa_ws_42_2", id2)
}

func TestOpenAIWSConnPool_AcquireCleanupInterval(t *testing.T) {
	require.Equal(t, 3*time.Second, svc_gateway.OpenAIWSAcquireCleanupInterval)
	require.Less(t, svc_gateway.OpenAIWSAcquireCleanupInterval, svc_gateway.OpenAIWSBackgroundSweepTicker)
}

func TestNormalizeOpenAIWSRoutingAffinityPrefersCanonicalAndSortsVariants(t *testing.T) {
	headers := http.Header{
		"X-CODEX-ROUTING-HINT": []string{" variant-uppercase "},
		"X-Codex-Routing-Hint": []string{" ", " canonical "},
	}

	require.Equal(t, "canonical", svc_gateway.NormalizeOpenAIWSRoutingAffinity(headers))

	delete(headers, "X-Codex-Routing-Hint")
	require.Equal(t, "variant-uppercase", svc_gateway.NormalizeOpenAIWSRoutingAffinity(headers))
}

func TestOpenAIWSConnLease_WriteJSONAndGuards(t *testing.T) {
	conn := svc_gateway.NewOpenAIWSConn("lease_write", 1, &openAIWSFakeConn{}, nil)
	lease := &svc_gateway.OpenAIWSConnLease{Conn: conn}
	require.NoError(t, lease.WriteJSON(map[string]any{"type": "response.create"}, 0))

	var nilLease *svc_gateway.OpenAIWSConnLease
	err := nilLease.WriteJSONWithContextTimeout(context.Background(), map[string]any{"type": "response.create"}, time.Second)
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)

	err = (&svc_gateway.OpenAIWSConnLease{}).WriteJSONWithContextTimeout(context.Background(), map[string]any{"type": "response.create"}, time.Second)
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)
}

func TestOpenAIWSConn_WriteJSONWithTimeout_NilParentContextUsesBackground(t *testing.T) {
	probe := &openAIWSContextProbeConn{}
	conn := svc_gateway.NewOpenAIWSConn("ctx_probe", 1, probe, nil)
	require.NoError(t, conn.WriteJSONWithTimeout(context.Background(), map[string]any{"type": "response.create"}, 0))
	require.NotNil(t, probe.lastWriteCtx)
}

func TestOpenAIWSConnPool_TargetConnCountAdaptive(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 6
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 1
	cfg.Gateway.OpenAIWS.PoolTargetUtilization = 0.5

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	ap := pool.GetOrCreateAccountPool(88)

	conn1 := svc_gateway.NewOpenAIWSConn("c1", 88, nil, nil)
	conn2 := svc_gateway.NewOpenAIWSConn("c2", 88, nil, nil)
	require.True(t, conn1.TryAcquire())
	require.True(t, conn2.TryAcquire())
	conn1.Waiters.Store(1)
	conn2.Waiters.Store(1)

	ap.Conns[conn1.Id] = conn1
	ap.Conns[conn2.Id] = conn2

	target := pool.TargetConnCountLocked(ap, pool.MaxConnsHardCap())
	require.Equal(t, 6, target, "应按 inflight+waiters 与 target_utilization 自适应扩容到上限")

	conn1.InternalRelease()
	conn2.InternalRelease()
	conn1.Waiters.Store(0)
	conn2.Waiters.Store(0)
	target = pool.TargetConnCountLocked(ap, pool.MaxConnsHardCap())
	require.Equal(t, 1, target, "低负载时应缩回到最小空闲连接")
}

func TestOpenAIWSConnPool_TargetConnCountMinIdleZero(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 4
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.PoolTargetUtilization = 0.8

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	ap := pool.GetOrCreateAccountPool(66)

	target := pool.TargetConnCountLocked(ap, pool.MaxConnsHardCap())
	require.Equal(t, 0, target, "min_idle=0 且无负载时应允许缩容到 0")
}

func TestOpenAIWSConnPool_EnsureTargetIdleAsync(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 4
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 2
	cfg.Gateway.OpenAIWS.PoolTargetUtilization = 0.8
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 1

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	pool.SetClientDialerForTest(&openAIWSFakeDialer{})

	accountID := int64(77)
	account := &svc_contracts.Account{ID: accountID, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	ap := pool.GetOrCreateAccountPool(accountID)
	ap.Mu.Lock()
	ap.LastAcquire = &svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
	}
	ap.Mu.Unlock()

	pool.EnsureTargetIdleAsync(accountID)

	require.Eventually(t, func() bool {
		ap, ok := pool.GetAccountPool(accountID)
		if !ok || ap == nil {
			return false
		}
		ap.Mu.Lock()
		defer ap.Mu.Unlock()
		return len(ap.Conns) >= 2
	}, 2*time.Second, 20*time.Millisecond)

	metrics := pool.SnapshotMetrics()
	require.GreaterOrEqual(t, metrics.ScaleUpTotal, int64(2))
}

func TestOpenAIWSConnPool_EnsureTargetIdleAsyncCooldown(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 4
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 2
	cfg.Gateway.OpenAIWS.PoolTargetUtilization = 0.8
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 1
	cfg.Gateway.OpenAIWS.PrewarmCooldownMS = 500

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := &openAIWSCountingDialer{}
	pool.SetClientDialerForTest(dialer)

	accountID := int64(178)
	account := &svc_contracts.Account{ID: accountID, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	ap := pool.GetOrCreateAccountPool(accountID)
	ap.Mu.Lock()
	ap.LastAcquire = &svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
	}
	ap.Mu.Unlock()

	pool.EnsureTargetIdleAsync(accountID)
	require.Eventually(t, func() bool {
		ap, ok := pool.GetAccountPool(accountID)
		if !ok || ap == nil {
			return false
		}
		ap.Mu.Lock()
		defer ap.Mu.Unlock()
		return len(ap.Conns) >= 2 && !ap.PrewarmActive
	}, 2*time.Second, 20*time.Millisecond)
	firstDialCount := dialer.DialCount()
	require.GreaterOrEqual(t, firstDialCount, 2)

	// 人工制造缺口触发新一轮预热需求。
	ap, ok := pool.GetAccountPool(accountID)
	require.True(t, ok)
	require.NotNil(t, ap)
	ap.Mu.Lock()
	for id := range ap.Conns {
		delete(ap.Conns, id)
		break
	}
	ap.Mu.Unlock()

	pool.EnsureTargetIdleAsync(accountID)
	time.Sleep(120 * time.Millisecond)
	require.Equal(t, firstDialCount, dialer.DialCount(), "cooldown 窗口内不应再次触发预热")

	time.Sleep(450 * time.Millisecond)
	pool.EnsureTargetIdleAsync(accountID)
	require.Eventually(t, func() bool {
		return dialer.DialCount() > firstDialCount
	}, 2*time.Second, 20*time.Millisecond)
}

func TestOpenAIWSConnPool_EnsureTargetIdleAsyncFailureSuppress(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 1
	cfg.Gateway.OpenAIWS.PoolTargetUtilization = 0.8
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 1
	cfg.Gateway.OpenAIWS.PrewarmCooldownMS = 0

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := &openAIWSAlwaysFailDialer{}
	pool.SetClientDialerForTest(dialer)

	accountID := int64(279)
	account := &svc_contracts.Account{ID: accountID, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	ap := pool.GetOrCreateAccountPool(accountID)
	ap.Mu.Lock()
	ap.LastAcquire = &svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
	}
	ap.Mu.Unlock()

	pool.EnsureTargetIdleAsync(accountID)
	require.Eventually(t, func() bool {
		ap, ok := pool.GetAccountPool(accountID)
		if !ok || ap == nil {
			return false
		}
		ap.Mu.Lock()
		defer ap.Mu.Unlock()
		return !ap.PrewarmActive
	}, 2*time.Second, 20*time.Millisecond)

	pool.EnsureTargetIdleAsync(accountID)
	require.Eventually(t, func() bool {
		ap, ok := pool.GetAccountPool(accountID)
		if !ok || ap == nil {
			return false
		}
		ap.Mu.Lock()
		defer ap.Mu.Unlock()
		return !ap.PrewarmActive
	}, 2*time.Second, 20*time.Millisecond)
	require.Equal(t, 2, dialer.DialCount())

	// 连续失败达到阈值后，新的预热触发应被抑制，不再继续拨号。
	pool.EnsureTargetIdleAsync(accountID)
	time.Sleep(120 * time.Millisecond)
	require.Equal(t, 2, dialer.DialCount())
}

func TestOpenAIWSConnPool_AcquireQueueWaitMetrics(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.QueueLimitPerConn = 4

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	accountID := int64(99)
	account := &svc_contracts.Account{ID: accountID, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	conn := svc_gateway.NewOpenAIWSConn("busy", accountID, &openAIWSFakeConn{}, nil)
	require.True(t, conn.TryAcquire()) // 占用连接，触发后续排队

	ap := pool.EnsureAccountPoolLocked(accountID)
	ap.Mu.Lock()
	ap.Conns[conn.Id] = conn
	ap.LastAcquire = &svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
	}
	ap.Mu.Unlock()

	go func() {
		time.Sleep(60 * time.Millisecond)
		conn.InternalRelease()
	}()

	lease, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
	})
	require.NoError(t, err)
	require.NotNil(t, lease)
	require.True(t, lease.Reused())
	require.GreaterOrEqual(t, lease.QueueWaitDuration(), 50*time.Millisecond)
	lease.Release()

	metrics := pool.SnapshotMetrics()
	require.GreaterOrEqual(t, metrics.AcquireQueueWaitTotal, int64(1))
	require.Greater(t, metrics.AcquireQueueWaitMsTotal, int64(0))
	require.GreaterOrEqual(t, metrics.ConnPickTotal, int64(1))
}

func TestOpenAIWSConnPool_AcquireAtCapacityWakesWhenAnotherConnReleases(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.QueueLimitPerConn = 4

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	accountID := int64(993)
	account := &svc_contracts.Account{ID: accountID, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	req := svc_gateway.OpenAIWSAcquireRequest{Account: account, WSURL: "wss://example.com/v1/responses"}
	target := svc_gateway.NewOpenAIWSConn("target", accountID, &openAIWSFakeConn{}, nil)
	other := svc_gateway.NewOpenAIWSConn("other", accountID, &openAIWSFakeConn{}, nil)
	require.True(t, target.TryAcquire())
	require.True(t, other.TryAcquire())
	// other 上已有一个等待者，新来的等待者会挂到 target 上。
	other.Waiters.Add(1)

	ap := pool.EnsureAccountPoolLocked(accountID)
	ap.Mu.Lock()
	ap.Conns[target.Id] = target
	ap.Conns[other.Id] = other
	ap.LastAcquire = &req
	ap.Mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	type result struct {
		lease *svc_gateway.OpenAIWSConnLease
		err   error
	}
	resultCh := make(chan result, 1)
	go func() {
		lease, err := pool.Acquire(ctx, req)
		resultCh <- result{lease: lease, err: err}
	}()
	require.Eventually(t, func() bool { return target.Waiters.Load() == 1 }, time.Second, 5*time.Millisecond)

	time.Sleep(40 * time.Millisecond)
	otherLease := &svc_gateway.OpenAIWSConnLease{InternalPool: pool, InternalAccountID: accountID, Conn: other}
	otherLease.Release()

	select {
	case got := <-resultCh:
		require.NoError(t, got.err)
		require.NotNil(t, got.lease)
		require.Equal(t, other.Id, got.lease.ConnID())
		require.True(t, got.lease.Reused())
		require.GreaterOrEqual(t, got.lease.QueueWaitDuration(), 30*time.Millisecond, "queue wait accumulated before the wake-up must be carried into the lease")
		got.lease.Release()
	case <-time.After(500 * time.Millisecond):
		t.Fatal("waiter queued on a busy connection must be woken when another connection is released")
	}
	require.Equal(t, int32(0), target.Waiters.Load())
	metrics := pool.SnapshotMetrics()
	require.Equal(t, int64(1), metrics.AcquireQueueWaitTotal)
	require.GreaterOrEqual(t, metrics.AcquireQueueWaitMsTotal, int64(30))
}

func TestOpenAIWSConnPool_AcquireAtCapacityWakesWhenCapacityFreedByEviction(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.QueueLimitPerConn = 4

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := &openAIWSCountingDialer{}
	pool.SetClientDialerForTest(dialer)
	accountID := int64(994)
	account := &svc_contracts.Account{ID: accountID, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	req := svc_gateway.OpenAIWSAcquireRequest{Account: account, WSURL: "wss://example.com/v1/responses"}
	target := svc_gateway.NewOpenAIWSConn("target", accountID, &openAIWSFakeConn{}, nil)
	other := svc_gateway.NewOpenAIWSConn("other", accountID, &openAIWSFakeConn{}, nil)
	require.True(t, target.TryAcquire())
	require.True(t, other.TryAcquire())
	other.Waiters.Add(1)

	ap := pool.EnsureAccountPoolLocked(accountID)
	ap.Mu.Lock()
	ap.Conns[target.Id] = target
	ap.Conns[other.Id] = other
	ap.LastAcquire = &req
	ap.Mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	type result struct {
		lease *svc_gateway.OpenAIWSConnLease
		err   error
	}
	resultCh := make(chan result, 1)
	go func() {
		lease, err := pool.Acquire(ctx, req)
		resultCh <- result{lease: lease, err: err}
	}()
	require.Eventually(t, func() bool { return target.Waiters.Load() == 1 }, time.Second, 5*time.Millisecond)

	// 剔除另一条连接腾出名额，等待者应重新选择并新拨号，而不是继续等 target。
	time.Sleep(40 * time.Millisecond)
	pool.EvictConn(accountID, other.Id)

	select {
	case got := <-resultCh:
		require.NoError(t, got.err)
		require.NotNil(t, got.lease)
		require.False(t, got.lease.Reused())
		require.NotEqual(t, target.Id, got.lease.ConnID())
		require.GreaterOrEqual(t, got.lease.QueueWaitDuration(), 30*time.Millisecond, "queue wait must be carried into a lease obtained by dialing after the wake-up")
		got.lease.Release()
	case <-time.After(500 * time.Millisecond):
		t.Fatal("waiter queued on a busy connection must be woken when pool capacity is freed")
	}
	require.Equal(t, 1, dialer.DialCount())
	require.Equal(t, int32(0), target.Waiters.Load())
	metrics := pool.SnapshotMetrics()
	require.Equal(t, int64(1), metrics.AcquireQueueWaitTotal)
	require.GreaterOrEqual(t, metrics.AcquireQueueWaitMsTotal, int64(30))
}

func TestOpenAIWSConnPool_AcquireAtCapacityCanceledWaiterDoesNotTakeReleasedConn(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.QueueLimitPerConn = 4

	accountID := int64(995)
	account := &svc_contracts.Account{ID: accountID, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	req := svc_gateway.OpenAIWSAcquireRequest{Account: account, WSURL: "wss://example.com/v1/responses"}
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	target := svc_gateway.NewOpenAIWSConn("target", accountID, &openAIWSFakeConn{}, nil)
	other := svc_gateway.NewOpenAIWSConn("other", accountID, &openAIWSFakeConn{}, nil)
	require.True(t, target.TryAcquire())
	require.True(t, other.TryAcquire())
	other.Waiters.Add(1)

	ap := pool.EnsureAccountPoolLocked(accountID)
	ap.Mu.Lock()
	ap.Conns[target.Id] = target
	ap.Conns[other.Id] = other
	ap.LastAcquire = &req
	ap.Mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type result struct {
		lease *svc_gateway.OpenAIWSConnLease
		err   error
	}
	resultCh := make(chan result, 1)
	go func() {
		lease, err := pool.Acquire(ctx, req)
		resultCh <- result{lease: lease, err: err}
	}()
	require.Eventually(t, func() bool { return target.Waiters.Load() == 1 }, time.Second, 5*time.Millisecond)

	// 持锁广播：等待者被唤醒后卡在重新取锁上，此时取消请求并归还 other 的令牌，
	// 解锁后重选会看到一条空闲连接，但请求已经取消，不能带着租约返回。
	ap.Mu.Lock()
	ap.SignalChangedLocked()
	cancel()
	other.InternalRelease()
	ap.Mu.Unlock()

	select {
	case got := <-resultCh:
		require.ErrorIs(t, got.err, context.Canceled)
		require.Nil(t, got.lease, "a canceled waiter must not come back with a lease after a pool change wake-up")
	case <-time.After(500 * time.Millisecond):
		t.Fatal("canceled waiter must return promptly")
	}
	require.True(t, other.TryAcquire(), "the released token must stay available to other acquirers")
	other.InternalRelease()
	require.Equal(t, int32(0), target.Waiters.Load())
}

func TestOpenAIWSConnPool_DialSuccessWakesTopologyWaiterAndCanceledWaiterDoesNotLoseLease(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1
	cfg.Gateway.OpenAIWS.QueueLimitPerConn = 4

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := newOpenAIWSFirstDialBlockingCaptureDialer()
	pool.SetClientDialerForTest(dialer)
	account := &svc_contracts.Account{ID: 991, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	req := svc_gateway.OpenAIWSAcquireRequest{Account: account, WSURL: "wss://example.com/v1/responses"}

	type result struct {
		lease *svc_gateway.OpenAIWSConnLease
		err   error
	}
	firstCh := make(chan result, 1)
	go func() {
		lease, err := pool.Acquire(context.Background(), req)
		firstCh <- result{lease: lease, err: err}
	}()
	<-dialer.firstStarted

	waitCtx, cancelWait := context.WithCancel(context.Background())
	secondCh := make(chan result, 1)
	waitReq := req
	waitReq.Headers = http.Header{svc_gateway.OpenAICodexRoutingHintHeader: {"model=gpt-5.6-codex;tier=priority"}}
	go func() {
		lease, err := pool.Acquire(waitCtx, waitReq)
		secondCh <- result{lease: lease, err: err}
	}()

	close(dialer.releaseFirst)
	first := <-firstCh
	require.NoError(t, first.err)
	require.NotNil(t, first.lease)

	// The second acquire initially waits on the account topology channel while
	// the first dial is in flight. Dial success must wake it immediately so it
	// can queue on the newly-created (still leased) connection.
	require.Eventually(t, func() bool {
		ap, ok := pool.GetAccountPool(account.ID)
		if !ok || ap == nil {
			return false
		}
		ap.Mu.Lock()
		defer ap.Mu.Unlock()
		for _, conn := range ap.Conns {
			if conn != nil && conn.Waiters.Load() == 1 {
				return true
			}
		}
		return false
	}, time.Second, 5*time.Millisecond)

	cancelWait()
	second := <-secondCh
	require.ErrorIs(t, second.err, context.Canceled)
	require.Nil(t, second.lease)
	ap, ok := pool.GetAccountPool(account.ID)
	require.True(t, ok)
	ap.Mu.Lock()
	require.NotNil(t, ap.LastAcquire)
	require.Empty(t, svc_gateway.NormalizeOpenAIWSRoutingAffinity(ap.LastAcquire.Headers), "a canceled acquire must not replace the successful prewarm target")
	ap.Mu.Unlock()
	first.lease.Release()

	third, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	require.True(t, third.Reused(), "a canceled waiter must not consume the released semaphore token")
	require.Equal(t, first.lease.ConnID(), third.ConnID())
	third.Release()
}

func TestOpenAIWSConnPool_PrewarmHintChangeDoesNotInvalidateHealthyDial(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 1
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 2

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := newOpenAIWSFirstDialBlockingCaptureDialer()
	pool.SetClientDialerForTest(dialer)
	account := &svc_contracts.Account{ID: 992, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	oldHeaders := make(http.Header)
	oldHeaders.Set(svc_gateway.OpenAICodexRoutingHintHeader, "model=gpt-5.6-codex")
	newHeaders := make(http.Header)
	newHeaders.Set(svc_gateway.OpenAICodexRoutingHintHeader, "model=gpt-5.6-codex;tier=priority")
	ap := pool.GetOrCreateAccountPool(account.ID)
	ap.Mu.Lock()
	ap.LastAcquire = &svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
		Headers: oldHeaders,
	}
	ap.Mu.Unlock()

	pool.EnsureTargetIdleAsync(account.ID)
	<-dialer.firstStarted

	// Simulate a newer priority target arriving while the old model-only
	// prewarm dial is in flight. Routing hints are advisory, so this alone must
	// not discard an otherwise compatible connection.
	ap.Mu.Lock()
	ap.LastAcquire = &svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
		Headers: newHeaders,
	}
	ap.Mu.Unlock()
	close(dialer.releaseFirst)

	require.Eventually(t, func() bool {
		ap.Mu.Lock()
		defer ap.Mu.Unlock()
		if ap.PrewarmActive || len(ap.Conns) != 1 {
			return false
		}
		for _, conn := range ap.Conns {
			return conn != nil && conn.RoutingAffinity == "model=gpt-5.6-codex"
		}
		return false
	}, 2*time.Second, 10*time.Millisecond)
	require.Equal(t, 1, dialer.DialCount(), "routing-hint-only changes must not turn advisory metadata into hard reconnects")
}

func TestOpenAIWSConnPool_ClearAccountWakesIncompatibleTopologyWaiter(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := &openAIWSCountingDialer{}
	pool.SetClientDialerForTest(dialer)
	account := &svc_contracts.Account{ID: 993, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	baseReq := svc_gateway.OpenAIWSAcquireRequest{Account: account, WSURL: "wss://example.com/v1/responses"}
	betaAReq := baseReq
	betaAReq.Headers = http.Header{"X-Codex-Beta-Features": {"feature_a"}}
	betaBReq := baseReq
	betaBReq.Headers = http.Header{"X-Codex-Beta-Features": {"feature_b"}}

	busy, err := pool.Acquire(context.Background(), betaAReq)
	require.NoError(t, err)
	require.Equal(t, 1, dialer.DialCount())

	type result struct {
		lease *svc_gateway.OpenAIWSConnLease
		err   error
	}
	resultCh := make(chan result, 1)
	waitCtx, cancelWait := context.WithTimeout(context.Background(), time.Second)
	defer cancelWait()
	go func() {
		lease, acquireErr := pool.Acquire(waitCtx, betaBReq)
		resultCh <- result{lease: lease, err: acquireErr}
	}()

	require.Never(t, func() bool { return dialer.DialCount() > 1 }, 50*time.Millisecond, 5*time.Millisecond)
	pool.ClearAccount(account.ID)

	resultB := <-resultCh
	require.NoError(t, resultB.err)
	require.NotNil(t, resultB.lease)
	require.False(t, resultB.lease.Reused())
	require.Equal(t, 2, dialer.DialCount(), "ClearAccount must wake the waiter to redial immediately")
	resultB.lease.Release()
	busy.Release()
}

func TestOpenAIWSConnPool_ClearAccountDoesNotReviveInFlightDialGeneration(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := newOpenAIWSFirstDialBlockingCaptureDialer()
	pool.SetClientDialerForTest(dialer)
	account := &svc_contracts.Account{ID: 994, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	req := svc_gateway.OpenAIWSAcquireRequest{Account: account, WSURL: "wss://example.com/v1/responses"}

	type result struct {
		lease *svc_gateway.OpenAIWSConnLease
		err   error
	}
	resultCh := make(chan result, 1)
	go func() {
		lease, err := pool.Acquire(context.Background(), req)
		resultCh <- result{lease: lease, err: err}
	}()
	<-dialer.firstStarted

	pool.ClearAccount(account.ID)
	close(dialer.releaseFirst)
	got := <-resultCh
	require.NoError(t, got.err)
	require.NotNil(t, got.lease)
	require.Equal(t, 2, dialer.DialCount(), "the pre-clear dial must be discarded and retried in the new generation")
	require.True(t, strings.HasSuffix(got.lease.ConnID(), "_2"))

	ap, ok := pool.GetAccountPool(account.ID)
	require.True(t, ok)
	ap.Mu.Lock()
	require.Equal(t, uint64(1), ap.Generation)
	require.Len(t, ap.Conns, 1)
	require.NotNil(t, ap.LastAcquire, "only the post-clear successful acquire may restore the prewarm target")
	ap.Mu.Unlock()
	got.lease.Release()
}

func TestOpenAIWSConnPool_ForceNewConnSkipsReuse(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := &openAIWSCountingDialer{}
	pool.SetClientDialerForTest(dialer)

	account := &svc_contracts.Account{ID: 123, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}

	lease1, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
	})
	require.NoError(t, err)
	require.NotNil(t, lease1)
	lease1.Release()

	lease2, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account:      account,
		WSURL:        "wss://example.com/v1/responses",
		ForceNewConn: true,
	})
	require.NoError(t, err)
	require.NotNil(t, lease2)
	lease2.Release()

	require.Equal(t, 2, dialer.DialCount(), "ForceNewConn=true 时应跳过空闲连接复用并新建连接")
}

func TestOpenAIWSConnPool_AcquireReusesOnlyMatchingBetaFeatures(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := &openAIWSCountingDialer{}
	pool.SetClientDialerForTest(dialer)

	account := &svc_contracts.Account{ID: 128, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	baseReq := svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
	}

	plainLease, err := pool.Acquire(context.Background(), baseReq)
	require.NoError(t, err)
	plainConnID := plainLease.ConnID()
	plainLease.Release()

	betaReq := baseReq
	betaReq.Headers = http.Header{"X-Codex-Beta-Features": {" remote_compaction_v2 ", " responses_websockets_v2 "}}
	betaLease, err := pool.Acquire(context.Background(), betaReq)
	require.NoError(t, err)
	require.False(t, betaLease.Reused())
	require.NotEqual(t, plainConnID, betaLease.ConnID())
	betaConnID := betaLease.ConnID()
	betaLease.Release()

	reorderedReq := baseReq
	reorderedReq.Headers = http.Header{"X-Codex-Beta-Features": {"responses_websockets_v2,remote_compaction_v2"}}
	reorderedLease, err := pool.Acquire(context.Background(), reorderedReq)
	require.NoError(t, err)
	require.True(t, reorderedLease.Reused())
	require.Equal(t, betaConnID, reorderedLease.ConnID())
	reorderedLease.Release()

	_, err = pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account:            account,
		WSURL:              baseReq.WSURL,
		Headers:            betaReq.Headers,
		PreferredConnID:    plainConnID,
		ForcePreferredConn: true,
	})
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSPreferredConnUnavailable)

	plainLease, err = pool.Acquire(context.Background(), baseReq)
	require.NoError(t, err)
	require.True(t, plainLease.Reused())
	require.Equal(t, plainConnID, plainLease.ConnID())
	plainLease.Release()

	require.Equal(t, 2, dialer.DialCount())
}

func activeCodexFingerprintPoolAccountForTest(id int64) *svc_contracts.Account {
	return &svc_contracts.Account{
		ID:       id,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeOAuth,
		Extra: map[string]any{
			svc_orchestration.CodexFingerprintModeExtraKey:  "session",
			svc_administration.CodexFingerprintSeedExtraKey: "11111111-1111-4111-8111-111111111111",
		},
	}
}

func stableOpenAIWSIdentityHeadersForTest() http.Header {
	headers := make(http.Header)
	headers.Set("X-Codex-Beta-Features", "remote_compaction_v2,responses_websockets_v2")
	headers.Set("X-Codex-Installation-ID", "install-a")
	headers.Set("session-id", "session-hyphen-a")
	headers.Set("session_id", "session-underscore-a")
	headers.Set("thread-id", "thread-a")
	headers.Set("x-client-request-id", "client-request-a")
	headers.Set("x-codex-window-id", "window-a")
	return headers
}

func TestOpenAIWSConnPool_AcquireReusesSameStableIdentityWithDifferentTurnMetadata(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := &openAIWSCountingDialer{}
	pool.SetClientDialerForTest(dialer)
	account := activeCodexFingerprintPoolAccountForTest(132)
	headers := stableOpenAIWSIdentityHeadersForTest()
	headers.Set("Authorization", "Bearer token-a")
	headers.Set("x-codex-turn-metadata", `{"turn_id":"turn-a"}`)

	first, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
		Headers: headers,
	})
	require.NoError(t, err)
	firstConnID := first.ConnID()
	first.Release()

	nextHeaders := stableOpenAIWSIdentityHeadersForTest()
	nextHeaders.Set("Authorization", "Bearer token-b")
	nextHeaders.Set("x-codex-turn-metadata", `{"turn_id":"turn-b"}`)
	nextHeaders.Set(svc_gateway.OpenAICodexRoutingHintHeader, "model=gpt-5.6-codex;tier=priority")
	second, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
		Headers: nextHeaders,
	})
	require.NoError(t, err)
	require.True(t, second.Reused())
	require.Equal(t, firstConnID, second.ConnID())
	second.Release()
	require.Equal(t, 1, dialer.DialCount(), "stable identity match should ignore auth, turn metadata, and soft routing hints")
}

func TestOpenAIWSConnPool_AcquireDoesNotReuseDifferentStableIdentity(t *testing.T) {
	for _, tt := range []struct {
		name   string
		header string
		value  string
	}{
		{name: "installation", header: "x-codex-installation-id", value: "install-b"},
		{name: "session hyphen", header: "session-id", value: "session-hyphen-b"},
		{name: "session underscore", header: "session_id", value: "session-underscore-b"},
		{name: "thread", header: "thread-id", value: "thread-b"},
		{name: "client request", header: "x-client-request-id", value: "client-request-b"},
		{name: "window", header: "x-codex-window-id", value: "window-b"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
			cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
			cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2

			pool := svc_gateway.NewOpenAIWSConnPool(cfg)
			dialer := &openAIWSCountingDialer{}
			pool.SetClientDialerForTest(dialer)
			account := activeCodexFingerprintPoolAccountForTest(133)

			first, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
				Account: account,
				WSURL:   "wss://example.com/v1/responses",
				Headers: stableOpenAIWSIdentityHeadersForTest(),
			})
			require.NoError(t, err)
			firstConnID := first.ConnID()
			first.Release()

			nextHeaders := stableOpenAIWSIdentityHeadersForTest()
			nextHeaders.Set(tt.header, tt.value)
			second, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
				Account: account,
				WSURL:   "wss://example.com/v1/responses",
				Headers: nextHeaders,
			})
			require.NoError(t, err)
			require.False(t, second.Reused())
			require.NotEqual(t, firstConnID, second.ConnID())
			second.Release()
			require.Equal(t, 2, dialer.DialCount())
		})
	}
}

func TestOpenAIWSConnPool_AcquireRoutingHintRemainsSoftAffinity(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := &openAIWSCountingDialer{}
	pool.SetClientDialerForTest(dialer)
	account := activeCodexFingerprintPoolAccountForTest(134)

	firstHeaders := stableOpenAIWSIdentityHeadersForTest()
	firstHeaders.Set(svc_gateway.OpenAICodexRoutingHintHeader, "model=gpt-5.6-codex")
	first, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
		Headers: firstHeaders,
	})
	require.NoError(t, err)
	firstConnID := first.ConnID()
	first.Release()

	secondHeaders := stableOpenAIWSIdentityHeadersForTest()
	secondHeaders.Set(svc_gateway.OpenAICodexRoutingHintHeader, "model=gpt-5.6-codex;tier=priority")
	second, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
		Headers: secondHeaders,
	})
	require.NoError(t, err)
	require.True(t, second.Reused())
	require.Equal(t, firstConnID, second.ConnID())
	second.Release()
	require.Equal(t, 1, dialer.DialCount())
}

func TestOpenAIWSConnPool_DeviceModeKeysOnlyInstallationIdentity(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := &openAIWSCountingDialer{}
	pool.SetClientDialerForTest(dialer)
	account := activeCodexFingerprintPoolAccountForTest(135)
	account.Extra[svc_orchestration.CodexFingerprintModeExtraKey] = "device"

	firstHeaders := stableOpenAIWSIdentityHeadersForTest()
	first, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
		Headers: firstHeaders,
	})
	require.NoError(t, err)
	firstConnID := first.ConnID()
	first.Release()

	sessionChanged := stableOpenAIWSIdentityHeadersForTest()
	sessionChanged.Set("session-id", "session-hyphen-b")
	sessionChanged.Set("session_id", "session-underscore-b")
	sessionChanged.Set("thread-id", "thread-b")
	sessionChanged.Set("x-client-request-id", "client-request-b")
	sessionChanged.Set("x-codex-window-id", "window-b")
	second, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
		Headers: sessionChanged,
	})
	require.NoError(t, err)
	require.True(t, second.Reused())
	require.Equal(t, firstConnID, second.ConnID())
	second.Release()

	installationChanged := sessionChanged.Clone()
	installationChanged.Set("x-codex-installation-id", "install-b")
	third, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
		Headers: installationChanged,
	})
	require.NoError(t, err)
	require.False(t, third.Reused())
	require.NotEqual(t, firstConnID, third.ConnID())
	third.Release()
	require.Equal(t, 2, dialer.DialCount())
}

func TestOpenAIWSConnPool_AcquireReplacesIdleConnWithDifferentBetaFeatures(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := &openAIWSCountingDialer{}
	pool.SetClientDialerForTest(dialer)

	account := &svc_contracts.Account{ID: 129, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	plainLease, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
	})
	require.NoError(t, err)
	plainConnID := plainLease.ConnID()
	plainLease.Release()

	betaLease, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
		Headers: http.Header{"X-Codex-Beta-Features": {"remote_compaction_v2"}},
	})
	require.NoError(t, err)
	require.False(t, betaLease.Reused())
	require.NotEqual(t, plainConnID, betaLease.ConnID())
	betaLease.Release()

	require.Equal(t, 2, dialer.DialCount())
}

func TestOpenAIWSConnPool_AcquireWaitsForBusyIncompatibleConnection(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := &openAIWSCountingDialer{}
	pool.SetClientDialerForTest(dialer)
	account := &svc_contracts.Account{ID: 130, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	baseReq := svc_gateway.OpenAIWSAcquireRequest{Account: account, WSURL: "wss://example.com/v1/responses"}

	plainLease, err := pool.Acquire(context.Background(), baseReq)
	require.NoError(t, err)
	plainConnID := plainLease.ConnID()

	type acquireResult struct {
		lease *svc_gateway.OpenAIWSConnLease
		err   error
	}
	resultCh := make(chan acquireResult, 1)
	var done atomic.Bool
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go func() {
		betaReq := baseReq
		betaReq.Headers = http.Header{"X-Codex-Beta-Features": {"remote_compaction_v2"}}
		lease, acquireErr := pool.Acquire(ctx, betaReq)
		resultCh <- acquireResult{lease: lease, err: acquireErr}
		done.Store(true)
	}()

	require.Never(t, done.Load, 50*time.Millisecond, 5*time.Millisecond)
	plainLease.Release()

	result := <-resultCh
	require.NoError(t, result.err)
	require.NotNil(t, result.lease)
	require.False(t, result.lease.Reused())
	require.NotEqual(t, plainConnID, result.lease.ConnID())
	result.lease.Release()
	require.Equal(t, 2, dialer.DialCount())
}

func TestOpenAIWSConnPool_AcquireReplacesIncompatibleIdleWhenMatchingBusy(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	dialer := &openAIWSCountingDialer{}
	pool.SetClientDialerForTest(dialer)
	account := &svc_contracts.Account{ID: 131, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	baseReq := svc_gateway.OpenAIWSAcquireRequest{Account: account, WSURL: "wss://example.com/v1/responses"}

	plainLease, err := pool.Acquire(context.Background(), baseReq)
	require.NoError(t, err)
	plainConnID := plainLease.ConnID()
	plainLease.Release()

	betaReq := baseReq
	betaReq.Headers = http.Header{"X-Codex-Beta-Features": {"remote_compaction_v2"}}
	busyBetaLease, err := pool.Acquire(context.Background(), betaReq)
	require.NoError(t, err)

	secondBetaLease, err := pool.Acquire(context.Background(), betaReq)
	require.NoError(t, err)
	require.False(t, secondBetaLease.Reused())
	require.NotEqual(t, plainConnID, secondBetaLease.ConnID())
	require.NotEqual(t, busyBetaLease.ConnID(), secondBetaLease.ConnID())

	secondBetaLease.Release()
	busyBetaLease.Release()
	require.Equal(t, 3, dialer.DialCount())
}

func TestOpenAIWSConnPool_AcquireForcePreferredConnUnavailable(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	account := &svc_contracts.Account{ID: 124, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	ap := pool.GetOrCreateAccountPool(account.ID)
	otherConn := svc_gateway.NewOpenAIWSConn("other_conn", account.ID, &openAIWSFakeConn{}, nil)
	ap.Mu.Lock()
	ap.Conns[otherConn.Id] = otherConn
	ap.Mu.Unlock()

	_, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account:            account,
		WSURL:              "wss://example.com/v1/responses",
		ForcePreferredConn: true,
	})
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSPreferredConnUnavailable)

	_, err = pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account:            account,
		WSURL:              "wss://example.com/v1/responses",
		PreferredConnID:    "missing_conn",
		ForcePreferredConn: true,
	})
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSPreferredConnUnavailable)
}

func TestOpenAIWSConnPool_AcquireForcePreferredConnQueuesOnPreferredOnly(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2
	cfg.Gateway.OpenAIWS.QueueLimitPerConn = 4

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	account := &svc_contracts.Account{ID: 125, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	ap := pool.GetOrCreateAccountPool(account.ID)
	preferredConn := svc_gateway.NewOpenAIWSConn("preferred_conn", account.ID, &openAIWSFakeConn{}, nil)
	otherConn := svc_gateway.NewOpenAIWSConn("other_conn_idle", account.ID, &openAIWSFakeConn{}, nil)
	require.True(t, preferredConn.TryAcquire(), "先占用 preferred 连接，触发排队获取")
	ap.Mu.Lock()
	ap.Conns[preferredConn.Id] = preferredConn
	ap.Conns[otherConn.Id] = otherConn
	ap.InternalLastCleanupAt = time.Now()
	ap.Mu.Unlock()

	go func() {
		time.Sleep(60 * time.Millisecond)
		preferredConn.InternalRelease()
	}()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	lease, err := pool.Acquire(ctx, svc_gateway.OpenAIWSAcquireRequest{
		Account:            account,
		WSURL:              "wss://example.com/v1/responses",
		PreferredConnID:    preferredConn.Id,
		ForcePreferredConn: true,
	})
	require.NoError(t, err)
	require.NotNil(t, lease)
	require.Equal(t, preferredConn.Id, lease.ConnID(), "严格模式应只等待并复用 preferred 连接，不可漂移")
	require.GreaterOrEqual(t, lease.QueueWaitDuration(), 40*time.Millisecond)
	lease.Release()
	require.True(t, otherConn.TryAcquire(), "other 连接不应被严格模式抢占")
	otherConn.InternalRelease()
}

func TestOpenAIWSConnPool_AcquireForcePreferredConnDirectAndQueueFull(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2
	cfg.Gateway.OpenAIWS.QueueLimitPerConn = 1

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	account := &svc_contracts.Account{ID: 127, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	ap := pool.GetOrCreateAccountPool(account.ID)
	preferredConn := svc_gateway.NewOpenAIWSConn("preferred_conn_direct", account.ID, &openAIWSFakeConn{}, nil)
	otherConn := svc_gateway.NewOpenAIWSConn("other_conn_direct", account.ID, &openAIWSFakeConn{}, nil)
	ap.Mu.Lock()
	ap.Conns[preferredConn.Id] = preferredConn
	ap.Conns[otherConn.Id] = otherConn
	ap.InternalLastCleanupAt = time.Now()
	ap.Mu.Unlock()

	lease, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account:            account,
		WSURL:              "wss://example.com/v1/responses",
		PreferredConnID:    preferredConn.Id,
		ForcePreferredConn: true,
	})
	require.NoError(t, err)
	require.Equal(t, preferredConn.Id, lease.ConnID(), "preferred 空闲时应直接命中")
	lease.Release()

	require.True(t, preferredConn.TryAcquire())
	preferredConn.Waiters.Store(1)
	_, err = pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account:            account,
		WSURL:              "wss://example.com/v1/responses",
		PreferredConnID:    preferredConn.Id,
		ForcePreferredConn: true,
	})
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnQueueFull, "严格模式下队列满应直接失败，不得漂移")
	preferredConn.Waiters.Store(0)
	preferredConn.InternalRelease()
}

func TestOpenAIWSConnPool_CleanupSkipsPinnedConn(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 0

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	accountID := int64(126)
	ap := pool.GetOrCreateAccountPool(accountID)
	pinnedConn := svc_gateway.NewOpenAIWSConn("pinned_conn", accountID, &openAIWSFakeConn{}, nil)
	idleConn := svc_gateway.NewOpenAIWSConn("idle_conn", accountID, &openAIWSFakeConn{}, nil)
	ap.Mu.Lock()
	ap.Conns[pinnedConn.Id] = pinnedConn
	ap.Conns[idleConn.Id] = idleConn
	ap.Mu.Unlock()

	require.True(t, pool.PinConn(accountID, pinnedConn.Id))
	evicted := pool.CleanupAccountLocked(ap, time.Now(), pool.MaxConnsHardCap())
	svc_gateway.CloseOpenAIWSConns(evicted)

	ap.Mu.Lock()
	_, pinnedExists := ap.Conns[pinnedConn.Id]
	_, idleExists := ap.Conns[idleConn.Id]
	ap.Mu.Unlock()
	require.True(t, pinnedExists, "被 active ingress 绑定的连接不应被 cleanup 回收")
	require.False(t, idleExists, "非绑定的空闲连接应被回收")

	pool.UnpinConn(accountID, pinnedConn.Id)
	evicted = pool.CleanupAccountLocked(ap, time.Now(), pool.MaxConnsHardCap())
	svc_gateway.CloseOpenAIWSConns(evicted)
	ap.Mu.Lock()
	_, pinnedExists = ap.Conns[pinnedConn.Id]
	ap.Mu.Unlock()
	require.False(t, pinnedExists, "解绑后连接应可被正常回收")
}

func TestOpenAIWSConnPool_PinUnpinConnBranches(t *testing.T) {
	var nilPool *svc_gateway.OpenAIWSConnPool
	require.False(t, nilPool.PinConn(1, "x"))
	nilPool.UnpinConn(1, "x")

	cfg := &config.Config{}
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	accountID := int64(128)
	ap := &svc_gateway.OpenAIWSAccountPool{
		Conns: map[string]*svc_gateway.OpenAIWSConn{},
	}
	pool.InternalAccounts.Store(accountID, ap)

	require.False(t, pool.PinConn(0, "x"))
	require.False(t, pool.PinConn(999, "x"))
	require.False(t, pool.PinConn(accountID, ""))
	require.False(t, pool.PinConn(accountID, "missing"))

	conn := svc_gateway.NewOpenAIWSConn("pin_refcount", accountID, &openAIWSFakeConn{}, nil)
	ap.Mu.Lock()
	ap.Conns[conn.Id] = conn
	ap.Mu.Unlock()
	require.True(t, pool.PinConn(accountID, conn.Id))
	require.True(t, pool.PinConn(accountID, conn.Id))

	ap.Mu.Lock()
	require.Equal(t, 2, ap.PinnedConns[conn.Id])
	ap.Mu.Unlock()

	pool.UnpinConn(accountID, conn.Id)
	ap.Mu.Lock()
	require.Equal(t, 1, ap.PinnedConns[conn.Id])
	ap.Mu.Unlock()

	pool.UnpinConn(accountID, conn.Id)
	ap.Mu.Lock()
	_, exists := ap.PinnedConns[conn.Id]
	ap.Mu.Unlock()
	require.False(t, exists)

	pool.UnpinConn(accountID, conn.Id)
	pool.UnpinConn(accountID, "")
	pool.UnpinConn(0, conn.Id)
	pool.UnpinConn(999, conn.Id)
}

func TestOpenAIWSConnPool_EffectiveMaxConnsByAccount(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 8
	cfg.Gateway.OpenAIWS.DynamicMaxConnsByAccountConcurrencyEnabled = true
	cfg.Gateway.OpenAIWS.OAuthMaxConnsFactor = 1.0
	cfg.Gateway.OpenAIWS.APIKeyMaxConnsFactor = 0.6

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)

	oauthHigh := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Concurrency: 10}
	require.Equal(t, 8, pool.EffectiveMaxConnsByAccount(oauthHigh), "应受全局硬上限约束")

	oauthLow := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Concurrency: 3}
	require.Equal(t, 3, pool.EffectiveMaxConnsByAccount(oauthLow))

	apiKeyHigh := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Concurrency: 10}
	require.Equal(t, 6, pool.EffectiveMaxConnsByAccount(apiKeyHigh), "API Key 应按系数缩放")

	apiKeyLow := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Concurrency: 1}
	require.Equal(t, 1, pool.EffectiveMaxConnsByAccount(apiKeyLow), "最小值应保持为 1")

	unlimited := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Concurrency: 0}
	require.Equal(t, 8, pool.EffectiveMaxConnsByAccount(unlimited), "无限并发应回退到全局硬上限")

	require.Equal(t, 8, pool.EffectiveMaxConnsByAccount(nil), "缺少账号上下文应回退到全局硬上限")
}

func TestOpenAIWSConnPool_EffectiveMaxConnsDisabledFallbackHardCap(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 8
	cfg.Gateway.OpenAIWS.DynamicMaxConnsByAccountConcurrencyEnabled = false
	cfg.Gateway.OpenAIWS.OAuthMaxConnsFactor = 1.0
	cfg.Gateway.OpenAIWS.APIKeyMaxConnsFactor = 1.0

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Concurrency: 2}
	require.Equal(t, 8, pool.EffectiveMaxConnsByAccount(account), "关闭动态模式后应保持旧行为")
}

func TestOpenAIWSConnPool_EffectiveMaxConnsByAccount_ModeRouterV2(t *testing.T) {
	tests := []struct {
		name        string
		accountType string
		concurrency int
		factor      float64
		dynamic     bool
		want        int
	}{
		{name: "oauth expansion", accountType: svc_contracts.AccountTypeOAuth, concurrency: 1, factor: 5, dynamic: true, want: 5},
		{name: "apikey expansion", accountType: svc_contracts.AccountTypeAPIKey, concurrency: 1, factor: 5, dynamic: true, want: 5},
		{name: "oauth fraction", accountType: svc_contracts.AccountTypeOAuth, concurrency: 20, factor: 0.3, dynamic: true, want: 6},
		{name: "apikey rounding", accountType: svc_contracts.AccountTypeAPIKey, concurrency: 3, factor: 0.6, dynamic: true, want: 2},
		{name: "minimum one", accountType: svc_contracts.AccountTypeOAuth, concurrency: 1, factor: 0.3, dynamic: true, want: 1},
		{name: "hard cap", accountType: svc_contracts.AccountTypeOAuth, concurrency: 3, factor: 5, dynamic: true, want: 8},
		{name: "dynamic disabled", accountType: svc_contracts.AccountTypeAPIKey, concurrency: 2, factor: 0.6, want: 8},
		{name: "zero concurrency", accountType: svc_contracts.AccountTypeOAuth, factor: 5, dynamic: true, want: 0},
		{name: "negative concurrency", accountType: svc_contracts.AccountTypeAPIKey, concurrency: -1, factor: 5, dynamic: true, want: 0},
		{name: "zero concurrency dynamic disabled", accountType: svc_contracts.AccountTypeOAuth, factor: 5, want: 0},
		{name: "negative concurrency dynamic disabled", accountType: svc_contracts.AccountTypeAPIKey, concurrency: -1, factor: 5, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Gateway.OpenAIWS.ModeRouterV2Enabled = true
			cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 8
			cfg.Gateway.OpenAIWS.DynamicMaxConnsByAccountConcurrencyEnabled = tt.dynamic
			cfg.Gateway.OpenAIWS.OAuthMaxConnsFactor = 1
			cfg.Gateway.OpenAIWS.APIKeyMaxConnsFactor = 1
			if tt.accountType == svc_contracts.AccountTypeOAuth {
				cfg.Gateway.OpenAIWS.OAuthMaxConnsFactor = tt.factor
			} else {
				cfg.Gateway.OpenAIWS.APIKeyMaxConnsFactor = tt.factor
			}
			pool := svc_gateway.NewOpenAIWSConnPool(cfg)
			t.Cleanup(pool.Close)
			account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: tt.accountType, Concurrency: tt.concurrency}
			require.Equal(t, tt.want, pool.EffectiveMaxConnsByAccount(account))
			require.Equal(t, 8, pool.EffectiveMaxConnsByAccount(nil))
		})
	}
}

func TestOpenAIWSConnPool_AcquireRetainedSessionsUsesScaledCapacity(t *testing.T) {
	for _, mode := range []struct {
		name string
		v2   bool
	}{
		{name: "legacy"},
		{name: "mode router v2", v2: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Gateway.OpenAIWS.ModeRouterV2Enabled = mode.v2
			cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 3
			cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 3
			cfg.Gateway.OpenAIWS.PoolTargetUtilization = 1
			cfg.Gateway.OpenAIWS.DynamicMaxConnsByAccountConcurrencyEnabled = true
			cfg.Gateway.OpenAIWS.OAuthMaxConnsFactor = 2
			pool := svc_gateway.NewOpenAIWSConnPool(cfg)
			pool.SetClientDialerForTest(&openAIWSFakeDialer{})
			t.Cleanup(pool.Close)
			req := svc_gateway.OpenAIWSAcquireRequest{
				Account: &svc_contracts.Account{ID: 902, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Concurrency: 2},
				WSURL:   "wss://example.com/v1/responses",
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			leases := make([]*svc_gateway.OpenAIWSConnLease, 0, 3)
			for range 3 {
				lease, err := pool.Acquire(ctx, req)
				require.NoError(t, err, "轮次之间仍持有连接的会话应可使用系数扩出的容量")
				t.Cleanup(lease.Release)
				leases = append(leases, lease)
			}

			fullCtx, fullCancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
			defer fullCancel()
			_, err := pool.Acquire(fullCtx, req)
			require.ErrorIs(t, err, context.DeadlineExceeded, "扩容后仍必须受全局硬上限约束")

			leases[0].Release()
			reused, err := pool.Acquire(ctx, req)
			require.NoError(t, err)
			defer reused.Release()
			require.Equal(t, leases[0].ConnID(), reused.ConnID())
			require.True(t, reused.Reused())
		})
	}
}

func TestOpenAIWSConnPool_AcquireRejectsWhenEffectiveMaxConnsIsZero(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.ModeRouterV2Enabled = true
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 8
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)

	account := &svc_contracts.Account{ID: 901, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Concurrency: 0}
	_, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
	})
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnQueueFull)
}

func TestOpenAIWSConnLease_ReadMessageWithContextTimeout_PerRead(t *testing.T) {
	conn := svc_gateway.NewOpenAIWSConn("timeout", 1, &openAIWSBlockingConn{readDelay: 80 * time.Millisecond}, nil)
	lease := &svc_gateway.OpenAIWSConnLease{Conn: conn}

	_, err := lease.ReadMessageWithContextTimeout(context.Background(), 20*time.Millisecond)
	require.Error(t, err)
	require.ErrorIs(t, err, context.DeadlineExceeded)

	payload, err := lease.ReadMessageWithContextTimeout(context.Background(), 150*time.Millisecond)
	require.NoError(t, err)
	require.Contains(t, string(payload), "response.completed")

	parentCtx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = lease.ReadMessageWithContextTimeout(parentCtx, 150*time.Millisecond)
	require.Error(t, err)
	require.ErrorIs(t, err, context.Canceled)
}

func TestOpenAIWSConnLease_WriteJSONWithContextTimeout_RespectsParentContext(t *testing.T) {
	conn := svc_gateway.NewOpenAIWSConn("write_timeout_ctx", 1, &openAIWSWriteBlockingConn{}, nil)
	lease := &svc_gateway.OpenAIWSConnLease{Conn: conn}

	parentCtx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	err := lease.WriteJSONWithContextTimeout(parentCtx, map[string]any{"type": "response.create"}, 2*time.Minute)
	elapsed := time.Since(start)

	require.Error(t, err)
	require.ErrorIs(t, err, context.Canceled)
	require.Less(t, elapsed, 200*time.Millisecond)
}

func TestOpenAIWSConnLease_PingWithTimeout(t *testing.T) {
	conn := svc_gateway.NewOpenAIWSConn("ping_ok", 1, &openAIWSFakeConn{}, nil)
	lease := &svc_gateway.OpenAIWSConnLease{Conn: conn}
	require.NoError(t, lease.PingWithTimeout(50*time.Millisecond))

	var nilLease *svc_gateway.OpenAIWSConnLease
	err := nilLease.PingWithTimeout(50 * time.Millisecond)
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)
}

func TestOpenAIWSConn_ReadAndWriteCanProceedConcurrently(t *testing.T) {
	conn := svc_gateway.NewOpenAIWSConn("full_duplex", 1, &openAIWSBlockingConn{readDelay: 120 * time.Millisecond}, nil)

	readDone := make(chan error, 1)
	go func() {
		_, err := conn.InternalReadMessageWithContextTimeout(context.Background(), 200*time.Millisecond)
		readDone <- err
	}()

	// 让读取先占用 readMu。
	time.Sleep(20 * time.Millisecond)

	start := time.Now()
	err := conn.InternalPingWithTimeout(50 * time.Millisecond)
	elapsed := time.Since(start)

	require.NoError(t, err)
	require.Less(t, elapsed, 80*time.Millisecond, "写路径不应被读锁长期阻塞")
	require.NoError(t, <-readDone)
}

func TestOpenAIWSConnPool_BackgroundPingSweep_EvictsDeadIdleConn(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)

	accountID := int64(301)
	ap := pool.GetOrCreateAccountPool(accountID)
	conn := svc_gateway.NewOpenAIWSConn("dead_idle", accountID, &openAIWSPingFailConn{}, nil)
	ap.Mu.Lock()
	ap.Conns[conn.Id] = conn
	ap.Mu.Unlock()

	pool.RunBackgroundPingSweep()

	ap.Mu.Lock()
	_, exists := ap.Conns[conn.Id]
	ap.Mu.Unlock()
	require.False(t, exists, "后台 ping 失败的空闲连接应被回收")
}

func TestOpenAIWSConnPool_BackgroundCleanupSweep_WithoutAcquire(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)

	accountID := int64(302)
	ap := pool.GetOrCreateAccountPool(accountID)
	stale := svc_gateway.NewOpenAIWSConn("stale_bg", accountID, &openAIWSFakeConn{}, nil)
	stale.CreatedAtNano.Store(time.Now().Add(-2 * time.Hour).UnixNano())
	stale.LastUsedNano.Store(time.Now().Add(-2 * time.Hour).UnixNano())
	ap.Mu.Lock()
	ap.Conns[stale.Id] = stale
	ap.Mu.Unlock()

	pool.RunBackgroundCleanupSweep(time.Now())

	ap.Mu.Lock()
	_, exists := ap.Conns[stale.Id]
	ap.Mu.Unlock()
	require.False(t, exists, "后台清理应在无新 acquire 时也回收过期连接")
}

func TestOpenAIWSConnPool_RecyclesUnsupportedIdlePingConnection(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2
	pool := &svc_gateway.OpenAIWSConnPool{Cfg: cfg}

	accountID := int64(303)
	ap := &svc_gateway.OpenAIWSAccountPool{Conns: make(map[string]*svc_gateway.OpenAIWSConn)}
	conn := svc_gateway.NewOpenAIWSConn("stale_unsupported_idle_ping", accountID, &openAIWSIdlePingUnsupportedConn{}, nil)
	conn.LastUsedNano.Store(time.Now().Add(-svc_gateway.OpenAIWSConnIdleRecycleAfter - time.Second).UnixNano())
	ap.Conns[conn.Id] = conn
	pool.InternalAccounts.Store(accountID, ap)

	pool.RunBackgroundCleanupSweep(time.Now())

	ap.Mu.Lock()
	_, exists := ap.Conns[conn.Id]
	ap.Mu.Unlock()
	require.False(t, exists, "不支持无 reader idle ping 的陈旧连接应被主动回收")
	select {
	case <-conn.ClosedCh:
	default:
		t.Fatal("被回收的陈旧连接应已关闭")
	}
}

func TestOpenAIWSConnPool_BackgroundWorkerGuardBranches(t *testing.T) {
	var nilPool *svc_gateway.OpenAIWSConnPool
	require.NotPanics(t, func() {
		nilPool.StartBackgroundWorkers()
		nilPool.RunBackgroundPingWorker()
		nilPool.RunBackgroundPingSweep()
		_ = nilPool.SnapshotIdleConnsForPing()
		nilPool.RunBackgroundCleanupWorker()
		nilPool.RunBackgroundCleanupSweep(time.Now())
	})

	poolNoStop := &svc_gateway.OpenAIWSConnPool{}
	require.NotPanics(t, func() {
		poolNoStop.StartBackgroundWorkers()
	})

	poolStopPing := &svc_gateway.OpenAIWSConnPool{WorkerStopCh: make(chan struct{})}
	pingDone := make(chan struct{})
	go func() {
		poolStopPing.RunBackgroundPingWorker()
		close(pingDone)
	}()
	close(poolStopPing.WorkerStopCh)
	select {
	case <-pingDone:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("runBackgroundPingWorker 未在 stop 信号后退出")
	}

	poolStopCleanup := &svc_gateway.OpenAIWSConnPool{WorkerStopCh: make(chan struct{})}
	cleanupDone := make(chan struct{})
	go func() {
		poolStopCleanup.RunBackgroundCleanupWorker()
		close(cleanupDone)
	}()
	close(poolStopCleanup.WorkerStopCh)
	select {
	case <-cleanupDone:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("runBackgroundCleanupWorker 未在 stop 信号后退出")
	}
}

func TestOpenAIWSConnPool_SnapshotIdleConnsForPing_SkipsInvalidEntries(t *testing.T) {
	pool := &svc_gateway.OpenAIWSConnPool{}
	pool.InternalAccounts.Store("invalid-key", &svc_gateway.OpenAIWSAccountPool{})
	pool.InternalAccounts.Store(int64(123), "invalid-value")

	accountID := int64(123)
	ap := &svc_gateway.OpenAIWSAccountPool{
		Conns: make(map[string]*svc_gateway.OpenAIWSConn),
	}
	ap.Conns["nil_conn"] = nil

	leased := svc_gateway.NewOpenAIWSConn("leased", accountID, &openAIWSFakeConn{}, nil)
	require.True(t, leased.TryAcquire())
	ap.Conns[leased.Id] = leased

	waiting := svc_gateway.NewOpenAIWSConn("waiting", accountID, &openAIWSFakeConn{}, nil)
	waiting.Waiters.Store(1)
	ap.Conns[waiting.Id] = waiting

	idle := svc_gateway.NewOpenAIWSConn("idle", accountID, &openAIWSFakeConn{}, nil)
	ap.Conns[idle.Id] = idle

	pool.InternalAccounts.Store(accountID, ap)
	candidates := pool.SnapshotIdleConnsForPing()
	require.Len(t, candidates, 1)
	require.Equal(t, idle.Id, candidates[0].Conn.Id)
}

func TestOpenAIWSConnPool_RunBackgroundCleanupSweep_SkipsInvalidAndUsesAccountCap(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 4
	cfg.Gateway.OpenAIWS.DynamicMaxConnsByAccountConcurrencyEnabled = true

	pool := &svc_gateway.OpenAIWSConnPool{Cfg: cfg}
	pool.InternalAccounts.Store("bad-key", "bad-value")

	accountID := int64(2026)
	ap := &svc_gateway.OpenAIWSAccountPool{
		Conns: make(map[string]*svc_gateway.OpenAIWSConn),
	}
	ap.Conns["nil_conn"] = nil
	stale := svc_gateway.NewOpenAIWSConn("stale_bg_cleanup", accountID, &openAIWSFakeConn{}, nil)
	stale.CreatedAtNano.Store(time.Now().Add(-2 * time.Hour).UnixNano())
	stale.LastUsedNano.Store(time.Now().Add(-2 * time.Hour).UnixNano())
	ap.Conns[stale.Id] = stale
	ap.LastAcquire = &svc_gateway.OpenAIWSAcquireRequest{
		Account: &svc_contracts.Account{
			ID:          accountID,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Concurrency: 1,
		},
	}
	pool.InternalAccounts.Store(accountID, ap)

	now := time.Now()
	require.NotPanics(t, func() {
		pool.RunBackgroundCleanupSweep(now)
	})

	ap.Mu.Lock()
	_, nilConnExists := ap.Conns["nil_conn"]
	_, exists := ap.Conns[stale.Id]
	lastCleanupAt := ap.InternalLastCleanupAt
	ap.Mu.Unlock()

	require.False(t, nilConnExists, "后台清理应移除无效 nil 连接条目")
	require.False(t, exists, "后台清理应清理过期连接")
	require.Equal(t, now, lastCleanupAt)
}

func TestOpenAIWSConnPool_QueueLimitPerConn_DefaultAndConfigured(t *testing.T) {
	var nilPool *svc_gateway.OpenAIWSConnPool
	require.Equal(t, 256, nilPool.QueueLimitPerConn())

	pool := &svc_gateway.OpenAIWSConnPool{Cfg: &config.Config{}}
	require.Equal(t, 256, pool.QueueLimitPerConn())

	pool.Cfg.Gateway.OpenAIWS.QueueLimitPerConn = 9
	require.Equal(t, 9, pool.QueueLimitPerConn())
}

func TestOpenAIWSConnPool_Close(t *testing.T) {
	cfg := &config.Config{}
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)

	// Close 应该可以安全调用
	pool.Close()

	// workerStopCh 应已关闭
	select {
	case <-pool.WorkerStopCh:
		// 预期：channel 已关闭
	default:
		t.Fatal("Close 后 workerStopCh 应已关闭")
	}

	// 多次调用 Close 不应 panic
	pool.Close()

	// nil pool 调用 Close 不应 panic
	var nilPool *svc_gateway.OpenAIWSConnPool
	nilPool.Close()
}

func TestOpenAIWSDialError_ErrorAndUnwrap(t *testing.T) {
	baseErr := errors.New("boom")
	dialErr := &svc_gateway.OpenAIWSDialError{StatusCode: 502, Err: baseErr}
	require.Contains(t, dialErr.Error(), "status=502")
	require.ErrorIs(t, dialErr.Unwrap(), baseErr)

	noStatus := &svc_gateway.OpenAIWSDialError{Err: baseErr}
	require.Contains(t, noStatus.Error(), "boom")

	var nilDialErr *svc_gateway.OpenAIWSDialError
	require.Equal(t, "", nilDialErr.Error())
	require.NoError(t, nilDialErr.Unwrap())
}

func TestOpenAIWSConnLease_ReadWriteHelpersAndConnStats(t *testing.T) {
	conn := svc_gateway.NewOpenAIWSConn("helper_conn", 1, &openAIWSFakeConn{}, http.Header{
		"X-Test": []string{" value "},
	})
	lease := &svc_gateway.OpenAIWSConnLease{Conn: conn}

	require.NoError(t, lease.WriteJSONContext(context.Background(), map[string]any{"type": "response.create"}))
	payload, err := lease.ReadMessage(100 * time.Millisecond)
	require.NoError(t, err)
	require.Contains(t, string(payload), "response.completed")

	payload, err = lease.ReadMessageContext(context.Background())
	require.NoError(t, err)
	require.Contains(t, string(payload), "response.completed")

	payload, err = conn.ReadMessageWithTimeout(100 * time.Millisecond)
	require.NoError(t, err)
	require.Contains(t, string(payload), "response.completed")

	require.Equal(t, "value", conn.InternalHandshakeHeader(" X-Test "))
	require.NotZero(t, conn.InternalCreatedAt())
	require.NotZero(t, conn.InternalLastUsedAt())
	require.GreaterOrEqual(t, conn.Age(time.Now()), time.Duration(0))
	require.GreaterOrEqual(t, conn.IdleDuration(time.Now()), time.Duration(0))
	require.False(t, conn.IsLeased())

	// 覆盖空上下文路径
	_, err = conn.InternalReadMessage(context.Background())
	require.NoError(t, err)

	// 覆盖 nil 保护分支
	var nilConn *svc_gateway.OpenAIWSConn
	require.ErrorIs(t, nilConn.WriteJSONWithTimeout(context.Background(), map[string]any{}, time.Second), svc_contracts.ErrOpenAIWSConnClosed)
	_, err = nilConn.ReadMessageWithTimeout(10 * time.Millisecond)
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)
	_, err = nilConn.InternalReadMessageWithContextTimeout(context.Background(), 10*time.Millisecond)
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)
}

func TestOpenAIWSConnPool_PickOldestIdleAndAccountPoolLoad(t *testing.T) {
	pool := &svc_gateway.OpenAIWSConnPool{}
	accountID := int64(404)
	ap := &svc_gateway.OpenAIWSAccountPool{Conns: map[string]*svc_gateway.OpenAIWSConn{}}

	idleOld := svc_gateway.NewOpenAIWSConn("idle_old", accountID, &openAIWSFakeConn{}, nil)
	idleOld.LastUsedNano.Store(time.Now().Add(-10 * time.Minute).UnixNano())
	idleNew := svc_gateway.NewOpenAIWSConn("idle_new", accountID, &openAIWSFakeConn{}, nil)
	idleNew.LastUsedNano.Store(time.Now().Add(-1 * time.Minute).UnixNano())
	leased := svc_gateway.NewOpenAIWSConn("leased", accountID, &openAIWSFakeConn{}, nil)
	require.True(t, leased.TryAcquire())
	leased.Waiters.Store(2)

	ap.Conns[idleOld.Id] = idleOld
	ap.Conns[idleNew.Id] = idleNew
	ap.Conns[leased.Id] = leased

	oldest := pool.PickOldestIdleConnLocked(ap)
	require.NotNil(t, oldest)
	require.Equal(t, idleOld.Id, oldest.Id)

	inflight, waiters := svc_gateway.AccountPoolLoadLocked(ap)
	require.Equal(t, 1, inflight)
	require.Equal(t, 2, waiters)

	pool.InternalAccounts.Store(accountID, ap)
	loadInflight, loadWaiters, conns := pool.AccountPoolLoad(accountID)
	require.Equal(t, 1, loadInflight)
	require.Equal(t, 2, loadWaiters)
	require.Equal(t, 3, conns)

	zeroInflight, zeroWaiters, zeroConns := pool.AccountPoolLoad(0)
	require.Equal(t, 0, zeroInflight)
	require.Equal(t, 0, zeroWaiters)
	require.Equal(t, 0, zeroConns)
}

func TestOpenAIWSConnPool_Close_WaitsWorkerGroupAndNilStopChannel(t *testing.T) {
	pool := &svc_gateway.OpenAIWSConnPool{}
	release := make(chan struct{})
	pool.WorkerWg.Add(1)
	go func() {
		defer pool.WorkerWg.Done()
		<-release
	}()

	closed := make(chan struct{})
	go func() {
		pool.Close()
		close(closed)
	}()

	select {
	case <-closed:
		t.Fatal("Close 不应在 WaitGroup 未完成时提前返回")
	case <-time.After(30 * time.Millisecond):
	}

	close(release)
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("Close 未等待 workerWg 完成")
	}
}

func TestOpenAIWSConnPool_Close_ClosesOnlyIdleConnections(t *testing.T) {
	pool := &svc_gateway.OpenAIWSConnPool{
		WorkerStopCh: make(chan struct{}),
	}

	accountID := int64(606)
	ap := &svc_gateway.OpenAIWSAccountPool{
		Conns: map[string]*svc_gateway.OpenAIWSConn{},
	}
	idle := svc_gateway.NewOpenAIWSConn("idle_conn", accountID, &openAIWSFakeConn{}, nil)
	leased := svc_gateway.NewOpenAIWSConn("leased_conn", accountID, &openAIWSFakeConn{}, nil)
	require.True(t, leased.TryAcquire())

	ap.Conns[idle.Id] = idle
	ap.Conns[leased.Id] = leased
	pool.InternalAccounts.Store(accountID, ap)
	pool.InternalAccounts.Store("invalid-key", "invalid-value")

	pool.Close()

	select {
	case <-idle.ClosedCh:
		// idle should be closed
	default:
		t.Fatal("空闲连接应在 Close 时被关闭")
	}

	select {
	case <-leased.ClosedCh:
		t.Fatal("已租赁连接不应在 Close 时被关闭")
	default:
	}

	leased.InternalRelease()
	pool.Close()
}

func TestOpenAIWSConnPool_RunBackgroundPingSweep_ConcurrencyLimit(t *testing.T) {
	cfg := &config.Config{}
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	accountID := int64(505)
	ap := pool.GetOrCreateAccountPool(accountID)

	var current atomic.Int32
	var maxConcurrent atomic.Int32
	release := make(chan struct{})
	for i := 0; i < 25; i++ {
		conn := svc_gateway.NewOpenAIWSConn(pool.NextConnID(accountID), accountID, &openAIWSPingBlockingConn{
			current:       &current,
			maxConcurrent: &maxConcurrent,
			release:       release,
		}, nil)
		ap.Mu.Lock()
		ap.Conns[conn.Id] = conn
		ap.Mu.Unlock()
	}

	done := make(chan struct{})
	go func() {
		pool.RunBackgroundPingSweep()
		close(done)
	}()

	require.Eventually(t, func() bool {
		return maxConcurrent.Load() >= 10
	}, time.Second, 10*time.Millisecond)

	close(release)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("runBackgroundPingSweep 未在释放后完成")
	}

	require.LessOrEqual(t, maxConcurrent.Load(), int32(10))
}

func TestOpenAIWSConnLease_BasicGetterBranches(t *testing.T) {
	var nilLease *svc_gateway.OpenAIWSConnLease
	require.Equal(t, "", nilLease.ConnID())
	require.Equal(t, time.Duration(0), nilLease.QueueWaitDuration())
	require.Equal(t, time.Duration(0), nilLease.ConnPickDuration())
	require.False(t, nilLease.Reused())
	require.Equal(t, "", nilLease.HandshakeHeader("x-test"))
	require.False(t, nilLease.IsPrewarmed())
	nilLease.MarkPrewarmed()
	nilLease.Release()

	conn := svc_gateway.NewOpenAIWSConn("getter_conn", 1, &openAIWSFakeConn{}, http.Header{"X-Test": []string{"ok"}})
	lease := &svc_gateway.OpenAIWSConnLease{
		Conn:           conn,
		QueueWait:      3 * time.Millisecond,
		ConnPick:       4 * time.Millisecond,
		InternalReused: true,
	}
	require.Equal(t, "getter_conn", lease.ConnID())
	require.Equal(t, 3*time.Millisecond, lease.QueueWaitDuration())
	require.Equal(t, 4*time.Millisecond, lease.ConnPickDuration())
	require.True(t, lease.Reused())
	require.Equal(t, "ok", lease.HandshakeHeader("x-test"))
	require.False(t, lease.IsPrewarmed())
	lease.MarkPrewarmed()
	require.True(t, lease.IsPrewarmed())
	lease.Release()
}

func TestOpenAIWSConnPool_UtilityBranches(t *testing.T) {
	var nilPool *svc_gateway.OpenAIWSConnPool
	require.Equal(t, svc_gateway.OpenAIWSPoolMetricsSnapshot{}, nilPool.SnapshotMetrics())
	require.Equal(t, svc_contracts.OpenAIWSTransportMetricsSnapshot{}, nilPool.SnapshotTransportMetrics())

	pool := &svc_gateway.OpenAIWSConnPool{Cfg: &config.Config{}}
	pool.Metrics.InternalAcquireTotal.Store(7)
	pool.Metrics.InternalAcquireReuseTotal.Store(3)
	metrics := pool.SnapshotMetrics()
	require.Equal(t, int64(7), metrics.AcquireTotal)
	require.Equal(t, int64(3), metrics.AcquireReuseTotal)

	// 非 transport metrics dialer 路径
	pool.ClientDialer = &openAIWSFakeDialer{}
	require.Equal(t, svc_contracts.OpenAIWSTransportMetricsSnapshot{}, pool.SnapshotTransportMetrics())
	pool.SetClientDialerForTest(nil)
	require.NotNil(t, pool.ClientDialer)

	require.Equal(t, 8, nilPool.MaxConnsHardCap())
	require.False(t, nilPool.DynamicMaxConnsEnabled())
	require.Equal(t, 1.0, nilPool.MaxConnsFactorByAccount(nil))
	require.Equal(t, 0, nilPool.MinIdlePerAccount())
	require.Equal(t, 4, nilPool.MaxIdlePerAccount())
	require.Equal(t, 256, nilPool.QueueLimitPerConn())
	require.Equal(t, 0.7, nilPool.TargetUtilization())
	require.Equal(t, time.Duration(0), nilPool.PrewarmCooldown())
	require.Equal(t, 10*time.Second, nilPool.DialTimeout())

	// shouldSuppressPrewarmLocked 覆盖 3 条分支
	now := time.Now()
	apNilFail := &svc_gateway.OpenAIWSAccountPool{PrewarmFails: 1}
	require.False(t, pool.ShouldSuppressPrewarmLocked(apNilFail, now))
	apZeroTime := &svc_gateway.OpenAIWSAccountPool{PrewarmFails: 2}
	require.False(t, pool.ShouldSuppressPrewarmLocked(apZeroTime, now))
	require.Equal(t, 0, apZeroTime.PrewarmFails)
	apOldFail := &svc_gateway.OpenAIWSAccountPool{PrewarmFails: 2, PrewarmFailAt: now.Add(-svc_gateway.OpenAIWSPrewarmFailureWindow - time.Second)}
	require.False(t, pool.ShouldSuppressPrewarmLocked(apOldFail, now))
	apRecentFail := &svc_gateway.OpenAIWSAccountPool{PrewarmFails: svc_gateway.OpenAIWSPrewarmFailureSuppress, PrewarmFailAt: now}
	require.True(t, pool.ShouldSuppressPrewarmLocked(apRecentFail, now))

	// recordConnPickDuration 的保护分支
	nilPool.RecordConnPickDuration(10 * time.Millisecond)
	pool.RecordConnPickDuration(-10 * time.Millisecond)
	require.Equal(t, int64(1), pool.Metrics.InternalConnPickTotal.Load())

	// account pool 读写分支
	require.Nil(t, nilPool.GetOrCreateAccountPool(1))
	require.Nil(t, pool.GetOrCreateAccountPool(0))
	pool.InternalAccounts.Store(int64(7), "invalid")
	ap := pool.GetOrCreateAccountPool(7)
	require.NotNil(t, ap)
	_, ok := pool.GetAccountPool(0)
	require.False(t, ok)
	_, ok = pool.GetAccountPool(12345)
	require.False(t, ok)
	pool.InternalAccounts.Store(int64(8), "bad-type")
	_, ok = pool.GetAccountPool(8)
	require.False(t, ok)

	// health check 条件
	require.False(t, pool.ShouldHealthCheckConn(nil))
	conn := svc_gateway.NewOpenAIWSConn("health", 1, &openAIWSFakeConn{}, nil)
	conn.LastUsedNano.Store(time.Now().Add(-svc_gateway.OpenAIWSConnHealthCheckIdle - time.Second).UnixNano())
	require.True(t, pool.ShouldHealthCheckConn(conn))
	unsafeConn := svc_gateway.NewOpenAIWSConn("unsafe_health", 1, &openAIWSIdlePingUnsupportedConn{}, nil)
	unsafeConn.LastUsedNano.Store(time.Now().Add(-svc_gateway.OpenAIWSConnHealthCheckIdle - time.Second).UnixNano())
	require.False(t, pool.ShouldHealthCheckConn(unsafeConn))
}

func TestOpenAIWSConn_LeaseAndTimeHelpers_NilAndClosedBranches(t *testing.T) {
	var nilConn *svc_gateway.OpenAIWSConn
	nilConn.Touch()
	require.Equal(t, time.Time{}, nilConn.InternalCreatedAt())
	require.Equal(t, time.Time{}, nilConn.InternalLastUsedAt())
	require.Equal(t, time.Duration(0), nilConn.IdleDuration(time.Now()))
	require.Equal(t, time.Duration(0), nilConn.Age(time.Now()))
	require.False(t, nilConn.IsLeased())
	require.False(t, nilConn.InternalIsPrewarmed())
	nilConn.InternalMarkPrewarmed()

	conn := svc_gateway.NewOpenAIWSConn("lease_state", 1, &openAIWSFakeConn{}, nil)
	require.True(t, conn.TryAcquire())
	require.True(t, conn.IsLeased())
	conn.InternalRelease()
	require.False(t, conn.IsLeased())
	conn.InternalClose()
	require.False(t, conn.TryAcquire())

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := conn.InternalAcquire(ctx)
	require.Error(t, err)
}

func TestOpenAIWSConnLease_ReadWriteNilConnBranches(t *testing.T) {
	lease := &svc_gateway.OpenAIWSConnLease{}
	require.ErrorIs(t, lease.WriteJSON(map[string]any{"k": "v"}, time.Second), svc_contracts.ErrOpenAIWSConnClosed)
	require.ErrorIs(t, lease.WriteJSONContext(context.Background(), map[string]any{"k": "v"}), svc_contracts.ErrOpenAIWSConnClosed)
	_, err := lease.ReadMessage(10 * time.Millisecond)
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)
	_, err = lease.ReadMessageContext(context.Background())
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)
	_, err = lease.ReadMessageWithContextTimeout(context.Background(), 10*time.Millisecond)
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)
}

func TestOpenAIWSConnLease_ReleasedLeaseGuards(t *testing.T) {
	conn := svc_gateway.NewOpenAIWSConn("released_guard", 1, &openAIWSFakeConn{}, nil)
	lease := &svc_gateway.OpenAIWSConnLease{Conn: conn}

	require.NoError(t, lease.PingWithTimeout(50*time.Millisecond))

	lease.Release()
	lease.Release() // idempotent

	require.ErrorIs(t, lease.WriteJSON(map[string]any{"k": "v"}, time.Second), svc_contracts.ErrOpenAIWSConnClosed)
	require.ErrorIs(t, lease.WriteJSONContext(context.Background(), map[string]any{"k": "v"}), svc_contracts.ErrOpenAIWSConnClosed)
	require.ErrorIs(t, lease.WriteJSONWithContextTimeout(context.Background(), map[string]any{"k": "v"}, time.Second), svc_contracts.ErrOpenAIWSConnClosed)

	_, err := lease.ReadMessage(10 * time.Millisecond)
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)
	_, err = lease.ReadMessageContext(context.Background())
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)
	_, err = lease.ReadMessageWithContextTimeout(context.Background(), 10*time.Millisecond)
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)

	require.ErrorIs(t, lease.PingWithTimeout(50*time.Millisecond), svc_contracts.ErrOpenAIWSConnClosed)
}

func TestOpenAIWSConnLease_MarkBrokenAfterRelease_NoEviction(t *testing.T) {
	conn := svc_gateway.NewOpenAIWSConn("released_markbroken", 7, &openAIWSFakeConn{}, nil)
	ap := &svc_gateway.OpenAIWSAccountPool{
		Conns: map[string]*svc_gateway.OpenAIWSConn{
			conn.Id: conn,
		},
	}
	pool := &svc_gateway.OpenAIWSConnPool{}
	pool.InternalAccounts.Store(int64(7), ap)

	lease := &svc_gateway.OpenAIWSConnLease{
		InternalPool:      pool,
		InternalAccountID: 7,
		Conn:              conn,
	}

	lease.Release()
	lease.MarkBroken()

	ap.Mu.Lock()
	_, exists := ap.Conns[conn.Id]
	ap.Mu.Unlock()
	require.True(t, exists, "released lease should not evict active pool connection")
}

func TestOpenAIWSConn_AdditionalGuardBranches(t *testing.T) {
	var nilConn *svc_gateway.OpenAIWSConn
	require.False(t, nilConn.TryAcquire())
	require.ErrorIs(t, nilConn.InternalAcquire(context.Background()), svc_contracts.ErrOpenAIWSConnClosed)
	nilConn.InternalRelease()
	nilConn.InternalClose()
	require.Equal(t, "", nilConn.InternalHandshakeHeader("x-test"))

	connBusy := svc_gateway.NewOpenAIWSConn("busy_ctx", 1, &openAIWSFakeConn{}, nil)
	require.True(t, connBusy.TryAcquire())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.ErrorIs(t, connBusy.InternalAcquire(ctx), context.Canceled)
	connBusy.InternalRelease()

	connClosed := svc_gateway.NewOpenAIWSConn("closed_guard", 1, &openAIWSFakeConn{}, nil)
	connClosed.InternalClose()
	require.ErrorIs(
		t,
		connClosed.WriteJSONWithTimeout(context.Background(), map[string]any{"k": "v"}, time.Second),
		svc_contracts.ErrOpenAIWSConnClosed,
	)
	_, err := connClosed.InternalReadMessageWithContextTimeout(context.Background(), time.Second)
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)
	require.ErrorIs(t, connClosed.InternalPingWithTimeout(time.Second), svc_contracts.ErrOpenAIWSConnClosed)

	connNoWS := svc_gateway.NewOpenAIWSConn("no_ws", 1, nil, nil)
	require.ErrorIs(t, connNoWS.InternalWriteJSON(map[string]any{"k": "v"}, context.Background()), svc_contracts.ErrOpenAIWSConnClosed)
	_, err = connNoWS.InternalReadMessage(context.Background())
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)
	require.ErrorIs(t, connNoWS.InternalPingWithTimeout(time.Second), svc_contracts.ErrOpenAIWSConnClosed)
	require.Equal(t, "", connNoWS.InternalHandshakeHeader("x-test"))

	connOK := svc_gateway.NewOpenAIWSConn("ok", 1, &openAIWSFakeConn{}, nil)
	require.NoError(t, connOK.InternalWriteJSON(map[string]any{"k": "v"}, nil))
	_, err = connOK.InternalReadMessageWithContextTimeout(context.Background(), 0)
	require.NoError(t, err)
	require.NoError(t, connOK.InternalPingWithTimeout(0))

	connZero := svc_gateway.NewOpenAIWSConn("zero_ts", 1, &openAIWSFakeConn{}, nil)
	connZero.CreatedAtNano.Store(0)
	connZero.LastUsedNano.Store(0)
	require.True(t, connZero.InternalCreatedAt().IsZero())
	require.True(t, connZero.InternalLastUsedAt().IsZero())
	require.Equal(t, time.Duration(0), connZero.IdleDuration(time.Now()))
	require.Equal(t, time.Duration(0), connZero.Age(time.Now()))

	require.Nil(t, svc_gateway.CloneOpenAIWSAcquireRequestPtr(nil))
	copied := svc_contracts.CloneHeader(http.Header{
		"X-Empty": []string{},
		"X-Test":  []string{"v1"},
	})
	require.Contains(t, copied, "X-Empty")
	require.Nil(t, copied["X-Empty"])
	require.Equal(t, "v1", copied.Get("X-Test"))

	svc_gateway.CloseOpenAIWSConns([]*svc_gateway.OpenAIWSConn{nil, connOK})
}

func TestOpenAIWSConnPool_CanceledWaiterReturnsDeliveredLease(t *testing.T) {
	conn := svc_gateway.NewOpenAIWSConn("cancelled_delivery", 1, &openAIWSFakeConn{}, nil)

	// Both branches of acquire's select are ready. Before the post-delivery
	// cancellation check this intermittently returned nil after consuming the
	// only lease token, which made the next pool acquire block forever.
	for range 64 {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		require.ErrorIs(t, conn.InternalAcquire(ctx), context.Canceled)
		require.True(t, conn.TryAcquire(), "a canceled waiter must return a delivered lease token")
		conn.InternalRelease()
	}
}

func TestOpenAIWSConnLease_MarkBrokenEvictsConn(t *testing.T) {
	pool := svc_gateway.NewOpenAIWSConnPool(&config.Config{})
	accountID := int64(5001)
	conn := svc_gateway.NewOpenAIWSConn("broken_me", accountID, &openAIWSFakeConn{}, nil)
	ap := pool.GetOrCreateAccountPool(accountID)
	ap.Mu.Lock()
	ap.Conns[conn.Id] = conn
	ap.Mu.Unlock()

	lease := &svc_gateway.OpenAIWSConnLease{
		InternalPool:      pool,
		InternalAccountID: accountID,
		Conn:              conn,
	}
	lease.MarkBroken()

	ap.Mu.Lock()
	_, exists := ap.Conns[conn.Id]
	ap.Mu.Unlock()
	require.False(t, exists)
	require.False(t, conn.TryAcquire(), "被标记为 broken 的连接应被关闭")
}

func TestOpenAIWSConnPool_TargetConnCountAndPrewarmBranches(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)

	require.Equal(t, 0, pool.TargetConnCountLocked(nil, 1))
	ap := &svc_gateway.OpenAIWSAccountPool{Conns: map[string]*svc_gateway.OpenAIWSConn{}}
	require.Equal(t, 0, pool.TargetConnCountLocked(ap, 0))

	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 3
	require.Equal(t, 1, pool.TargetConnCountLocked(ap, 1), "minIdle 应被 maxConns 截断")

	// 覆盖 waiters>0 且 target 需要至少 len(conns)+1 的分支
	cfg.Gateway.OpenAIWS.MinIdlePerAccount = 0
	cfg.Gateway.OpenAIWS.PoolTargetUtilization = 0.9
	busy := svc_gateway.NewOpenAIWSConn("busy_target", 2, &openAIWSFakeConn{}, nil)
	require.True(t, busy.TryAcquire())
	busy.Waiters.Store(1)
	ap.Conns[busy.Id] = busy
	target := pool.TargetConnCountLocked(ap, 4)
	require.GreaterOrEqual(t, target, len(ap.Conns)+1)

	// prewarm: account pool 缺失时，拨号后的连接应被关闭并提前返回
	req := svc_gateway.OpenAIWSAcquireRequest{
		Account: &svc_contracts.Account{ID: 999, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
		WSURL:   "wss://example.com/v1/responses",
	}
	pool.PrewarmConns(999, req, 1)

	// prewarm: 拨号失败分支（prewarmFails 累加）
	accountID := int64(1000)
	failPool := svc_gateway.NewOpenAIWSConnPool(cfg)
	failPool.SetClientDialerForTest(&openAIWSAlwaysFailDialer{})
	apFail := failPool.GetOrCreateAccountPool(accountID)
	apFail.Mu.Lock()
	apFail.Creating = 1
	apFail.Mu.Unlock()
	req.Account.ID = accountID
	failPool.PrewarmConns(accountID, req, 1)
	apFail.Mu.Lock()
	require.GreaterOrEqual(t, apFail.PrewarmFails, 1)
	apFail.Mu.Unlock()
}

func TestOpenAIWSConnPool_Acquire_ErrorBranches(t *testing.T) {
	var nilPool *svc_gateway.OpenAIWSConnPool
	_, err := nilPool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{})
	require.Error(t, err)

	pool := svc_gateway.NewOpenAIWSConnPool(&config.Config{})
	_, err = pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: &svc_contracts.Account{ID: 1},
		WSURL:   "   ",
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "ws url is empty")

	// target=nil 分支：池满且仅有 nil 连接
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.QueueLimitPerConn = 1
	fullPool := svc_gateway.NewOpenAIWSConnPool(cfg)
	account := &svc_contracts.Account{ID: 2001, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	ap := fullPool.GetOrCreateAccountPool(account.ID)
	ap.Mu.Lock()
	ap.Conns["nil"] = nil
	ap.InternalLastCleanupAt = time.Now()
	ap.Mu.Unlock()
	_, err = fullPool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
	})
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnClosed)

	// queue full 分支：waiters 达上限
	account2 := &svc_contracts.Account{ID: 2002, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	ap2 := fullPool.GetOrCreateAccountPool(account2.ID)
	conn := svc_gateway.NewOpenAIWSConn("queue_full", account2.ID, &openAIWSFakeConn{}, nil)
	require.True(t, conn.TryAcquire())
	conn.Waiters.Store(1)
	ap2.Mu.Lock()
	ap2.Conns[conn.Id] = conn
	ap2.InternalLastCleanupAt = time.Now()
	ap2.Mu.Unlock()
	_, err = fullPool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account2,
		WSURL:   "wss://example.com/v1/responses",
	})
	require.ErrorIs(t, err, svc_contracts.ErrOpenAIWSConnQueueFull)
}

type openAIWSFakeDialer struct{}

func (d *openAIWSFakeDialer) Dial(
	ctx context.Context,
	wsURL string,
	headers http.Header,
	proxyURL string,
) (svc_contracts.OpenAIWSClientConn, int, http.Header, error) {
	_ = ctx
	_ = wsURL
	_ = headers
	_ = proxyURL
	return &openAIWSFakeConn{}, 0, nil, nil
}

type openAIWSCountingDialer struct {
	mu        sync.Mutex
	dialCount int
}

type openAIWSFirstDialBlockingCaptureDialer struct {
	mu           sync.Mutex
	dialCount    int
	headers      []http.Header
	firstStarted chan struct{}
	releaseFirst chan struct{}
}

func newOpenAIWSFirstDialBlockingCaptureDialer() *openAIWSFirstDialBlockingCaptureDialer {
	return &openAIWSFirstDialBlockingCaptureDialer{
		firstStarted: make(chan struct{}),
		releaseFirst: make(chan struct{}),
	}
}

type openAIWSAlwaysFailDialer struct {
	mu        sync.Mutex
	dialCount int
}

type openAIWSPingBlockingConn struct {
	current       *atomic.Int32
	maxConcurrent *atomic.Int32
	release       <-chan struct{}
}

type openAIWSIdlePingUnsupportedConn struct {
	openAIWSFakeConn
}

func (c *openAIWSIdlePingUnsupportedConn) SupportsIdlePingWithoutReader() bool {
	return false
}

func (c *openAIWSPingBlockingConn) WriteJSON(context.Context, any) error {
	return nil
}

func (c *openAIWSPingBlockingConn) ReadMessage(context.Context) ([]byte, error) {
	return []byte(`{"type":"response.completed","response":{"id":"resp_blocking_ping"}}`), nil
}

func (c *openAIWSPingBlockingConn) Ping(ctx context.Context) error {
	if c.current == nil || c.maxConcurrent == nil {
		return nil
	}

	now := c.current.Add(1)
	for {
		prev := c.maxConcurrent.Load()
		if now <= prev || c.maxConcurrent.CompareAndSwap(prev, now) {
			break
		}
	}
	defer c.current.Add(-1)

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.release:
		return nil
	}
}

func (c *openAIWSPingBlockingConn) Close() error {
	return nil
}

func (d *openAIWSCountingDialer) Dial(
	ctx context.Context,
	wsURL string,
	headers http.Header,
	proxyURL string,
) (svc_contracts.OpenAIWSClientConn, int, http.Header, error) {
	_ = ctx
	_ = wsURL
	_ = headers
	_ = proxyURL
	d.mu.Lock()
	d.dialCount++
	d.mu.Unlock()
	return &openAIWSFakeConn{}, 0, nil, nil
}

func (d *openAIWSFirstDialBlockingCaptureDialer) Dial(
	ctx context.Context,
	wsURL string,
	headers http.Header,
	proxyURL string,
) (svc_contracts.OpenAIWSClientConn, int, http.Header, error) {
	_ = wsURL
	_ = proxyURL
	d.mu.Lock()
	d.dialCount++
	dialNumber := d.dialCount
	d.headers = append(d.headers, svc_contracts.CloneHeader(headers))
	d.mu.Unlock()
	if dialNumber == 1 {
		close(d.firstStarted)
		select {
		case <-ctx.Done():
			return nil, 0, nil, ctx.Err()
		case <-d.releaseFirst:
		}
	}
	return &openAIWSFakeConn{}, 0, nil, nil
}

func (d *openAIWSFirstDialBlockingCaptureDialer) DialCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dialCount
}

func (d *openAIWSCountingDialer) DialCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dialCount
}

func (d *openAIWSAlwaysFailDialer) Dial(
	ctx context.Context,
	wsURL string,
	headers http.Header,
	proxyURL string,
) (svc_contracts.OpenAIWSClientConn, int, http.Header, error) {
	_ = ctx
	_ = wsURL
	_ = headers
	_ = proxyURL
	d.mu.Lock()
	d.dialCount++
	d.mu.Unlock()
	return nil, 503, nil, errors.New("dial failed")
}

func (d *openAIWSAlwaysFailDialer) DialCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dialCount
}

type openAIWSFakeConn struct {
	mu      sync.Mutex
	closed  bool
	payload [][]byte
}

func (c *openAIWSFakeConn) WriteJSON(ctx context.Context, value any) error {
	_ = ctx
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errors.New("closed")
	}
	c.payload = append(c.payload, []byte("ok"))
	_ = value
	return nil
}

func (c *openAIWSFakeConn) ReadMessage(ctx context.Context) ([]byte, error) {
	_ = ctx
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, errors.New("closed")
	}
	return []byte(`{"type":"response.completed","response":{"id":"resp_fake"}}`), nil
}

func (c *openAIWSFakeConn) Ping(ctx context.Context) error {
	_ = ctx
	return nil
}

func (c *openAIWSFakeConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	return nil
}

type openAIWSBlockingConn struct {
	readDelay time.Duration
}

func (c *openAIWSBlockingConn) WriteJSON(ctx context.Context, value any) error {
	_ = ctx
	_ = value
	return nil
}

func (c *openAIWSBlockingConn) ReadMessage(ctx context.Context) ([]byte, error) {
	delay := c.readDelay
	if delay <= 0 {
		delay = 10 * time.Millisecond
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return []byte(`{"type":"response.completed","response":{"id":"resp_blocking"}}`), nil
	}
}

func (c *openAIWSBlockingConn) Ping(ctx context.Context) error {
	_ = ctx
	return nil
}

func (c *openAIWSBlockingConn) Close() error {
	return nil
}

type openAIWSWriteBlockingConn struct{}

func (c *openAIWSWriteBlockingConn) WriteJSON(ctx context.Context, _ any) error {
	<-ctx.Done()
	return ctx.Err()
}

func (c *openAIWSWriteBlockingConn) ReadMessage(context.Context) ([]byte, error) {
	return []byte(`{"type":"response.completed","response":{"id":"resp_write_block"}}`), nil
}

func (c *openAIWSWriteBlockingConn) Ping(context.Context) error {
	return nil
}

func (c *openAIWSWriteBlockingConn) Close() error {
	return nil
}

type openAIWSPingFailConn struct{}

func (c *openAIWSPingFailConn) WriteJSON(context.Context, any) error {
	return nil
}

func (c *openAIWSPingFailConn) ReadMessage(context.Context) ([]byte, error) {
	return []byte(`{"type":"response.completed","response":{"id":"resp_ping_fail"}}`), nil
}

func (c *openAIWSPingFailConn) Ping(context.Context) error {
	return errors.New("ping failed")
}

func (c *openAIWSPingFailConn) Close() error {
	return nil
}

type openAIWSContextProbeConn struct {
	lastWriteCtx context.Context
}

func (c *openAIWSContextProbeConn) WriteJSON(ctx context.Context, _ any) error {
	c.lastWriteCtx = ctx
	return nil
}

func (c *openAIWSContextProbeConn) ReadMessage(context.Context) ([]byte, error) {
	return []byte(`{"type":"response.completed","response":{"id":"resp_ctx_probe"}}`), nil
}

func (c *openAIWSContextProbeConn) Ping(context.Context) error {
	return nil
}

func (c *openAIWSContextProbeConn) Close() error {
	return nil
}

type openAIWSNilConnDialer struct{}

func (d *openAIWSNilConnDialer) Dial(
	ctx context.Context,
	wsURL string,
	headers http.Header,
	proxyURL string,
) (svc_contracts.OpenAIWSClientConn, int, http.Header, error) {
	_ = ctx
	_ = wsURL
	_ = headers
	_ = proxyURL
	return nil, 200, nil, nil
}

func TestOpenAIWSConnPool_DialConnNilConnection(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 1

	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	pool.SetClientDialerForTest(&openAIWSNilConnDialer{})
	account := &svc_contracts.Account{ID: 91, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}

	_, err := pool.Acquire(context.Background(), svc_gateway.OpenAIWSAcquireRequest{
		Account: account,
		WSURL:   "wss://example.com/v1/responses",
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "nil connection")
}

func TestOpenAIWSConnPool_SnapshotTransportMetrics(t *testing.T) {
	cfg := &config.Config{}
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)

	dialer, ok := pool.ClientDialer.(*svc_contracts.CoderOpenAIWSClientDialer)
	require.True(t, ok)

	_, err := dialer.ProxyHTTPClient("http://127.0.0.1:28080")
	require.NoError(t, err)
	_, err = dialer.ProxyHTTPClient("http://127.0.0.1:28080")
	require.NoError(t, err)
	_, err = dialer.ProxyHTTPClient("http://127.0.0.1:28081")
	require.NoError(t, err)

	snapshot := pool.SnapshotTransportMetrics()
	require.Equal(t, int64(1), snapshot.ProxyClientCacheHits)
	require.Equal(t, int64(2), snapshot.ProxyClientCacheMisses)
	require.InDelta(t, 1.0/3.0, snapshot.TransportReuseRatio, 0.0001)
}
