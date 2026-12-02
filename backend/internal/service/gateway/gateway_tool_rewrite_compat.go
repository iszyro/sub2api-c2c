package gateway

import (
	toolrewrite "github.com/Wei-Shaw/sub2api/internal/service/toolrewrite"
)

const toolNameRewriteKey = toolrewrite.ToolNameRewriteKey

type ToolNameRewrite = toolrewrite.ToolNameRewrite

func buildToolNameRewriteFromBody(body []byte) *ToolNameRewrite {
	return toolrewrite.BuildToolNameRewriteFromBody(body)
}

func applyToolNameRewriteToBody(body []byte, rw *ToolNameRewrite) []byte {
	return toolrewrite.ApplyToolNameRewriteToBody(body, rw)
}

func ApplyToolsLastCacheBreakpoint(body []byte) []byte {
	return toolrewrite.ApplyToolsLastCacheBreakpoint(body)
}

func stripDeferredToolCacheControl(body []byte) []byte {
	return toolrewrite.StripDeferredToolCacheControl(body)
}

func reverseToolNamesIfPresent(c interface {
	Get(string) (any, bool)
}, chunk []byte) []byte {
	return toolrewrite.ReverseToolNamesIfPresent(c, chunk)
}

const ToolNameRewriteKey = toolrewrite.ToolNameRewriteKey
