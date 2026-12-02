package gateway_test

import (
	context "context"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	coderws "github.com/coder/websocket"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	strings "strings"
	sync "sync"
	atomic "sync/atomic"
	testing "testing"
	time "time"
)

// openAIWSReaderLoopFakeConn 模拟 coder/websocket 的契约：
// 控制帧只在有人阻塞读时被消费，因此 Ping 只有在存在未返回的 ReadMessage 时才成功。
type openAIWSReaderLoopFakeConn struct {
	messages  chan []byte
	failCh    chan struct{}
	failOnce  sync.Once
	failErr   error
	closed    chan struct{}
	closeOnce sync.Once
	readers   atomic.Int32
	pings     atomic.Int32
	pinging   atomic.Int32
	pingDelay time.Duration
	pingHold  chan struct{}
	pingErr   error
}

func newOpenAIWSReaderLoopFakeConn() *openAIWSReaderLoopFakeConn {
	return &openAIWSReaderLoopFakeConn{
		messages: make(chan []byte, 8),
		failCh:   make(chan struct{}),
		closed:   make(chan struct{}),
	}
}

func (c *openAIWSReaderLoopFakeConn) WriteJSON(context.Context, any) error {
	return nil
}

func (c *openAIWSReaderLoopFakeConn) ReadMessage(ctx context.Context) ([]byte, error) {
	c.readers.Add(1)
	defer c.readers.Add(-1)
	select {
	case msg := <-c.messages:
		return msg, nil
	case <-c.failCh:
		return nil, c.failErr
	case <-c.closed:
		return nil, errors.New("closed")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (c *openAIWSReaderLoopFakeConn) Ping(ctx context.Context) error {
	c.pings.Add(1)
	if c.readers.Load() == 0 {
		return errors.New("ping without reader")
	}
	c.pinging.Add(1)
	defer c.pinging.Add(-1)
	if c.pingHold != nil {
		select {
		case <-c.pingHold:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if c.pingDelay > 0 {
		timer := time.NewTimer(c.pingDelay)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return c.pingErr
}

// openAIWSSlowPingConn 是没有读循环的旧式连接，用来确认请求路径上的健康检查语义不变。
type openAIWSSlowPingConn struct {
	openAIWSFakeConn
	pingDelay time.Duration
}

func (c *openAIWSSlowPingConn) Ping(ctx context.Context) error {
	timer := time.NewTimer(c.pingDelay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *openAIWSReaderLoopFakeConn) SupportsIdlePingWithoutReader() bool {
	return false
}

func (c *openAIWSReaderLoopFakeConn) RequiresReaderLoop() bool {
	return true
}

func (c *openAIWSReaderLoopFakeConn) Close() error {
	c.closeOnce.Do(func() { close(c.closed) })
	return nil
}

func (c *openAIWSReaderLoopFakeConn) failReads(err error) {
	c.failOnce.Do(func() {
		c.failErr = err
		close(c.failCh)
	})
}

func (c *openAIWSReaderLoopFakeConn) IsClosed() bool {
	select {
	case <-c.closed:
		return true
	default:
		return false
	}
}

type openAIWSReaderLoopFakeDialer struct {
	mu    sync.Mutex
	conns []*openAIWSReaderLoopFakeConn
}

func (d *openAIWSReaderLoopFakeDialer) Dial(context.Context, string, http.Header, string) (svc_contracts.OpenAIWSClientConn, int, http.Header, error) {
	conn := newOpenAIWSReaderLoopFakeConn()
	d.mu.Lock()
	d.conns = append(d.conns, conn)
	d.mu.Unlock()
	return conn, http.StatusSwitchingProtocols, nil, nil
}

func (d *openAIWSReaderLoopFakeDialer) dialed() []*openAIWSReaderLoopFakeConn {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]*openAIWSReaderLoopFakeConn(nil), d.conns...)
}

func requireConnClosed(t *testing.T, conn *svc_gateway.OpenAIWSConn) {
	t.Helper()
	select {
	case <-conn.ClosedCh:
	case <-time.After(time.Second):
		t.Fatal("连接应已关闭")
	}
}

func TestCoderOpenAIWSClientConn_RequiresReaderLoop(t *testing.T) {
	require.True(t, (&svc_contracts.CoderOpenAIWSClientConn{}).RequiresReaderLoop())
}

func TestOpenAIWSConnReaderLoop_NotStartedForPlainConn(t *testing.T) {
	conn := svc_gateway.NewOpenAIWSConn("rl_plain", 1, &openAIWSFakeConn{}, nil)
	defer conn.InternalClose()
	require.False(t, conn.HasReaderLoop())
}

func TestOpenAIWSConnReaderLoop_KeepsReaderWhileIdleSoPingSucceeds(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	conn := svc_gateway.NewOpenAIWSConn("rl_idle_ping", 1, fake, nil)

	require.True(t, conn.HasReaderLoop())
	require.Eventually(t, func() bool { return fake.readers.Load() == 1 }, time.Second, 5*time.Millisecond)
	require.True(t, conn.InternalSupportsIdlePingWithoutReader())
	require.NoError(t, conn.InternalPingWithTimeout(time.Second))

	conn.InternalClose()
	require.Eventually(t, func() bool { return fake.readers.Load() == 0 }, time.Second, 5*time.Millisecond, "关闭后读循环应退出")
}

func TestOpenAIWSConnReaderLoop_DeliversMessagesInOrder(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	conn := svc_gateway.NewOpenAIWSConn("rl_order", 1, fake, nil)
	defer conn.InternalClose()
	require.True(t, conn.TryAcquire())

	fake.messages <- []byte("m1")
	fake.messages <- []byte("m2")
	fake.messages <- []byte("m3")
	for _, want := range []string{"m1", "m2", "m3"} {
		got, err := conn.ReadMessageWithTimeout(time.Second)
		require.NoError(t, err)
		require.Equal(t, want, string(got))
	}
}

func TestOpenAIWSConnReaderLoop_ReadTimeoutClosesConn(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	conn := svc_gateway.NewOpenAIWSConn("rl_timeout", 1, fake, nil)
	require.True(t, conn.TryAcquire())

	_, err := conn.ReadMessageWithTimeout(30 * time.Millisecond)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	requireConnClosed(t, conn)
	require.True(t, fake.IsClosed())
}

func TestOpenAIWSConnReaderLoop_UpstreamCloseWhileIdleClosesConn(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	conn := svc_gateway.NewOpenAIWSConn("rl_idle_close", 1, fake, nil)

	fake.failReads(errors.New("received close frame: keepalive ping timeout"))
	requireConnClosed(t, conn)
	require.False(t, conn.TryAcquire(), "上游已关闭的连接不能再被借出")
	require.True(t, conn.ReaderLoopClosedByPeer(), "上游主动关闭应被记为对端关闭")
}

func TestOpenAIWSConnReaderLoop_LocalCloseIsNotPeerClose(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	conn := svc_gateway.NewOpenAIWSConn("rl_local_close", 1, fake, nil)
	require.Eventually(t, func() bool { return fake.readers.Load() == 1 }, time.Second, 5*time.Millisecond)

	conn.InternalClose()
	require.Eventually(t, func() bool { return fake.readers.Load() == 0 }, time.Second, 5*time.Millisecond)
	require.False(t, conn.ReaderLoopClosedByPeer(), "本地主动关闭引发的读错误不应记为对端关闭")
}

func TestOpenAIWSConnReaderLoop_UpstreamCloseWhileReadingReturnsCause(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	conn := svc_gateway.NewOpenAIWSConn("rl_read_close", 1, fake, nil)
	require.True(t, conn.TryAcquire())

	upstreamErr := errors.New("received close frame: keepalive ping timeout")
	done := make(chan error, 1)
	go func() {
		_, err := conn.ReadMessageWithTimeout(time.Second)
		done <- err
	}()
	require.Eventually(t, func() bool {
		if conn.ReadMu.TryLock() {
			conn.ReadMu.Unlock()
			return false
		}
		return true
	}, time.Second, 5*time.Millisecond, "借用者应已进入读等待")
	fake.failReads(upstreamErr)

	select {
	case err := <-done:
		require.ErrorIs(t, err, upstreamErr)
	case <-time.After(time.Second):
		t.Fatal("借用者应收到上游关闭错误")
	}
	requireConnClosed(t, conn)
}

func TestOpenAIWSConnReaderLoop_ReadAfterUpstreamCloseReturnsCause(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	conn := svc_gateway.NewOpenAIWSConn("rl_late_read", 1, fake, nil)
	require.True(t, conn.TryAcquire())

	upstreamErr := errors.New("received close frame: keepalive ping timeout")
	fake.failReads(upstreamErr)
	requireConnClosed(t, conn)

	_, err := conn.ReadMessageWithTimeout(time.Second)
	require.ErrorIs(t, err, upstreamErr, "持有租约期间上游关闭，之后的读应带回关闭原因")
}

// 上游发完最后一条事件随即关闭连接时，借用者必须先拿到已缓存的事件，之后才收到关闭错误。
func TestOpenAIWSConnReaderLoop_BufferedMessageDeliveredAfterPeerClose(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	conn := svc_gateway.NewOpenAIWSConn("rl_buffered_close", 1, fake, nil)
	require.True(t, conn.TryAcquire())

	fake.messages <- []byte(`{"type":"response.completed"}`)
	require.Eventually(t, conn.ReaderLoopPending, time.Second, 5*time.Millisecond)
	upstreamErr := errors.New("received close frame: status = StatusNormalClosure")
	fake.failReads(upstreamErr)
	requireConnClosed(t, conn)

	payload, err := conn.ReadMessageWithTimeout(time.Second)
	require.NoError(t, err, "连接关闭前已缓存的事件不能丢")
	require.Equal(t, `{"type":"response.completed"}`, string(payload))

	_, err = conn.ReadMessageWithTimeout(time.Second)
	require.ErrorIs(t, err, upstreamErr)
}

func TestOpenAIWSConnPool_PeerClosedIdleConnEvictedImmediately(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 1
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	defer pool.Close()
	dialer := &openAIWSReaderLoopFakeDialer{}
	pool.SetClientDialerForTest(dialer)

	account := &svc_contracts.Account{ID: 307, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	req := svc_gateway.OpenAIWSAcquireRequest{Account: account, WSURL: "wss://example.com/v1/responses"}

	first, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	firstID := first.ConnID()
	first.Release()

	dialer.dialed()[0].failReads(errors.New("received close frame: keepalive ping timeout"))
	requireConnClosed(t, first.Conn)

	ap, ok := pool.GetAccountPool(account.ID)
	require.True(t, ok)
	require.Eventually(t, func() bool {
		ap.Mu.Lock()
		defer ap.Mu.Unlock()
		_, exists := ap.Conns[firstID]
		return !exists
	}, time.Second, 5*time.Millisecond, "上游关闭的空闲连接应立即移出账号池")

	acquireCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	second, err := pool.Acquire(acquireCtx, req)
	require.NoError(t, err, "池满时死连接不应继续占用容量")
	defer second.Release()
	require.NotEqual(t, firstID, second.ConnID())
	require.Len(t, dialer.dialed(), 2)
}

func newReaderLoopTestPool(t *testing.T, maxConns int) (*svc_gateway.OpenAIWSConnPool, *openAIWSReaderLoopFakeDialer, svc_gateway.OpenAIWSAcquireRequest) {
	t.Helper()
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = maxConns
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = maxConns
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 1
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	t.Cleanup(pool.Close)
	dialer := &openAIWSReaderLoopFakeDialer{}
	pool.SetClientDialerForTest(dialer)
	account := &svc_contracts.Account{ID: 308, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	return pool, dialer, svc_gateway.OpenAIWSAcquireRequest{Account: account, WSURL: "wss://example.com/v1/responses"}
}

func requireConnGone(t *testing.T, pool *svc_gateway.OpenAIWSConnPool, accountID int64, connID string) {
	t.Helper()
	ap, ok := pool.GetAccountPool(accountID)
	require.True(t, ok)
	ap.Mu.Lock()
	defer ap.Mu.Unlock()
	_, exists := ap.Conns[connID]
	require.False(t, exists, "失效连接应已移出账号池")
}

// 池上限为 1：唯一的空闲连接空闲期收到残留消息，本次获取必须直接新建，不能等清理周期。
func TestOpenAIWSConnPool_DirtyIdleConnReplacedAtCapacity(t *testing.T) {
	pool, dialer, req := newReaderLoopTestPool(t, 1)

	first, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	firstID := first.ConnID()
	first.Release()
	dialer.dialed()[0].messages <- []byte(`{"type":"response.output_text.delta"}`)
	require.Eventually(t, first.Conn.ReaderLoopPending, time.Second, 5*time.Millisecond)

	acquireCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	second, err := pool.Acquire(acquireCtx, req)
	require.NoError(t, err)
	defer second.Release()
	require.NotEqual(t, firstID, second.ConnID())
	require.Len(t, dialer.dialed(), 2)
	requireConnGone(t, pool, req.Account.ID, firstID)
	requireConnClosed(t, first.Conn)
}

// 池已满且其余连接都在忙：脏的空闲连接要让位给新建连接，而不是把请求挂到忙连接上排队。
func TestOpenAIWSConnPool_DirtyIdleConnReplacedWhileOthersBusy(t *testing.T) {
	pool, dialer, req := newReaderLoopTestPool(t, 2)

	busy, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	defer busy.Release()
	idle, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	idleID := idle.ConnID()
	idle.Release()
	dialer.dialed()[1].messages <- []byte(`{"type":"response.output_text.delta"}`)
	require.Eventually(t, idle.Conn.ReaderLoopPending, time.Second, 5*time.Millisecond)

	acquireCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	fresh, err := pool.Acquire(acquireCtx, req)
	require.NoError(t, err)
	defer fresh.Release()
	require.NotEqual(t, idleID, fresh.ConnID())
	require.NotEqual(t, busy.ConnID(), fresh.ConnID())
	require.Len(t, dialer.dialed(), 3)
	requireConnGone(t, pool, req.Account.ID, idleID)
}

// 排队等待的获取在拿到令牌时发现连接已脏：应把它出池并新建，而不是失败。
func TestOpenAIWSConnPool_QueuedAcquireReplacesDirtyConnOnHandoff(t *testing.T) {
	pool, dialer, req := newReaderLoopTestPool(t, 1)

	first, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	firstID := first.ConnID()

	type acquireResult struct {
		lease *svc_gateway.OpenAIWSConnLease
		err   error
	}
	done := make(chan acquireResult, 1)
	go func() {
		acquireCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		lease, err := pool.Acquire(acquireCtx, req)
		done <- acquireResult{lease: lease, err: err}
	}()
	require.Eventually(t, func() bool { return first.Conn.Waiters.Load() == 1 }, time.Second, 5*time.Millisecond)

	dialer.dialed()[0].messages <- []byte(`{"type":"response.output_text.delta"}`)
	require.Eventually(t, first.Conn.ReaderLoopPending, time.Second, 5*time.Millisecond)
	first.Release()

	select {
	case res := <-done:
		require.NoError(t, res.err)
		defer res.lease.Release()
		require.NotEqual(t, firstID, res.lease.ConnID())
	case <-time.After(4 * time.Second):
		t.Fatal("排队获取未返回")
	}
	require.Len(t, dialer.dialed(), 2)
	requireConnGone(t, pool, req.Account.ID, firstID)
}

func newSweepTestPool(conn *svc_gateway.OpenAIWSConn, accountID int64) (*svc_gateway.OpenAIWSConnPool, *svc_gateway.OpenAIWSAccountPool) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2
	pool := &svc_gateway.OpenAIWSConnPool{Cfg: cfg}
	ap := &svc_gateway.OpenAIWSAccountPool{Conns: map[string]*svc_gateway.OpenAIWSConn{conn.Id: conn}}
	pool.InternalAccounts.Store(accountID, ap)
	return pool, ap
}

func requireInPool(t *testing.T, ap *svc_gateway.OpenAIWSAccountPool, connID string, want bool) {
	t.Helper()
	ap.Mu.Lock()
	defer ap.Mu.Unlock()
	_, exists := ap.Conns[connID]
	require.Equal(t, want, exists)
}

// 后台巡检经代理往返可能超过 2 秒：慢 pong 不应被判死。
func TestOpenAIWSConnPool_BackgroundPingSweepToleratesSlowPong(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	fake.pingDelay = 2500 * time.Millisecond
	conn := svc_gateway.NewOpenAIWSConn("rl_slow_pong", 309, fake, nil)
	defer conn.InternalClose()
	pool, ap := newSweepTestPool(conn, 309)
	require.Eventually(t, func() bool { return fake.readers.Load() == 1 }, time.Second, 5*time.Millisecond)

	pool.RunBackgroundPingSweep()

	requireInPool(t, ap, conn.Id, true)
	require.False(t, conn.IsClosed(), "慢 pong 的健康连接不应被巡检剔除")
	require.EqualValues(t, 1, fake.pings.Load())
}

// ping 期间连接被借出，随后 ping 失败：巡检不得剔除已借出的连接。
func TestOpenAIWSConnPool_BackgroundPingSweepSkipsLeasedConnOnFailure(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	fake.pingHold = make(chan struct{})
	fake.pingErr = errors.New("pong lost")
	conn := svc_gateway.NewOpenAIWSConn("rl_leased_during_ping", 310, fake, nil)
	defer conn.InternalClose()
	pool, ap := newSweepTestPool(conn, 310)
	require.Eventually(t, func() bool { return fake.readers.Load() == 1 }, time.Second, 5*time.Millisecond)

	done := make(chan struct{})
	go func() {
		defer close(done)
		pool.RunBackgroundPingSweep()
	}()
	require.Eventually(t, func() bool { return fake.pinging.Load() == 1 }, time.Second, 5*time.Millisecond)
	require.True(t, conn.TryAcquire(), "ping 进行中连接应仍可借出")
	close(fake.pingHold)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("巡检未结束")
	}

	requireInPool(t, ap, conn.Id, true)
	require.False(t, conn.IsClosed(), "已借出的连接不应被巡检剔除")
}

// 巡检判定失败到真正剔除之间若被借出，绝不能关闭借用者手里的连接：
// 用 ap.mu 把 evictConn 卡在门口，在这个空隙里借出连接，复现"看一眼再动手"的竞态。
func TestOpenAIWSConnPool_BackgroundPingSweepNeverClosesConnLeasedInEvictWindow(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	fake.pingHold = make(chan struct{})
	fake.pingErr = errors.New("pong lost")
	conn := svc_gateway.NewOpenAIWSConn("rl_evict_window", 312, fake, nil)
	defer conn.InternalClose()
	pool, ap := newSweepTestPool(conn, 312)
	require.Eventually(t, func() bool { return fake.readers.Load() == 1 }, time.Second, 5*time.Millisecond)

	done := make(chan struct{})
	go func() {
		defer close(done)
		pool.RunBackgroundPingSweep()
	}()
	require.Eventually(t, func() bool { return fake.pinging.Load() == 1 }, time.Second, 5*time.Millisecond)

	ap.Mu.Lock()
	close(fake.pingHold)
	time.Sleep(50 * time.Millisecond)
	leased := conn.TryAcquire()
	ap.Mu.Unlock()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("巡检未结束")
	}

	if leased {
		require.False(t, conn.IsClosed(), "借用者拿到租约后，巡检不得再关闭该连接")
		requireInPool(t, ap, conn.Id, true)
	} else {
		require.True(t, conn.IsClosed(), "巡检拿到租约令牌后才允许剔除")
	}
}

// 读超时后必须立即切断连接：上游已不响应时礼貌关闭握手要等 5 秒，会拖慢重试。
func TestOpenAIWSConnReaderLoop_ReadTimeoutAbortsWithoutCloseHandshake(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srvConn, err := coderws.Accept(w, r, nil)
		if err != nil {
			return
		}
		<-release
		_ = srvConn.CloseNow()
	}))
	defer server.Close()

	ws, _, _, err := svc_contracts.NewDefaultOpenAIWSClientDialer().Dial(context.Background(), "ws"+strings.TrimPrefix(server.URL, "http"), nil, "")
	require.NoError(t, err)
	conn := svc_gateway.NewOpenAIWSConn("rl_read_timeout_abort", 1, ws, nil)
	defer conn.InternalClose()
	require.True(t, conn.TryAcquire())

	started := time.Now()
	_, err = conn.ReadMessageWithTimeout(20 * time.Millisecond)
	elapsed := time.Since(started)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Less(t, elapsed, 500*time.Millisecond, "读超时后关闭不应等待关闭握手")
	requireConnClosed(t, conn)
}

