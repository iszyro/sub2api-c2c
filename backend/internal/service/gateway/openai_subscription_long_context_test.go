//go:build unit

package gateway_test

import (
	context "context"
	fmt "fmt"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestOpenAISubscriptionLongContextExempt(t *testing.T) {
	oauth := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	for _, tt := range []struct {
		name    string
		account *svc_contracts.Account
		result  *svc_gateway.OpenAIForwardResult
		want    bool
	}{
		{name: "空账号", result: &svc_gateway.OpenAIForwardResult{Model: "gpt-6.1-sol"}},
		{name: "空结果", account: oauth},
		{name: "订阅", account: oauth, result: &svc_gateway.OpenAIForwardResult{Model: "gpt-6.1-sol"}, want: true},
		{name: "别名", account: oauth, result: &svc_gateway.OpenAIForwardResult{Model: "openai/GPT_6.1_SOL-max"}, want: true},
		{name: "压缩", account: oauth, result: &svc_gateway.OpenAIForwardResult{Model: "gpt-6.1-sol-openai-compact"}, want: true},
		{name: "映射到目标", account: oauth, result: &svc_gateway.OpenAIForwardResult{Model: "custom", UpstreamModel: "gpt-6.1-sol"}, want: true},
		{name: "映射离开目标", account: oauth, result: &svc_gateway.OpenAIForwardResult{Model: "gpt-6.1-sol", UpstreamModel: "gpt-6-sol"}},
		{name: "仅计费标签相同", account: oauth, result: &svc_gateway.OpenAIForwardResult{Model: "gpt-6-sol", BillingModel: "gpt-6.1-sol"}},
		{name: "仅响应标签相同", account: oauth, result: &svc_gateway.OpenAIForwardResult{Model: "gpt-6-sol", UpstreamResponseModel: "gpt-6.1-sol"}},
		{name: "其他模型", account: oauth, result: &svc_gateway.OpenAIForwardResult{Model: "gpt-6-astra"}},
		{name: "相似名称", account: oauth, result: &svc_gateway.OpenAIForwardResult{Model: "gpt-6.1-sol-preview"}},
		{name: "API账号", account: &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}, result: &svc_gateway.OpenAIForwardResult{Model: "gpt-6.1-sol"}},
		{name: "其他平台", account: &svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth}, result: &svc_gateway.OpenAIForwardResult{Model: "gpt-6.1-sol"}},
		{name: "订阅访问令牌", account: &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeSetupToken}, result: &svc_gateway.OpenAIForwardResult{Model: "gpt-6.1-sol"}, want: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, svc_gateway.OpenAISubscriptionLongContextExempt(tt.account, tt.result))
		})
	}
}

