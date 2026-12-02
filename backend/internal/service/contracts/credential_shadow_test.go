package contracts_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	testing "testing"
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

func TestResolveCredentialAccount(t *testing.T) {
	ctx := context.Background()
	pid := int64(100)

	// 普通账号（非影子）→ 返回自身
	parent := &svc_contracts.Account{ID: 100, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive}
	repo := newStubCredRepo(parent)
	got, err := svc_contracts.ResolveCredentialAccount(ctx, repo, parent)
	require.NoError(t, err)
	require.Equal(t, int64(100), got.ID)

	// 影子账号 + 合法 OpenAI OAuth 母账号 → 返回母账号
	shadow := &svc_contracts.Account{ID: 200, ParentAccountID: &pid, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	got, err = svc_contracts.ResolveCredentialAccount(ctx, repo, shadow)
	require.NoError(t, err)
	require.Equal(t, int64(100), got.ID)

	// 影子账号 + 母账号非 OpenAI OAuth（API Key 类型）→ 返回 error
	badRepo := newStubCredRepo(&svc_contracts.Account{ID: 100, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey})
	_, err = svc_contracts.ResolveCredentialAccount(ctx, badRepo, shadow)
	require.Error(t, err)
}