// ping 等待 pong 期间不能阻塞写：借用者写请求不应等到 pong 回来。
func TestOpenAIWSConnPingDoesNotBlockWrite(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	fake.pingHold = make(chan struct{})
	conn := svc_gateway.NewOpenAIWSConn("rl_ping_write", 1, fake, nil)
	defer conn.InternalClose()
	defer close(fake.pingHold)
	require.Eventually(t, func() bool { return fake.readers.Load() == 1 }, time.Second, 5*time.Millisecond)

	pingDone := make(chan error, 1)
	go func() { pingDone <- conn.InternalPingWithTimeout(5 * time.Second) }()
	require.Eventually(t, func() bool { return fake.pinging.Load() == 1 }, time.Second, 5*time.Millisecond)

	started := time.Now()
	require.NoError(t, conn.WriteJSONWithTimeout(context.Background(), map[string]any{"type": "response.create"}, time.Second))
	require.Less(t, time.Since(started), 300*time.Millisecond, "写请求不应等待 ping 的 pong")
	require.EqualValues(t, 1, fake.pinging.Load(), "写完成时 ping 仍应在等待 pong")
}

// 有读循环的连接不再做借出前的空闲健康检查：上游关闭能被即时感知，巡检已覆盖半开探测。
func TestOpenAIWSConnPool_AcquireSkipsIdleHealthCheckForReaderLoopConn(t *testing.T) {
	pool, dialer, req := newReaderLoopTestPool(t, 1)

	first, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	firstID := first.ConnID()
	first.Release()
	first.Conn.LastUsedNano.Store(time.Now().Add(-svc_gateway.OpenAIWSConnHealthCheckIdle - time.Second).UnixNano())

	second, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	defer second.Release()
	require.Equal(t, firstID, second.ConnID())
	require.Zero(t, dialer.dialed()[0].pings.Load(), "有读循环的连接借出时不应再 ping")
}

