package gateway_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	http "net/http"
	testing "testing"
)

// stubChatGPTHeadersRepo 是最小化 AccountRepository stub，仅实现 GetByID，
// 供 TestResolveAndSetOpenAIChatGPTAccountHeaders 使用。
type stubChatGPTHeadersRepo struct {
	svc_contracts.AccountRepository
	byID map[int64]*svc_contracts.Account
}

func (r *stubChatGPTHeadersRepo) GetByID(_ context.Context, id int64) (*svc_contracts.Account, error) {
	return r.byID[id], nil
}

func TestResolveAndSetOpenAIChatGPTAccountHeaders(t *testing.T) {
	ctx := context.Background()
	pid := int64(100)

	parentCreds := map[string]any{"chatgpt_account_id": "org-parent"}
	parent := &svc_contracts.Account{
		ID:          100,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeOAuth,
		Status:      svc_contracts.StatusActive,
		Credentials: parentCreds,
	}
	repo := &stubChatGPTHeadersRepo{byID: map[int64]*svc_contracts.Account{100: parent}}

	t.Run("shadow_resolves_to_parent_org", func(t *testing.T) {
		shadow := &svc_contracts.Account{
			ID:              200,
			ParentAccountID: &pid,
			Platform:        svc_contracts.PlatformOpenAI,
			Type:            svc_contracts.AccountTypeOAuth,
		}
		headers := make(http.Header)
		err := svc_gateway.ResolveAndSetOpenAIChatGPTAccountHeaders(ctx, repo, headers, shadow)
		require.NoError(t, err)
		require.Equal(t, "org-parent", headers.Get("chatgpt-account-id"),
			"影子账号应透传母账号的 chatgpt-account-id")
	})

	t.Run("normal_account_passthrough", func(t *testing.T) {
		ownCreds := map[string]any{"chatgpt_account_id": "org-own"}
		normal := &svc_contracts.Account{
			ID:          300,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeOAuth,
			Credentials: ownCreds,
		}
		headers := make(http.Header)
		err := svc_gateway.ResolveAndSetOpenAIChatGPTAccountHeaders(ctx, repo, headers, normal)
		require.NoError(t, err)
		require.Equal(t, "org-own", headers.Get("chatgpt-account-id"),
			"普通账号应透传自身的 chatgpt-account-id")
	})
}
