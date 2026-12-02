package orchestration

import (
	concurrency "github.com/Wei-Shaw/sub2api/internal/service/concurrency"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

type APIKeyConcurrencyCache = concurrency.APIKeyConcurrencyCache

type OpenAIWSIngressLeaseCache = concurrency.OpenAIWSIngressLeaseCache

func RequestIDPrefix() string { return concurrency.RequestIDPrefix() }

func NewConcurrencyService(cache svc_contracts.ConcurrencyCache) *svc_contracts.ConcurrencyService {
	return (*svc_contracts.ConcurrencyService)(concurrency.NewConcurrencyService(cache))
}

func CalculateMaxWait(userConcurrency int) int { return concurrency.CalculateMaxWait(userConcurrency) }
