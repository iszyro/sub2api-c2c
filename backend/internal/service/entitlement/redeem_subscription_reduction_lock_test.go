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

func TestRedeemReductionUsesLockedSubscription(t *testing.T) {
	now := time.Now()
	stale := svc_contracts.UserSubscription{ID: 7, UserID: 11, GroupID: 13, ExpiresAt: now.AddDate(0, 0, 10), Status: svc_contracts.SubscriptionStatusActive, Notes: "old"}
	current := stale
	current.ExpiresAt = now.AddDate(0, 0, 20)
	current.Notes = "renewed"
	repo := &lockingRenewalRepo{stale: stale, current: current}
	svc := &svc_entitlement.RedeemService{InternalSubscriptionService: svc_entitlement.NewSubscriptionService(nil, repo, nil, nil, nil)}
	require.NoError(t, svc.ReduceOrCancelSubscription(context.Background(), 11, 13, 1, "minus-one-day"))
	require.Equal(t, current.ExpiresAt.AddDate(0, 0, -1), repo.current.ExpiresAt)
	require.Contains(t, repo.current.Notes, "renewed")
	require.Equal(t, 1, repo.lockReads)
}

type failingReductionLockRepo struct {
	*lockingRenewalRepo
	err error
}

func (r *failingReductionLockRepo) GetByIDForUpdate(context.Context, int64) (*svc_contracts.UserSubscription, error) {
	return nil, r.err
}

func TestRedeemReductionLockFailureDoesNotWrite(t *testing.T) {
	sub := svc_contracts.UserSubscription{ID: 7, ExpiresAt: time.Now().AddDate(0, 0, 10), Status: svc_contracts.SubscriptionStatusActive, Notes: "unchanged"}
	repo := &failingReductionLockRepo{lockingRenewalRepo: &lockingRenewalRepo{stale: sub, current: sub}, err: errors.New("lock failed")}
	svc := &svc_entitlement.RedeemService{InternalSubscriptionService: svc_entitlement.NewSubscriptionService(nil, repo, nil, nil, nil)}
	require.ErrorIs(t, svc.ReduceOrCancelSubscription(context.Background(), 11, 13, 1, "deduct"), repo.err)
	require.Equal(t, sub, repo.current)
}
