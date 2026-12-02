package gateway_test

import (
	context "context"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// stubCredRepo 是最小化 AccountRepository stub，仅实现 GetByID，供 credential_shadow_test 使用。
// 嵌入接口满足完整方法集；未实现的方法若被调用会 panic，从而快速暴露误调用。
type stubCredRepo struct {
	svc_contracts.AccountRepository
	parent *svc_contracts.Account
}

func (s *stubCredRepo) GetByID(_ context.Context, _ int64) (*svc_contracts.Account, error) {
	return s.parent, nil
}

func newStubCredRepo(parent *svc_contracts.Account) svc_contracts.AccountRepository {
	return &stubCredRepo{parent: parent}
}
