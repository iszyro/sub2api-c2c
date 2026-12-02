package gateway_test

import (
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	assert "github.com/stretchr/testify/assert"
	http "net/http"
	testing "testing"
)

func TestShouldFailoverUpstreamError_405IsFailoverEligible(t *testing.T) {
	svc := &svc_gateway.OpenAIGatewayService{}

	assert.True(t, svc.ShouldFailoverUpstreamError(http.StatusMethodNotAllowed),
		"405 should trigger failover so sticky sessions can escape to healthy accounts")
}

func TestShouldFailoverUpstreamError_ExistingCodesStillWork(t *testing.T) {
	svc := &svc_gateway.OpenAIGatewayService{}

	failoverCodes := []int{401, 402, 403, 405, 429, 529, 500, 502, 503, 504}
	for _, code := range failoverCodes {
		assert.True(t, svc.ShouldFailoverUpstreamError(code), "status %d should trigger failover", code)
	}

	nonFailoverCodes := []int{200, 201, 400, 404, 408, 422}
	for _, code := range nonFailoverCodes {
		assert.False(t, svc.ShouldFailoverUpstreamError(code), "status %d should NOT trigger failover", code)
	}
}