// 没有读循环的旧式连接保持原语义：空闲超过阈值借出前 ping，2 秒无 pong 即换连接。
func TestOpenAIWSConnPool_AcquireIdleHealthCheckStillAppliesWithoutReaderLoop(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 1
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 1
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 1
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	defer pool.Close()
	dialer := &openAIWSQueueDialer{conns: []svc_contracts.OpenAIWSClientConn{
		&openAIWSSlowPingConn{pingDelay: 2200 * time.Millisecond},
		&openAIWSFakeConn{},
	}}
	pool.SetClientDialerForTest(dialer)
	account := &svc_contracts.Account{ID: 311, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	req := svc_gateway.OpenAIWSAcquireRequest{Account: account, WSURL: "wss://example.com/v1/responses"}

	first, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	firstID := first.ConnID()
	first.Release()
	first.Conn.LastUsedNano.Store(time.Now().Add(-svc_gateway.OpenAIWSConnHealthCheckIdle - time.Second).UnixNano())

	started := time.Now()
	second, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	defer second.Release()
	require.NotEqual(t, firstID, second.ConnID(), "2 秒内无 pong 的旧式连接应被换掉")
	require.GreaterOrEqual(t, time.Since(started), svc_gateway.OpenAIWSConnHealthCheckTO)
	require.Equal(t, 2, dialer.DialCount())
}

func TestOpenAIWSConnReaderLoop_DataWhileIdleRejectsLease(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	conn := svc_gateway.NewOpenAIWSConn("rl_dirty_try", 1, fake, nil)

	fake.messages <- []byte(`{"type":"response.output_text.delta"}`)
	require.Eventually(t, conn.ReaderLoopPending, time.Second, 5*time.Millisecond)

	require.False(t, conn.TryAcquire(), "空闲期收到数据的连接不能借出")
	require.True(t, conn.IsUnusable(), "脏连接应标记为不可用，由池在锁外关闭")
	require.False(t, conn.TryAcquire(), "脏连接的令牌不应归还，避免被其他获取者拿到")
}

func TestOpenAIWSConnReaderLoop_DataWhileIdleRejectsBlockingAcquire(t *testing.T) {
	fake := newOpenAIWSReaderLoopFakeConn()
	conn := svc_gateway.NewOpenAIWSConn("rl_dirty_acquire", 1, fake, nil)

	fake.messages <- []byte(`{"type":"response.output_text.delta"}`)
	require.Eventually(t, conn.ReaderLoopPending, time.Second, 5*time.Millisecond)

	require.ErrorIs(t, conn.InternalAcquire(context.Background()), svc_contracts.ErrOpenAIWSConnClosed)
	require.True(t, conn.IsUnusable(), "脏连接应标记为不可用，由池在锁外关闭")
	require.False(t, conn.TryAcquire(), "脏连接的令牌不应归还")
}

func TestOpenAIWSConnPool_ReaderLoopConnNotIdleRecycled(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2
	pool := &svc_gateway.OpenAIWSConnPool{Cfg: cfg}

	accountID := int64(304)
	ap := &svc_gateway.OpenAIWSAccountPool{Conns: make(map[string]*svc_gateway.OpenAIWSConn)}
	conn := svc_gateway.NewOpenAIWSConn("rl_no_recycle", accountID, newOpenAIWSReaderLoopFakeConn(), nil)
	defer conn.InternalClose()
	conn.LastUsedNano.Store(time.Now().Add(-svc_gateway.OpenAIWSConnIdleRecycleAfter - time.Second).UnixNano())
	ap.Conns[conn.Id] = conn
	pool.InternalAccounts.Store(accountID, ap)

	pool.RunBackgroundCleanupSweep(time.Now())

	ap.Mu.Lock()
	_, exists := ap.Conns[conn.Id]
	ap.Mu.Unlock()
	require.True(t, exists, "有常驻读循环的连接不应按空闲阈值回收")
}

// 用真实 coder/websocket 连接复现线上场景：空闲池化连接必须能应答服务端 ping，
// 服务端随后以 1011/keepalive ping timeout 关闭时，池要立即感知并保留关闭原因。
func TestOpenAIWSConnReaderLoop_RealConnAnswersServerPingWhileIdle(t *testing.T) {
	pingResult := make(chan error, 1)
	closeNow := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		srvConn, err := coderws.Accept(w, r, nil)
		if err != nil {
			pingResult <- err
			return
		}
		defer func() { _ = srvConn.CloseNow() }()
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		readDone := make(chan struct{})
		go func() {
			defer close(readDone)
			_, _, _ = srvConn.Reader(ctx)
		}()
		pingResult <- srvConn.Ping(ctx)
		<-closeNow
		_ = srvConn.Write(ctx, coderws.MessageText, []byte(`{"type":"response.completed"}`))
		_ = srvConn.Close(coderws.StatusInternalError, "keepalive ping timeout")
		<-readDone
	}))
	defer server.Close()

	ws, _, _, err := svc_contracts.NewDefaultOpenAIWSClientDialer().Dial(context.Background(), "ws"+strings.TrimPrefix(server.URL, "http"), nil, "")
	require.NoError(t, err)
	conn := svc_gateway.NewOpenAIWSConn("rl_real", 1, ws, nil)
	defer conn.InternalClose()
	require.True(t, conn.HasReaderLoop())

	select {
	case pingErr := <-pingResult:
		require.NoError(t, pingErr, "空闲池化连接应由读循环应答服务端 ping")
	case <-time.After(5 * time.Second):
		t.Fatal("服务端 ping 未在期限内收到 pong")
	}
	require.Eventually(t, func() bool { return conn.InternalUpstreamPingCount() == 1 }, time.Second, 5*time.Millisecond)

	require.True(t, conn.TryAcquire())
	close(closeNow)
	requireConnClosed(t, conn)
	require.True(t, conn.ReaderLoopClosedByPeer())

	payload, err := conn.ReadMessageWithTimeout(2 * time.Second)
	require.NoError(t, err, "close 帧之前的数据帧必须先交给借用者")
	require.Equal(t, `{"type":"response.completed"}`, string(payload))
	_, err = conn.ReadMessageWithTimeout(2 * time.Second)
	require.Error(t, err)
	require.Contains(t, err.Error(), "keepalive ping timeout")
}

