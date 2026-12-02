package orchestration

import (
	context "context"
	networkpolicy "github.com/Wei-Shaw/sub2api/internal/service/networkpolicy"
	net "net"
)

func isPrivateOrLoopbackHost(ctx context.Context, hostname string) (bool, error) {
	return networkpolicy.IsPrivateOrLoopbackHost(ctx, hostname)
}

func safeDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return networkpolicy.SafeDialContext(ctx, network, address)
}
