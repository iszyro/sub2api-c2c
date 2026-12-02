package identity_test

import (
	context "context"
	json "encoding/json"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestAPIKeyAuthSnapshotGroupForceOpenAIFastRoundtrip(t *testing.T) {
	groupID := int64(50)
	apiKey := &svc_contracts.APIKey{
		ID: 82, UserID: 40, GroupID: &groupID, Key: "sk-fast-roundtrip", Status: svc_contracts.StatusActive,
		User: &svc_contracts.User{ID: 40, Status: svc_contracts.StatusActive},
		Group: &svc_contracts.Group{
			ID: groupID, Name: "fast-roundtrip", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive,
			Hydrated: true, ForceOpenAIFast: true, FreeOpenAIFast: true,
		},
	}
	svc := &svc_identity.APIKeyService{}

	payload, err := json.Marshal(&svc_identity.APIKeyAuthCacheEntry{Snapshot: svc.SnapshotFromAPIKey(context.Background(), apiKey)})
	require.NoError(t, err)
	var cached svc_identity.APIKeyAuthCacheEntry
	require.NoError(t, json.Unmarshal(payload, &cached))

	materialized, used, err := svc.ApplyAuthCacheEntry(apiKey.Key, &cached)
	require.NoError(t, err)
	require.True(t, used)
	require.NotNil(t, materialized.Group)
	require.True(t, materialized.Group.Hydrated)
	require.True(t, materialized.Group.ForceOpenAIFast)
	require.True(t, materialized.Group.FreeOpenAIFast)
	require.Equal(t, svc_identity.ApiKeyAuthSnapshotVersion, cached.Snapshot.Version)
}
