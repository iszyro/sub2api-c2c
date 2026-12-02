package gateway

import (
	ops "github.com/Wei-Shaw/sub2api/internal/service/ops"
	gin "github.com/gin-gonic/gin"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

const OpsProxyNameUnknown = ops.OpsProxyNameUnknown

func SafeUpstreamURL(rawURL string) string { return ops.SafeUpstreamURL(rawURL) }

const OpsUpstreamLatencyMsKey = ops.OpsUpstreamLatencyMsKey

const OpsOpenAIWSQueueWaitMsKey = ops.OpsOpenAIWSQueueWaitMsKey

const OpsOpenAIWSConnPickMsKey = ops.OpsOpenAIWSConnPickMsKey

const OpsOpenAIWSConnReusedKey = ops.OpsOpenAIWSConnReusedKey

const OpsOpenAIWSConnIDKey = ops.OpsOpenAIWSConnIDKey

const OpsSkipPassthroughKey = ops.OpsSkipPassthroughKey

const OpsClientBusinessLimitedReasonLocalFeatureGate = ops.OpsClientBusinessLimitedReasonLocalFeatureGate

const OpsClientBusinessLimitedReasonLocalPolicyDenied = ops.OpsClientBusinessLimitedReasonLocalPolicyDenied

func MarkResponseCommitted(c *gin.Context) { ops.MarkResponseCommitted(c) }

func IsResponseCommitted(c *gin.Context) bool { return ops.IsResponseCommitted(c) }

func SetOpsLatencyMs(c *gin.Context, key string, value int64) { ops.SetOpsLatencyMs(c, key, value) }

func SetOpsUpstreamModel(c *gin.Context, model string) { ops.SetOpsUpstreamModel(c, model) }

func MarkOpsClientBusinessLimited(c *gin.Context, reason string) {
	ops.MarkOpsClientBusinessLimited(c, reason)
}

func MarkOpsRequestScopedError(c *gin.Context, errType string) {
	ops.MarkOpsRequestScopedError(c, errType)
}

func MarkOpsStreamError(c *gin.Context, errType, message string, intendedStatus int) {
	ops.MarkOpsStreamError(c, errType, message, intendedStatus)
}

func MarkOpsStreamFailure(c *gin.Context, errType, code, message string, intendedStatus int) {
	ops.MarkOpsStreamFailure(c, errType, code, message, intendedStatus)
}

func MarkOpsStreamErrorValue(c *gin.Context, streamErr svc_contracts.OpsStreamError) {
	ops.MarkOpsStreamErrorValue(c, streamErr)
}

func InternalSetOpsUpstreamError(c *gin.Context, upstreamStatusCode int, upstreamMessage, upstreamDetail string) {
	ops.StoreOpsUpstreamError(c, upstreamStatusCode, upstreamMessage, upstreamDetail)
}

func AppendOpsUpstreamError(c *gin.Context, ev svc_contracts.OpsUpstreamErrorEvent) {
	ops.AppendOpsUpstreamError(c, ev)
}

func opsUpstreamProxyAttribution(account *svc_contracts.Account) (*int64, string) {
	return ops.OpsUpstreamProxyAttribution(opsProxyAccountView(account))
}

func OpsUpstreamProxyID(account *svc_contracts.Account) *int64 {
	return ops.OpsUpstreamProxyID(opsProxyAccountView(account))
}

func OpsUpstreamProxyName(account *svc_contracts.Account) string {
	return ops.OpsUpstreamProxyName(opsProxyAccountView(account))
}

func OpsUpstreamWSProxyAttribution(account *svc_contracts.Account) (*int64, string) {
	return ops.OpsUpstreamWSProxyAttribution(opsProxyAccountView(account))
}

const opsGatewayFailureStageAccountAuth = ops.GatewayFailureStageAccountAuth
