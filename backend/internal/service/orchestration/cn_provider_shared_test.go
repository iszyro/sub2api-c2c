package orchestration_test

import (
	context "context"
	tlsfingerprint "github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	io "io"
	http "net/http"
	strings "strings"
)

type cnBalanceResponseUpstream struct {
	statusCode int
	body       string
}

func (u *cnBalanceResponseUpstream) Do(
	_ *http.Request,
	_ string,
	_ int64,
	_ int,
) (*http.Response, error) {
	return &http.Response{
		StatusCode: u.statusCode,
		Body:       io.NopCloser(strings.NewReader(u.body)),
		Header:     make(http.Header),
	}, nil
}

func (u *cnBalanceResponseUpstream) DoWithTLS(
	req *http.Request,
	proxyURL string,
	accountID int64,
	accountConcurrency int,
	_ *tlsfingerprint.Profile,
) (*http.Response, error) {
	return u.Do(req, proxyURL, accountID, accountConcurrency)
}

type cnBalanceProbeRepo struct {
	svc_contracts.AccountRepository
	account     *svc_contracts.Account
	extraWrites []map[string]any
}

func (r *cnBalanceProbeRepo) GetByID(_ context.Context, _ int64) (*svc_contracts.Account, error) {
	return r.account, nil
}

func (r *cnBalanceProbeRepo) UpdateExtra(_ context.Context, _ int64, updates map[string]any) error {
	r.extraWrites = append(r.extraWrites, updates)
	return nil
}

func newDeepSeekBalanceProbeAccount() *svc_contracts.Account {
	return &svc_contracts.Account{
		ID:       42,
		Platform: svc_contracts.PlatformDeepseek,
		Type:     svc_contracts.AccountTypeAPIKey,
		Status:   svc_contracts.StatusActive,
		Credentials: map[string]any{
			"account_mode": svc_orchestration.AccountModePayG,
			"api_key":      "sk-test",
			"base_url":     "https://relay.example.com",
		},
	}
}
