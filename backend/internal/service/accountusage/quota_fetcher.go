package accountusage

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// QuotaFetcher 额度获取接口，各平台实现此接口
type QuotaFetcher interface {
	// CanFetch 检查是否可以获取此账户的额度
	CanFetch(account *svc_contracts.Account) bool
	// FetchQuota 获取账户额度信息
	FetchQuota(ctx context.Context, account *svc_contracts.Account, proxyURL string) (*svc_contracts.QuotaResult, error)
}
