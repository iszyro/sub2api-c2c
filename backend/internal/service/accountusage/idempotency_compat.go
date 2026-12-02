package accountusage

import (
	idempotency "github.com/Wei-Shaw/sub2api/internal/service/idempotency"
)

var ErrIdempotencyInProgress = idempotency.ErrIdempotencyInProgress

var ErrIdempotencyRetryBackoff = idempotency.ErrIdempotencyRetryBackoff
