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

func TestRecordUsage_ReasoningPricingUsesForwardedEffort(t *testing.T) {
	for _, platform := range []string{svc_contracts.PlatformAnthropic, svc_contracts.PlatformOpenAI} {
		t.Run(platform, func(t *testing.T) {
			usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
			userRepo := &openAIRecordUsageUserRepoStub{}
			subRepo := &openAIRecordUsageSubRepoStub{}
			groupID := int64(77)
			inputPrice, outputPrice := 0.001, 0.002
			requested, forwarded := "max", "high"
			model := "gpt-5.4"
			if platform == svc_contracts.PlatformAnthropic {
				model = "claude-fable-5-1"
			}
			apiKey := &svc_contracts.APIKey{
				ID: 10, GroupID: &groupID,
				Group: &svc_contracts.Group{
					ID: groupID, Platform: platform, Status: svc_contracts.StatusActive, Hydrated: true, RateMultiplier: 0.5,
					ModelPricing: []svc_contracts.ChannelModelPricing{{
						Models: []string{model}, BillingMode: svc_contracts.BillingModeToken,
						InputPrice: &inputPrice, OutputPrice: &outputPrice,
						ReasoningEffortMultipliers: map[string]float64{"high": 1.5, "max": 3},
					}},
				},
			}
			account := &svc_contracts.Account{ID: 30, Platform: platform, Type: svc_contracts.AccountTypeAPIKey}
			user := &svc_contracts.User{ID: 20}
			if platform == svc_contracts.PlatformAnthropic {
				svc := newGatewayRecordUsageServiceForTest(usageRepo, userRepo, subRepo)
				svc.InternalResolver = svc_gateway.NewModelPricingResolver(nil, svc.InternalBillingService)
				require.NoError(t, svc.RecordUsage(context.Background(), &svc_gateway.RecordUsageInput{
					Result: &svc_gateway.ForwardResult{
						RequestID: "reasoning_pricing", Model: model, Duration: time.Second,
						Usage:           svc_gateway.ClaudeUsage{InputTokens: 100, OutputTokens: 50},
						ReasoningEffort: &forwarded, RequestedReasoningEffort: &requested,
					},
					APIKey: apiKey, User: user, Account: account,
				}))
			} else {
				svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
				svc.InternalResolver = svc_gateway.NewModelPricingResolver(nil, svc.InternalBillingService)
				require.NoError(t, svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
					Result: &svc_gateway.OpenAIForwardResult{
						RequestID: "reasoning_pricing", Model: model, Duration: time.Second,
						Usage:           svc_gateway.OpenAIUsage{InputTokens: 100, OutputTokens: 50},
						ReasoningEffort: &forwarded, RequestedReasoningEffort: &requested,
					},
					APIKey: apiKey, User: user, Account: account,
				}))
			}
			require.NotNil(t, usageRepo.lastLog)
			require.InDelta(t, 0.3, usageRepo.lastLog.TotalCost, 1e-12)
			require.InDelta(t, 0.15, usageRepo.lastLog.ActualCost, 1e-12)
			require.Equal(t, forwarded, *usageRepo.lastLog.ReasoningEffort)
			require.Equal(t, requested, *usageRepo.lastLog.RequestedReasoningEffort)
			require.InDelta(t, 0.15, userRepo.lastAmount, 1e-12)
		})
	}
}
