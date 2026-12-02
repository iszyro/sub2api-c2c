//go:build unit

package gateway_test

import (
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestWSPassthroughUsageMeta_InitFromFirstFrame_MappedModelCandidate(t *testing.T) {
	body := []byte(`{"type":"response.create","model":"sol","reasoning":{"effort":"max"}}`)

	meta := svc_gateway.NewOpenAIWSPassthroughUsageMeta("sol", body)
	meta.InitFromFirstFrame(body, "gpt-5.6-sol")

	got := meta.InternalReasoningEffort.Load()
	require.NotNil(t, got, "reasoning effort should be set")
	require.Equal(t, "max", *got, "mapped model gpt-5.6-sol should preserve max")
}

func TestWSPassthroughUsageMeta_InitFromFirstFrame_NonGPT56FallsBackToXHigh(t *testing.T) {
	body := []byte(`{"type":"response.create","model":"gpt-5.4","reasoning":{"effort":"max"}}`)

	meta := svc_gateway.NewOpenAIWSPassthroughUsageMeta("gpt-5.4", body)
	meta.InitFromFirstFrame(body, "gpt-5.4")
	meta.CaptureRequestedReasoningEffort(body, "gpt-5.4")

	got := meta.InternalReasoningEffort.Load()
	require.NotNil(t, got)
	require.Equal(t, "xhigh", *got, "non-5.6 model should normalize max to xhigh")
	requested := meta.InternalRequestedReasoningEffort.Load()
	require.NotNil(t, requested)
	require.Equal(t, "max", *requested, "usage should keep the pre-mapping requested effort")
}

func TestWSPassthroughUsageMeta_UpdateFromResponseCreate_MappedModelCandidate(t *testing.T) {
	body := []byte(`{"type":"response.create","model":"sol","reasoning":{"effort":"max"}}`)

	meta := svc_gateway.NewOpenAIWSPassthroughUsageMeta("sol", body)
	meta.UpdateFromResponseCreate(body, "gpt-5.6-sol", "sol")

	got := meta.InternalReasoningEffort.Load()
	require.NotNil(t, got)
	require.Equal(t, "max", *got, "mapped model should preserve max on multi-turn update")
}
