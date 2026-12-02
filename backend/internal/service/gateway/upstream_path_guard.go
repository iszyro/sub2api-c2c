package gateway

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	strings "strings"
)

// sanitizedUpstreamPathSuffix 校验 "/a/b" 形态的路径后缀。
// ok=false 表示后缀不可转发，调用方必须拒绝请求，而不是降级成空后缀——否则
// /responses/compact 之类的请求语义会被静默改写。空后缀合法，表示"没有子路径"。
func SanitizedUpstreamPathSuffix(raw string) (string, bool) {
	suffix := strings.TrimSpace(raw)
	if suffix == "" {
		return "", true
	}
	if !strings.HasPrefix(suffix, "/") {
		return "", false
	}
	segments := strings.Split(strings.TrimPrefix(suffix, "/"), "/")
	if len(segments) > svc_contracts.MaxUpstreamPathSegments {
		return "", false
	}
	for _, segment := range segments {
		if !svc_contracts.IsSafeUpstreamPathSegment(segment) {
			return "", false
		}
	}
	return suffix, true
}
