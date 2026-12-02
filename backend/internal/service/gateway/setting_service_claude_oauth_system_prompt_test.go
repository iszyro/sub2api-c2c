package gateway_test

import (
	testing "testing"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
)

func resetGatewayForwardingSettingsCacheForTest(t *testing.T) {
	t.Helper()
	svc_settings.GatewayForwardingSF.Forget("gateway_forwarding")
	svc_contracts.GatewayForwardingCache.Store(&svc_contracts.CachedGatewayForwardingSettings{})
	t.Cleanup(func() {
		svc_settings.GatewayForwardingSF.Forget("gateway_forwarding")
		svc_contracts.GatewayForwardingCache.Store(&svc_contracts.CachedGatewayForwardingSettings{})
	})
}
