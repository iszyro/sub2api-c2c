package accountusage

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	xai "github.com/Wei-Shaw/sub2api/internal/pkg/xai"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// buildGrokBillingURL 解析 billing 探测端点：跟随账号的转发 base_url，
// 未定制的账号仍指向官方 CLI 网关。
func BuildGrokBillingURL(account *svc_contracts.Account, cfg *config.Config, weekly bool) (string, error) {
	validator, err := svc_contracts.GrokBaseURLValidator(account, cfg)
	if err != nil {
		return "", err
	}
	baseURL := account.GetGrokBaseURL()
	// Official public/regional API hosts do not expose Grok Build billing.
	// Keep custom relays on their configured host because they may proxy the CLI
	// billing path alongside inference.
	if xai.IsOfficialBaseURL(baseURL) && !svc_contracts.IsGrokCLIProxyBaseURL(baseURL) {
		baseURL = xai.DefaultCLIBaseURL
	}
	return xai.BuildBillingURLWithValidator(baseURL, weekly, validator)
}
