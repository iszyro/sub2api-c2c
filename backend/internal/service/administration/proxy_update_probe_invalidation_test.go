//go:build unit

package administration_test

import (
	context "context"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

type updatingProxyRepoStub struct {
	*proxyRepoStub
	proxy       *svc_contracts.Proxy
	updateCalls int
}

func (s *updatingProxyRepoStub) GetByID(context.Context, int64) (*svc_contracts.Proxy, error) {
	copy := *s.proxy
	return &copy, nil
}

func (s *updatingProxyRepoStub) Update(_ context.Context, proxy *svc_contracts.Proxy) error {
	s.updateCalls++
	copy := *proxy
	s.proxy = &copy
	return nil
}

func TestBothProxyUpdateServicesUseRepositoryUpdateBoundary(t *testing.T) {
	t.Run("ProxyService", func(t *testing.T) {
		repo := &updatingProxyRepoStub{
			proxyRepoStub: &proxyRepoStub{},
			proxy:         &svc_contracts.Proxy{ID: 9, Protocol: "http", Host: "old.example", Port: 8080, Status: svc_contracts.StatusActive},
		}
		svc := svc_orchestration.NewProxyService(repo)
		host := "new.example"

		_, err := svc.Update(context.Background(), 9, svc_orchestration.UpdateProxyRequest{Host: &host})

		require.NoError(t, err)
		require.Equal(t, 1, repo.updateCalls)
		require.Equal(t, host, repo.proxy.Host)
	})

	t.Run("adminService", func(t *testing.T) {
		repo := &updatingProxyRepoStub{
			proxyRepoStub: &proxyRepoStub{},
			proxy: &svc_contracts.Proxy{
				ID:             9,
				Protocol:       "http",
				Host:           "old.example",
				Port:           8080,
				Status:         svc_contracts.StatusActive,
				FallbackMode:   svc_administration.FallbackModeNone,
				ExpiryWarnDays: 7,
			},
		}
		svc := &svc_administration.AdminServiceImpl{ProxyRepo: repo}
		warnDays := 7

		_, err := svc.UpdateProxy(context.Background(), 9, &svc_contracts.UpdateProxyInput{
			Host:           "new.example",
			FallbackMode:   svc_administration.FallbackModeNone,
			ExpiryWarnDays: &warnDays,
		})

		require.NoError(t, err)
		require.Equal(t, 1, repo.updateCalls)
		require.Equal(t, "new.example", repo.proxy.Host)
	})
}
