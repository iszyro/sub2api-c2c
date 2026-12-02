package contracts_test

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestResolveModelsListReadLimit(t *testing.T) {
	t.Run("nil config uses default", func(t *testing.T) {
		require.Equal(t, config.DefaultModelsListReadMaxBytes, svc_contracts.ResolveModelsListReadLimit(nil))
	})

	t.Run("configured limit wins", func(t *testing.T) {
		cfg := &config.Config{}
		cfg.Gateway.ModelsListReadMaxBytes = 16 << 20
		require.Equal(t, int64(16<<20), svc_contracts.ResolveModelsListReadLimit(cfg))
	})

	t.Run("non-positive limit uses default", func(t *testing.T) {
		cfg := &config.Config{}
		require.Equal(t, config.DefaultModelsListReadMaxBytes, svc_contracts.ResolveModelsListReadLimit(cfg))
	})
}
