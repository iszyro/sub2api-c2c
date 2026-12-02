package contracts

import (
	ops "github.com/Wei-Shaw/sub2api/internal/service/ops"
)

type OpsRepository = ops.OpsRepository

type OpsAdvancedSettings = ops.OpsAdvancedSettings

type OpsOpenAIAccountQuotaAutoPauseSettings = ops.OpsOpenAIAccountQuotaAutoPauseSettings

type OpsQueryMode = ops.OpsQueryMode

type OpsStreamError = ops.OpsStreamError

type OpsUpstreamErrorEvent = ops.OpsUpstreamErrorEvent

type OpsSystemLogSink = ops.OpsSystemLogSink

func TruncateString(s string, max int) string { return ops.TruncateString(s, max) }

type OpsService = ops.OpsService

func ShallowCopyMap(m map[string]any) map[string]any { return ops.ShallowCopyMap(m) }

func InternalSanitizeUpstreamErrorMessage(msg string) string {
	return ops.SanitizeUpstreamErrorMessage(msg)
}
