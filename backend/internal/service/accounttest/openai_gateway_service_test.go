package accounttest_test

import (
	context "context"
	errors "errors"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

type stubOpenAIAccountRepo struct {
	svc_contracts.AccountRepository
	accounts []svc_contracts.Account
}

type snapshotUpdateAccountRepo struct {
	stubOpenAIAccountRepo
	updateExtraCalls chan map[string]any
}

func (r *snapshotUpdateAccountRepo) UpdateExtra(ctx context.Context, id int64, updates map[string]any) error {
	if r.updateExtraCalls != nil {
		copied := make(map[string]any, len(updates))
		for k, v := range updates {
			copied[k] = v
		}
		r.updateExtraCalls <- copied
	}
	return nil
}

func (r stubOpenAIAccountRepo) GetByID(ctx context.Context, id int64) (*svc_contracts.Account, error) {
	for i := range r.accounts {
		if r.accounts[i].ID == id {
			return &r.accounts[i], nil
		}
	}
	return nil, errors.New("account not found")
}

func (r stubOpenAIAccountRepo) GetByIDs(ctx context.Context, ids []int64) ([]*svc_contracts.Account, error) {
	if len(ids) == 0 {
		return []*svc_contracts.Account{}, nil
	}
	index := make(map[int64]*svc_contracts.Account, len(r.accounts))
	for i := range r.accounts {
		account := &r.accounts[i]
		index[account.ID] = account
	}
	out := make([]*svc_contracts.Account, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		if account, ok := index[id]; ok {
			out = append(out, account)
		}
	}
	return out, nil
}

func (r stubOpenAIAccountRepo) ListSchedulableByGroupIDAndPlatform(ctx context.Context, groupID int64, platform string) ([]svc_contracts.Account, error) {
	var result []svc_contracts.Account
	for _, acc := range r.accounts {
		if acc.Platform == platform {
			result = append(result, acc)
		}
	}
	return result, nil
}

func (r stubOpenAIAccountRepo) ListSchedulableByPlatform(ctx context.Context, platform string) ([]svc_contracts.Account, error) {
	var result []svc_contracts.Account
	for _, acc := range r.accounts {
		if acc.Platform == platform {
			result = append(result, acc)
		}
	}
	return result, nil
}

func (r stubOpenAIAccountRepo) ListSchedulableUngroupedByPlatform(ctx context.Context, platform string) ([]svc_contracts.Account, error) {
	return r.ListSchedulableByPlatform(ctx, platform)
}
