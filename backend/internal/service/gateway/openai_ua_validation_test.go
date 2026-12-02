package gateway_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestCanonicalCodexIdentityValidatesBeforeTrimming(t *testing.T) {
	svc_contracts.CodexCanonicalUAMu.RLock()
	previous := svc_contracts.CodexCanonicalUAResolver
	svc_contracts.CodexCanonicalUAMu.RUnlock()
	t.Cleanup(func() { svc_gateway.SetCodexCanonicalUserAgentResolver(previous) })

	for _, raw := range []string{
		"\ncodex-tui/0.200.1 (Windows)",
		"codex-tui/0.200.1 (Windows)\n",
		"codex-tui/0.200.1 bad\x00",
	} {
		svc_gateway.SetCodexCanonicalUserAgentResolver(func() string { return raw })
		identity := svc_contracts.ResolveCodexOutboundIdentity("")
		require.Equal(t, svc_contracts.CodexCLIUserAgent, identity.InternalUserAgent)
		require.Equal(t, svc_contracts.CodexCLIVersion, identity.InternalVersion)
	}

	svc_gateway.SetCodexCanonicalUserAgentResolver(nil)
	identity := svc_contracts.ResolveCodexOutboundIdentity("codex_cli_rs/0.145.2 (Windows)\n")
	require.Equal(t, svc_contracts.CodexCLIUserAgent, identity.InternalUserAgent)
}
