package gateway_test

import (
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
)

func TestWriteOpenAIFastPolicyBlockedResponseMarksBusinessLimited(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)

	svc_gateway.WriteOpenAIFastPolicyBlockedResponse(c, &svc_gateway.OpenAIFastBlockedError{Message: "custom fast policy block"})

	require.Equal(t, http.StatusForbidden, rec.Code)
	require.True(t, svc_orchestration.HasOpsClientBusinessLimited(c))
	reason, ok := c.Get(svc_orchestration.OpsClientBusinessLimitedReasonKey)
	require.True(t, ok)
	require.Equal(t, svc_gateway.OpsClientBusinessLimitedReasonLocalPolicyDenied, reason)
}
