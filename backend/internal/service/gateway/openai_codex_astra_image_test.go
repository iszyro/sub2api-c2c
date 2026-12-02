package gateway_test

import (
	context "context"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestBuildCodexModelsManifestForGroupCorrectsOfficialAstraStaleModalities(t *testing.T) {
	t.Parallel()

	const groupID int64 = 780
	account := svc_contracts.Account{
		ID:          1,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "sk-test"},
	}
	account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{
		Models: map[string]svc_contracts.UpstreamModelMetadata{
			"gpt-6-astra": {ID: "gpt-6-astra", InputModalities: []string{"text"}},
		},
	})

	svc := &svc_gateway.GatewayService{InternalAccountRepo: codexModelsVisibilityAccountRepo{
		byGroup: map[int64][]svc_contracts.Account{groupID: {account}},
	}}

	body, err := svc.BuildCodexModelsManifestForGroup(
		context.Background(),
		&svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformOpenAI},
		"",
		[]string{"gpt-6-astra"},
	)
	require.NoError(t, err)
	models := decodeCodexManifestModels(t, body)
	require.Len(t, models, 1)
	require.Equal(t, []any{"text", "image"}, models[0]["input_modalities"])
}

func TestBuildCodexModelsManifestForGroupPreservesCompatibleAstraTextOnlyMetadata(t *testing.T) {
	t.Parallel()

	const groupID int64 = 781
	account := svc_contracts.Account{
		ID:          2,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "sk-test", "base_url": "https://relay.example.test/v1"},
	}
	account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{
		Models: map[string]svc_contracts.UpstreamModelMetadata{
			"gpt-6-astra": {ID: "gpt-6-astra", InputModalities: []string{"text"}},
		},
	})

	svc := &svc_gateway.GatewayService{InternalAccountRepo: codexModelsVisibilityAccountRepo{
		byGroup: map[int64][]svc_contracts.Account{groupID: {account}},
	}}

	body, err := svc.BuildCodexModelsManifestForGroup(
		context.Background(),
		&svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformOpenAI},
		"",
		[]string{"gpt-6-astra"},
	)
	require.NoError(t, err)
	models := decodeCodexManifestModels(t, body)
	require.Len(t, models, 1)
	require.Equal(t, []any{"text"}, models[0]["input_modalities"])
}
