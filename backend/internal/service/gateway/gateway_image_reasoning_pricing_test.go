//go:build unit

package gateway_test

import (
	context "context"
	fmt "fmt"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestRecordUsage_ImageReasoningPricing(t *testing.T) {
	for _, platform := range []string{svc_contracts.PlatformAnthropic, svc_contracts.PlatformOpenAI} {
		for _, source := range []string{svc_gateway.PricingSourceChannel, svc_gateway.PricingSourceGroup} {
			for _, mode := range []svc_orchestration.BillingMode{svc_contracts.BillingModeImage, svc_contracts.BillingModePerRequest} {
				for _, independent := range []bool{false, true} {
					for _, effort := range []string{"high", "low", ""} {
						name := fmt.Sprintf("%s/%s/%s/independent=%t/effort=%s", platform, source, mode, independent, effort)
						t.Run(name, func(t *testing.T) {
							usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
							userRepo := &openAIRecordUsageUserRepoStub{}
							subRepo := &openAIRecordUsageSubRepoStub{}
							groupID := int64(77)
							model := "gemini-3-pro-image-preview"
							price := 0.25
							pricing := svc_contracts.ChannelModelPricing{
								Models: []string{model}, BillingMode: mode, PerRequestPrice: &price,
								ReasoningEffortMultipliers: map[string]float64{"high": 2},
							}
							resolver := newOpenAIImageChannelPricingResolverForTest(t, groupID, model, price)

							group := &svc_contracts.Group{
								ID: groupID, Platform: platform, Status: svc_contracts.StatusActive, Hydrated: true,
								RateMultiplier: 0.5, ImageRateIndependent: independent, ImageRateMultiplier: 0.25,
							}
							if source == svc_gateway.PricingSourceGroup {
								group.ModelPricing = []svc_contracts.ChannelModelPricing{pricing}
								// A matching group card owns the multiplier; the channel must not stack on top.
								pricing.ReasoningEffortMultipliers = map[string]float64{"high": 3}
							}
							resolver = svc_gateway.NewModelPricingResolver(repriceChannelService(t, resolver.ChannelService(), groupID, model, &pricing), resolver.BillingService())
							apiKey := &svc_contracts.APIKey{ID: 10, GroupID: &groupID, Group: group}
							account := &svc_contracts.Account{ID: 30, Platform: platform, Type: svc_contracts.AccountTypeAPIKey}
							user := &svc_contracts.User{ID: 20}
							var forwardedEffort *string
							if effort != "" {
								forwardedEffort = &effort
							}
							if platform == svc_contracts.PlatformAnthropic {
								svc := newGatewayRecordUsageServiceForTest(usageRepo, userRepo, subRepo)
								svc.InternalResolver = resolver
								require.NoError(t, svc.RecordUsage(context.Background(), &svc_gateway.RecordUsageInput{
									Result: &svc_gateway.ForwardResult{
										RequestID: "image_reasoning_pricing", Model: model, Duration: time.Second,
										ImageCount: 2, ImageSize: "1K", ReasoningEffort: forwardedEffort,
									},
									APIKey: apiKey, User: user, Account: account,
								}))
							} else {
								svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
								svc.InternalResolver = resolver
								require.NoError(t, svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
									Result: &svc_gateway.OpenAIForwardResult{
										RequestID: "image_reasoning_pricing", Model: model, Duration: time.Second,
										ImageCount: 2, ImageSize: "1K", ReasoningEffort: forwardedEffort,
									},
									APIKey: apiKey, User: user, Account: account,
								}))
							}
							wantTotal := 0.5
							if effort == "high" {
								wantTotal *= 2
							}
							wantRate := 0.5
							if independent {
								wantRate = 0.25
							}
							require.NotNil(t, usageRepo.lastLog)
							require.InDelta(t, wantTotal, usageRepo.lastLog.TotalCost, 1e-12)
							require.InDelta(t, wantTotal*wantRate, usageRepo.lastLog.ActualCost, 1e-12)
							require.InDelta(t, wantTotal*wantRate, userRepo.lastAmount, 1e-12)
							require.Equal(t, forwardedEffort, usageRepo.lastLog.ReasoningEffort)
							require.Equal(t, 2, usageRepo.lastLog.ImageCount)
							require.Equal(t, string(mode), *usageRepo.lastLog.BillingMode)
						})
					}
				}
			}
		}
	}
}

func TestCalculateRecordUsageCost_MediaReasoningPricing(t *testing.T) {
	for _, source := range []string{svc_gateway.PricingSourceChannel, svc_gateway.PricingSourceGroup} {
		for _, media := range []string{"gateway_audio", "openai_audio", "openai_video"} {
			t.Run(source+"/"+media, func(t *testing.T) {
				groupID := int64(77)
				model, effort := "media-model", "high"
				price := 0.25
				resolver := newOpenAIImageChannelPricingResolverForTest(t, groupID, model, price)
				pricing := resolver.ChannelService().GetChannelModelPricing(context.Background(), groupID, model)
				pricing.BillingMode = svc_contracts.BillingModePerRequest
				pricing.ReasoningEffortMultipliers = map[string]float64{"high": 2}
				wantTotal := 1.0 // Two units at $0.25, with high=2.
				if media == "openai_video" {
					pricing.BillingMode = svc_gateway.BillingModeVideo
					wantTotal = 5 // Two five-second videos at $0.25/second, with high=2.
				}
				apiKey := &svc_contracts.APIKey{GroupID: &groupID, Group: &svc_contracts.Group{ID: groupID, Hydrated: true}}
				if source == svc_gateway.PricingSourceGroup {
					pricing.Models = []string{model}
					apiKey.Group.ModelPricing = []svc_contracts.ChannelModelPricing{*pricing}
					pricing.ReasoningEffortMultipliers = map[string]float64{"high": 3}
				}
				resolver = svc_gateway.NewModelPricingResolver(repriceChannelService(t, resolver.ChannelService(), groupID, model, pricing), resolver.BillingService())
				var cost *svc_contracts.CostBreakdown
				if media == "gateway_audio" {
					svc := &svc_gateway.GatewayService{InternalBillingService: resolver.BillingService(), InternalResolver: resolver}
					cost = svc.CalculateRecordUsageCost(context.Background(), &svc_gateway.ForwardResult{
						ReasoningEffort: &effort, AudioUsage: &svc_gateway.AudioUsage{Mode: "tts", DurationOrUnits: 2},
					}, apiKey, model, 0.5, 0.5, time.Time{})
				} else {
					svc := &svc_gateway.OpenAIGatewayService{InternalBillingService: resolver.BillingService(), InternalResolver: resolver}
					result := &svc_gateway.OpenAIForwardResult{ReasoningEffort: &effort}
					if media == "openai_audio" {
						result.AudioUsage = &svc_gateway.AudioUsage{Mode: "tts", DurationOrUnits: 2}
					} else {
						result.VideoCount, result.VideoDurationSeconds = 2, 5
					}
					var err error
					cost, err = svc.CalculateOpenAIRecordUsageCost(context.Background(), result, apiKey,
						[]string{model}, 0.5, 0.5, 0.5, 0.5, svc_gateway.UsageTokens{}, "", nil, false, time.Time{})
					require.NoError(t, err)
				}
				require.NotNil(t, cost)
				require.InDelta(t, wantTotal, cost.TotalCost, 1e-12)
				require.InDelta(t, wantTotal*0.5, cost.ActualCost, 1e-12)
			})
		}
	}
}
