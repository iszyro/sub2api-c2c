package settings

import (
	context "context"

	http "net/http"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gin "github.com/gin-gonic/gin"
)

// antigravityRetryLoopParams 重试循环的参数
type AntigravityRetryLoopParams struct {
	Ctx                     context.Context                                                                                                                                                                                                                                      `json:"-" yaml:"-" xml:"-"`
	InternalPrefix          string                                                                                                                                                                                                                                               `json:"-" yaml:"-" xml:"-"`
	InternalAccount         *svc_contracts.Account                                                                                                                                                                                                                               `json:"-" yaml:"-" xml:"-"`
	InternalProxyURL        string                                                                                                                                                                                                                                               `json:"-" yaml:"-" xml:"-"`
	InternalAccessToken     string                                                                                                                                                                                                                                               `json:"-" yaml:"-" xml:"-"`
	InternalAction          string                                                                                                                                                                                                                                               `json:"-" yaml:"-" xml:"-"`
	InternalBody            []byte                                                                                                                                                                                                                                               `json:"-" yaml:"-" xml:"-"`
	C                       *gin.Context                                                                                                                                                                                                                                         `json:"-" yaml:"-" xml:"-"`
	HttpUpstream            svc_contracts.HTTPUpstream                                                                                                                                                                                                                           `json:"-" yaml:"-" xml:"-"`
	InternalSettingService  *SettingService                                                                                                                                                                                                                                      `json:"-" yaml:"-" xml:"-"`
	InternalAccountRepo     svc_contracts.AccountRepository                                                                                                                                                                                                                      `json:"-" yaml:"-" xml:"-"` // 用于智能重试的模型级别限流
	HandleError             func(ctx context.Context, prefix string, account *svc_contracts.Account, statusCode int, headers http.Header, body []byte, requestedModel string, groupID int64, sessionHash string, isStickySession bool) *svc_contracts.HandleModelRateLimitResult `json:"-" yaml:"-" xml:"-"`
	InternalRequestedModel  string                                                                                                                                                                                                                                               `json:"-" yaml:"-" xml:"-"` // 用于限流检查的原始请求模型
	InternalIsStickySession bool                                                                                                                                                                                                                                                 `json:"-" yaml:"-" xml:"-"` // 是否为粘性会话（用于账号切换时的缓存计费判断）
	InternalGroupID         int64                                                                                                                                                                                                                                                `json:"-" yaml:"-" xml:"-"` // 用于模型级限流时清除粘性会话
	InternalSessionHash     string                                                                                                                                                                                                                                               `json:"-" yaml:"-" xml:"-"` // 用于模型级限流时清除粘性会话
}
