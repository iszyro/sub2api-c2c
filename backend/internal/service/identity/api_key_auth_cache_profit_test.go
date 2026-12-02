package identity_test

import (
	context "context"
	json "encoding/json"
	ctxkey "github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func profitAuthTestAPIKey() *svc_contracts.APIKey {
	groupID := int64(50)
	return &svc_contracts.APIKey{
		ID:      82,
		UserID:  40,
		GroupID: &groupID,
		Name:    "profit-auth-roundtrip",
		Status:  svc_contracts.StatusActive,
		User: &svc_contracts.User{
			ID:          40,
			Email:       "profit@test.local",
			Status:      svc_contracts.StatusActive,
			Concurrency: 5,
		},
		Group: &svc_contracts.Group{
			ID:                   groupID,
			Name:                 "VIP-roundtrip",
			Platform:             svc_contracts.PlatformOpenAI,
			Status:               svc_contracts.StatusActive,
			Hydrated:             true,
			RateMultiplier:       0.06,
			SubscriptionType:     svc_administration.SubscriptionTypeStandard,
			PeakRateEnabled:      false,
			ProfitControlEnabled: true,
			ProfitMinMargin:      0.2,
			ProfitSafetyBuffer:   0.05,
		},
	}
}

// 快照构建 → L2 JSON 往返 → 还原 → 装门：利润字段必须全程保真，阈值与
// 计费同源（0.06 × (1−0.25) = 0.045）。
func TestAPIKeyAuthSnapshotProfitControlRoundtrip(t *testing.T) {
	svc := &svc_identity.APIKeyService{}
	apiKey := profitAuthTestAPIKey()

	snapshot := svc.SnapshotFromAPIKey(context.Background(), apiKey)
	require.NotNil(t, snapshot)
	require.Equal(t, svc_identity.ApiKeyAuthSnapshotVersion, snapshot.Version)
	require.Equal(t, svc_identity.ApiKeyAuthSnapshotVersion, snapshot.Version, "认证快照版本必须与当前常量一致")

	// 模拟 L2 缓存的完整 JSON 往返（与 apiKeyCache.SetAuthCache/GetAuthCache 同构）。
	payload, err := json.Marshal(&svc_identity.APIKeyAuthCacheEntry{Snapshot: snapshot})
	require.NoError(t, err)
	var restored svc_identity.APIKeyAuthCacheEntry
	require.NoError(t, json.Unmarshal(payload, &restored))

	materialized, used, err := svc.ApplyAuthCacheEntry(apiKey.Key, &restored)
	require.NoError(t, err)
	require.True(t, used)
	require.NotNil(t, materialized.Group)
	require.True(t, materialized.Group.Hydrated)
	require.True(t, materialized.Group.ProfitControlEnabled)
	require.InDelta(t, 0.2, materialized.Group.ProfitMinMargin, 1e-12)
	require.InDelta(t, 0.05, materialized.Group.ProfitSafetyBuffer, 1e-12)
	require.InDelta(t, 0.06, materialized.Group.RateMultiplier, 1e-12)

	// 中间件语义：materialized.Group 进请求 ctx → 门必须按快照配置装上。
	ctx := context.WithValue(context.Background(), ctxkey.Group, materialized.Group)
	gwSvc := &svc_gateway.OpenAIGatewayService{}
	gate := gwSvc.ResolveOpenAIProfitControlGate(ctx, materialized.GroupID)
	require.NotNil(t, gate, "还原后的认证分组必须能装门（投影漏列时本断言最先失败）")
	require.InDelta(t, 0.06*(1-0.25), gate.Threshold, 1e-12)
}

// 旧版本快照（v16 及更早，无利润字段保真保证）必须被淘汰回源，不得复用。
func TestAPIKeyAuthSnapshotOldVersionEvicted(t *testing.T) {
	svc := &svc_identity.APIKeyService{}
	snapshot := svc.SnapshotFromAPIKey(context.Background(), profitAuthTestAPIKey())
	require.NotNil(t, snapshot)
	snapshot.Version = 16

	materialized, used, err := svc.ApplyAuthCacheEntry("sk-old", &svc_identity.APIKeyAuthCacheEntry{Snapshot: snapshot})
	require.NoError(t, err)
	require.False(t, used, "版本不匹配的缓存条目必须淘汰并回源重建")
	require.Nil(t, materialized)
}
