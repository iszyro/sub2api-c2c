package gatewaystate

import (
	"context"
	"time"
)

// StateCache is the session-binding subset of the gateway cache used by this store.
type StateCache interface {
	GetSessionAccountID(ctx context.Context, groupID int64, sessionHash string) (int64, error)
	SetSessionAccountID(ctx context.Context, groupID int64, sessionHash string, accountID int64, ttl time.Duration) error
	DeleteSessionAccountID(ctx context.Context, groupID int64, sessionHash string) error
}

// SetSweepInterval configures background expiry before the first write.
// It returns false once the cache has initialized or closed. Non-positive
// intervals retain the default selected during initialization.
func (c *SessionMemoryCache) SetSweepInterval(interval time.Duration) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries != nil || c.closed {
		return false
	}
	c.sweep = interval
	return true
}
