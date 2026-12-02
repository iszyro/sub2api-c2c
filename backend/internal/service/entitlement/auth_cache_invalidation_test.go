//go:build unit

package entitlement_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestUsageService_InvalidateUsageCaches(t *testing.T) {
	invalidator := &authCacheInvalidatorStub{}
	svc := &svc_reporting.UsageService{AuthCacheInvalidator: invalidator}

	svc.InvalidateUsageCaches(context.Background(), 7, false)
	require.Empty(t, invalidator.userIDs)

	svc.InvalidateUsageCaches(context.Background(), 7, true)
	require.Equal(t, []int64{7}, invalidator.userIDs)
}

func TestRedeemService_InvalidateRedeemCaches_AuthCache(t *testing.T) {
	invalidator := &authCacheInvalidatorStub{}
	svc := &svc_entitlement.RedeemService{AuthCacheInvalidator: invalidator}

	svc.InvalidateRedeemCaches(context.Background(), 11, &svc_contracts.RedeemCode{Type: svc_contracts.RedeemTypeBalance})
	svc.InvalidateRedeemCaches(context.Background(), 11, &svc_contracts.RedeemCode{Type: svc_contracts.RedeemTypeConcurrency})
	groupID := int64(3)
	svc.InvalidateRedeemCaches(context.Background(), 11, &svc_contracts.RedeemCode{Type: svc_contracts.RedeemTypeSubscription, GroupID: &groupID})

	require.Equal(t, []int64{11, 11, 11}, invalidator.userIDs)
}
