//go:build unit

package gateway_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func boolPtrForImageBillingTest(v bool) *bool { return &v }

func TestImageCountBillingApplies(t *testing.T) {
	enabled := &svc_contracts.APIKey{Group: &svc_contracts.Group{ImageCountBilling: true}}
	disabled := &svc_contracts.APIKey{Group: &svc_contracts.Group{ImageCountBilling: false}}

	require.True(t, svc_gateway.ImageCountBillingApplies(enabled, true))
	require.False(t, svc_gateway.ImageCountBillingApplies(enabled, false), "混合请求不能受开关影响")
	require.False(t, svc_gateway.ImageCountBillingApplies(disabled, true))
	require.False(t, svc_gateway.ImageCountBillingApplies(nil, true))
}

// F1：composite 分组配置了 token 定价又开启按张计费时，图片不能按 $0 结算。
func TestCalculateRecordUsageCost_ImageCountBillingGroupTokenPricing(t *testing.T) {
	groupID := int64(901)
	model := "gpt-image-2"
	resolver := newOpenAITokenImageChannelPricingResolverForTest(t, groupID, model)
	group := &svc_contracts.Group{
		ID:                   groupID,
		Platform:             svc_contracts.PlatformComposite,
		Status:               svc_contracts.StatusActive,
		Hydrated:             true,
		AllowImageGeneration: true,
		ImageCountBilling:    true,
		ImagePrice1K:         f64p(0.5),
		ModelPricing: []svc_contracts.ChannelModelPricing{{
			Models:      []string{model},
			BillingMode: svc_contracts.BillingModeToken,
			InputPrice:  f64p(3e-6),
			OutputPrice: f64p(15e-6),
		}},
	}
	apiKey := &svc_contracts.APIKey{ID: 1, GroupID: &groupID, Group: group}
	svc := &svc_gateway.GatewayService{InternalBillingService: resolver.BillingService(), InternalResolver: resolver}

	cost := svc.CalculateRecordUsageCost(context.Background(), &svc_gateway.ForwardResult{
		Model: model, ImageCount: 2, ImageSize: "1K", ImageEndpoint: true,
		Usage: svc_gateway.ClaudeUsage{InputTokens: 1000, OutputTokens: 1000},
	}, apiKey, model, 1, 1, time.Time{})

	require.NotNil(t, cost)
	require.InDelta(t, 1.0, cost.TotalCost, 1e-12, "应回落分组图片价，而不是 token 定价的 $0")
	require.Equal(t, string(svc_contracts.BillingModeImage), cost.BillingMode)
}

// F3：渠道 token 定价 + 开关开启时必须强制按张计费，与 OpenAI 流水线一致。
func TestCalculateRecordUsageCost_ImageCountBillingChannelTokenPricing(t *testing.T) {
	groupID := int64(902)
	model := "gpt-image-2"
	resolver := newOpenAITokenImageChannelPricingResolverForTest(t, groupID, model)
	group := &svc_contracts.Group{
		ID:                   groupID,
		Platform:             svc_contracts.PlatformOpenAI,
		Status:               svc_contracts.StatusActive,
		Hydrated:             true,
		AllowImageGeneration: true,
		ImageCountBilling:    true,
		ImagePrice1K:         f64p(0.4),
	}
	apiKey := &svc_contracts.APIKey{ID: 2, GroupID: &groupID, Group: group}
	svc := &svc_gateway.GatewayService{InternalBillingService: resolver.BillingService(), InternalResolver: resolver}

	cost := svc.CalculateRecordUsageCost(context.Background(), &svc_gateway.ForwardResult{
		Model: model, ImageCount: 2, ImageSize: "1K", ImageEndpoint: true,
		Usage: svc_gateway.ClaudeUsage{InputTokens: 1_000_000, OutputTokens: 10_000},
	}, apiKey, model, 1, 1, time.Time{})

	require.NotNil(t, cost)
	require.InDelta(t, 0.8, cost.TotalCost, 1e-12)
	require.Equal(t, string(svc_contracts.BillingModeImage), cost.BillingMode)
}

