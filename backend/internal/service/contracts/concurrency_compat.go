package contracts

import (
	context "context"
	concurrency "github.com/Wei-Shaw/sub2api/internal/service/concurrency"
	time "time"
)

type ConcurrencyCache = concurrency.ConcurrencyCache

type OpenAIWSIngressLease = concurrency.OpenAIWSIngressLease

// ConcurrencyService retains the original method signatures while sharing the
// extracted implementation's storage without copying its mutexes or atomics.
type ConcurrencyService concurrency.ConcurrencyService

type AcquireResult = concurrency.AcquireResult

type AccountWithConcurrency = concurrency.AccountWithConcurrency

type UserWithConcurrency = concurrency.UserWithConcurrency

type AccountLoadInfo = concurrency.AccountLoadInfo

type UserLoadInfo = concurrency.UserLoadInfo

func (s *ConcurrencyService) CleanupStaleProcessSlots(ctx context.Context) error {
	return (*concurrency.ConcurrencyService)(s).CleanupStaleProcessSlots(ctx)
}

func (s *ConcurrencyService) AcquireOpenAIWSIngressLease(ctx context.Context, apiKeyID int64, maxConnections int) (*OpenAIWSIngressLease, bool, error) {
	return (*concurrency.ConcurrencyService)(s).AcquireOpenAIWSIngressLease(ctx, apiKeyID, maxConnections)
}

func (s *ConcurrencyService) SetAccountLoadBatchCacheTTL(ttl time.Duration) {
	(*concurrency.ConcurrencyService)(s).SetAccountLoadBatchCacheTTL(ttl)
}

func (s *ConcurrencyService) AcquireAccountSlot(ctx context.Context, accountID int64, maxConcurrency int) (*AcquireResult, error) {
	return (*concurrency.ConcurrencyService)(s).AcquireAccountSlot(ctx, accountID, maxConcurrency)
}

func (s *ConcurrencyService) AcquireUserSlot(ctx context.Context, userID int64, maxConcurrency int) (*AcquireResult, error) {
	return (*concurrency.ConcurrencyService)(s).AcquireUserSlot(ctx, userID, maxConcurrency)
}

func (s *ConcurrencyService) TrackAPIKeySlot(ctx context.Context, apiKeyID int64) func() {
	return (*concurrency.ConcurrencyService)(s).TrackAPIKeySlot(ctx, apiKeyID)
}

func (s *ConcurrencyService) GetAPIKeyConcurrencyBatch(ctx context.Context, apiKeyIDs []int64) (map[int64]int, error) {
	return (*concurrency.ConcurrencyService)(s).GetAPIKeyConcurrencyBatch(ctx, apiKeyIDs)
}

func (s *ConcurrencyService) IncrementWaitCount(ctx context.Context, userID int64, maxWait int) (bool, error) {
	return (*concurrency.ConcurrencyService)(s).IncrementWaitCount(ctx, userID, maxWait)
}

func (s *ConcurrencyService) DecrementWaitCount(ctx context.Context, userID int64) {
	(*concurrency.ConcurrencyService)(s).DecrementWaitCount(ctx, userID)
}

func (s *ConcurrencyService) IncrementAccountWaitCount(ctx context.Context, accountID int64, maxWait int) (bool, error) {
	return (*concurrency.ConcurrencyService)(s).IncrementAccountWaitCount(ctx, accountID, maxWait)
}

func (s *ConcurrencyService) DecrementAccountWaitCount(ctx context.Context, accountID int64) {
	(*concurrency.ConcurrencyService)(s).DecrementAccountWaitCount(ctx, accountID)
}

func (s *ConcurrencyService) GetAccountWaitingCount(ctx context.Context, accountID int64) (int, error) {
	return (*concurrency.ConcurrencyService)(s).GetAccountWaitingCount(ctx, accountID)
}

func (s *ConcurrencyService) GetAccountsLoadBatch(ctx context.Context, accounts []AccountWithConcurrency) (map[int64]*AccountLoadInfo, error) {
	return (*concurrency.ConcurrencyService)(s).GetAccountsLoadBatch(ctx, accounts)
}

func (s *ConcurrencyService) GetAccountsLoadBatchFresh(ctx context.Context, accounts []AccountWithConcurrency) (map[int64]*AccountLoadInfo, error) {
	return (*concurrency.ConcurrencyService)(s).GetAccountsLoadBatchFresh(ctx, accounts)
}

func (s *ConcurrencyService) GetUsersLoadBatch(ctx context.Context, users []UserWithConcurrency) (map[int64]*UserLoadInfo, error) {
	return (*concurrency.ConcurrencyService)(s).GetUsersLoadBatch(ctx, users)
}

func (s *ConcurrencyService) CleanupExpiredAccountSlots(ctx context.Context, accountID int64) error {
	return (*concurrency.ConcurrencyService)(s).CleanupExpiredAccountSlots(ctx, accountID)
}

func (s *ConcurrencyService) StartSlotCleanupWorker(_ AccountRepository, interval time.Duration) {
	(*concurrency.ConcurrencyService)(s).StartSlotCleanupWorker(interval)
}

func (s *ConcurrencyService) GetAccountConcurrencyBatch(ctx context.Context, accountIDs []int64) (map[int64]int, error) {
	return (*concurrency.ConcurrencyService)(s).GetAccountConcurrencyBatch(ctx, accountIDs)
}

func (s *ConcurrencyService) InternalConcurrencyCache() ConcurrencyCache {
	return (*concurrency.ConcurrencyService)(s).Cache()
}
