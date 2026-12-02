package contracts

import (
	idempotency "github.com/Wei-Shaw/sub2api/internal/service/idempotency"
)

var ErrIdempotencyKeyRequired = idempotency.ErrIdempotencyKeyRequired

type IdempotencyExecuteOptions = idempotency.IdempotencyExecuteOptions

type IdempotencyCoordinator = idempotency.IdempotencyCoordinator

func NormalizeIdempotencyKey(raw string) (string, error) {
	return idempotency.NormalizeIdempotencyKey(raw)
}
