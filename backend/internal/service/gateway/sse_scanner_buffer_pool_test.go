package gateway_test

import (
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestSSEScannerBuf64KPool_GetPutDoesNotPanic(t *testing.T) {
	buf := svc_gateway.GetSSEScannerBuf64K()
	require.NotNil(t, buf)
	require.Equal(t, svc_gateway.SseScannerBuf64KSize, len(buf[:]))

	buf[0] = 1
	svc_gateway.PutSSEScannerBuf64K(buf)

	// 允许传入 nil，确保不会 panic
	svc_gateway.PutSSEScannerBuf64K(nil)
}
