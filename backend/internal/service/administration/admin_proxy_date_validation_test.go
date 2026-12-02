//go:build unit

package administration_test

import (
	context "context"
	json "encoding/json"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestAdminProxyRejectsOutOfRangeExpiry(t *testing.T) {
	for _, year := range []int{-1, 10000} {
		expiry := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
		t.Run(expiry.String(), func(t *testing.T) {
			// A nil repository ensures rejection happens before any persistence or probe.
			svc := &svc_administration.AdminServiceImpl{}
			_, err := svc.CreateProxy(context.Background(), &svc_contracts.CreateProxyInput{ExpiresAt: &expiry})
			require.Error(t, err)
			require.Contains(t, err.Error(), "proxy expiry year")
			_, err = svc.UpdateProxy(context.Background(), 1, &svc_contracts.UpdateProxyInput{ExpiresAt: &expiry})
			require.Error(t, err)
			require.Contains(t, err.Error(), "proxy expiry year")
		})
	}
}

func TestAdminProxyAcceptsJSONExpiryBoundaries(t *testing.T) {
	for _, year := range []int{0, 9999} {
		expiry := time.Date(year, 12, 31, 23, 59, 59, 0, time.UTC)
		repo := &updatingProxyRepoStub{proxyRepoStub: &proxyRepoStub{}, proxy: &svc_contracts.Proxy{ID: 9}}
		svc := &svc_administration.AdminServiceImpl{ProxyRepo: repo}
		got, err := svc.UpdateProxy(context.Background(), 9, &svc_contracts.UpdateProxyInput{ExpiresAt: &expiry})
		require.NoError(t, err)
		_, err = json.Marshal(got)
		require.NoError(t, err)
		require.Equal(t, &expiry, repo.proxy.ExpiresAt)
	}
}
