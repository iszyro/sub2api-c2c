//go:build unit

package accountusage_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func (m *mockAccountRepoForPlatform) ListOAuthRefreshCandidates(context.Context) ([]svc_contracts.Account, error) {
	panic("unexpected ListOAuthRefreshCandidates call")
}
