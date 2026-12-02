package identity_test

import (
	context "context"
	json "encoding/json"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

// 固定账号 manifest 配置必须在认证快照 JSON 往返后完整保留，
// 否则开关在缓存路径上会静默失效（投影对账由集成测试兜底，此处覆盖快照序列化）。
func TestAPIKeyAuthSnapshotGroupCodexModelsManifestRoundtrip(t *testing.T) {
	groupID := int64(60)
	apiKey := &svc_contracts.APIKey{
		ID: 92, UserID: 46, GroupID: &groupID, Key: "sk-codex-manifest-roundtrip", Status: svc_contracts.StatusActive,
		User: &svc_contracts.User{ID: 46, Status: svc_contracts.StatusActive},
		Group: &svc_contracts.Group{
			ID: groupID, Name: "codex-manifest-roundtrip", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive,
			Hydrated: true,
			CodexModelsManifestConfig: svc_contracts.GroupCodexModelsManifestConfig{
				Enabled:             true,
				AccountIDs:          []int64{7, 8},
				FallbackToScheduler: true,
			},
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
	require.True(t, materialized.Group.CodexModelsManifestConfig.Enabled)
	require.Equal(t, []int64{7, 8}, materialized.Group.CodexModelsManifestConfig.AccountIDs)
	require.True(t, materialized.Group.CodexModelsManifestConfig.FallbackToScheduler)
	require.Equal(t, svc_identity.ApiKeyAuthSnapshotVersion, cached.Snapshot.Version)
}
