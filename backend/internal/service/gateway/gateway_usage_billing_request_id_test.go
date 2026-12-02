//go:build unit

package gateway_test

import (
	context "context"
	ctxkey "github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	strings "strings"
	testing "testing"
)

func TestResolveUsageBillingRequestID_ForcedWebSearchBeatsClientID(t *testing.T) {
	t.Parallel()
	ctx := context.WithValue(context.Background(), ctxkey.ClientRequestID, "client-shared-id")
	got := svc_gateway.ResolveUsageBillingRequestID(ctx, "web_search:uuid-1")
	require.Equal(t, "web_search:uuid-1", got)
}

func TestResolveUsageBillingRequestID_ClientWinsOverPlainUpstream(t *testing.T) {
	t.Parallel()
	ctx := context.WithValue(context.Background(), ctxkey.ClientRequestID, "client-shared-id")
	got := svc_gateway.ResolveUsageBillingRequestID(ctx, "resp_abc")
	require.Equal(t, "client:client-shared-id", got)
}

func TestIsForcedUsageBillingRequestID(t *testing.T) {
	t.Parallel()
	require.True(t, svc_gateway.IsForcedUsageBillingRequestID("web_search:x"))
	require.True(t, svc_gateway.IsForcedUsageBillingRequestID("grok-video:task-1"))
	require.True(t, svc_gateway.IsForcedUsageBillingRequestID("grok_audio:up-1"))
	require.True(t, svc_gateway.IsForcedUsageBillingRequestID("grok_realtime:sess-1"))
	require.True(t, svc_gateway.IsForcedUsageBillingRequestID(svc_gateway.GeminiCachedContentCreateUsageRequestID("abc")))
	require.False(t, svc_gateway.IsForcedUsageBillingRequestID("resp_abc"))
}

func TestGeminiCachedContentUsageRequestIDs(t *testing.T) {
	t.Parallel()
	publicID, err := svc_gateway.NewGeminiCachedContentPublicID()
	require.NoError(t, err)
	create := svc_gateway.GeminiCachedContentCreateUsageRequestID(publicID)
	patch := svc_gateway.GeminiCachedContentPatchUsageRequestID(publicID)
	require.Equal(t, "gcache:create:"+publicID, create)
	require.True(t, strings.HasPrefix(patch, "gcache:patch:"+publicID+":"))
	require.NotEqual(t, patch, svc_gateway.GeminiCachedContentPatchUsageRequestID(publicID), "每次延长各自唯一")
	require.LessOrEqual(t, len(create), 64, "usage_logs.request_id 列长 64")
	require.LessOrEqual(t, len(patch), 64, "usage_logs.request_id 列长 64")

	ctx := context.WithValue(context.Background(), ctxkey.ClientRequestID, "client-shared-id")
	require.Equal(t, create, svc_gateway.ResolveUsageBillingRequestID(ctx, create), "缓存费用行不被客户端请求 id 覆盖")
	require.Equal(t, patch, svc_gateway.ResolveUsageBillingRequestID(ctx, patch))
}

func TestStableGrokAudioBillingRequestID(t *testing.T) {
	t.Parallel()
	require.Equal(t, "grok_audio:up-1", svc_gateway.StableGrokAudioBillingRequestID("up-1"))
	require.Equal(t, "grok_audio:up-1", svc_gateway.StableGrokAudioBillingRequestID("grok_audio:up-1"))
	got := svc_gateway.StableGrokAudioBillingRequestID("")
	require.True(t, strings.HasPrefix(got, "grok_audio:"))
	require.Greater(t, len(got), len("grok_audio:"))
}

func TestStableGrokRealtimeBillingRequestID(t *testing.T) {
	t.Parallel()
	require.Equal(t, "grok_realtime:s1", svc_gateway.StableGrokRealtimeBillingRequestID("s1"))
	require.Equal(t, "grok_realtime:s1", svc_gateway.StableGrokRealtimeBillingRequestID("grok_realtime:s1"))
	got := svc_gateway.StableGrokRealtimeBillingRequestID("")
	require.True(t, strings.HasPrefix(got, "grok_realtime:"))
}

func TestResolveUsageBillingRequestID_ForcedGrokAudioBeatsClientID(t *testing.T) {
	t.Parallel()
	ctx := context.WithValue(context.Background(), ctxkey.ClientRequestID, "client-shared-id")
	got := svc_gateway.ResolveUsageBillingRequestID(ctx, svc_gateway.StableGrokAudioBillingRequestID("up-9"))
	require.Equal(t, "grok_audio:up-9", got)
}