// F4：开关只作用于图片端点，混合请求仍按 token 计费。
func TestCalculateRecordUsageCost_ImageCountBillingIgnoresMixedRequests(t *testing.T) {
	groupID := int64(903)
	model := "gpt-image-2"
	resolver := newOpenAITokenImageChannelPricingResolverForTest(t, groupID, model)
	group := &svc_contracts.Group{
		ID:                   groupID,
		Platform:             svc_contracts.PlatformComposite,
		Status:               svc_contracts.StatusActive,
		Hydrated:             true,
		AllowImageGeneration: true,
		ImageCountBilling:    true,
		ImagePrice1K:         f64p(0.4),
	}
	apiKey := &svc_contracts.APIKey{ID: 3, GroupID: &groupID, Group: group}
	svc := &svc_gateway.GatewayService{InternalBillingService: resolver.BillingService(), InternalResolver: resolver}

	cost := svc.CalculateRecordUsageCost(context.Background(), &svc_gateway.ForwardResult{
		Model: model, ImageCount: 1, ImageSize: "1K", ImageEndpoint: false,
		Usage: svc_gateway.ClaudeUsage{InputTokens: 1_000_000, OutputTokens: 10_000},
	}, apiKey, model, 1, 1, time.Time{})

	require.NotNil(t, cost)
	require.Equal(t, string(svc_contracts.BillingModeToken), cost.BillingMode)
	require.Greater(t, cost.TotalCost, 0.0)
}

func TestCalculateOpenAIRecordUsageCost_ImageCountBillingIgnoresMixedRequests(t *testing.T) {
	groupID := int64(904)
	model := "gpt-image-2"
	resolver := newOpenAITokenImageChannelPricingResolverForTest(t, groupID, model)
	group := &svc_contracts.Group{
		ID:                   groupID,
		Platform:             svc_contracts.PlatformOpenAI,
		Status:               svc_contracts.StatusActive,
		Hydrated:             true,
		AllowImageGeneration: true,
		ImageCountBilling:    true,
		ImagePrice1K:         f64p(0.4),
	}
	apiKey := &svc_contracts.APIKey{ID: 4, GroupID: &groupID, Group: group}
	svc := &svc_gateway.OpenAIGatewayService{InternalBillingService: resolver.BillingService(), InternalResolver: resolver}

	cost, err := svc.CalculateOpenAIRecordUsageCost(context.Background(), &svc_gateway.OpenAIForwardResult{
		Model: model, ImageCount: 1, ImageSize: "1K", ImageEndpoint: false,
	}, apiKey, []string{model}, 1, 1, 1, 1,
		svc_gateway.UsageTokens{InputTokens: 1_000_000, OutputTokens: 10_000},
		"", nil, false, time.Time{})

	require.NoError(t, err)
	require.NotNil(t, cost)
	require.Equal(t, string(svc_contracts.BillingModeToken), cost.BillingMode)
	require.Greater(t, cost.TotalCost, 0.0)
}

