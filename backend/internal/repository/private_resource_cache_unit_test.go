//go:build unit

package repository

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestPrivateResourceNeverStoredInSharedSchedulerCache(t *testing.T) {
	cache, mr := newSchedulerCacheUnitWithRedis(t)
	owner := int64(7)
	a := &service.Account{ID: 42, OwnerUserID: &owner, Platform: "openai", Status: "active", Schedulable: true,
		Credentials: map[string]any{"api_key": "must-not-enter-redis"}}
	require.NoError(t, cache.SetAccount(context.Background(), a))
	for _, key := range mr.Keys() {
		value, _ := mr.Get(key)
		require.NotContains(t, value, "must-not-enter-redis")
	}
	got, err := cache.GetAccount(context.Background(), a.ID)
	require.NoError(t, err)
	require.Nil(t, got)
}
