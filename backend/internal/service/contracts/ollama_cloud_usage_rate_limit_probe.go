package contracts

import (
	time "time"
)

// OllamaCloudUsageRateLimitProbeCallback is invoked (on the coordinator goroutine)
// when an account's Ollama Cloud usage is confirmed exhausted from a fresh
// successful snapshot; resetAt is the earliest wall-clock rollover of the
// exhausted window(s). It is never invoked for accounts that are not configured
// Ollama usage accounts, lack a web session, are in failure backoff, or whose most
// recent snapshot is not exhausted.
//
// The callback runs on the single coordinator, so it must not block indefinitely:
// the next serialized probe (and Stop) would be held back. It MAY do bounded
// persistence — e.g. a limited DB write-back under its own timeout context — and
// must not spawn unbounded goroutines. Stop waits the coordinator, so it may wait
// out an in-flight callback's own bounded write-back timeout (shorter than the
// probe task timeout) rather than a strict probe timeout; keep any persistence
// bounded so Stop returns promptly. The 429-wiring author is responsible for how
// the callback maps to a rate-limit write-back.
type OllamaCloudUsageRateLimitProbeCallback func(accountID int64, resetAt time.Time)
