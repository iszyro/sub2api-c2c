//go:build unit

package administration_test

import (
	context "context"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestAdminProxyPartialUpdatePreservesOmittedSettings(t *testing.T) {
	for _, input := range []*svc_contracts.UpdateProxyInput{{Status: "inactive"}, {Name: "renamed"}, {Host: "new.example"}} {
		expiry := time.Now().Add(24 * time.Hour)
		backup := int64(10)
		original := &svc_contracts.Proxy{ID: 9, Name: "original", Host: "old.example", Status: svc_contracts.StatusActive, ExpiresAt: &expiry, FallbackMode: svc_administration.FallbackModeProxy, BackupProxyID: &backup, ExpiryWarnDays: 7}
		repo := &updatingProxyRepoStub{proxyRepoStub: &proxyRepoStub{}, proxy: original}
		svc := &svc_administration.AdminServiceImpl{ProxyRepo: repo}
		got, err := svc.UpdateProxy(context.Background(), 9, input)
		require.NoError(t, err)
		require.Equal(t, original.ExpiresAt, got.ExpiresAt)
		require.Equal(t, original.FallbackMode, got.FallbackMode)
		require.Equal(t, original.BackupProxyID, got.BackupProxyID)
		require.Equal(t, original.ExpiryWarnDays, got.ExpiryWarnDays)
		require.Equal(t, 1, repo.updateCalls)
	}
}

func TestAdminProxyPartialUpdateClearsAndSetsSettings(t *testing.T) {
	expiry := time.Now().Add(time.Hour)
	backup := int64(10)
	zero := 0
	repo := &updatingProxyRepoStub{proxyRepoStub: &proxyRepoStub{}, proxy: &svc_contracts.Proxy{ID: 9, ExpiresAt: &expiry, FallbackMode: svc_administration.FallbackModeProxy, BackupProxyID: &backup, ExpiryWarnDays: 7}}
	svc := &svc_administration.AdminServiceImpl{ProxyRepo: repo}
	got, err := svc.UpdateProxy(context.Background(), 9, &svc_contracts.UpdateProxyInput{
		ClearExpiresAt: true, FallbackMode: svc_administration.FallbackModeNone, ClearBackupID: true, ExpiryWarnDays: &zero,
	})
	require.NoError(t, err)
	require.Nil(t, got.ExpiresAt)
	require.Nil(t, got.BackupProxyID)
	require.Equal(t, svc_administration.FallbackModeNone, got.FallbackMode)
	require.Zero(t, got.ExpiryWarnDays)
	days := 3
	got, err = svc.UpdateProxy(context.Background(), 9, &svc_contracts.UpdateProxyInput{
		ExpiresAt: &expiry, FallbackMode: svc_administration.FallbackModeProxy, BackupProxyID: &backup, ExpiryWarnDays: &days,
	})
	require.NoError(t, err)
	require.Equal(t, &expiry, got.ExpiresAt)
	require.Equal(t, &backup, got.BackupProxyID)
	require.Equal(t, svc_administration.FallbackModeProxy, got.FallbackMode)
	require.Equal(t, days, got.ExpiryWarnDays)
}

func TestAdminProxyPartialUpdateValidatesMergedFallback(t *testing.T) {
	backup := int64(10)
	self := int64(9)
	negative := -1
	for _, tc := range []struct {
		name      string
		input     svc_contracts.UpdateProxyInput
		wantError bool
	}{
		{name: "reuse existing backup", input: svc_contracts.UpdateProxyInput{FallbackMode: svc_administration.FallbackModeProxy}},
		{name: "clear required backup", input: svc_contracts.UpdateProxyInput{ClearBackupID: true}, wantError: true},
		{name: "self backup", input: svc_contracts.UpdateProxyInput{BackupProxyID: &self}, wantError: true},
		{name: "negative warning", input: svc_contracts.UpdateProxyInput{ExpiryWarnDays: &negative}, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &updatingProxyRepoStub{proxyRepoStub: &proxyRepoStub{}, proxy: &svc_contracts.Proxy{ID: 9, FallbackMode: svc_administration.FallbackModeProxy, BackupProxyID: &backup}}
			svc := &svc_administration.AdminServiceImpl{ProxyRepo: repo}
			_, err := svc.UpdateProxy(context.Background(), 9, &tc.input)
			if tc.wantError {
				require.Error(t, err)
				require.Zero(t, repo.updateCalls)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
