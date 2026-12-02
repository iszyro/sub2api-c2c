//go:build unit

package administration_test

import (
	context "context"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestAdminProxyUpdateCredentials(t *testing.T) {
	check := func(name string, input svc_contracts.UpdateProxyInput, username, password string) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			repo := &updatingProxyRepoStub{proxyRepoStub: &proxyRepoStub{}, proxy: &svc_contracts.Proxy{
				ID: 9, Username: "old-user", Password: "old-pass", FallbackMode: svc_administration.FallbackModeNone,
			}}
			svc := &svc_administration.AdminServiceImpl{ProxyRepo: repo}
			got, err := svc.UpdateProxy(context.Background(), 9, &input)
			require.NoError(t, err)
			require.Equal(t, username, got.Username)
			require.Equal(t, password, got.Password)
			require.Equal(t, 1, repo.updateCalls)
		})
	}
	empty, username, password := "", "new-user", "new-pass"
	check("omitted", svc_contracts.UpdateProxyInput{Status: "inactive"}, "old-user", "old-pass")
	check("clear both", svc_contracts.UpdateProxyInput{Username: &empty, Password: &empty}, "", "")
	check("clear username only", svc_contracts.UpdateProxyInput{Username: &empty}, "", "old-pass")
	check("clear password only", svc_contracts.UpdateProxyInput{Password: &empty}, "old-user", "")
	check("replace both", svc_contracts.UpdateProxyInput{Username: &username, Password: &password}, username, password)
}
