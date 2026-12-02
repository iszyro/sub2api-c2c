package idempotency

import "time"

func ptrTime(value time.Time) *time.Time { return &value }
