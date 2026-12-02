package accounttest

import (
	http "net/http"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	uuid "github.com/google/uuid"
)

// applyOpenAICodexProbeHeaders 为合成探测请求补齐 Codex 身份和引擎指纹。
func applyOpenAICodexProbeHeaders(h http.Header) {
	if h == nil {
		return
	}
	svc_contracts.EnsureCodexIdentityHeaders(h)
	h.Set("X-Codex-Window-ID", uuid.NewString())
}
