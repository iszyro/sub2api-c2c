//go:build unit

package gateway_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestOpenAIGatewayServiceRecordUsage_AggregatorClaudeUsesDefaultPricing(t *testing.T) {
	for _, platform := range []string{svc_contracts.PlatformCommandCode, svc_contracts.PlatformCline} {
		for _, model := range []string{"claude-sonnet-4-6", "anthropic/claude-sonnet-4-6"} {
			t.Run(platform+"/"+model, func(t *testing.T) {
				usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
				userRepo := &openAIRecordUsageUserRepoStub{}
				svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, &openAIRecordUsageSubRepoStub{}, nil)
				svc.InternalResolver = svc_gateway.NewModelPricingResolver(nil, svc.InternalBillingService)
				group := &svc_contracts.Group{ID: 1, Platform: platform, RateMultiplier: 1.1}
				usage := svc_gateway.OpenAIUsage{InputTokens: 1000, OutputTokens: 200}
				expected := expectedOpenAICost(t, svc, model, usage, group.RateMultiplier)
				require.Greater(t, expected.ActualCost, 0.0)

				err := svc.RecordUsage(context.Background(), providerClaudeRecordUsageInput(platform, model, group, usage))

				require.NoError(t, err)
				require.Equal(t, 1, usageRepo.calls)
				require.NotNil(t, usageRepo.lastLog)
				require.Equal(t, usage.InputTokens, usageRepo.lastLog.InputTokens)
				require.Equal(t, usage.OutputTokens, usageRepo.lastLog.OutputTokens)
				require.InDelta(t, expected.TotalCost, usageRepo.lastLog.TotalCost, 1e-12)
				require.InDelta(t, expected.ActualCost, usageRepo.lastLog.ActualCost, 1e-12)
				require.Equal(t, 1, userRepo.deductCalls)
				require.InDelta(t, expected.ActualCost, userRepo.lastAmount, 1e-12)
			})
		}
	}
}

func TestOpenAIGatewayServiceRecordUsage_CNAndOpenCodeClaudeRequireExplicitPricing(t *testing.T) {
	for _, platform := range []string{svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo} {
		t.Run(platform, func(t *testing.T) {
			usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
			userRepo := &openAIRecordUsageUserRepoStub{}
			svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, &openAIRecordUsageSubRepoStub{}, nil)
			svc.InternalResolver = svc_gateway.NewModelPricingResolver(nil, svc.InternalBillingService)
			group := &svc_contracts.Group{ID: 1, Platform: platform, RateMultiplier: 1.1}
			usage := svc_gateway.OpenAIUsage{InputTokens: 1000, OutputTokens: 200}

			err := svc.RecordUsage(context.Background(), providerClaudeRecordUsageInput(platform, "claude-sonnet-4-6", group, usage))

			require.NoError(t, err)
			require.Equal(t, 1, usageRepo.calls)
			require.NotNil(t, usageRepo.lastLog)
			require.Equal(t, usage.InputTokens, usageRepo.lastLog.InputTokens)
			require.Equal(t, usage.OutputTokens, usageRepo.lastLog.OutputTokens)
			require.Zero(t, usageRepo.lastLog.TotalCost)
			require.Zero(t, usageRepo.lastLog.ActualCost)
			require.Zero(t, userRepo.deductCalls)
		})
	}
}

func TestOpenAIGatewayServiceRecordUsage_CNAndOpenCodeClaudeHonorExplicitPricing(t *testing.T) {
	const model = "claude-sonnet-4-6"
	for _, platform := range []string{svc_contracts.PlatformKimi, svc_contracts.PlatformOpenCodeGo} {
		for _, source := range []string{svc_gateway.PricingSourceGroup, svc_gateway.PricingSourceChannel} {
			t.Run(platform+"/"+source, func(t *testing.T) {
				usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
				userRepo := &openAIRecordUsageUserRepoStub{}
				svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, &openAIRecordUsageSubRepoStub{}, nil)
				group := &svc_contracts.Group{ID: 1, Platform: platform, RateMultiplier: 1.25}
				inputPrice, outputPrice := 1e-6, 2e-6
				pricing := svc_contracts.ChannelModelPricing{
					Models: []string{model}, BillingMode: svc_contracts.BillingModeToken,
					InputPrice: &inputPrice, OutputPrice: &outputPrice,
				}
				if source == svc_gateway.PricingSourceGroup {
					group.ModelPricing = []svc_contracts.ChannelModelPricing{pricing}
				} else {
					cache := newEmptyChannelCache()
					cache.pricingByGroupModel[channelModelKey{groupID: group.ID, platform: platform, model: model}] = &pricing
					cache.channelByGroupID[group.ID] = &svc_gateway.Channel{ID: 1, Status: svc_contracts.StatusActive}
					cache.groupPlatform[group.ID] = platform
					cache.loadedAt = time.Now()
					svc.InternalChannelService = &svc_contracts.ChannelService{}
					svc.InternalChannelService = seedChannelService(svc.InternalChannelService, cache)
				}
				svc.InternalResolver = svc_gateway.NewModelPricingResolver(svc.InternalChannelService, svc.InternalBillingService)
				usage := svc_gateway.OpenAIUsage{InputTokens: 1000, OutputTokens: 200}
				expectedTotal := float64(usage.InputTokens)*inputPrice + float64(usage.OutputTokens)*outputPrice
				expectedActual := expectedTotal * group.RateMultiplier

				err := svc.RecordUsage(context.Background(), providerClaudeRecordUsageInput(platform, model, group, usage))

				require.NoError(t, err)
				require.NotNil(t, usageRepo.lastLog)
				require.InDelta(t, expectedTotal, usageRepo.lastLog.TotalCost, 1e-12)
				require.InDelta(t, expectedActual, usageRepo.lastLog.ActualCost, 1e-12)
				require.Equal(t, 1, userRepo.deductCalls)
				require.InDelta(t, expectedActual, userRepo.lastAmount, 1e-12)
			})
		}
	}
}

func providerClaudeRecordUsageInput(platform, model string, group *svc_contracts.Group, usage svc_gateway.OpenAIUsage) *svc_gateway.OpenAIRecordUsageInput {
	return &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "provider_claude_" + platform,
			Model:     model, BillingModel: model, UpstreamModel: model,
			Usage: usage, Duration: time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10, GroupID: &group.ID, Group: group},
		User:    &svc_contracts.User{ID: 20},
		Account: &svc_contracts.Account{ID: 30, Platform: platform, Type: svc_contracts.AccountTypeAPIKey},
	}
}
