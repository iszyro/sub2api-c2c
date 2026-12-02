package settings

import (
	bytes "bytes"
	context "context"

	http "net/http"
	strings "strings"

	config "github.com/Wei-Shaw/sub2api/internal/config"

	gin "github.com/gin-gonic/gin"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func BuildGrokResponsesRequest(ctx context.Context, c *gin.Context, account *svc_contracts.Account, body []byte, token, cacheIdentity string, cfg *config.Config, settings ...*SettingService) (*http.Request, error) {
	targetURL, err := BuildGrokResponsesURL(account, cfg, settings...)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req = req.WithContext(svc_contracts.WithHTTPUpstreamProfile(req.Context(), svc_contracts.HTTPUpstreamProfileGrok))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if account.IsGrokOAuth() {
		svc_contracts.ApplyGrokCLIHeaders(req.Header)
	}
	svc_contracts.ApplyGrokCacheHeaders(req.Header, cacheIdentity)
	if c != nil {
		if v := c.GetHeader("OpenAI-Beta"); strings.TrimSpace(v) != "" {
			req.Header.Set("OpenAI-Beta", v)
		}
	}
	// 账号级请求头覆写最后应用，使配置值优先于上面的内置默认头；
	// 打到官方 CLI 网关时身份头仍由共享传输层最终强制。
	account.ApplyHeaderOverrides(req.Header)
	return req, nil
}
