package settings

import (
	idempotency "github.com/Wei-Shaw/sub2api/internal/service/idempotency"
)

const IdempotencyStatusProcessing = idempotency.IdempotencyStatusProcessing

var ErrIdempotencyStoreUnavail = idempotency.ErrIdempotencyStoreUnavail

type IdempotencyRecord = idempotency.IdempotencyRecord

func HashIdempotencyKey(key string) string { return idempotency.HashIdempotencyKey(key) }
