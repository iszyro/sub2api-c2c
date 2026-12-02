package orchestration

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	idempotency "github.com/Wei-Shaw/sub2api/internal/service/idempotency"
	time "time"
)

const IdempotencyStatusSucceeded = idempotency.IdempotencyStatusSucceeded

const IdempotencyStatusFailedRetryable = idempotency.IdempotencyStatusFailedRetryable

var ErrIdempotencyKeyInvalid = idempotency.ErrIdempotencyKeyInvalid

var ErrIdempotencyKeyConflict = idempotency.ErrIdempotencyKeyConflict

var ErrIdempotencyInvalidPayload = idempotency.ErrIdempotencyInvalidPayload

type IdempotencyRepository = idempotency.IdempotencyRepository

type IdempotencyConfig = idempotency.IdempotencyConfig

func DefaultIdempotencyConfig() IdempotencyConfig { return idempotency.DefaultIdempotencyConfig() }

type IdempotencyExecuteResult = idempotency.IdempotencyExecuteResult

func SetDefaultIdempotencyCoordinator(svc *svc_contracts.IdempotencyCoordinator) {
	idempotency.SetDefaultIdempotencyCoordinator(svc)
}

func DefaultIdempotencyCoordinator() *svc_contracts.IdempotencyCoordinator {
	return idempotency.DefaultIdempotencyCoordinator()
}

func DefaultWriteIdempotencyTTL() time.Duration { return idempotency.DefaultWriteIdempotencyTTL() }

func DefaultSystemOperationIdempotencyTTL() time.Duration {
	return idempotency.DefaultSystemOperationIdempotencyTTL()
}

func NewIdempotencyCoordinator(repo IdempotencyRepository, cfg IdempotencyConfig) *svc_contracts.IdempotencyCoordinator {
	return idempotency.NewIdempotencyCoordinator(repo, cfg)
}

func BuildIdempotencyFingerprint(method, route, actorScope string, payload any) (string, error) {
	return idempotency.BuildIdempotencyFingerprint(method, route, actorScope, payload)
}

func RetryAfterSecondsFromError(err error) int { return idempotency.RetryAfterSecondsFromError(err) }

type IdempotencyMetricsSnapshot = idempotency.IdempotencyMetricsSnapshot

func GetIdempotencyMetricsSnapshot() IdempotencyMetricsSnapshot {
	return idempotency.GetIdempotencyMetricsSnapshot()
}

func RecordIdempotencyStoreUnavailable(endpoint, scope, strategy string) {
	idempotency.RecordIdempotencyStoreUnavailable(endpoint, scope, strategy)
}

var ErrSystemOperationBusy = idempotency.ErrSystemOperationBusy

type SystemOperationLock = idempotency.SystemOperationLock

type SystemOperationLockService = idempotency.SystemOperationLockService

func NewSystemOperationLockService(repo IdempotencyRepository, cfg IdempotencyConfig) *SystemOperationLockService {
	return idempotency.NewSystemOperationLockService(repo, cfg)
}

type IdempotencyCleanupService = idempotency.IdempotencyCleanupService

func NewIdempotencyCleanupService(repo IdempotencyRepository, cfg *config.Config) *IdempotencyCleanupService {
	return idempotency.NewIdempotencyCleanupService(repo, cfg)
}
