package gateway

import (
	context "context"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// WithSessionBinding 将会话指纹注入 context（由 HTTP 入口中间件调用）。
func WithSessionBinding(ctx context.Context, binding *svc_contracts.SessionBinding) context.Context {
	if binding == nil {
		return ctx
	}
	return context.WithValue(ctx, svc_contracts.SessionBindingCtxKey{}, binding)
}
