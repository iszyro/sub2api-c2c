//go:build unit

package gateway_test

import (
	context "context"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

const (
	// 1M 输入 token 下，渠道价与官方兜底价的期望费用（USD）
	channelPricingExpectedChannelCost  = 0.4
	channelPricingExpectedOfficialCost = 0.2
	// 用于验证「不相关的渠道配置不会被误命中」的对照价
	channelPricingUnrelatedCost = 0.9
)

// tokenPricingForModels 构造 token 计费模式的渠道定价；inputPerMillion 单位为 USD/1M token。
func tokenPricingForModels(models []string, inputPerMillion float64) svc_contracts.ChannelModelPricing {
	return svc_contracts.ChannelModelPricing{
		Platform:        svc_contracts.PlatformOpenAI,
		Models:          models,
		BillingMode:     svc_contracts.BillingModeToken,
		InputPrice:      svc_orchestration.Float64Ptr(inputPerMillion / 1e6),
		OutputPrice:     svc_orchestration.Float64Ptr(2.4e-6),
		CacheWritePrice: svc_orchestration.Float64Ptr(0.5e-6),
		CacheReadPrice:  svc_orchestration.Float64Ptr(0.04e-6),
	}
}

func newChannelServiceWithPricings(groupID int64, pricings []svc_contracts.ChannelModelPricing) *svc_contracts.ChannelService {
	ch := svc_gateway.Channel{
		ID:           1,
		Name:         "codex-channel",
		Status:       svc_contracts.StatusActive,
		ModelPricing: pricings,
		GroupIDs:     []int64{groupID},
	}
	cs := &svc_contracts.ChannelService{}
	cs = seedChannelService(cs, populateChannelCache([]svc_gateway.Channel{ch}, map[int64]string{groupID: svc_contracts.PlatformOpenAI}))
	return cs
}

// recordUsageWithChannelPricing 用给定的渠道定价跑一次 RecordUsage，返回落库的 UsageLog。
func recordUsageWithChannelPricing(t *testing.T, requestedModel string, subscriptionGroup bool, pricings []svc_contracts.ChannelModelPricing) *svc_contracts.UsageLog {
	t.Helper()
	const groupID = int64(777)

	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
	cs := newChannelServiceWithPricings(groupID, pricings)
	svc.InternalChannelService = cs
	svc.InternalResolver = svc_gateway.NewModelPricingResolver(cs, svc.InternalBillingService)

	group := &svc_contracts.Group{
		ID:             groupID,
		Platform:       svc_contracts.PlatformOpenAI,
		RateMultiplier: 1,
	}
	if subscriptionGroup {
		group.SubscriptionType = svc_administration.SubscriptionTypeSubscription
	}

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:    "resp_luna_5256",
			Model:        requestedModel,
			BillingModel: requestedModel,
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  1_000_000,
				OutputTokens: 0,
			},
			Duration: time.Second,
		},
		ChannelUsageFields: svc_gateway.ChannelUsageFields{
			OriginalModel:      requestedModel,
			ChannelMappedModel: requestedModel,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      1,
			GroupID: i64p(groupID),
			Group:   group,
		},
		User:    &svc_contracts.User{ID: 1},
		Account: &svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformOpenAI},
	})
	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	return usageRepo.lastLog
}

// 基线：请求模型与渠道定价 key 完全一致 → 按渠道价计。
func TestChannelPricing_ExactModelMatch(t *testing.T) {
	log := recordUsageWithChannelPricing(t, "gpt-5.6-luna", false, []svc_contracts.ChannelModelPricing{
		tokenPricingForModels([]string{"gpt-5.6-luna"}, channelPricingExpectedChannelCost),
	})
	require.InDelta(t, channelPricingExpectedChannelCost, log.InputCost, 1e-9)
}

// issue #5256 主回归：请求模型带 effort 后缀、渠道只配基名（无通配符）→ 仍应按渠道价计。
// 修复前此处得到 0.2（官方兜底价）。
func TestChannelPricing_SuffixedModelUsesNormalizedChannelPricing(t *testing.T) {
	log := recordUsageWithChannelPricing(t, "gpt-5.6-luna-high", false, []svc_contracts.ChannelModelPricing{
		tokenPricingForModels([]string{"gpt-5.6-luna"}, channelPricingExpectedChannelCost),
	})
	require.InDelta(t, channelPricingExpectedChannelCost, log.InputCost, 1e-9,
		"suffixed request model should fall back to the normalized channel pricing; got %v (%v = official fallback)",
		log.InputCost, channelPricingExpectedOfficialCost)
}

// 同一根因的另一种变体名：上游返回带日期后缀的模型名
// （isCodexDateSuffix，如 gpt-5.6-luna-2026-08-01），渠道只配基名 → 仍应按渠道价计。
func TestChannelPricing_DateSuffixedModelUsesNormalizedChannelPricing(t *testing.T) {
	log := recordUsageWithChannelPricing(t, "gpt-5.6-luna-2026-08-01", false, []svc_contracts.ChannelModelPricing{
		tokenPricingForModels([]string{"gpt-5.6-luna"}, channelPricingExpectedChannelCost),
	})
	require.InDelta(t, channelPricingExpectedChannelCost, log.InputCost, 1e-9,
		"date-suffixed request model should fall back to the normalized channel pricing; got %v", log.InputCost)
}

// 精确匹配优先：同时配了变体名与基名时，请求变体名必须命中变体的显式配价，
// 不能被归一化后的基名覆盖。
func TestChannelPricing_ExactVariantWinsOverNormalizedBaseName(t *testing.T) {
	log := recordUsageWithChannelPricing(t, "gpt-5.6-luna-high", false, []svc_contracts.ChannelModelPricing{
		tokenPricingForModels([]string{"gpt-5.6-luna-high"}, channelPricingUnrelatedCost),
		tokenPricingForModels([]string{"gpt-5.6-luna"}, channelPricingExpectedChannelCost),
	})
	require.InDelta(t, channelPricingUnrelatedCost, log.InputCost, 1e-9,
		"explicit per-variant channel pricing must win over the normalized base name")
}

// 订阅型分组走同一条渠道定价解析路径。
func TestChannelPricing_SuffixedModelSubscriptionGroup(t *testing.T) {
	log := recordUsageWithChannelPricing(t, "gpt-5.6-luna-high", true, []svc_contracts.ChannelModelPricing{
		tokenPricingForModels([]string{"gpt-5.6-luna"}, channelPricingExpectedChannelCost),
	})
	require.InDelta(t, channelPricingExpectedChannelCost, log.InputCost, 1e-9)
}

// 反向保护：渠道只配了不相关的模型时，归一化查找不得误命中该配置，
// 应落回官方兜底价。
func TestChannelPricing_UnrelatedChannelModelNotMatched(t *testing.T) {
	log := recordUsageWithChannelPricing(t, "gpt-5.6-luna-high", false, []svc_contracts.ChannelModelPricing{
		tokenPricingForModels([]string{"gpt-5.4"}, channelPricingUnrelatedCost),
	})
	require.InDelta(t, channelPricingExpectedOfficialCost, log.InputCost, 1e-9,
		"normalized lookup must not match an unrelated channel pricing entry")
}
