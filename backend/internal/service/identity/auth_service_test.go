package identity_test

import (
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestIsReservedEmail_DingTalkDomain(t *testing.T) {
	require.True(t, svc_identity.IsReservedEmail("dingtalk-123@dingtalk-connect.invalid"))
	require.True(t, svc_identity.IsReservedEmail("DINGTALK-456@DINGTALK-CONNECT.INVALID")) // case-insensitive
	require.False(t, svc_identity.IsReservedEmail("real@dingtalk.com"))
}
