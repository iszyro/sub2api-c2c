package gateway

import (
	fmt "fmt"
	http "net/http"

	accountprovider "github.com/Wei-Shaw/sub2api/internal/service/account"
	gin "github.com/gin-gonic/gin"
)

func writeOpenCodeUnsupportedModelError(c *gin.Context, isAnthropic bool, model string) error {
	msg := fmt.Sprintf("Model '%s' is not supported on OpenCode standard gateway (gemini models require Google SDK endpoint, jev models require System One endpoint)", model)
	if c != nil {
		if isAnthropic {
			c.JSON(http.StatusBadRequest, gin.H{
				"type": "error",
				"error": gin.H{
					"type":    "invalid_request_error",
					"message": msg,
				},
			})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": gin.H{
					"type":    "invalid_request_error",
					"code":    "model_not_supported",
					"message": msg,
				},
			})
		}
	}
	return fmt.Errorf("opencode unsupported model: %s", model)
}

// openCodeGoQuotaURL 根据 base_url 解析 OpenCode Go 额度端点。
// /zen/go/v1（Chat 协议默认，DefaultOpenCodeGoBaseURL）与 /zen/go
// （Anthropic 协议默认，DefaultOpenCodeGoAnthropicBaseURL）两种 base 统一
// 剥掉尾部 /v1 后拼回 /v1/usage（实测 /zen/go/usage → 404），协议切换不
// 影响额度探测端点。与 kimiQuotaURL 同一惯例。
func OpenCodeGoQuotaURL(baseURL string) string { return accountprovider.OpenCodeGoQuotaURL(baseURL) }
