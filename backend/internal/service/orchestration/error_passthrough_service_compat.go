package orchestration

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	errorpolicy "github.com/Wei-Shaw/sub2api/internal/service/errorpolicy"
)

type ErrorPassthroughRepository = errorpolicy.ErrorPassthroughRepository

type ErrorPassthroughCache = errorpolicy.ErrorPassthroughCache

func NewErrorPassthroughService(
	repo ErrorPassthroughRepository,
	cache ErrorPassthroughCache,
) *svc_contracts.ErrorPassthroughService {
	return errorpolicy.NewErrorPassthroughService(repo, cache)
}
