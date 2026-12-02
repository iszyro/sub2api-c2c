//go:build unit

package entitlement_test

import (
	context "context"
	errors "errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

// redeemRateLimitCacheStub 实现 RedeemCache，记录各方法调用次数并允许注入错误。
type redeemRateLimitCacheStub struct {
	count          int
	getErr         error
	incrementErr   error
	getCalls       int
	incrementCalls int
	acquireCalls   int
	releaseCalls   int
}

func (c *redeemRateLimitCacheStub) GetRedeemAttemptCount(context.Context, int64) (int, error) {
	c.getCalls++
	return c.count, c.getErr
}

func (c *redeemRateLimitCacheStub) IncrementRedeemAttemptCount(context.Context, int64) error {
	c.incrementCalls++
	if c.incrementErr != nil {
		return c.incrementErr
	}
	c.count++
	return nil
}

func (c *redeemRateLimitCacheStub) AcquireRedeemLock(context.Context, string, time.Duration) (bool, error) {
	c.acquireCalls++
	return true, nil
}

func (c *redeemRateLimitCacheStub) ReleaseRedeemLock(context.Context, string) error {
	c.releaseCalls++
	return nil
}

func TestPublicRedeemAllowsLastAttemptBeforeLimit(t *testing.T) {
	cache := &redeemRateLimitCacheStub{count: svc_entitlement.RedeemMaxFailedAttempts - 1}
	redeemRepo := &redeemRejectRepo{code: svc_contracts.RedeemCode{Code: "OTHER"}}
	svc := &svc_entitlement.RedeemService{RedeemRepo: redeemRepo, Cache: cache}

	result, err := svc.Redeem(context.Background(), 42, "MISSING")

	require.Nil(t, result)
	require.ErrorIs(t, err, svc_contracts.ErrRedeemCodeNotFound)
	require.Equal(t, svc_entitlement.RedeemMaxFailedAttempts, cache.count)
	require.Equal(t, 1, cache.getCalls)
	require.Equal(t, 1, cache.incrementCalls)
	require.Equal(t, 1, cache.acquireCalls)
	require.Equal(t, 1, cache.releaseCalls)
}

func TestPublicRedeemCountsOnlyConfiguredDomainFailures(t *testing.T) {
	past := time.Now().Add(-time.Minute)
	tests := []struct {
		name    string
		code    svc_contracts.RedeemCode
		input   string
		wantErr error
	}{
		{
			name:    "not found",
			code:    svc_contracts.RedeemCode{Code: "OTHER"},
			input:   "MISSING",
			wantErr: svc_contracts.ErrRedeemCodeNotFound,
		},
		{
			name: "expired",
			code: svc_contracts.RedeemCode{
				ID: 1, Code: "EXPIRED", Type: svc_contracts.RedeemTypeBalance, Value: 10,
				Status: svc_contracts.StatusUnused, ExpiresAt: &past,
			},
			input:   "EXPIRED",
			wantErr: svc_contracts.ErrRedeemCodeExpired,
		},
		{
			name: "used",
			code: svc_contracts.RedeemCode{
				ID: 2, Code: "USED", Type: svc_contracts.RedeemTypeBalance, Value: 10,
				Status: svc_contracts.StatusUsed,
			},
			input:   "USED",
			wantErr: svc_contracts.ErrRedeemCodeUsed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := &redeemRateLimitCacheStub{}
			svc := &svc_entitlement.RedeemService{
				RedeemRepo: &redeemRejectRepo{code: tt.code},
				Cache:      cache,
			}

			result, err := svc.Redeem(context.Background(), 42, tt.input)

			require.Nil(t, result)
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, 1, cache.getCalls)
			require.Equal(t, 1, cache.incrementCalls)
			require.Equal(t, 1, cache.count)
		})
	}
}

func TestPublicRedeemRateLimitFailsOpenWhenCounterReadFails(t *testing.T) {
	cache := &redeemRateLimitCacheStub{
		count:  svc_entitlement.RedeemMaxFailedAttempts,
		getErr: errors.New("redis unavailable"),
	}
	svc := &svc_entitlement.RedeemService{
		RedeemRepo: &redeemRejectRepo{code: svc_contracts.RedeemCode{Code: "OTHER"}},
		Cache:      cache,
	}

	result, err := svc.Redeem(context.Background(), 42, "MISSING")

	require.Nil(t, result)
	require.ErrorIs(t, err, svc_contracts.ErrRedeemCodeNotFound)
	require.Equal(t, 1, cache.getCalls)
	require.Equal(t, 1, cache.incrementCalls)
}

func TestPublicRedeemCounterWriteFailurePreservesDomainError(t *testing.T) {
	cache := &redeemRateLimitCacheStub{incrementErr: errors.New("redis unavailable")}
	svc := &svc_entitlement.RedeemService{
		RedeemRepo: &redeemRejectRepo{code: svc_contracts.RedeemCode{Code: "OTHER"}},
		Cache:      cache,
	}

	result, err := svc.Redeem(context.Background(), 42, "MISSING")

	require.Nil(t, result)
	require.ErrorIs(t, err, svc_contracts.ErrRedeemCodeNotFound)
	require.Equal(t, 1, cache.incrementCalls)
	require.Zero(t, cache.count)
}

func TestSuccessfulPublicRedeemDoesNotMutateFailureCounter(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	userID := int64(42)
	code := &svc_contracts.RedeemCode{
		ID: 101, Code: "PUBLIC-SUCCESS", Type: svc_contracts.RedeemTypeBalance, Value: 10, Status: svc_contracts.StatusUnused,
	}
	redeemRepo := &paymentOrderLifecycleRedeemRepo{
		codesByCode: map[string]*svc_contracts.RedeemCode{code.Code: code},
	}
	userRepo := &mockUserRepo{getByIDUser: &svc_contracts.User{ID: userID}}
	userRepo.updateBalanceFn = func(context.Context, int64, float64) error { return nil }
	cache := &redeemRateLimitCacheStub{count: 7}
	svc := svc_entitlement.NewRedeemService(redeemRepo, userRepo, nil, cache, nil, client, nil, nil)

	result, err := svc.Redeem(ctx, userID, code.Code)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, 1, cache.getCalls)
	require.Zero(t, cache.incrementCalls)
	require.Equal(t, 7, cache.count)
	require.Equal(t, 1, cache.acquireCalls)
	require.Equal(t, 1, cache.releaseCalls)
	require.Len(t, redeemRepo.useCalls, 1)
}