func TestOpenAIWSConnPool_AcquireSnapshotsIdleBefore(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 1
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	defer pool.Close()
	pool.SetClientDialerForTest(&openAIWSReaderLoopFakeDialer{})

	account := &svc_contracts.Account{ID: 306, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	req := svc_gateway.OpenAIWSAcquireRequest{Account: account, WSURL: "wss://example.com/v1/responses"}

	first, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	require.Less(t, first.IdleBefore(), 500*time.Millisecond)
	first.Release()
	first.Conn.LastUsedNano.Store(time.Now().Add(-5 * time.Second).UnixNano())
	first.Conn.CreatedAtNano.Store(time.Now().Add(-time.Minute).UnixNano())

	second, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	defer second.Release()
	require.True(t, second.Reused())
	require.GreaterOrEqual(t, second.IdleBefore(), 5*time.Second, "借出时应记录借出前的空闲时长")
	require.GreaterOrEqual(t, second.AgeBefore(), time.Minute, "借出时应记录连接年龄")
	require.Zero(t, second.UpstreamPingCount())
}

func TestOpenAIWSConnPool_AcquireSkipsDirtyIdleConn(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.MaxConnsPerAccount = 2
	cfg.Gateway.OpenAIWS.MaxIdlePerAccount = 2
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 1
	pool := svc_gateway.NewOpenAIWSConnPool(cfg)
	defer pool.Close()
	dialer := &openAIWSReaderLoopFakeDialer{}
	pool.SetClientDialerForTest(dialer)

	account := &svc_contracts.Account{ID: 305, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	req := svc_gateway.OpenAIWSAcquireRequest{Account: account, WSURL: "wss://example.com/v1/responses"}

	first, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	firstID := first.ConnID()
	first.Release()

	dialed := dialer.dialed()
	require.Len(t, dialed, 1)
	dialed[0].messages <- []byte(`{"type":"response.output_text.delta"}`)
	require.Eventually(t, first.Conn.ReaderLoopPending, time.Second, 5*time.Millisecond)

	second, err := pool.Acquire(context.Background(), req)
	require.NoError(t, err)
	defer second.Release()
	require.NotEqual(t, firstID, second.ConnID(), "脏连接不应再被借出")
	require.Len(t, dialer.dialed(), 2)
	requireConnClosed(t, first.Conn)
}
