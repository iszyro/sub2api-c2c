package accounttest_test

import (
	context "context"

	http "net/http"

	time "time"

	tlsfingerprint "github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

type systemOneHTTPUpstream struct {
	do func(*http.Request) (*http.Response, error)
}

type systemOnePolicyAccountRepo struct {
	svc_contracts.AccountRepository
	account          *svc_contracts.Account
	rateLimitedCalls int
	overloadedCalls  int
	errorCalls       int
}

func (r *systemOnePolicyAccountRepo) GetByID(context.Context, int64) (*svc_contracts.Account, error) {
	return r.account, nil
}

func (r *systemOnePolicyAccountRepo) SetRateLimited(context.Context, int64, time.Time) error {
	r.rateLimitedCalls++
	return nil
}

func (r *systemOnePolicyAccountRepo) SetOverloaded(context.Context, int64, time.Time) error {
	r.overloadedCalls++
	return nil
}

func (r *systemOnePolicyAccountRepo) SetError(context.Context, int64, string) error {
	r.errorCalls++
	return nil
}

func (u *systemOneHTTPUpstream) Do(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	return u.do(req)
}

func (u *systemOneHTTPUpstream) DoWithTLS(req *http.Request, _ string, _ int64, _ int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return u.do(req)
}
