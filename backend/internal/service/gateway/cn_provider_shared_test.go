package gateway_test

import (
	context "context"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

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
