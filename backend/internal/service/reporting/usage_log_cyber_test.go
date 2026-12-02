package reporting_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestRequestTypeCyberBlocked(t *testing.T) {
	require.True(t, svc_contracts.RequestTypeCyberBlocked.IsValid())
	require.Equal(t, "cyber", svc_contracts.RequestTypeCyberBlocked.String())

	rt, err := svc_reporting.ParseUsageRequestType("cyber")
	require.NoError(t, err)
	require.Equal(t, svc_contracts.RequestTypeCyberBlocked, rt)

	// 显式 cyber 被 EffectiveRequestType 保留（不被 legacy 推导覆盖）
	u := &svc_contracts.UsageLog{RequestType: svc_contracts.RequestTypeCyberBlocked, Stream: true}
	require.Equal(t, svc_contracts.RequestTypeCyberBlocked, u.EffectiveRequestType())

	// Sync 保留 cyber 且不覆盖真实 stream
	u.SyncRequestTypeAndLegacyFields()
	require.Equal(t, svc_contracts.RequestTypeCyberBlocked, u.RequestType)
	require.True(t, u.Stream, "cyber 不应覆盖真实 stream 字段")
}
