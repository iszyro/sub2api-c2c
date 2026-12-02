//go:build unit

package identity_test

import (
	fmt "fmt"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	require "github.com/stretchr/testify/require"
	sync "sync"
	testing "testing"
	time "time"
)

func newInvalidAuthLimiterForTest(threshold, capacity int) *svc_identity.InvalidAuthAbuseLimiter {
	cfg := &config.Config{APIKeyAuth: config.APIKeyAuthCacheConfig{
		InvalidAbuse: config.InvalidAuthAbuseConfig{
			Enabled: true, Threshold: threshold, WindowSeconds: 60, BlockSeconds: 10, Capacity: capacity,
		},
	}}
	return svc_identity.NewInvalidAuthAbuseLimiter(cfg)
}

func TestInvalidAuthAbuseLimiterBlocksAndExpires(t *testing.T) {
	l := newInvalidAuthLimiterForTest(3, 16)
	now := time.Date(2026, 7, 17, 0, 0, 0, 0, time.UTC)
	l.InternalNow = func() time.Time { return now }

	for range 3 {
		l.InternalRecord("203.0.113.1")
	}
	retry, blocked := l.InternalCheck("203.0.113.1")
	require.True(t, blocked)
	require.Equal(t, 10*time.Second, retry)

	now = now.Add(11 * time.Second)
	_, blocked = l.InternalCheck("203.0.113.1")
	require.False(t, blocked)
	now = now.Add(61 * time.Second)
	_, blocked = l.InternalCheck("203.0.113.1")
	require.False(t, blocked)
	require.Zero(t, l.InternalHealth().Tracked)
}

func TestInvalidAuthAbuseLimiterCapacityUsesBoundedOverflowProtection(t *testing.T) {
	l := newInvalidAuthLimiterForTest(2, 2)
	now := time.Now()
	l.InternalNow = func() time.Time { return now }
	l.InternalRecord("198.51.100.1")
	l.InternalRecord("198.51.100.2")
	l.InternalRecord("198.51.100.3")
	l.InternalRecord("198.51.100.4")

	_, blocked := l.InternalCheck("198.51.100.5")
	require.True(t, blocked)
	_, trackedBlocked := l.InternalCheck("198.51.100.1")
	require.False(t, trackedBlocked, "global overflow protection should spare existing tracked NATs")
	health := l.InternalHealth()
	require.Equal(t, int64(2), health.Tracked)
	require.Equal(t, uint64(2), health.Overflowed)
	require.Equal(t, uint64(1), health.GlobalBlocked)
}

func TestInvalidAuthAbuseLimiterConcurrentCapacityIsBounded(t *testing.T) {
	const capacity = 64
	l := newInvalidAuthLimiterForTest(1000, capacity)
	var wg sync.WaitGroup
	for i := range 1000 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			l.InternalRecord(fmt.Sprintf("198.51.100.%d", i))
		}(i)
	}
	wg.Wait()
	health := l.InternalHealth()
	require.LessOrEqual(t, health.Tracked, int64(capacity))
	require.Equal(t, uint64(1000), health.Recorded)
	require.Equal(t, uint64(1000-capacity), health.Overflowed)
}

func TestInvalidAuthAbuseLimiterReclaimsExpiredCapacity(t *testing.T) {
	const capacity = 16
	l := newInvalidAuthLimiterForTest(100, capacity)
	now := time.Now()
	l.InternalNow = func() time.Time { return now }
	for i := range capacity {
		l.InternalRecord(fmt.Sprintf("source-%d", i))
	}
	require.Equal(t, int64(capacity), l.InternalHealth().Tracked)

	now = now.Add(61 * time.Second)
	for i := range svc_identity.InvalidAuthAbuseShardCount {
		l.InternalCheck(fmt.Sprintf("new-source-%d", i))
		now = now.Add(101 * time.Millisecond)
	}
	require.Less(t, l.InternalHealth().Tracked, int64(capacity))
	l.InternalRecord("fresh-source")
	require.LessOrEqual(t, l.InternalHealth().Tracked, int64(capacity))
}
