package monitor

import (
	"context"
	"database/sql"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service/account"
	"github.com/Wei-Shaw/sub2api/internal/service/joblock"
	"github.com/Wei-Shaw/sub2api/internal/service/networkpolicy"
	"net"
	"strings"
	"time"
)

type Account = account.Account
type AccountRepository = account.AccountRepository
type UsageInfo = account.UsageInfo
type UsageProgress = account.UsageProgress
type AntigravityModelQuota = account.AntigravityModelQuota
type CNProviderQuotaProbeResult = account.CNProviderQuotaProbeResult
type CNProviderBalanceResult = account.CNProviderBalanceResult
type channelMonitorRuntimeReader = RuntimeReader

type SecretEncryptor interface {
	Encrypt(string) (string, error)
	Decrypt(string) (string, error)
}

const (
	PlatformOpenCodeGo       = domain.PlatformOpenCodeGo
	PlatformKimi             = domain.PlatformKimi
	PlatformZhipu            = domain.PlatformZhipu
	PlatformDeepseek         = domain.PlatformDeepseek
	PlatformMiniMax          = domain.PlatformMiniMax
	PlatformAnthropic        = domain.PlatformAnthropic
	PlatformOpenAI           = domain.PlatformOpenAI
	AccountTypeOAuth         = domain.AccountTypeOAuth
	AccountTypeSetupToken    = domain.AccountTypeSetupToken
	errorCodeUnauthenticated = "unauthenticated"
	errorCodeForbidden       = "forbidden"
)

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
func allCNBalancesBelowThreshold(r *CNProviderBalanceResult, t float64) bool {
	return account.AllCNBalancesBelowThreshold(r, t)
}
func tryAcquireSingletonLeaderLock(ctx context.Context, cache joblock.LeaderLockCache, db *sql.DB, key, owner string, ttl time.Duration) (func(), bool) {
	return joblock.TryAcquireSingletonLeaderLock(ctx, cache, db, key, owner, ttl)
}
func isPrivateOrLoopbackHost(ctx context.Context, host string) (bool, error) {
	return networkpolicy.IsPrivateOrLoopbackHost(ctx, host)
}
func safeDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return networkpolicy.SafeDialContext(ctx, network, address)
}
