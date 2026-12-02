//go:build unit

package gateway_test

import (
	context "context"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestWithGatewayTokenRequestPricingMarksOnlyExplicitTokenRequests(t *testing.T) {
	ctx, pricingAt := svc_gateway.WithGatewayTokenRequestPricing(context.Background())

	got, ok := svc_gateway.InternalGatewayTokenRequestPricingAtFromContext(ctx)
	require.True(t, ok)
	require.Equal(t, pricingAt, got)
	require.Equal(t, pricingAt, svc_gateway.GatewayTokenRequestPricingAtFromContext(ctx))
	require.True(t, svc_gateway.GatewayTokenRequestPricingAtFromContext(context.Background()).IsZero())
}