// 同时覆盖远程目录更新、静态兜底、旧计费入口和分组入口，校验真实扣款与账号成本。
func TestOpenAIGatewayServiceRecordUsage_GPT61SolSubscriptionLongContext(t *testing.T) {
	for _, catalog := range []bool{false, true} {
		for _, groupMode := range []string{"无分组", "分组关闭", "分组开启"} {
			for _, accountEnabled := range []bool{false, true} {
				for _, accountType := range []string{svc_contracts.AccountTypeOAuth, svc_contracts.AccountTypeSetupToken, svc_contracts.AccountTypeAPIKey} {
					for _, tier := range []string{"", "priority"} {
						name := fmt.Sprintf("目录=%t/%s/账号开关=%t/%s/%s", catalog, groupMode, accountEnabled, accountType, tier)
						t.Run(name, func(t *testing.T) {
							usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
							userRepo := &openAIRecordUsageUserRepoStub{}
							svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, &openAIRecordUsageSubRepoStub{}, nil)
							if catalog {
								svc.InternalBillingService = svc_orchestration.NewBillingService(svc.Cfg, newStubPricingServiceFromJSON(t, `{
									"gpt-6.1-sol": {"litellm_provider": "openai", "mode": "chat",
									"input_cost_per_token": 2e-6, "output_cost_per_token": 10e-6,
									"cache_read_input_token_cost": 0.1e-6, "cache_creation_input_token_cost": 2.5e-6,
									"input_cost_per_token_above_272k_tokens": 4e-6,
									"output_cost_per_token_above_272k_tokens": 15e-6}
								}`))
							}
							apiKey := &svc_contracts.APIKey{ID: 1}
							if groupMode != "无分组" {
								apiKey = openAIRecordUsageAPIKeyWithGroup(svc, 1, groupMode == "分组开启")
								apiKey.GroupID = i64p(1)
								apiKey.Group.RateMultiplier = 1.1
								svc.InternalChannelService = newTestChannelServiceForStats(t, &svc_gateway.Channel{ID: 1, Status: svc_contracts.StatusActive}, 1, svc_contracts.PlatformOpenAI)
							}
							account := &svc_contracts.Account{ID: 3, Platform: svc_contracts.PlatformOpenAI, Type: accountType,
								Extra: map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: accountEnabled}}
							err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
								Result: &svc_gateway.OpenAIForwardResult{
									RequestID: name, Model: "gpt-6.1-sol", ServiceTier: &tier, Duration: time.Second,
									// 普通输入只有 200k，由缓存使总上下文越过 272k。
									Usage: svc_gateway.OpenAIUsage{InputTokens: 300000, OutputTokens: 2000, CacheReadInputTokens: 80000, CacheCreationInputTokens: 20000},
								},
								APIKey: apiKey, User: &svc_contracts.User{ID: 2}, Account: account,
							})
							require.NoError(t, err)
							wantLong := accountType == svc_contracts.AccountTypeAPIKey && (accountEnabled || groupMode == "分组开启")
							inputFactor, outputFactor, tierFactor := 1.0, 1.0, 1.0
							if wantLong {
								inputFactor, outputFactor = 2, 1.5
							}
							if tier == "priority" {
								tierFactor = 2
							}
							log := usageRepo.lastLog
							require.NotNil(t, log)
							require.Equal(t, wantLong, log.LongContextBillingApplied)
							require.InDelta(t, 200000*2e-6*inputFactor*tierFactor, log.InputCost, 1e-12)
							require.InDelta(t, 80000*0.1e-6*inputFactor*tierFactor, log.CacheReadCost, 1e-12)
							require.InDelta(t, 20000*2.5e-6*inputFactor*tierFactor, log.CacheCreationCost, 1e-12)
							require.InDelta(t, 2000*10e-6*outputFactor*tierFactor, log.OutputCost, 1e-12)
							wantTotal := (0.458*inputFactor + 0.02*outputFactor) * tierFactor
							require.InDelta(t, wantTotal, log.TotalCost, 1e-12)
							require.InDelta(t, wantTotal*1.1, log.ActualCost, 1e-12)
							require.Equal(t, 1, userRepo.deductCalls)
							require.InDelta(t, wantTotal*1.1, userRepo.lastAmount, 1e-12)
							if groupMode != "无分组" {
								wantStats := 0.478 * tierFactor
								if accountType == svc_contracts.AccountTypeAPIKey && accountEnabled {
									wantStats = (0.458*2 + 0.02*1.5) * tierFactor
								}
								require.NotNil(t, log.AccountStatsCost)
								require.InDelta(t, wantStats, *log.AccountStatsCost, 1e-12)
							}
						})
					}
				}
			}
		}
	}
}

func TestOpenAIGatewayServiceRecordUsage_GPT61SolUsesCredentialAndUpstreamModel(t *testing.T) {
	for _, tt := range []struct {
		name       string
		model      string
		upstream   string
		parentType string
		wantTotal  float64
		wantLong   bool
	}{
		{name: "客户别名映射到目标", model: "custom", upstream: "gpt-6.1-sol", parentType: svc_contracts.AccountTypeOAuth, wantTotal: 0.62},
		{name: "请求目标映射到旧模型", model: "gpt-6.1-sol", upstream: "gpt-6-sol", parentType: svc_contracts.AccountTypeOAuth, wantTotal: 1.23, wantLong: true},
		{name: "其他订阅模型", model: "gpt-6-sol", parentType: svc_contracts.AccountTypeOAuth, wantTotal: 1.23, wantLong: true},
		{name: "订阅母账号", model: "gpt-6.1-sol", parentType: svc_contracts.AccountTypeOAuth, wantTotal: 0.62},
	} {
		t.Run(tt.name, func(t *testing.T) {
			usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
			svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
			parentID := int64(4)
			svc.InternalAccountRepo = &openAIRecordUsageAccountRepoStub{account: &svc_contracts.Account{
				ID: parentID, Platform: svc_contracts.PlatformOpenAI, Type: tt.parentType,
				Extra: map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: true},
			}}
			err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
				Result: &svc_gateway.OpenAIForwardResult{RequestID: tt.name, Model: tt.model, UpstreamModel: tt.upstream,
					Usage: svc_gateway.OpenAIUsage{InputTokens: 300000, OutputTokens: 2000}, Duration: time.Second},
				APIKey: openAIRecordUsageAPIKeyWithGroup(svc, 1, true), User: &svc_contracts.User{ID: 2},
				Account: &svc_contracts.Account{ID: 3, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, ParentAccountID: &parentID, QuotaDimension: svc_administration.QuotaDimensionSpark},
			})
			require.NoError(t, err)
			require.Equal(t, tt.wantLong, usageRepo.lastLog.LongContextBillingApplied)
			require.InDelta(t, tt.wantTotal, usageRepo.lastLog.TotalCost, 1e-12)
		})
	}
}

