package contracts

import (
	fmt "fmt"
	strings "strings"
)

const (
	// maxUpstreamPathSegmentLen 单个路径片段长度上限。真实的 response id、模型名
	// 都远短于此，留足余量只为拒绝异常输入。
	MaxUpstreamPathSegmentLen = 128
	// maxUpstreamPathSegments 后缀允许的片段数上限（如 /{id}/cancel 为 2）。
	MaxUpstreamPathSegments = 8
)

// isSafeUpstreamPathSegmentByte 是闭集允许清单：只放行 `\w`（即 [A-Za-z0-9_]）
// 以及真实取值必需的 `-` 与 `.`。其余字符（含控制字符与非 ASCII）一律拒绝。
func isSafeUpstreamPathSegmentByte(b byte) bool {
	switch {
	case b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z', b >= '0' && b <= '9':
		return true
	case b == '_', b == '-', b == '.':
		return true
	default:
		return false
	}
}

// isSafeUpstreamPathSegment 判断 segment 能否原样拼进上游 URL 的一个 path 片段。
//
// 允许清单里唯一在路径语义中有特殊含义的字符是 `.`，因此额外要求片段不能只由点
// 组成——各类实现对这种片段的解释并不一致，直接拒绝最省心。
func IsSafeUpstreamPathSegment(segment string) bool {
	if segment == "" || len(segment) > MaxUpstreamPathSegmentLen {
		return false
	}
	dotsOnly := true
	for i := 0; i < len(segment); i++ {
		if !isSafeUpstreamPathSegmentByte(segment[i]) {
			return false
		}
		if segment[i] != '.' {
			dotsOnly = false
		}
	}
	return !dotsOnly
}

// validateUpstreamPathSegment 供 URL 构造点使用：不合规的片段直接变成显式错误，
// 不再继续构造与发出上游请求。
func ValidateUpstreamPathSegment(kind, segment string) error {
	if IsSafeUpstreamPathSegment(strings.TrimSpace(segment)) {
		return nil
	}
	// 不回显原始输入，避免把它写进日志与错误响应。
	return fmt.Errorf("invalid %s for upstream url path", kind)
}
