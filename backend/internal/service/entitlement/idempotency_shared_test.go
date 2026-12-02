package entitlement_test

import (
	context "context"
	errors "errors"

	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	time "time"
)

type failingIdempotencyRepo struct{}

func (failingIdempotencyRepo) CreateProcessing(context.Context, *svc_settings.IdempotencyRecord) (bool, error) {
	return false, errors.New("store unavailable")
}

func (failingIdempotencyRepo) GetByScopeAndKeyHash(context.Context, string, string) (*svc_settings.IdempotencyRecord, error) {
	return nil, errors.New("store unavailable")
}

func (failingIdempotencyRepo) TryReclaim(context.Context, int64, string, time.Time, time.Time, time.Time) (bool, error) {
	return false, errors.New("store unavailable")
}

func (failingIdempotencyRepo) ExtendProcessingLock(context.Context, int64, string, time.Time, time.Time) (bool, error) {
	return false, errors.New("store unavailable")
}

func (failingIdempotencyRepo) MarkSucceeded(context.Context, int64, int, string, time.Time) error {
	return errors.New("store unavailable")
}

func (failingIdempotencyRepo) MarkFailedRetryable(context.Context, int64, string, time.Time, time.Time) error {
	return errors.New("store unavailable")
}

func (failingIdempotencyRepo) DeleteExpired(context.Context, time.Time, int) (int64, error) {
	return 0, errors.New("store unavailable")
}