func TestOpenAIGatewayServiceRecordUsage_GPT61SolLongContextBoundary(t *testing.T) {
	for _, totalInput := range []int{271999, 272000, 272001} {
		for _, accountType := range []string{svc_contracts.AccountTypeOAuth, svc_contracts.AccountTypeAPIKey} {
			t.Run(fmt.Sprintf("%s/%d", accountType, totalInput), func(t *testing.T) {
				usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
				svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
				err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
					Result: &svc_gateway.OpenAIForwardResult{RequestID: "boundary", Model: "gpt-6.1-sol", Duration: time.Second,
						Usage: svc_gateway.OpenAIUsage{InputTokens: totalInput, OutputTokens: 1000}},
					APIKey: openAIRecordUsageAPIKeyWithGroup(svc, 1, true), User: &svc_contracts.User{ID: 2},
					Account: &svc_contracts.Account{ID: 3, Platform: svc_contracts.PlatformOpenAI, Type: accountType,
						Extra: map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: true}},
				})
				require.NoError(t, err)
				wantLong := accountType == svc_contracts.AccountTypeAPIKey && totalInput > 272000
				wantInput, wantOutput := float64(totalInput)*2e-6, 0.01
				if wantLong {
					wantInput *= 2
					wantOutput *= 1.5
				}
				require.Equal(t, wantLong, usageRepo.lastLog.LongContextBillingApplied)
				require.InDelta(t, wantInput, usageRepo.lastLog.InputCost, 1e-12)
				require.InDelta(t, wantOutput, usageRepo.lastLog.OutputCost, 1e-12)
			})
		}
	}
}

func TestOpenAIGatewayServiceRecordUsage_GPT61SolExemptionSurvivesRepricing(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, &openAIRecordUsageSubRepoStub{}, nil)
	apiKey := openAIRecordUsageAPIKeyWithGroup(svc, 1, true)
	apiKey.GroupID = i64p(1)
	apiKey.Group.Platform = svc_contracts.PlatformOpenAI
	apiKey.Group.RateMultiplier = 1.1
	apiKey.Group.FreeOpenAIFast = true
	svc.InternalChannelService = newTestChannelServiceForStats(t, &svc_gateway.Channel{ID: 1, Status: svc_contracts.StatusActive}, 1, svc_contracts.PlatformOpenAI)
	tier := "priority"
	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "repricing", Model: "gpt-6-sol", UpstreamModel: "gpt-6.1-sol", BillingModel: "gpt-6-sol",
			UpstreamResponseModel: "gpt-6.1-sol", ServiceTier: &tier, Duration: time.Second,
			Usage: svc_gateway.OpenAIUsage{InputTokens: 300000, OutputTokens: 2000, CacheReadInputTokens: 80000},
		},
		APIKey: apiKey, User: &svc_contracts.User{ID: 2},
		Account: &svc_contracts.Account{ID: 3, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth,
			Extra: map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: true}},
		ChannelUsageFields: svc_gateway.ChannelUsageFields{BillingModelSource: svc_gateway.BillingModelSourceResponse},
	})
	require.NoError(t, err)
	// 响应模型改用较低的缓存价；免费 Fast 再按标准档扣款，两次重算均须保留豁免。
	const standardCost = 220000*2e-6 + 80000*0.1e-6 + 2000*10e-6
	require.InDelta(t, standardCost*2, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, standardCost*1.1, usageRepo.lastLog.ActualCost, 1e-12)
	require.InDelta(t, standardCost*1.1, userRepo.lastAmount, 1e-12)
	require.False(t, usageRepo.lastLog.LongContextBillingApplied)
	require.NotNil(t, usageRepo.lastLog.AccountStatsCost)
	require.InDelta(t, standardCost*2, *usageRepo.lastLog.AccountStatsCost, 1e-12)
}
