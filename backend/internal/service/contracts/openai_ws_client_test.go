package contracts_test

import (
	fmt "fmt"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	http "net/http"
	testing "testing"
	time "time"
)

func TestCoderOpenAIWSClientDialer_ProxyHTTPClientReuse(t *testing.T) {
	dialer := svc_contracts.NewDefaultOpenAIWSClientDialer()
	impl, ok := dialer.(*svc_contracts.CoderOpenAIWSClientDialer)
	require.True(t, ok)

	c1, err := impl.ProxyHTTPClient("http://127.0.0.1:8080")
	require.NoError(t, err)
	c2, err := impl.ProxyHTTPClient("http://127.0.0.1:8080")
	require.NoError(t, err)
	require.Same(t, c1, c2, "同一代理地址应复用同一个 HTTP 客户端")

	c3, err := impl.ProxyHTTPClient("http://127.0.0.1:8081")
	require.NoError(t, err)
	require.NotSame(t, c1, c3, "不同代理地址应分离客户端")
}

func TestCoderOpenAIWSClientDialer_ProxyHTTPClientInvalidURL(t *testing.T) {
	dialer := svc_contracts.NewDefaultOpenAIWSClientDialer()
	impl, ok := dialer.(*svc_contracts.CoderOpenAIWSClientDialer)
	require.True(t, ok)

	_, err := impl.ProxyHTTPClient("://bad")
	require.Error(t, err)
}

func TestCoderOpenAIWSClientDialer_TransportMetricsSnapshot(t *testing.T) {
	dialer := svc_contracts.NewDefaultOpenAIWSClientDialer()
	impl, ok := dialer.(*svc_contracts.CoderOpenAIWSClientDialer)
	require.True(t, ok)

	_, err := impl.ProxyHTTPClient("http://127.0.0.1:18080")
	require.NoError(t, err)
	_, err = impl.ProxyHTTPClient("http://127.0.0.1:18080")
	require.NoError(t, err)
	_, err = impl.ProxyHTTPClient("http://127.0.0.1:18081")
	require.NoError(t, err)

	snapshot := impl.SnapshotTransportMetrics()
	require.Equal(t, int64(1), snapshot.ProxyClientCacheHits)
	require.Equal(t, int64(2), snapshot.ProxyClientCacheMisses)
	require.InDelta(t, 1.0/3.0, snapshot.TransportReuseRatio, 0.0001)
}

func TestCoderOpenAIWSClientDialer_ProxyClientCacheCapacity(t *testing.T) {
	dialer := svc_contracts.NewDefaultOpenAIWSClientDialer()
	impl, ok := dialer.(*svc_contracts.CoderOpenAIWSClientDialer)
	require.True(t, ok)

	total := svc_contracts.OpenAIWSProxyClientCacheMaxEntries + 32
	for i := 0; i < total; i++ {
		_, err := impl.ProxyHTTPClient(fmt.Sprintf("http://127.0.0.1:%d", 20000+i))
		require.NoError(t, err)
	}

	impl.ProxyMu.Lock()
	cacheSize := len(impl.ProxyClients)
	impl.ProxyMu.Unlock()

	require.LessOrEqual(t, cacheSize, svc_contracts.OpenAIWSProxyClientCacheMaxEntries, "代理客户端缓存应受容量上限约束")
}

func TestCoderOpenAIWSClientDialer_ProxyClientCacheIdleTTL(t *testing.T) {
	dialer := svc_contracts.NewDefaultOpenAIWSClientDialer()
	impl, ok := dialer.(*svc_contracts.CoderOpenAIWSClientDialer)
	require.True(t, ok)

	oldProxy := "http://127.0.0.1:28080"
	_, err := impl.ProxyHTTPClient(oldProxy)
	require.NoError(t, err)

	impl.ProxyMu.Lock()
	oldEntry := impl.ProxyClients[oldProxy]
	require.NotNil(t, oldEntry)
	oldEntry.LastUsedUnixNano = time.Now().Add(-svc_contracts.OpenAIWSProxyClientCacheIdleTTL - time.Minute).UnixNano()
	impl.ProxyMu.Unlock()

	// 触发一次新的代理获取，驱动 TTL 清理。
	_, err = impl.ProxyHTTPClient("http://127.0.0.1:28081")
	require.NoError(t, err)

	impl.ProxyMu.Lock()
	_, exists := impl.ProxyClients[oldProxy]
	impl.ProxyMu.Unlock()

	require.False(t, exists, "超过空闲 TTL 的代理客户端应被回收")
}

func TestCoderOpenAIWSClientDialer_ProxyTransportTLSHandshakeTimeout(t *testing.T) {
	dialer := svc_contracts.NewDefaultOpenAIWSClientDialer()
	impl, ok := dialer.(*svc_contracts.CoderOpenAIWSClientDialer)
	require.True(t, ok)

	client, err := impl.ProxyHTTPClient("http://127.0.0.1:38080")
	require.NoError(t, err)
	require.NotNil(t, client)

	transport, ok := client.Transport.(*http.Transport)
	require.True(t, ok)
	require.NotNil(t, transport)
	require.Equal(t, 10*time.Second, transport.TLSHandshakeTimeout)
}

func TestCoderOpenAIWSClientConn_DoesNotSupportIdlePingWithoutReader(t *testing.T) {
	require.False(t, (&svc_contracts.CoderOpenAIWSClientConn{}).SupportsIdlePingWithoutReader())
}
