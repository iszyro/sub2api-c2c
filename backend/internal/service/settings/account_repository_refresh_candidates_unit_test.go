//go:build unit

package settings_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func (m *mockAccountRepoForPlatform) ListOAuthRefreshCandidates(context.Context) ([]svc_contracts.Account, error) {
	panic("unexpected ListOAuthRefreshCandidates call")
}

func (m *mockAccountRepoForGemini) ListOAuthRefreshCandidates(context.Context) ([]svc_contracts.Account, error) {
	return m.ListActive(context.Background())
}
