package gateway

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	http "net/http"
)

// resolveAndSetOpenAIChatGPTAccountHeaders 解析 spark 影子账号至其母账号（凭据透传），
// 再调用 setOpenAIChatGPTAccountHeaders 写入 chatgpt-account-id / x-openai-fedramp 头。
// 普通账号（非影子）为直通，行为与直接调用 setOpenAIChatGPTAccountHeaders 一致。
func ResolveAndSetOpenAIChatGPTAccountHeaders(ctx context.Context, repo svc_contracts.AccountRepository, headers http.Header, account *svc_contracts.Account) error {
	credAccount, err := svc_contracts.ResolveCredentialAccount(ctx, repo, account)
	if err != nil {
		return err
	}
	svc_contracts.SetOpenAIChatGPTAccountHeaders(headers, credAccount)
	return nil
}