func TestGroupService_ImageCountBillingValidation(t *testing.T) {
	ctx := context.Background()

	t.Run("创建入口固定 anthropic 平台，拒绝开关", func(t *testing.T) {
		svc := svc_orchestration.NewGroupService(nil, nil)
		_, err := svc.Create(ctx, svc_orchestration.CreateGroupRequest{Name: "g", ImageCountBilling: true})
		require.ErrorContains(t, err, "image_count_billing")
	})

	t.Run("更新时未开启图片生成则拒绝", func(t *testing.T) {
		repo := &groupRepoStubForAdmin{getByID: &svc_contracts.Group{
			ID: 1, Platform: svc_contracts.PlatformComposite, AllowImageGeneration: false,
		}}
		svc := svc_orchestration.NewGroupService(repo, nil)
		_, err := svc.Update(ctx, 1, svc_orchestration.UpdateGroupRequest{ImageCountBilling: boolPtrForImageBillingTest(true)})
		require.ErrorContains(t, err, "image_count_billing")
	})

	t.Run("更新时不支持的平台拒绝", func(t *testing.T) {
		repo := &groupRepoStubForAdmin{getByID: &svc_contracts.Group{
			ID: 2, Platform: svc_contracts.PlatformAnthropic, AllowImageGeneration: true,
		}}
		svc := svc_orchestration.NewGroupService(repo, nil)
		_, err := svc.Update(ctx, 2, svc_orchestration.UpdateGroupRequest{ImageCountBilling: boolPtrForImageBillingTest(true)})
		require.ErrorContains(t, err, "image_count_billing")
	})

	t.Run("合法开启", func(t *testing.T) {
		repo := &groupRepoStubForAdmin{getByID: &svc_contracts.Group{
			ID: 3, Platform: svc_contracts.PlatformComposite, AllowImageGeneration: true,
		}}
		svc := svc_orchestration.NewGroupService(repo, nil)
		updated, err := svc.Update(ctx, 3, svc_orchestration.UpdateGroupRequest{ImageCountBilling: boolPtrForImageBillingTest(true)})
		require.NoError(t, err)
		require.True(t, updated.ImageCountBilling)
	})

	t.Run("关闭图片生成时自动清理开关", func(t *testing.T) {
		repo := &groupRepoStubForAdmin{getByID: &svc_contracts.Group{
			ID: 4, Platform: svc_contracts.PlatformComposite, AllowImageGeneration: false, ImageCountBilling: true,
		}}
		svc := svc_orchestration.NewGroupService(repo, nil)
		updated, err := svc.Update(ctx, 4, svc_orchestration.UpdateGroupRequest{})
		require.NoError(t, err)
		require.False(t, updated.ImageCountBilling)
	})
}

// 渠道按次定价只配置按上下文分档（无尺寸档）时，尺寸档未命中，必须用 token
// 上下文匹配档位；漏传 Tokens 会让档位永不命中而按 $0 结算。与开关无关。
func TestCalculateRecordUsageCost_ChannelPerRequestContextTierUsesTokens(t *testing.T) {
	for _, switchOn := range []bool{false, true} {
		groupID := int64(905)
		model := "gemini-3-pro-image"
		resolver := newOpenAITokenImageChannelPricingResolverForTest(t, groupID, model)
		maxTokens := 1000
		pricing := &svc_contracts.ChannelModelPricing{
			BillingMode: svc_contracts.BillingModePerRequest,
			Intervals: []svc_contracts.PricingInterval{
				{MinTokens: 0, MaxTokens: &maxTokens, PerRequestPrice: f64p(0.1)},
				{MinTokens: 1000, PerRequestPrice: f64p(0.3)},
			},
		}
		resolver = svc_gateway.NewModelPricingResolver(repriceChannelService(t, resolver.ChannelService(), groupID, model, pricing), resolver.BillingService())
		group := &svc_contracts.Group{
			ID:                   groupID,
			Platform:             svc_contracts.PlatformComposite,
			Status:               svc_contracts.StatusActive,
			Hydrated:             true,
			AllowImageGeneration: true,
			ImageCountBilling:    switchOn,
		}
		apiKey := &svc_contracts.APIKey{ID: 5, GroupID: &groupID, Group: group}
		svc := &svc_gateway.GatewayService{InternalBillingService: resolver.BillingService(), InternalResolver: resolver}

		cost := svc.CalculateRecordUsageCost(context.Background(), &svc_gateway.ForwardResult{
			Model: model, ImageCount: 2, ImageSize: "1K", ImageEndpoint: true,
			Usage: svc_gateway.ClaudeUsage{InputTokens: 5000, OutputTokens: 100},
		}, apiKey, model, 1, 1, time.Time{})

		require.NotNil(t, cost)
		require.InDelta(t, 0.6, cost.TotalCost, 1e-12, "switch=%v: 应按上下文档 0.3 × 2 张结算", switchOn)
	}
}
