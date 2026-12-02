//go:build unit

package credentials_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func (m *mockAccountRepoForGemini) ListOAuthRefreshCandidates(context.Context) ([]svc_contracts.Account, error) {
	return m.ListActive(context.Background())
}
