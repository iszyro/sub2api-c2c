package gateway

import (
	errors "errors"

	http "net/http"

	strings "strings"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// vertexServiceAccountNotFoundError 识别 SA 已不存在：token 端点返回
// 400 {"error":"invalid_grant","error_description":"Invalid grant: account not found"}。
// 该凭据再也换不到 token，账号需要人工更换凭据。
func VertexServiceAccountNotFoundError(err error) (*svc_contracts.VertexTokenRequestError, bool) {
	var tokenErr *svc_contracts.VertexTokenRequestError
	if !errors.As(err, &tokenErr) {
		return nil, false
	}
	if tokenErr.StatusCode != http.StatusBadRequest || tokenErr.Code != "invalid_grant" ||
		!strings.Contains(strings.ToLower(tokenErr.Description), "account not found") {
		return nil, false
	}
	return tokenErr, true
}
