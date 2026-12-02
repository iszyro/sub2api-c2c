//go:build unit

package gateway_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestCalculateWebSearchCostDefaultAndOverride(t *testing.T) {
	t.Parallel()
	s := &svc_contracts.BillingService{}

	// 默认价：官方 $10/1000 次 = 0.01/次
	cost := s.CalculateWebSearchCost(1, nil, 1.0)
	require.InDelta(t, 0.01, cost.TotalCost, 1e-12)
	require.InDelta(t, 0.01, cost.ActualCost, 1e-12)
	require.Equal(t, string(svc_contracts.BillingModePerRequest), cost.BillingMode)

	// 分组覆盖价 + 倍率
	cost = s.CalculateWebSearchCost(1, svc_orchestration.Float64Ptr(0.02), 2.5)
	require.InDelta(t, 0.02, cost.TotalCost, 1e-12)
	require.InDelta(t, 0.05, cost.ActualCost, 1e-12)

	// 0 = 免费（区别于 nil = 默认价）
	cost = s.CalculateWebSearchCost(1, svc_orchestration.Float64Ptr(0), 3.0)
	require.Zero(t, cost.TotalCost)
	require.Zero(t, cost.ActualCost)

	// 负数倍率按 0 处理，避免按 1x 误扣
	cost = s.CalculateWebSearchCost(1, nil, -1)
	require.InDelta(t, 0.01, cost.TotalCost, 1e-12)
	require.Zero(t, cost.ActualCost)

	// 次数 <= 0 不产生费用
	cost = s.CalculateWebSearchCost(0, svc_orchestration.Float64Ptr(0.02), 1.0)
	require.Zero(t, cost.TotalCost)
	require.Empty(t, cost.BillingMode)
}

func TestCalculateOpenAIRecordUsageCostWebSearchPerCall(t *testing.T) {
	t.Parallel()
	svc := &svc_gateway.OpenAIGatewayService{InternalBillingService: &svc_contracts.BillingService{}}
	groupID := int64(11)

	// 分组未配置单价：默认 0.01。按次搜索使用不含高峰因子的基础倍率（第 4 个倍率参数 2.0），
	// 即使 token 倍率（含高峰，3.0）更高也不采用。
	apiKey := &svc_contracts.APIKey{ID: 1, GroupID: &groupID, Group: &svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformOpenAI}}
	result := &svc_gateway.OpenAIForwardResult{Model: "gpt-5.6-sol", UpstreamModel: "gpt-5.6-sol", WebSearchCalls: 1}
	cost, err := svc.CalculateOpenAIRecordUsageCost(context.Background(), result, apiKey, []string{"gpt-5.6-sol"}, 3.0, 1.0, 1.0, 2.0, svc_gateway.UsageTokens{}, "", svc_orchestration.BoolPtr(false), false, time.Time{})
	require.NoError(t, err)
	require.Equal(t, string(svc_contracts.BillingModePerRequest), cost.BillingMode)
	require.InDelta(t, 0.01, cost.TotalCost, 1e-12)
	require.InDelta(t, 0.02, cost.ActualCost, 1e-12)

	// 分组配置单价 0.005
	apiKey.Group.WebSearchPricePerCall = svc_orchestration.Float64Ptr(0.005)
	cost, err = svc.CalculateOpenAIRecordUsageCost(context.Background(), result, apiKey, []string{"gpt-5.6-sol"}, 1.0, 1.0, 1.0, 1.0, svc_gateway.UsageTokens{}, "", svc_orchestration.BoolPtr(false), false, time.Time{})
	require.NoError(t, err)
	require.InDelta(t, 0.005, cost.TotalCost, 1e-12)
	require.InDelta(t, 0.005, cost.ActualCost, 1e-12)

	// WebSearchCalls = 0 时不得走按次分支（无定价数据会返回 pricing 错误，
	// 证明回落到了 token 路径而不是被按次分支吞掉）。
	result.WebSearchCalls = 0
	_, err = svc.CalculateOpenAIRecordUsageCost(context.Background(), result, apiKey, []string{"gpt-5.6-sol"}, 1.0, 1.0, 1.0, 1.0, svc_gateway.UsageTokens{InputTokens: 10}, "", svc_orchestration.BoolPtr(false), false, time.Time{})
	require.Error(t, err)
}

func TestAPIKeyService_SnapshotRoundTrip_PreservesWebSearchPricePerCall(t *testing.T) {
	svc := svc_identity.NewAPIKeyService(nil, nil, nil, nil, nil, nil, &config.Config{})
	groupID := int64(9)
	apiKey := &svc_contracts.APIKey{
		ID:      1,
		UserID:  2,
		GroupID: &groupID,
		Key:     "k-websearch",
		Status:  svc_contracts.StatusActive,
		User:    &svc_contracts.User{ID: 2, Status: svc_contracts.StatusActive, Role: svc_contracts.RoleUser},
		Group: &svc_contracts.Group{
			ID:                    groupID,
			Name:                  "openai",
			Platform:              svc_contracts.PlatformOpenAI,
			Status:                svc_contracts.StatusActive,
			SubscriptionType:      svc_administration.SubscriptionTypeStandard,
			RateMultiplier:        1,
			WebSearchPricePerCall: svc_orchestration.Float64Ptr(0.008),
		},
	}

	snapshot := svc.SnapshotFromAPIKey(context.Background(), apiKey)
	roundTrip := svc.SnapshotToAPIKey(apiKey.Key, snapshot)

	require.NotNil(t, roundTrip)
	require.NotNil(t, roundTrip.Group)
	require.NotNil(t, roundTrip.Group.WebSearchPricePerCall)
	require.InDelta(t, 0.008, *roundTrip.Group.WebSearchPricePerCall, 1e-12)
}
