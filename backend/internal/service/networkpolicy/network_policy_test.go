package networkpolicy

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAddressPolicySharedByMonitorAndImageDownloads(t *testing.T) {
	for _, tc := range []struct {
		address string
		blocked bool
	}{
		{"127.0.0.1", true}, {"10.2.3.4", true}, {"172.16.0.1", true},
		{"172.31.255.254", true}, {"192.168.1.1", true}, {"169.254.169.254", true},
		{"100.64.0.1", true}, {"0.0.0.0", true}, {"::", true}, {"::1", true},
		{"fc00::1", true}, {"fe80::1", true}, {"ff02::1", true}, {"::ffff:10.0.0.1", true},
		{"8.8.8.8", false}, {"2001:4860:4860::8888", false},
	} {
		t.Run(tc.address, func(t *testing.T) {
			require.Equal(t, tc.blocked, IsPrivateIP(net.ParseIP(tc.address)))
			blocked, err := IsPrivateOrLoopbackHost(context.Background(), tc.address)
			require.NoError(t, err)
			require.Equal(t, tc.blocked, blocked)
		})
	}
	require.True(t, IsPrivateIP(nil))
}

func TestMonitorDialRejectsMetadataAndPrivateDestinations(t *testing.T) {
	// All destinations must be rejected before a socket is opened; no external DNS is used.
	for _, address := range []string{
		"127.0.0.1:80", "10.0.0.1:80", "169.254.169.254:80", "[::1]:80",
		"[::ffff:192.168.0.1]:80", "LOCALHOST:80", "metadata.google.internal:80",
		"instance-data.ec2.internal:80", "missing-port",
	} {
		t.Run(address, func(t *testing.T) {
			conn, err := SafeDialContext(context.Background(), "tcp", address)
			require.Error(t, err)
			require.Nil(t, conn)
		})
	}
}
