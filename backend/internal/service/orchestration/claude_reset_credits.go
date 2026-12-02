package orchestration

import (
	http "net/http"

	time "time"

	httpclient "github.com/Wei-Shaw/sub2api/internal/pkg/httpclient"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_credentials "github.com/Wei-Shaw/sub2api/internal/service/credentials"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
)

func NewClaudeResetCreditService(accounts svc_contracts.AccountRepository, tokens *svc_credentials.ClaudeTokenProvider, proxies svc_contracts.ProxyRepository, settings *svc_settings.SettingService) *svc_settings.ClaudeResetCreditService {
	s := &svc_settings.ClaudeResetCreditService{InternalAccounts: accounts, Tokens: tokens, Proxies: proxies, Settings: settings, InternalNow: time.Now}
	s.InternalDo = func(req *http.Request, proxy string) (*http.Response, error) {
		client, err := httpclient.GetClient(httpclient.Options{ProxyURL: proxy, Timeout: 25 * time.Second, ValidateResolvedIP: true})
		if err != nil {
			return nil, err
		}
		// Never forward OAuth credentials across redirects, even to another public host.
		isolated := *client
		isolated.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		return isolated.Do(req)
	}
	return s
}
