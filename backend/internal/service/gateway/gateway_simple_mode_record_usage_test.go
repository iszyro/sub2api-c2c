//go:build unit

package gateway_test

import (
	context "context"
	fmt "fmt"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestSimpleModeRecordUsageWindowOptIn(t *testing.T) {
	for _, openAI := range []bool{false, true} {
		for _, enabled := range []bool{false, true} {
			for _, stream := range []bool{false, true} {
				t.Run(fmt.Sprintf("openai=%v/enabled=%v/stream=%v", openAI, enabled, stream), func(t *testing.T) {
					logs := &openAIRecordUsageLogRepoStub{inserted: true}
					billing := &openAIRecordUsageBillingRepoStub{}
					users := &openAIRecordUsageUserRepoStub{}
					subs := &openAIRecordUsageSubRepoStub{}
					key := &svc_contracts.APIKey{ID: 1, Quota: 100, RateLimit5h: 30, Group: &svc_contracts.Group{RateMultiplier: 1}}
					user := &svc_contracts.User{ID: 2, Balance: 0}
					account := &svc_contracts.Account{ID: 3, Type: svc_contracts.AccountTypeAPIKey}
					if openAI {
						svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(logs, billing, users, subs, nil)
						svc.Cfg.RunMode = config.RunModeSimple
						svc.Cfg.SimpleModeKeyRateLimitEnabled = enabled
						err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
							Result: &svc_gateway.OpenAIForwardResult{RequestID: "simple-request", Model: "gpt-5.1", Usage: svc_gateway.OpenAIUsage{InputTokens: 100, OutputTokens: 20}, Stream: stream},
							APIKey: key, User: user, Account: account,
						})
						require.NoError(t, err)
					} else {
						svc := newGatewayRecordUsageServiceWithBillingRepoForTest(logs, billing, users, subs)
						svc.Cfg.RunMode = config.RunModeSimple
						svc.Cfg.SimpleModeKeyRateLimitEnabled = enabled
						err := svc.RecordUsage(context.Background(), &svc_gateway.RecordUsageInput{
							Result: &svc_gateway.ForwardResult{RequestID: "simple-request", Model: "claude-sonnet-4", Usage: svc_gateway.ClaudeUsage{InputTokens: 100, OutputTokens: 20}, Stream: stream},
							APIKey: key, User: user, Account: account,
						})
						require.NoError(t, err)
					}
					require.Equal(t, 1, logs.calls)
					require.Positive(t, logs.lastLog.ActualCost)
					require.Zero(t, users.deductCalls)
					require.Zero(t, subs.incrementCalls)
					if !enabled {
						require.Zero(t, billing.calls)
						return
					}
					require.Equal(t, 1, billing.calls)
					require.InDelta(t, logs.lastLog.ActualCost, billing.lastCmd.APIKeyRateLimitCost, 1e-12)
					require.Zero(t, billing.lastCmd.BalanceCost)
					require.Zero(t, billing.lastCmd.SubscriptionCost)
					require.Zero(t, billing.lastCmd.APIKeyQuotaCost)
					require.Zero(t, billing.lastCmd.AccountQuotaCost)
				})
			}
		}
	}
}
