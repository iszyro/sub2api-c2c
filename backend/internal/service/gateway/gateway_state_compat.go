package gateway

import (
	gatewaystate "github.com/Wei-Shaw/sub2api/internal/service/gatewaystate"
)

type SessionMemoryValue = gatewaystate.SessionMemoryValue

type SessionMemoryCache = gatewaystate.SessionMemoryCache

type DigestSessionStore = gatewaystate.DigestSessionStore

func NewDigestSessionStore() *DigestSessionStore { return gatewaystate.NewDigestSessionStore() }

const OpenAIWSStateStoreRedisTimeout = gatewaystate.OpenAIWSStateStoreRedisTimeout

const OpenAIWSInvalidEncryptedDigestsPerSession = gatewaystate.OpenAIWSInvalidEncryptedDigestsPerSession

type OpenAIWSStateStore = gatewaystate.OpenAIWSStateStore

func NewOpenAIWSStateStore(cache GatewayCache) OpenAIWSStateStore {
	return gatewaystate.NewOpenAIWSStateStore(cache)
}

func OpenAIWSResponseAccountCacheKey(responseID string) string {
	return gatewaystate.OpenAIWSResponseAccountCacheKey(responseID)
}

func logOpenAIWSModeInfo(format string, args ...any) {
	gatewaystate.LogOpenAIWSModeInfo(format, args...)
}
