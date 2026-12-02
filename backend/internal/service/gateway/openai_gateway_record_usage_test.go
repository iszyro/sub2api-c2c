package gateway_test

import (
	context "context"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	ctxkey "github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	require "github.com/stretchr/testify/require"
	strings "strings"
	testing "testing"
	time "time"
)

type openAIRecordUsageLogRepoStub struct {
	svc_contracts.UsageLogRepository

	inserted   bool
	err        error
	calls      int
	lastLog    *svc_contracts.UsageLog
	lastCtxErr error
}

func (s *openAIRecordUsageLogRepoStub) Create(ctx context.Context, log *svc_contracts.UsageLog) (bool, error) {
	s.calls++
	s.lastLog = log
	s.lastCtxErr = ctx.Err()
	return s.inserted, s.err
}

type openAIRecordUsageBillingRepoStub struct {
	svc_contracts.UsageBillingRepository

	result     *svc_entitlement.UsageBillingApplyResult
	err        error
	calls      int
	lastCmd    *svc_entitlement.UsageBillingCommand
	lastCtxErr error
}

type openAIRecordUsageAccountRepoStub struct {
	svc_contracts.AccountRepository
	account *svc_contracts.Account
	calls   int
}

func (s *openAIRecordUsageAccountRepoStub) GetByID(_ context.Context, _ int64) (*svc_contracts.Account, error) {
	s.calls++
	return s.account, nil
}

func (s *openAIRecordUsageBillingRepoStub) Apply(ctx context.Context, cmd *svc_entitlement.UsageBillingCommand) (*svc_entitlement.UsageBillingApplyResult, error) {
	s.calls++
	s.lastCmd = cmd
	s.lastCtxErr = ctx.Err()
	if s.err != nil {
		return nil, s.err
	}
	if s.result != nil {
		return s.result, nil
	}
	return &svc_entitlement.UsageBillingApplyResult{Applied: true}, nil
}

func TestOpenAIGatewayServiceRecordUsage_RejectsNilInput(t *testing.T) {
	svc := &svc_gateway.OpenAIGatewayService{}
	require.Error(t, svc.RecordUsage(context.Background(), nil))
	require.Error(t, svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{}))
}

func TestRecordCyberPolicyUsageLog_BillsRealUpstreamTokens(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	usage := svc_gateway.OpenAIUsage{InputTokens: 1200, OutputTokens: 300}

	// 流式 cyber：上游 response.failed 报告了真实 token，须按真实 token 计费并扣费，
	// 与 WS cyber / 正常请求口径一致（不再是 tokens=0 免费行）。
	svc.RecordCyberPolicyUsageLog(context.Background(), svc_gateway.CyberPolicyUsageInput{
		APIKey:       &svc_contracts.APIKey{ID: 2, User: &svc_contracts.User{ID: 1}},
		Account:      &svc_contracts.Account{ID: 3},
		RequestID:    "rid-cyber-stream",
		Model:        "gpt-5.1",
		Stream:       true,
		InputTokens:  1200,
		OutputTokens: 300,
	})

	require.Equal(t, 1, usageRepo.calls)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "gpt-5.1", usageRepo.lastLog.Model)
	require.Equal(t, 1200, usageRepo.lastLog.InputTokens)
	require.Equal(t, 300, usageRepo.lastLog.OutputTokens)
	require.Equal(t, svc_contracts.RequestTypeCyberBlocked, usageRepo.lastLog.RequestType, "cyber 行须标 request_type=cyber")
	require.True(t, usageRepo.lastLog.Stream, "cyber 不覆盖真实 stream 字段")

	expected := expectedOpenAICost(t, svc, "gpt-5.1", usage, 1.1)
	require.Greater(t, usageRepo.lastLog.ActualCost, 0.0, "流式 cyber 有真实 token，须计费")
	require.InDelta(t, expected.ActualCost, usageRepo.lastLog.ActualCost, 1e-12)
	require.Equal(t, 1, userRepo.deductCalls, "按真实 token 扣费，与 WS/正常请求一致")
	require.InDelta(t, expected.ActualCost, userRepo.lastAmount, 1e-12)
}

func TestRecordCyberPolicyUsageLog_NonStreamZeroTokensZeroCost(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)

	// 非流式直接拒：上游未报 token，mark token 为 0 → cost 自然为 0，仍写一条 cyber 行（可见）。
	svc.RecordCyberPolicyUsageLog(context.Background(), svc_gateway.CyberPolicyUsageInput{
		APIKey:    &svc_contracts.APIKey{ID: 2, User: &svc_contracts.User{ID: 1}},
		Account:   &svc_contracts.Account{ID: 3},
		RequestID: "rid-cyber-400",
		Model:     "gpt-5.1",
		Stream:    false,
	})

	require.Equal(t, 1, usageRepo.calls)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, 0, usageRepo.lastLog.InputTokens)
	require.Equal(t, 0, usageRepo.lastLog.OutputTokens)
	require.Zero(t, usageRepo.lastLog.TotalCost)
	require.Equal(t, svc_contracts.RequestTypeCyberBlocked, usageRepo.lastLog.RequestType)
}

func TestRecordCyberPolicyUsageLog_SkipsWhenIncomplete(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)

	acct := &svc_contracts.Account{ID: 3}
	svc.RecordCyberPolicyUsageLog(context.Background(), svc_gateway.CyberPolicyUsageInput{Account: acct, Model: "gpt-5"})                                                          // APIKey nil
	svc.RecordCyberPolicyUsageLog(context.Background(), svc_gateway.CyberPolicyUsageInput{APIKey: &svc_contracts.APIKey{ID: 2}, Account: acct, Model: "gpt-5"})                    // User nil
	svc.RecordCyberPolicyUsageLog(context.Background(), svc_gateway.CyberPolicyUsageInput{APIKey: &svc_contracts.APIKey{ID: 2, User: &svc_contracts.User{ID: 1}}, Model: "gpt-5"}) // Account nil
	svc.RecordCyberPolicyUsageLog(context.Background(), svc_gateway.CyberPolicyUsageInput{APIKey: &svc_contracts.APIKey{ID: 2, User: &svc_contracts.User{ID: 1}}, Account: acct})  // Model 空
	require.Equal(t, 0, usageRepo.calls, "APIKey/User/Account 缺失或 Model 空时跳过，不记不扣费")
}

type openAIRecordUsageUserRepoStub struct {
	svc_contracts.UserRepository

	deductCalls int
	deductErr   error
	lastAmount  float64
	lastCtxErr  error
}

func (s *openAIRecordUsageUserRepoStub) DeductBalance(ctx context.Context, id int64, amount float64) error {
	s.deductCalls++
	s.lastAmount = amount
	s.lastCtxErr = ctx.Err()
	return s.deductErr
}

func (s *openAIRecordUsageUserRepoStub) AdjustBalance(ctx context.Context, id int64, delta float64) (svc_contracts.BalanceChange, error) {
	panic("unexpected AdjustBalance call")
}

func (s *openAIRecordUsageUserRepoStub) SetBalance(ctx context.Context, id int64, value float64) (svc_contracts.BalanceChange, error) {
	panic("unexpected SetBalance call")
}

type openAIRecordUsageSubRepoStub struct {
	svc_contracts.UserSubscriptionRepository

	incrementCalls int
	incrementErr   error
	lastCtxErr     error
}

func (s *openAIRecordUsageSubRepoStub) IncrementUsage(ctx context.Context, id int64, costUSD float64) error {
	s.incrementCalls++
	s.lastCtxErr = ctx.Err()
	return s.incrementErr
}

type openAIRecordUsageAPIKeyQuotaStub struct {
	quotaCalls          int
	rateLimitCalls      int
	err                 error
	lastAmount          float64
	lastQuotaCtxErr     error
	lastRateLimitCtxErr error
}

func (s *openAIRecordUsageAPIKeyQuotaStub) UpdateQuotaUsed(ctx context.Context, apiKeyID int64, cost float64) error {
	s.quotaCalls++
	s.lastAmount = cost
	s.lastQuotaCtxErr = ctx.Err()
	return s.err
}

func (s *openAIRecordUsageAPIKeyQuotaStub) UpdateRateLimitUsage(ctx context.Context, apiKeyID int64, cost float64) error {
	s.rateLimitCalls++
	s.lastAmount = cost
	s.lastRateLimitCtxErr = ctx.Err()
	return s.err
}

type openAIUserGroupRateRepoStub struct {
	svc_contracts.UserGroupRateRepository

	rate  *float64
	err   error
	calls int
}

func (s *openAIUserGroupRateRepoStub) GetByUserAndGroup(ctx context.Context, userID, groupID int64) (*float64, error) {
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	return s.rate, nil
}

func i64p(v int64) *int64 {
	return &v
}

func newOpenAIRecordUsageServiceForTest(usageRepo svc_contracts.UsageLogRepository, userRepo svc_contracts.UserRepository, subRepo svc_contracts.UserSubscriptionRepository, rateRepo svc_contracts.UserGroupRateRepository) *svc_gateway.OpenAIGatewayService {
	cfg := &config.Config{}
	cfg.Default.RateMultiplier = 1.1
	svc := svc_gateway.NewOpenAIGatewayService(
		nil,
		usageRepo,
		nil,
		userRepo,
		subRepo,
		rateRepo,
		nil,
		cfg,
		nil,
		nil,
		svc_orchestration.NewBillingService(cfg, nil),
		nil,
		&svc_entitlement.BillingCacheService{},
		nil,
		&svc_contracts.DeferredService{},
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil, // userPlatformQuotaRepo
	)
	svc.UserGroupRateResolver = svc_gateway.NewUserGroupRateResolver(
		rateRepo,
		nil,
		svc_gateway.ResolveUserGroupRateCacheTTL(cfg),
		nil,
		"service.openai_gateway.test",
	)
	return svc
}

func openAIRecordUsageAPIKeyWithGroup(svc *svc_gateway.OpenAIGatewayService, id int64, groupLongContext bool) *svc_contracts.APIKey {
	svc.InternalResolver = svc_gateway.NewModelPricingResolver(nil, svc.InternalBillingService)
	return &svc_contracts.APIKey{
		ID: id,
		Group: &svc_contracts.Group{
			ID:                        1,
			LongContextPricingEnabled: groupLongContext,
		},
	}
}

func newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo svc_contracts.UsageLogRepository, billingRepo svc_contracts.UsageBillingRepository, userRepo svc_contracts.UserRepository, subRepo svc_contracts.UserSubscriptionRepository, rateRepo svc_contracts.UserGroupRateRepository) *svc_gateway.OpenAIGatewayService {
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, rateRepo)
	svc.UsageBillingRepo = billingRepo
	return svc
}

func expectedOpenAICost(t *testing.T, svc *svc_gateway.OpenAIGatewayService, model string, usage svc_gateway.OpenAIUsage, multiplier float64) *svc_contracts.CostBreakdown {
	t.Helper()

	cost, err := svc.InternalBillingService.CalculateCost(model, svc_gateway.UsageTokens{
		InputTokens:         max(usage.InputTokens-usage.CacheReadInputTokens-usage.CacheCreationInputTokens, 0),
		OutputTokens:        usage.OutputTokens,
		CacheCreationTokens: usage.CacheCreationInputTokens,
		CacheReadTokens:     usage.CacheReadInputTokens,
	}, multiplier)
	require.NoError(t, err)
	return cost
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func TestOpenAIGatewayServiceRecordUsage_ZeroUsageStillWritesUsageLog(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	billingRepo := &openAIRecordUsageBillingRepoStub{result: &svc_entitlement.UsageBillingApplyResult{Applied: true}}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	quotaSvc := &openAIRecordUsageAPIKeyQuotaStub{}
	svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_zero_usage",
			Usage:     svc_gateway.OpenAIUsage{},
			Model:     "gpt-5.1",
			Duration:  time.Second,
		},
		APIKey:        &svc_contracts.APIKey{ID: 1000, Quota: 100, Group: &svc_contracts.Group{RateMultiplier: 1}},
		User:          &svc_contracts.User{ID: 2000},
		Account:       &svc_contracts.Account{ID: 3000, Type: svc_contracts.AccountTypeAPIKey},
		APIKeyService: quotaSvc,
	})

	require.NoError(t, err)
	require.Equal(t, 1, billingRepo.calls)
	require.Equal(t, 1, usageRepo.calls)
	require.Equal(t, 0, userRepo.deductCalls)
	require.Equal(t, 0, subRepo.incrementCalls)
	require.Equal(t, 0, quotaSvc.quotaCalls)
	require.Equal(t, 0, quotaSvc.rateLimitCalls)

	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "resp_zero_usage", usageRepo.lastLog.RequestID)
	require.Zero(t, usageRepo.lastLog.InputTokens)
	require.Zero(t, usageRepo.lastLog.OutputTokens)
	require.Zero(t, usageRepo.lastLog.CacheCreationTokens)
	require.Zero(t, usageRepo.lastLog.CacheReadTokens)
	require.Zero(t, usageRepo.lastLog.ImageOutputTokens)
	require.Zero(t, usageRepo.lastLog.ImageCount)
	require.Zero(t, usageRepo.lastLog.InputCost)
	require.Zero(t, usageRepo.lastLog.OutputCost)
	require.Zero(t, usageRepo.lastLog.TotalCost)
	require.Zero(t, usageRepo.lastLog.ActualCost)

	require.NotNil(t, billingRepo.lastCmd)
	require.Zero(t, billingRepo.lastCmd.BalanceCost)
	require.Zero(t, billingRepo.lastCmd.SubscriptionCost)
	require.Zero(t, billingRepo.lastCmd.APIKeyQuotaCost)
	require.Zero(t, billingRepo.lastCmd.APIKeyRateLimitCost)
	require.Zero(t, billingRepo.lastCmd.AccountQuotaCost)
}

func TestOpenAIGatewayServiceRecordUsage_MissingPricingRecordsZeroCostUsageLog(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	billingRepo := &openAIRecordUsageBillingRepoStub{result: &svc_entitlement.UsageBillingApplyResult{Applied: true}}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	quotaSvc := &openAIRecordUsageAPIKeyQuotaStub{}
	svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_missing_pricing",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  1200,
				OutputTokens: 300,
			},
			Model:    "pricing-missing-test-model",
			Duration: time.Second,
		},
		APIKey:        &svc_contracts.APIKey{ID: 1002, Quota: 100, Group: &svc_contracts.Group{RateMultiplier: 1}},
		User:          &svc_contracts.User{ID: 2002},
		Account:       &svc_contracts.Account{ID: 3002, Type: svc_contracts.AccountTypeAPIKey},
		APIKeyService: quotaSvc,
	})

	require.NoError(t, err)
	require.Equal(t, 1, billingRepo.calls)
	require.Equal(t, 1, usageRepo.calls)
	require.Equal(t, 0, userRepo.deductCalls)
	require.Equal(t, 0, subRepo.incrementCalls)
	require.Equal(t, 0, quotaSvc.quotaCalls)
	require.Equal(t, 0, quotaSvc.rateLimitCalls)

	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "resp_missing_pricing", usageRepo.lastLog.RequestID)
	require.Equal(t, "pricing-missing-test-model", usageRepo.lastLog.Model)
	require.Equal(t, "pricing-missing-test-model", usageRepo.lastLog.RequestedModel)
	require.Equal(t, 1200, usageRepo.lastLog.InputTokens)
	require.Equal(t, 300, usageRepo.lastLog.OutputTokens)
	require.Zero(t, usageRepo.lastLog.TotalCost)
	require.Zero(t, usageRepo.lastLog.ActualCost)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_contracts.BillingModeToken), *usageRepo.lastLog.BillingMode)

	require.NotNil(t, billingRepo.lastCmd)
	require.Zero(t, billingRepo.lastCmd.BalanceCost)
	require.Zero(t, billingRepo.lastCmd.SubscriptionCost)
	require.Zero(t, billingRepo.lastCmd.APIKeyQuotaCost)
	require.Zero(t, billingRepo.lastCmd.APIKeyRateLimitCost)
	require.Zero(t, billingRepo.lastCmd.AccountQuotaCost)
}

func TestOpenAIGatewayServiceRecordUsage_UsesUserSpecificGroupRate(t *testing.T) {
	groupID := int64(11)
	groupRate := 1.4
	userRate := 1.8
	usage := svc_gateway.OpenAIUsage{InputTokens: 15, OutputTokens: 4, CacheReadInputTokens: 3}

	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	rateRepo := &openAIUserGroupRateRepoStub{rate: &userRate}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, rateRepo)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_user_group_rate",
			Usage:     usage,
			Model:     "gpt-5.1",
			Duration:  time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      1001,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:             groupID,
				RateMultiplier: groupRate,
			},
		},
		User:    &svc_contracts.User{ID: 2001},
		Account: &svc_contracts.Account{ID: 3001},
	})

	require.NoError(t, err)
	require.Equal(t, 1, rateRepo.calls)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, userRate, usageRepo.lastLog.RateMultiplier)
	require.Equal(t, 12, usageRepo.lastLog.InputTokens)
	require.Equal(t, 3, usageRepo.lastLog.CacheReadTokens)

	expected := expectedOpenAICost(t, svc, "gpt-5.1", usage, userRate)
	require.InDelta(t, expected.ActualCost, usageRepo.lastLog.ActualCost, 1e-12)
	require.InDelta(t, expected.ActualCost, userRepo.lastAmount, 1e-12)
	require.Equal(t, 1, userRepo.deductCalls)
}

func TestOpenAIGatewayServiceRecordUsage_PeakRateAffectsTokenModeImageOutputTokens(t *testing.T) {
	groupID := int64(14)
	groupRate := 1.0
	usage := svc_gateway.OpenAIUsage{
		InputTokens:       1000,
		OutputTokens:      600,
		ImageOutputTokens: 100,
	}

	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	svc.InternalResolver = newOpenAITokenImageChannelPricingResolverForTest(t, groupID, "gpt-5.1")

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:  "resp_peak_image_tokens",
			Usage:      usage,
			Model:      "gpt-5.1",
			Duration:   time.Second,
			ImageCount: 1,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      1004,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:                 groupID,
				RateMultiplier:     groupRate,
				SubscriptionType:   "subscription",
				PeakRateEnabled:    true,
				PeakStart:          "00:00",
				PeakEnd:            "23:59",
				PeakRateMultiplier: 3.0,
			},
		},
		User:    &svc_contracts.User{ID: 2004},
		Account: &svc_contracts.Account{ID: 3004},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, 3.0, usageRepo.lastLog.RateMultiplier)
	require.Equal(t, usage.ImageOutputTokens, usageRepo.lastLog.ImageOutputTokens)

	expected, err := svc.InternalBillingService.CalculateCostUnified(svc_gateway.CostInput{
		Ctx:     context.Background(),
		Model:   "gpt-5.1",
		GroupID: i64p(groupID),
		Tokens: svc_gateway.UsageTokens{
			InputTokens:       usage.InputTokens,
			OutputTokens:      usage.OutputTokens,
			ImageOutputTokens: usage.ImageOutputTokens,
		},
		RateMultiplier: 1.0,
		Resolver:       svc.InternalResolver,
	})
	require.NoError(t, err)
	expectedActual := expected.TotalCost * 3.0

	require.InDelta(t, expected.TotalCost, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, expected.ImageOutputCost, usageRepo.lastLog.ImageOutputCost, 1e-12)
	require.InDelta(t, expectedActual, usageRepo.lastLog.ActualCost, 1e-12)
	require.InDelta(t, expectedActual, userRepo.lastAmount, 1e-12)
}

func TestOpenAIGatewayServiceRecordUsage_TimePricingUsesPricingAt(t *testing.T) {
	groupID := int64(16)
	requestStart := time.Date(2024, time.January, 2, 2, 0, 0, 0, time.UTC) // 上海 10:00
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, &openAIRecordUsageSubRepoStub{}, nil)
	svc.InternalResolver = newOpenAITokenImageChannelPricingResolverWithTimeForTest(t, groupID, "gpt-5.1", &svc_orchestration.ChannelTimePricing{
		Timezone: "Asia/Shanghai",
		Periods:  []svc_orchestration.ChannelTimePricingPeriod{{StartTime: "09:00", EndTime: "12:00", Multiplier: 2}},
	})

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "openai_time_pricing_request_start",
			Model:     "gpt-5.1",
			Usage:     svc_gateway.OpenAIUsage{InputTokens: 1000, OutputTokens: 500},
		},
		APIKey: &svc_contracts.APIKey{ID: 1006, GroupID: i64p(groupID), Group: &svc_contracts.Group{
			ID: groupID, RateMultiplier: 0.8, SubscriptionType: svc_administration.SubscriptionTypeSubscription,
		}},
		User:      &svc_contracts.User{ID: 2006},
		Account:   &svc_contracts.Account{ID: 3006},
		PricingAt: requestStart,
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	baseCost := 1000*3e-6 + 500*15e-6
	require.InDelta(t, baseCost*2, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, baseCost*2*0.8, usageRepo.lastLog.ActualCost, 1e-12)
	require.InDelta(t, 0.8, usageRepo.lastLog.RateMultiplier, 1e-12)
}

func TestOpenAIGatewayServiceRecordUsage_TimePricingUsesExplicitPricingAt(t *testing.T) {
	groupID := int64(17)
	pricingAt := time.Date(2024, time.January, 2, 0, 0, 0, 0, time.UTC) // 上海 08:00
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, &openAIRecordUsageSubRepoStub{}, nil)
	svc.InternalResolver = newOpenAITokenImageChannelPricingResolverWithTimeForTest(t, groupID, "gpt-5.1", &svc_orchestration.ChannelTimePricing{
		Timezone: "Asia/Shanghai",
		Periods:  []svc_orchestration.ChannelTimePricingPeriod{{StartTime: "09:00", EndTime: "12:00", Multiplier: 2}},
	})

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "openai_time_pricing_explicit",
			Model:     "gpt-5.1",
			Usage:     svc_gateway.OpenAIUsage{InputTokens: 1000, OutputTokens: 500},
		},
		APIKey: &svc_contracts.APIKey{ID: 1007, GroupID: i64p(groupID), Group: &svc_contracts.Group{
			ID: groupID, RateMultiplier: 0.8, SubscriptionType: svc_administration.SubscriptionTypeSubscription,
		}},
		User:      &svc_contracts.User{ID: 2007},
		Account:   &svc_contracts.Account{ID: 3007},
		PricingAt: pricingAt,
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	baseCost := 1000*3e-6 + 500*15e-6
	require.InDelta(t, baseCost, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, baseCost*0.8, usageRepo.lastLog.ActualCost, 1e-12)
	require.InDelta(t, 0.8, usageRepo.lastLog.RateMultiplier, 1e-12)
}

func TestOpenAIGatewayServiceRecordUsage_DeepSeekAccountStatsUsesRequestPricingAtAndUpstreamModel(t *testing.T) {
	for _, model := range []struct {
		name        string
		offPeakCost float64
	}{
		{"deepseek-v4-flash", 1000*1.5e-7 + 500*6e-7 + 1000*3e-9},
		{"deepseek-v4-pro", 1000*6.6e-7 + 500*1.98e-6 + 1000*2.2e-8},
	} {
		for _, slot := range []struct {
			name       string
			pricingAt  time.Time
			multiplier float64
		}{
			{"peak", time.Date(2026, time.August, 24, 2, 0, 0, 0, time.UTC), 2},
			{"off_peak", time.Date(2026, time.August, 24, 12, 0, 0, 0, time.UTC), 1},
		} {
			t.Run(model.name+"/"+slot.name, func(t *testing.T) {
				usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
				userRepo := &openAIRecordUsageUserRepoStub{}
				svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, &openAIRecordUsageSubRepoStub{}, nil)
				groupID := int64(18)
				cache := newEmptyChannelCache()
				cache.channelByGroupID[groupID] = &svc_gateway.Channel{ID: 1, Status: svc_contracts.StatusActive}
				cache.groupPlatform[groupID] = svc_contracts.PlatformDeepseek
				cache.loadedAt = time.Now()
				svc.InternalChannelService = &svc_contracts.ChannelService{}
				svc.InternalChannelService = seedChannelService(svc.InternalChannelService, cache)
				svc.InternalResolver = svc_gateway.NewModelPricingResolver(svc.InternalChannelService, svc.InternalBillingService)
				alias := "customer-chat"
				inputPrice, outputPrice, cachePrice := 1e-6, 2e-6, 1e-7
				group := &svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformDeepseek, RateMultiplier: 0.8,
					ModelPricing: []svc_contracts.ChannelModelPricing{{
						Models: []string{alias}, BillingMode: svc_contracts.BillingModeToken,
						InputPrice: &inputPrice, OutputPrice: &outputPrice, CacheReadPrice: &cachePrice,
					}},
				}
				err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
					Result: &svc_gateway.OpenAIForwardResult{
						RequestID: "openai_deepseek_account_stats_" + model.name + "_" + slot.name,
						Model:     alias, BillingModel: alias, UpstreamModel: model.name,
						Usage: svc_gateway.OpenAIUsage{InputTokens: 2000, OutputTokens: 500, CacheReadInputTokens: 1000},
					},
					APIKey: &svc_contracts.APIKey{ID: 1008, GroupID: &groupID, Group: group},
					User:   &svc_contracts.User{ID: 2008}, Account: &svc_contracts.Account{ID: 3008, Platform: svc_contracts.PlatformDeepseek},
					PricingAt:          slot.pricingAt,
					ChannelUsageFields: svc_gateway.ChannelUsageFields{OriginalModel: alias, BillingModelSource: svc_gateway.BillingModelSourceRequested},
				})
				require.NoError(t, err)
				require.NotNil(t, usageRepo.lastLog)
				log := usageRepo.lastLog
				require.Equal(t, alias, log.RequestedModel)
				require.NotNil(t, log.UpstreamModel)
				require.Equal(t, model.name, *log.UpstreamModel)
				require.WithinDuration(t, time.Now(), log.CreatedAt, time.Minute)
				require.False(t, log.CreatedAt.Equal(slot.pricingAt), "request pricing time must differ from record creation")
				customerTotal := 1000*inputPrice + 500*outputPrice + 1000*cachePrice
				require.InDelta(t, customerTotal, log.TotalCost, 1e-12)
				require.InDelta(t, customerTotal*0.8, log.ActualCost, 1e-12)
				require.Equal(t, 1, userRepo.deductCalls)
				require.InDelta(t, customerTotal*0.8, userRepo.lastAmount, 1e-12)
				require.NotNil(t, log.AccountStatsCost)
				require.InDelta(t, model.offPeakCost*slot.multiplier, *log.AccountStatsCost, 1e-12,
					"account cost must use the upstream model and historical PricingAt")
			})
		}
	}
}

func TestOpenAIGatewayServiceRecordUsage_IncludesEndpointMetadata(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	rateRepo := &openAIUserGroupRateRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, rateRepo)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_endpoint_metadata",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  8,
				OutputTokens: 2,
			},
			Model:    "gpt-5.1",
			Duration: time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:    1002,
			Group: &svc_contracts.Group{RateMultiplier: 1},
		},
		User:             &svc_contracts.User{ID: 2002},
		Account:          &svc_contracts.Account{ID: 3002},
		InboundEndpoint:  " /v1/chat/completions ",
		UpstreamEndpoint: " /v1/responses ",
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.NotNil(t, usageRepo.lastLog.InboundEndpoint)
	require.Equal(t, "/v1/chat/completions", *usageRepo.lastLog.InboundEndpoint)
	require.NotNil(t, usageRepo.lastLog.UpstreamEndpoint)
	require.Equal(t, "/v1/responses", *usageRepo.lastLog.UpstreamEndpoint)
}

func TestOpenAIGatewayServiceRecordUsage_FallsBackToGroupDefaultRateOnResolverError(t *testing.T) {
	groupID := int64(12)
	groupRate := 1.6
	usage := svc_gateway.OpenAIUsage{InputTokens: 10, OutputTokens: 5, CacheReadInputTokens: 2}

	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	rateRepo := &openAIUserGroupRateRepoStub{err: errors.New("db unavailable")}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, rateRepo)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_group_default_on_error",
			Usage:     usage,
			Model:     "gpt-5.1",
			Duration:  time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      1002,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:             groupID,
				RateMultiplier: groupRate,
			},
		},
		User:    &svc_contracts.User{ID: 2002},
		Account: &svc_contracts.Account{ID: 3002},
	})

	require.NoError(t, err)
	require.Equal(t, 1, rateRepo.calls)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, groupRate, usageRepo.lastLog.RateMultiplier)

	expected := expectedOpenAICost(t, svc, "gpt-5.1", usage, groupRate)
	require.InDelta(t, expected.ActualCost, userRepo.lastAmount, 1e-12)
}

func TestOpenAIGatewayServiceRecordUsage_FallsBackToGroupDefaultRateWhenResolverMissing(t *testing.T) {
	groupID := int64(13)
	groupRate := 1.25
	usage := svc_gateway.OpenAIUsage{InputTokens: 9, OutputTokens: 4, CacheReadInputTokens: 1}

	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	svc.UserGroupRateResolver = nil

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_group_default_nil_resolver",
			Usage:     usage,
			Model:     "gpt-5.1",
			Duration:  time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      1003,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:             groupID,
				RateMultiplier: groupRate,
			},
		},
		User:    &svc_contracts.User{ID: 2003},
		Account: &svc_contracts.Account{ID: 3003},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, groupRate, usageRepo.lastLog.RateMultiplier)
}

func TestOpenAIGatewayServiceRecordUsage_DuplicateUsageLogSkipsBilling(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: false}
	billingRepo := &openAIRecordUsageBillingRepoStub{result: &svc_entitlement.UsageBillingApplyResult{Applied: false}}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_duplicate",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  8,
				OutputTokens: 4,
			},
			Model:    "gpt-5.1",
			Duration: time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 1004},
		User:    &svc_contracts.User{ID: 2004},
		Account: &svc_contracts.Account{ID: 3004},
	})

	require.NoError(t, err)
	require.Equal(t, 1, billingRepo.calls)
	require.Equal(t, 1, usageRepo.calls)
	require.Equal(t, 0, userRepo.deductCalls)
	require.Equal(t, 0, subRepo.incrementCalls)
}

func TestOpenAIGatewayServiceRecordUsage_DuplicateBillingKeySkipsBillingWithRepo(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: false}
	billingRepo := &openAIRecordUsageBillingRepoStub{result: &svc_entitlement.UsageBillingApplyResult{Applied: false}}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	quotaSvc := &openAIRecordUsageAPIKeyQuotaStub{}
	svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_duplicate_billing_key",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  8,
				OutputTokens: 4,
			},
			Model:    "gpt-5.1",
			Duration: time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:    10045,
			Quota: 100,
		},
		User:          &svc_contracts.User{ID: 20045},
		Account:       &svc_contracts.Account{ID: 30045},
		APIKeyService: quotaSvc,
	})

	require.NoError(t, err)
	require.Equal(t, 1, billingRepo.calls)
	require.Equal(t, 1, usageRepo.calls)
	require.Equal(t, 0, userRepo.deductCalls)
	require.Equal(t, 0, subRepo.incrementCalls)
	require.Equal(t, 0, quotaSvc.quotaCalls)
}

func TestOpenAIGatewayServiceRecordUsage_BillsWhenUsageLogCreateReturnsError(t *testing.T) {
	usage := svc_gateway.OpenAIUsage{InputTokens: 8, OutputTokens: 4}
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: false, err: errors.New("usage log batch state uncertain")}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_usage_log_error",
			Usage:     usage,
			Model:     "gpt-5.1",
			Duration:  time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10041},
		User:    &svc_contracts.User{ID: 20041},
		Account: &svc_contracts.Account{ID: 30041},
	})

	require.NoError(t, err)
	require.Equal(t, 1, usageRepo.calls)
	require.Equal(t, 1, userRepo.deductCalls)
	require.Equal(t, 0, subRepo.incrementCalls)
}

func TestOpenAIGatewayServiceRecordUsage_UsageLogWriteErrorDoesNotSkipBilling(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: false, err: svc_reporting.MarkUsageLogCreateNotPersisted(context.Canceled)}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	quotaSvc := &openAIRecordUsageAPIKeyQuotaStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_not_persisted",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  8,
				OutputTokens: 4,
			},
			Model:    "gpt-5.1",
			Duration: time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:    10043,
			Quota: 100,
		},
		User:          &svc_contracts.User{ID: 20043},
		Account:       &svc_contracts.Account{ID: 30043},
		APIKeyService: quotaSvc,
	})

	require.NoError(t, err)
	require.Equal(t, 1, usageRepo.calls)
	require.Equal(t, 1, userRepo.deductCalls)
	require.Equal(t, 0, subRepo.incrementCalls)
	require.Equal(t, 1, quotaSvc.quotaCalls)
}

func TestOpenAIGatewayServiceRecordUsage_BillingUsesDetachedContext(t *testing.T) {
	usage := svc_gateway.OpenAIUsage{InputTokens: 10, OutputTokens: 6, CacheReadInputTokens: 2}
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: false, err: context.DeadlineExceeded}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	quotaSvc := &openAIRecordUsageAPIKeyQuotaStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)

	reqCtx, cancel := context.WithCancel(context.Background())
	cancel()

	err := svc.RecordUsage(reqCtx, &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_detached_billing_ctx",
			Usage:     usage,
			Model:     "gpt-5.1",
			Duration:  time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:    10042,
			Quota: 100,
		},
		User:          &svc_contracts.User{ID: 20042},
		Account:       &svc_contracts.Account{ID: 30042},
		APIKeyService: quotaSvc,
	})

	require.NoError(t, err)
	require.Equal(t, 1, userRepo.deductCalls)
	require.NoError(t, userRepo.lastCtxErr)
	require.Equal(t, 1, quotaSvc.quotaCalls)
	require.NoError(t, quotaSvc.lastQuotaCtxErr)
}

func TestOpenAIGatewayServiceRecordUsage_BillingRepoUsesDetachedContext(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{}
	billingRepo := &openAIRecordUsageBillingRepoStub{result: &svc_entitlement.UsageBillingApplyResult{Applied: true}}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, userRepo, subRepo, nil)

	reqCtx, cancel := context.WithCancel(context.Background())
	cancel()

	err := svc.RecordUsage(reqCtx, &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_detached_billing_repo_ctx",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  8,
				OutputTokens: 4,
			},
			Model:    "gpt-5.1",
			Duration: time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10046},
		User:    &svc_contracts.User{ID: 20046},
		Account: &svc_contracts.Account{ID: 30046},
	})

	require.NoError(t, err)
	require.Equal(t, 1, billingRepo.calls)
	require.NoError(t, billingRepo.lastCtxErr)
	require.Equal(t, 1, usageRepo.calls)
	require.NoError(t, usageRepo.lastCtxErr)
}

func TestOpenAIGatewayServiceRecordUsage_BillingFingerprintIncludesRequestPayloadHash(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{}
	billingRepo := &openAIRecordUsageBillingRepoStub{result: &svc_entitlement.UsageBillingApplyResult{Applied: true}}
	svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)

	payloadHash := svc_reporting.HashUsageRequestPayload([]byte(`{"model":"gpt-5","input":"hello"}`))
	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "openai_payload_hash",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  10,
				OutputTokens: 6,
			},
			Model:    "gpt-5",
			Duration: time.Second,
		},
		APIKey:             &svc_contracts.APIKey{ID: 501, Quota: 100},
		User:               &svc_contracts.User{ID: 601},
		Account:            &svc_contracts.Account{ID: 701},
		RequestPayloadHash: payloadHash,
	})
	require.NoError(t, err)
	require.NotNil(t, billingRepo.lastCmd)
	require.Equal(t, payloadHash, billingRepo.lastCmd.RequestPayloadHash)
}

func TestOpenAIGatewayServiceRecordUsage_UsesFallbackRequestIDForBillingAndUsageLog(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{}
	billingRepo := &openAIRecordUsageBillingRepoStub{result: &svc_entitlement.UsageBillingApplyResult{Applied: true}}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, userRepo, subRepo, nil)

	ctx := context.WithValue(context.Background(), ctxkey.RequestID, "req-local-fallback")
	err := svc.RecordUsage(ctx, &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  8,
				OutputTokens: 4,
			},
			Model:    "gpt-5.1",
			Duration: time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10047},
		User:    &svc_contracts.User{ID: 20047},
		Account: &svc_contracts.Account{ID: 30047},
	})

	require.NoError(t, err)
	require.NotNil(t, billingRepo.lastCmd)
	require.Equal(t, "local:req-local-fallback", billingRepo.lastCmd.RequestID)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "local:req-local-fallback", usageRepo.lastLog.RequestID)
}

func TestOpenAIGatewayServiceRecordUsage_PrefersClientRequestIDOverUpstreamRequestID(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{}
	billingRepo := &openAIRecordUsageBillingRepoStub{result: &svc_entitlement.UsageBillingApplyResult{Applied: true}}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, userRepo, subRepo, nil)

	ctx := context.WithValue(context.Background(), ctxkey.ClientRequestID, "openai-client-stable-123")
	err := svc.RecordUsage(ctx, &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "upstream-openai-volatile-456",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  8,
				OutputTokens: 4,
			},
			Model:    "gpt-5.1",
			Duration: time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10049},
		User:    &svc_contracts.User{ID: 20049},
		Account: &svc_contracts.Account{ID: 30049},
	})

	require.NoError(t, err)
	require.NotNil(t, billingRepo.lastCmd)
	require.Equal(t, "client:openai-client-stable-123", billingRepo.lastCmd.RequestID)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "client:openai-client-stable-123", usageRepo.lastLog.RequestID)
}

func TestOpenAIGatewayServiceRecordUsage_WSModePrefersUpstreamRequestIDOverClientRequestID(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{}
	billingRepo := &openAIRecordUsageBillingRepoStub{result: &svc_entitlement.UsageBillingApplyResult{Applied: true}}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, userRepo, subRepo, nil)

	ctx := context.WithValue(context.Background(), ctxkey.ClientRequestID, "openai-ws-connection-123")
	err := svc.RecordUsage(ctx, &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:    "resp_openai_ws_turn_456",
			OpenAIWSMode: true,
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  8,
				OutputTokens: 4,
			},
			Model:    "gpt-5.1",
			Duration: time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10050},
		User:    &svc_contracts.User{ID: 20050},
		Account: &svc_contracts.Account{ID: 30050},
	})

	require.NoError(t, err)
	require.NotNil(t, billingRepo.lastCmd)
	require.Equal(t, "resp_openai_ws_turn_456", billingRepo.lastCmd.RequestID)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "resp_openai_ws_turn_456", usageRepo.lastLog.RequestID)
}

func TestOpenAIGatewayServiceRecordUsage_GeneratesRequestIDWhenAllSourcesMissing(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{}
	billingRepo := &openAIRecordUsageBillingRepoStub{result: &svc_entitlement.UsageBillingApplyResult{Applied: true}}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  8,
				OutputTokens: 4,
			},
			Model:    "gpt-5.1",
			Duration: time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10050},
		User:    &svc_contracts.User{ID: 20050},
		Account: &svc_contracts.Account{ID: 30050},
	})

	require.NoError(t, err)
	require.NotNil(t, billingRepo.lastCmd)
	require.True(t, strings.HasPrefix(billingRepo.lastCmd.RequestID, "generated:"))
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, billingRepo.lastCmd.RequestID, usageRepo.lastLog.RequestID)
}

func TestOpenAIGatewayServiceRecordUsage_BillingErrorWritesUnsettledUsageLog(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{}
	billingErr := errors.New("billing tx failed")
	billingRepo := &openAIRecordUsageBillingRepoStub{err: billingErr}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_billing_fail",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  8,
				OutputTokens: 4,
			},
			Model:    "gpt-5.1",
			Duration: time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10048},
		User:    &svc_contracts.User{ID: 20048},
		Account: &svc_contracts.Account{ID: 30048},
	})

	require.ErrorIs(t, err, billingErr)
	require.Equal(t, 1, billingRepo.calls)
	require.Equal(t, 1, usageRepo.calls)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, 8, usageRepo.lastLog.InputTokens)
	require.Equal(t, 4, usageRepo.lastLog.OutputTokens)
	require.Greater(t, usageRepo.lastLog.InputCost, 0.0)
	require.Greater(t, usageRepo.lastLog.OutputCost, 0.0)
	require.Greater(t, usageRepo.lastLog.TotalCost, 0.0)
	require.Zero(t, usageRepo.lastLog.ActualCost)
}

func TestOpenAIGatewayServiceRecordUsage_UpdatesAPIKeyQuotaWhenConfigured(t *testing.T) {
	usage := svc_gateway.OpenAIUsage{InputTokens: 10, OutputTokens: 6, CacheReadInputTokens: 2}
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	quotaSvc := &openAIRecordUsageAPIKeyQuotaStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_quota_update",
			Usage:     usage,
			Model:     "gpt-5.1",
			Duration:  time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:    1005,
			Quota: 100,
		},
		User:          &svc_contracts.User{ID: 2005},
		Account:       &svc_contracts.Account{ID: 3005},
		APIKeyService: quotaSvc,
	})

	require.NoError(t, err)
	require.Equal(t, 1, quotaSvc.quotaCalls)
	require.Equal(t, 0, quotaSvc.rateLimitCalls)
	expected := expectedOpenAICost(t, svc, "gpt-5.1", usage, 1.1)
	require.InDelta(t, expected.ActualCost, quotaSvc.lastAmount, 1e-12)
}

func TestOpenAIGatewayServiceRecordUsage_ClampsActualInputTokensToZero(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_clamp_actual_input",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:          2,
				OutputTokens:         1,
				CacheReadInputTokens: 5,
			},
			Model:    "gpt-5.1",
			Duration: time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 1006},
		User:    &svc_contracts.User{ID: 2006},
		Account: &svc_contracts.Account{ID: 3006},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, 0, usageRepo.lastLog.InputTokens)
}

func TestOpenAIGatewayServiceRecordUsage_GPT56SeparatesCacheWriteForBillingAndStats(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	svc.InternalBillingService = svc_orchestration.NewBillingService(svc.Cfg, newStubPricingServiceFromMap(map[string]*svc_orchestration.LiteLLMModelPricing{
		"gpt-5.6-sol": {
			InputCostPerToken:       5e-6,
			OutputCostPerToken:      30e-6,
			CacheReadInputTokenCost: 0.5e-6,
		},
	}))

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_gpt56_cache_write",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:              1000,
				OutputTokens:             50,
				CacheCreationInputTokens: 200,
				CacheReadInputTokens:     100,
			},
			Model:    "gpt-5.6-sol",
			Duration: time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 1056},
		User:    &svc_contracts.User{ID: 2056},
		Account: &svc_contracts.Account{ID: 3056},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, 700, usageRepo.lastLog.InputTokens)
	require.Equal(t, 200, usageRepo.lastLog.CacheCreationTokens)
	require.Equal(t, 100, usageRepo.lastLog.CacheReadTokens)
	require.Equal(t, 1050, usageRepo.lastLog.TotalTokens())
	require.InDelta(t, 700*5e-6, usageRepo.lastLog.InputCost, 1e-12)
	require.InDelta(t, 200*6.25e-6, usageRepo.lastLog.CacheCreationCost, 1e-12)
	require.InDelta(t, 100*0.5e-6, usageRepo.lastLog.CacheReadCost, 1e-12)
	require.InDelta(t, 50*30e-6, usageRepo.lastLog.OutputCost, 1e-12)
	require.InDelta(t, usageRepo.lastLog.TotalCost*1.1, usageRepo.lastLog.ActualCost, 1e-12)
}

func TestOpenAIGatewayServiceRecordUsage_Gpt54LongContextBillingDisabledWhenGroupAndAccountOff(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_gpt54_long_context",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  300000,
				OutputTokens: 2000,
			},
			Model:    "gpt-5.4-2026-03-05",
			Duration: time.Second,
		},
		APIKey:  openAIRecordUsageAPIKeyWithGroup(svc, 1014, false),
		User:    &svc_contracts.User{ID: 2014},
		Account: &svc_contracts.Account{ID: 3014, Platform: svc_contracts.PlatformOpenAI},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)

	expectedInput := 300000 * 2.5e-6
	expectedOutput := 2000 * 15e-6
	require.InDelta(t, expectedInput, usageRepo.lastLog.InputCost, 1e-10)
	require.InDelta(t, expectedOutput, usageRepo.lastLog.OutputCost, 1e-10)
	require.InDelta(t, expectedInput+expectedOutput, usageRepo.lastLog.TotalCost, 1e-10)
	require.InDelta(t, (expectedInput+expectedOutput)*1.1, usageRepo.lastLog.ActualCost, 1e-10)
	require.False(t, usageRepo.lastLog.LongContextBillingApplied)
	require.Equal(t, 1, userRepo.deductCalls)
}

// swapInOpenAILadderCatalog 给测试服务换上带 above_272k 阶梯字段的目录：
// 静态兜底价已不带阶梯，长上下文相关测试需要目录数据。
func swapInOpenAILadderCatalog(t *testing.T, svc *svc_gateway.OpenAIGatewayService) {
	t.Helper()
	cfg := &config.Config{}
	cfg.Default.RateMultiplier = 1.1
	svc.InternalBillingService = svc_orchestration.NewBillingService(cfg, newStubPricingServiceFromJSON(t, openAILadderCatalogJSON))
}

func TestOpenAIGatewayServiceRecordUsage_Gpt54LongContextBillingEnabledPerAccount(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	swapInOpenAILadderCatalog(t, svc)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_gpt54_long_context_disabled",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  300000,
				OutputTokens: 2000,
			},
			Model:    "gpt-5.4-2026-03-05",
			Duration: time.Second,
		},
		APIKey: openAIRecordUsageAPIKeyWithGroup(svc, 1015, true),
		User:   &svc_contracts.User{ID: 2015},
		Account: &svc_contracts.Account{
			ID:       3015,
			Platform: svc_contracts.PlatformOpenAI,
			Extra:    map[string]any{"openai_long_context_billing_enabled": true},
		},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)

	expectedInput := 300000 * 2.5e-6 * 2.0
	expectedOutput := 2000 * 15e-6 * 1.5
	require.InDelta(t, expectedInput, usageRepo.lastLog.InputCost, 1e-10)
	require.InDelta(t, expectedOutput, usageRepo.lastLog.OutputCost, 1e-10)
	require.InDelta(t, expectedInput+expectedOutput, usageRepo.lastLog.TotalCost, 1e-10)
	require.InDelta(t, (expectedInput+expectedOutput)*1.1, usageRepo.lastLog.ActualCost, 1e-10)
	require.True(t, usageRepo.lastLog.LongContextBillingApplied)
}

func TestOpenAIGatewayServiceRecordUsage_GroupOrAccountLongContextAllows(t *testing.T) {
	tokens := svc_gateway.OpenAIUsage{InputTokens: 300000, OutputTokens: 2000}
	baseInput := 300000 * 2.5e-6
	baseOutput := 2000 * 15e-6

	t.Run("group on account off", func(t *testing.T) {
		usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
		svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
		swapInOpenAILadderCatalog(t, svc)
		err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
			Result:  &svc_gateway.OpenAIForwardResult{RequestID: "resp_and_off", Usage: tokens, Model: "gpt-5.4-2026-03-05", Duration: time.Second},
			APIKey:  openAIRecordUsageAPIKeyWithGroup(svc, 1020, true),
			User:    &svc_contracts.User{ID: 2020},
			Account: &svc_contracts.Account{ID: 3020, Platform: svc_contracts.PlatformOpenAI},
		})
		require.NoError(t, err)
		require.True(t, usageRepo.lastLog.LongContextBillingApplied)
		require.InDelta(t, baseInput*2, usageRepo.lastLog.InputCost, 1e-10)
		require.InDelta(t, baseOutput*1.5, usageRepo.lastLog.OutputCost, 1e-10)
	})

	t.Run("group off account on", func(t *testing.T) {
		usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
		svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
		swapInOpenAILadderCatalog(t, svc)
		err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
			Result: &svc_gateway.OpenAIForwardResult{RequestID: "resp_and_group_off", Usage: tokens, Model: "gpt-5.4-2026-03-05", Duration: time.Second},
			APIKey: openAIRecordUsageAPIKeyWithGroup(svc, 1021, false),
			User:   &svc_contracts.User{ID: 2021},
			Account: &svc_contracts.Account{
				ID: 3021, Platform: svc_contracts.PlatformOpenAI,
				Extra: map[string]any{"openai_long_context_billing_enabled": true},
			},
		})
		require.NoError(t, err)
		require.True(t, usageRepo.lastLog.LongContextBillingApplied)
		require.InDelta(t, baseInput*2, usageRepo.lastLog.InputCost, 1e-10)
		require.InDelta(t, baseOutput*1.5, usageRepo.lastLog.OutputCost, 1e-10)
	})

	t.Run("group on account on", func(t *testing.T) {
		usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
		svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
		swapInOpenAILadderCatalog(t, svc)
		err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
			Result: &svc_gateway.OpenAIForwardResult{RequestID: "resp_and_on", Usage: tokens, Model: "gpt-5.4-2026-03-05", Duration: time.Second},
			APIKey: openAIRecordUsageAPIKeyWithGroup(svc, 1022, true),
			User:   &svc_contracts.User{ID: 2022},
			Account: &svc_contracts.Account{
				ID: 3022, Platform: svc_contracts.PlatformOpenAI,
				Extra: map[string]any{"openai_long_context_billing_enabled": true},
			},
		})
		require.NoError(t, err)
		require.True(t, usageRepo.lastLog.LongContextBillingApplied)
		require.InDelta(t, baseInput*2, usageRepo.lastLog.InputCost, 1e-10)
		require.InDelta(t, baseOutput*1.5, usageRepo.lastLog.OutputCost, 1e-10)
	})
}

// openai_long_context_billing_enabled is an OpenAI-only account setting, so it
// must not veto the official Grok >=200k ladder: a Grok account has no way to
// ever set that flag, which would make the group toggle unreachable.
func TestOpenAIGatewayServiceRecordUsage_GrokLongContextFollowsGroupToggleOnly(t *testing.T) {
	baseInput := 250000 * 2e-6
	baseOutput := 1000 * 6e-6

	grokAccount := func(id int64) *svc_contracts.Account {
		return &svc_contracts.Account{ID: id, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth}
	}

	t.Run("group on applies the official ladder", func(t *testing.T) {
		usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
		svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
		err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
			Result: &svc_gateway.OpenAIForwardResult{
				RequestID: "resp_grok_longctx_on",
				Usage:     svc_gateway.OpenAIUsage{InputTokens: 250000, OutputTokens: 1000},
				Model:     "grok-4.5",
				Duration:  time.Second,
			},
			APIKey:  openAIRecordUsageAPIKeyWithGroup(svc, 1030, true),
			User:    &svc_contracts.User{ID: 2030},
			Account: grokAccount(3030),
		})
		require.NoError(t, err)
		require.True(t, usageRepo.lastLog.LongContextBillingApplied)
		require.InDelta(t, baseInput*2, usageRepo.lastLog.InputCost, 1e-10)
		require.InDelta(t, baseOutput*2, usageRepo.lastLog.OutputCost, 1e-10)
	})

	t.Run("group off keeps the base card", func(t *testing.T) {
		usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
		svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
		err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
			Result: &svc_gateway.OpenAIForwardResult{
				RequestID: "resp_grok_longctx_off",
				Usage:     svc_gateway.OpenAIUsage{InputTokens: 250000, OutputTokens: 1000},
				Model:     "grok-4.5",
				Duration:  time.Second,
			},
			APIKey:  openAIRecordUsageAPIKeyWithGroup(svc, 1031, false),
			User:    &svc_contracts.User{ID: 2031},
			Account: grokAccount(3031),
		})
		require.NoError(t, err)
		require.False(t, usageRepo.lastLog.LongContextBillingApplied)
		require.InDelta(t, baseInput, usageRepo.lastLog.InputCost, 1e-10)
		require.InDelta(t, baseOutput, usageRepo.lastLog.OutputCost, 1e-10)
	})
}

func TestOpenAIGatewayServiceRecordUsage_SparkShadowUsesCurrentParentBillingSetting(t *testing.T) {
	tests := []struct {
		name          string
		parentEnabled bool
	}{
		{name: "parent opt out overrides stale enabled shadow", parentEnabled: false},
		{name: "parent opt in overrides stale disabled shadow", parentEnabled: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
			accountRepo := &openAIRecordUsageAccountRepoStub{account: &svc_contracts.Account{
				ID:       4016,
				Platform: svc_contracts.PlatformOpenAI,
				Type:     svc_contracts.AccountTypeOAuth,
				Extra:    map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: tt.parentEnabled},
			}}
			svc := newOpenAIRecordUsageServiceForTest(
				usageRepo,
				&openAIRecordUsageUserRepoStub{},
				&openAIRecordUsageSubRepoStub{},
				nil,
			)
			swapInOpenAILadderCatalog(t, svc)
			svc.InternalAccountRepo = accountRepo
			parentID := int64(4016)

			err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
				Result: &svc_gateway.OpenAIForwardResult{
					RequestID: "resp_gpt54_shadow_parent_setting",
					Usage:     svc_gateway.OpenAIUsage{InputTokens: 300000, OutputTokens: 2000},
					Model:     "gpt-5.4-2026-03-05",
					Duration:  time.Second,
				},
				APIKey: openAIRecordUsageAPIKeyWithGroup(svc, 1016, false),
				User:   &svc_contracts.User{ID: 2016},
				Account: &svc_contracts.Account{
					ID:              3016,
					Platform:        svc_contracts.PlatformOpenAI,
					Type:            svc_contracts.AccountTypeOAuth,
					ParentAccountID: &parentID,
					QuotaDimension:  svc_administration.QuotaDimensionSpark,
					Extra: map[string]any{
						svc_contracts.OpenAILongContextBillingEnabledKey: !tt.parentEnabled,
					},
				},
			})

			require.NoError(t, err)
			require.Equal(t, 1, accountRepo.calls)
			require.Equal(t, tt.parentEnabled, usageRepo.lastLog.LongContextBillingApplied)
		})
	}
}

func TestOpenAIGatewayServiceRecordUsage_ServiceTierPriorityUsesFastPricing(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	serviceTier := "priority"
	usage := svc_gateway.OpenAIUsage{InputTokens: 100, OutputTokens: 50}

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:   "resp_service_tier_priority",
			ServiceTier: &serviceTier,
			Usage:       usage,
			Model:       "gpt-5.4",
			Duration:    time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 1015},
		User:    &svc_contracts.User{ID: 2015},
		Account: &svc_contracts.Account{ID: 3015},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.NotNil(t, usageRepo.lastLog.ServiceTier)
	require.Equal(t, serviceTier, *usageRepo.lastLog.ServiceTier)

	baseCost, calcErr := svc.InternalBillingService.CalculateCost("gpt-5.4", svc_gateway.UsageTokens{InputTokens: 100, OutputTokens: 50}, 1.0)
	require.NoError(t, calcErr)
	require.InDelta(t, baseCost.TotalCost*2, usageRepo.lastLog.TotalCost, 1e-10)
}

func TestOpenAIGatewayServiceRecordUsage_ServiceTierFlexHalvesCost(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	serviceTier := "flex"
	usage := svc_gateway.OpenAIUsage{InputTokens: 100, OutputTokens: 50, CacheReadInputTokens: 20}

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:   "resp_service_tier_flex",
			ServiceTier: &serviceTier,
			Usage:       usage,
			Model:       "gpt-5.4",
			Duration:    time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 1016},
		User:    &svc_contracts.User{ID: 2016},
		Account: &svc_contracts.Account{ID: 3016},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)

	baseCost, calcErr := svc.InternalBillingService.CalculateCost("gpt-5.4", svc_gateway.UsageTokens{InputTokens: 80, OutputTokens: 50, CacheReadTokens: 20}, 1.0)
	require.NoError(t, calcErr)
	require.InDelta(t, baseCost.TotalCost*0.5, usageRepo.lastLog.TotalCost, 1e-10)
}

func TestNormalizeOpenAIServiceTier(t *testing.T) {
	t.Run("fast maps to priority", func(t *testing.T) {
		got := svc_gateway.NormalizeOpenAIServiceTier(" fast ")
		require.NotNil(t, got)
		require.Equal(t, "priority", *got)
	})

	t.Run("openai official tiers preserved", func(t *testing.T) {
		// OpenAI 官方文档定义的合法 tier 值都应被透传保留，避免因白名单过窄
		// 静默剥离客户端显式发送的合法字段。Codex 会发 priority/flex/ultrafast。
		for _, tier := range []string{"priority", "flex", "auto", "default", "scale", "ultrafast"} {
			got := svc_gateway.NormalizeOpenAIServiceTier(tier)
			require.NotNil(t, got, "tier %q should not be normalized to nil", tier)
			require.Equal(t, tier, *got)
		}
	})

	t.Run("invalid ignored", func(t *testing.T) {
		require.Nil(t, svc_gateway.NormalizeOpenAIServiceTier("turbo"))
		require.Nil(t, svc_gateway.NormalizeOpenAIServiceTier("xxx"))
	})
}

func TestExtractOpenAIServiceTier(t *testing.T) {
	require.Equal(t, "priority", *svc_gateway.ExtractOpenAIServiceTier(map[string]any{"service_tier": "fast"}))
	require.Equal(t, "flex", *svc_gateway.ExtractOpenAIServiceTier(map[string]any{"service_tier": "flex"}))
	require.Equal(t, "auto", *svc_gateway.ExtractOpenAIServiceTier(map[string]any{"service_tier": "auto"}))
	require.Equal(t, "default", *svc_gateway.ExtractOpenAIServiceTier(map[string]any{"service_tier": "default"}))
	require.Equal(t, "scale", *svc_gateway.ExtractOpenAIServiceTier(map[string]any{"service_tier": "scale"}))
	require.Equal(t, "ultrafast", *svc_gateway.ExtractOpenAIServiceTier(map[string]any{"service_tier": "ultrafast"}))
	require.Nil(t, svc_gateway.ExtractOpenAIServiceTier(map[string]any{"service_tier": 1}))
	require.Nil(t, svc_gateway.ExtractOpenAIServiceTier(nil))
}

func TestExtractOpenAIServiceTierFromBody(t *testing.T) {
	require.Equal(t, "priority", *svc_gateway.ExtractOpenAIServiceTierFromBody([]byte(`{"service_tier":"fast"}`)))
	require.Equal(t, "flex", *svc_gateway.ExtractOpenAIServiceTierFromBody([]byte(`{"service_tier":"flex"}`)))
	require.Equal(t, "auto", *svc_gateway.ExtractOpenAIServiceTierFromBody([]byte(`{"service_tier":"auto"}`)))
	require.Equal(t, "default", *svc_gateway.ExtractOpenAIServiceTierFromBody([]byte(`{"service_tier":"default"}`)))
	require.Equal(t, "scale", *svc_gateway.ExtractOpenAIServiceTierFromBody([]byte(`{"service_tier":"scale"}`)))
	require.Equal(t, "ultrafast", *svc_gateway.ExtractOpenAIServiceTierFromBody([]byte(`{"service_tier":"ultrafast"}`)))
	require.Nil(t, svc_gateway.ExtractOpenAIServiceTierFromBody([]byte(`{"service_tier":"turbo"}`)))
	require.Nil(t, svc_gateway.ExtractOpenAIServiceTierFromBody(nil))
}

func TestOpenAIGatewayServiceRecordUsage_UsesRequestedModelAndUpstreamModelMetadataFields(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	serviceTier := "priority"
	reasoning := "high"

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:       "resp_billing_model_override",
			BillingModel:    "gpt-5.1-codex",
			Model:           "gpt-5.1",
			UpstreamModel:   "gpt-5.1-codex",
			ServiceTier:     &serviceTier,
			ReasoningEffort: &reasoning,
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  20,
				OutputTokens: 10,
			},
			Duration:     2 * time.Second,
			FirstTokenMs: func() *int { v := 120; return &v }(),
		},
		APIKey:    &svc_contracts.APIKey{ID: 10, GroupID: i64p(11), Group: &svc_contracts.Group{ID: 11, RateMultiplier: 1.2}},
		User:      &svc_contracts.User{ID: 20},
		Account:   &svc_contracts.Account{ID: 30},
		UserAgent: "codex-cli/1.0",
		IPAddress: "127.0.0.1",
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "gpt-5.1", usageRepo.lastLog.Model)
	require.Equal(t, "gpt-5.1", usageRepo.lastLog.RequestedModel)
	require.NotNil(t, usageRepo.lastLog.UpstreamModel)
	require.Equal(t, "gpt-5.1-codex", *usageRepo.lastLog.UpstreamModel)
	require.NotNil(t, usageRepo.lastLog.ServiceTier)
	require.Equal(t, serviceTier, *usageRepo.lastLog.ServiceTier)
	require.NotNil(t, usageRepo.lastLog.ReasoningEffort)
	require.Equal(t, reasoning, *usageRepo.lastLog.ReasoningEffort)
	require.NotNil(t, usageRepo.lastLog.RequestedReasoningEffort)
	require.Equal(t, reasoning, *usageRepo.lastLog.RequestedReasoningEffort)
	require.NotNil(t, usageRepo.lastLog.UserAgent)
	require.Equal(t, "codex-cli/1.0", *usageRepo.lastLog.UserAgent)
	require.NotNil(t, usageRepo.lastLog.IPAddress)
	require.Equal(t, "127.0.0.1", *usageRepo.lastLog.IPAddress)
	require.NotNil(t, usageRepo.lastLog.GroupID)
	require.Equal(t, int64(11), *usageRepo.lastLog.GroupID)
	require.Equal(t, 1, userRepo.deductCalls)
}

func TestOpenAIGatewayServiceRecordUsage_PersistsRequestedReasoningEffort(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	requested := "max"
	forwarded := "xhigh"

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:                "resp_requested_effort",
			Model:                    "gpt-5.4",
			ReasoningEffort:          &forwarded,
			RequestedReasoningEffort: &requested,
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  20,
				OutputTokens: 10,
			},
			Duration: time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10},
		User:    &svc_contracts.User{ID: 20},
		Account: &svc_contracts.Account{ID: 30},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.NotNil(t, usageRepo.lastLog.ReasoningEffort)
	require.Equal(t, forwarded, *usageRepo.lastLog.ReasoningEffort)
	require.NotNil(t, usageRepo.lastLog.RequestedReasoningEffort)
	require.Equal(t, requested, *usageRepo.lastLog.RequestedReasoningEffort)
}

func TestOpenAIGatewayServiceRecordUsage_PreservesChannelMappedUpstreamModel(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:     "openai_channel_mapping_models",
			Model:         "gpt-5.6-terra",
			UpstreamModel: "gpt-5.6-terra",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:  20,
				OutputTokens: 10,
			},
			Duration: time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10},
		User:    &svc_contracts.User{ID: 20},
		Account: &svc_contracts.Account{ID: 30},
		ChannelUsageFields: svc_gateway.ChannelUsageFields{
			OriginalModel:      "gpt-5.6-sol",
			ChannelMappedModel: "gpt-5.6-terra",
		},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "gpt-5.6-sol", usageRepo.lastLog.RequestedModel)
	require.Equal(t, "gpt-5.6-terra", usageRepo.lastLog.Model)
	require.NotNil(t, usageRepo.lastLog.UpstreamModel)
	require.Equal(t, "gpt-5.6-terra", *usageRepo.lastLog.UpstreamModel)
}

func TestOpenAIGatewayServiceRecordUsage_PreservesLoopedChannelAndAccountUpstreamModel(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:     "openai_looped_mapping_models",
			Model:         "gpt-5.6-terra",
			UpstreamModel: "gpt-5.6-sol",
			Usage:         svc_gateway.OpenAIUsage{InputTokens: 20, OutputTokens: 10},
			Duration:      time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10},
		User:    &svc_contracts.User{ID: 20},
		Account: &svc_contracts.Account{ID: 30},
		ChannelUsageFields: svc_gateway.ChannelUsageFields{
			OriginalModel:      "gpt-5.6-sol",
			ChannelMappedModel: "gpt-5.6-terra",
		},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "gpt-5.6-sol", usageRepo.lastLog.RequestedModel)
	require.Equal(t, "gpt-5.6-terra", usageRepo.lastLog.Model)
	require.NotNil(t, usageRepo.lastLog.UpstreamModel)
	require.Equal(t, "gpt-5.6-sol", *usageRepo.lastLog.UpstreamModel)
}

func TestOpenAIGatewayServiceRecordUsage_BillsMappedRequestsUsingRequestedModel(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	usage := svc_gateway.OpenAIUsage{InputTokens: 20, OutputTokens: 10}

	// Billing should use the requested model ("gpt-5.1"), not the upstream mapped model ("gpt-5.1-codex").
	// This ensures pricing is always based on the model the user requested.
	expectedCost, err := svc.InternalBillingService.CalculateCost("gpt-5.1", svc_gateway.UsageTokens{
		InputTokens:  20,
		OutputTokens: 10,
	}, 1.1)
	require.NoError(t, err)

	err = svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:     "resp_upstream_model_billing_fallback",
			Model:         "gpt-5.1",
			UpstreamModel: "gpt-5.1-codex",
			Usage:         usage,
			Duration:      time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10},
		User:    &svc_contracts.User{ID: 20},
		Account: &svc_contracts.Account{ID: 30},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "gpt-5.1", usageRepo.lastLog.Model)
	require.Equal(t, expectedCost.ActualCost, usageRepo.lastLog.ActualCost)
	require.Equal(t, expectedCost.TotalCost, usageRepo.lastLog.TotalCost)
	require.Equal(t, expectedCost.ActualCost, userRepo.lastAmount)
}

func TestOpenAIGatewayServiceRecordUsage_ChannelMappedDoesNotOverrideBillingModelWhenUnmapped(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	usage := svc_gateway.OpenAIUsage{InputTokens: 20, OutputTokens: 10}

	// 渠道未发生模型映射时，应使用 result.BillingModel 中记录的实际上游计费模型，
	// 而不是未映射的原始请求模型。
	expectedCost, err := svc.InternalBillingService.CalculateCost("gpt-5.1", svc_gateway.UsageTokens{
		InputTokens:  20,
		OutputTokens: 10,
	}, 1.1)
	require.NoError(t, err)

	err = svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:     "resp_channel_unmapped_billing",
			Model:         "glm",
			BillingModel:  "gpt-5.1",
			UpstreamModel: "gpt-5.1",
			Usage:         usage,
			Duration:      time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10},
		User:    &svc_contracts.User{ID: 20},
		Account: &svc_contracts.Account{ID: 30},
		ChannelUsageFields: svc_gateway.ChannelUsageFields{
			ChannelID:          1,
			OriginalModel:      "glm",
			ChannelMappedModel: "glm", // channel did NOT map
			BillingModelSource: svc_gateway.BillingModelSourceChannelMapped,
		},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, expectedCost.ActualCost, usageRepo.lastLog.ActualCost)
	require.True(t, usageRepo.lastLog.ActualCost > 0, "cost must not be zero")
}

func TestOpenAIGatewayServiceRecordUsage_ChannelMappedOverridesBillingModelWhenMapped(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	usage := svc_gateway.OpenAIUsage{InputTokens: 20, OutputTokens: 10}

	// When channel DID map the model (ChannelMappedModel != OriginalModel),
	// billing should use the channel-mapped model, honoring admin intent.
	expectedCost, err := svc.InternalBillingService.CalculateCost("gpt-5.1", svc_gateway.UsageTokens{
		InputTokens:  20,
		OutputTokens: 10,
	}, 1.1)
	require.NoError(t, err)

	err = svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:     "resp_channel_mapped_billing",
			Model:         "glm",
			BillingModel:  "gpt-5.1-codex",
			UpstreamModel: "gpt-5.1-codex",
			Usage:         usage,
			Duration:      time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10},
		User:    &svc_contracts.User{ID: 20},
		Account: &svc_contracts.Account{ID: 30},
		ChannelUsageFields: svc_gateway.ChannelUsageFields{
			ChannelID:          1,
			OriginalModel:      "glm",
			ChannelMappedModel: "gpt-5.1", // channel mapped glm → gpt-5.1
			BillingModelSource: svc_gateway.BillingModelSourceChannelMapped,
		},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, expectedCost.ActualCost, usageRepo.lastLog.ActualCost)
	require.True(t, usageRepo.lastLog.ActualCost > 0, "cost must not be zero")
}

func TestOpenAIGatewayServiceRecordUsage_ResponsesMappedBillingModelHonorsBillingModelSource(t *testing.T) {
	usage := svc_gateway.OpenAIUsage{InputTokens: 20, OutputTokens: 10}
	tokens := svc_gateway.UsageTokens{InputTokens: 20, OutputTokens: 10}

	tests := []struct {
		name               string
		billingModelSource string
		wantBillingModel   string
	}{
		{
			name:               "upstream uses mapped billing model",
			billingModelSource: svc_gateway.BillingModelSourceUpstream,
			wantBillingModel:   "gpt-5.5",
		},
		{
			name:               "requested overrides mapped billing model",
			billingModelSource: svc_gateway.BillingModelSourceRequested,
			wantBillingModel:   "gpt-5.4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
			userRepo := &openAIRecordUsageUserRepoStub{}
			subRepo := &openAIRecordUsageSubRepoStub{}
			svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)

			expectedCost, err := svc.InternalBillingService.CalculateCost(tt.wantBillingModel, tokens, 1.1)
			require.NoError(t, err)

			err = svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
				Result: &svc_gateway.OpenAIForwardResult{
					RequestID:     "resp_mapped_billing_model_source",
					Model:         "gpt-5.4",
					BillingModel:  "gpt-5.5",
					UpstreamModel: "gpt-5.5",
					Usage:         usage,
					Duration:      time.Second,
				},
				APIKey:  &svc_contracts.APIKey{ID: 10},
				User:    &svc_contracts.User{ID: 20},
				Account: &svc_contracts.Account{ID: 30},
				ChannelUsageFields: svc_gateway.ChannelUsageFields{
					OriginalModel:      "gpt-5.4",
					ChannelMappedModel: "gpt-5.4",
					BillingModelSource: tt.billingModelSource,
				},
			})

			require.NoError(t, err)
			require.NotNil(t, usageRepo.lastLog)
			require.Equal(t, "gpt-5.4", usageRepo.lastLog.Model)
			require.InDelta(t, expectedCost.ActualCost, usageRepo.lastLog.ActualCost, 1e-12)
			require.InDelta(t, expectedCost.ActualCost, userRepo.lastAmount, 1e-12)
			require.True(t, usageRepo.lastLog.ActualCost > 0, "cost must not be zero")
		})
	}
}

func TestOpenAIGatewayServiceRecordUsage_BillsCompactOpenAIModelAlias(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	usage := svc_gateway.OpenAIUsage{InputTokens: 20, OutputTokens: 10}

	expectedCost, err := svc.InternalBillingService.CalculateCost("gpt-5.5", svc_gateway.UsageTokens{
		InputTokens:  20,
		OutputTokens: 10,
	}, 1.1)
	require.NoError(t, err)

	err = svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:     "resp_compact_openai_alias",
			Model:         "gpt5.5",
			UpstreamModel: "gpt-5.4",
			Usage:         usage,
			Duration:      time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10},
		User:    &svc_contracts.User{ID: 20},
		Account: &svc_contracts.Account{ID: 30},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "gpt5.5", usageRepo.lastLog.Model)
	require.NotNil(t, usageRepo.lastLog.UpstreamModel)
	require.Equal(t, "gpt-5.4", *usageRepo.lastLog.UpstreamModel)
	require.InDelta(t, expectedCost.ActualCost, usageRepo.lastLog.ActualCost, 1e-12)
	require.True(t, usageRepo.lastLog.ActualCost > 0, "cost must not be zero")
	require.InDelta(t, expectedCost.ActualCost, userRepo.lastAmount, 1e-12)
}

func TestOpenAIGatewayServiceRecordUsage_FallsBackToUpstreamModelWhenPrimaryUnpriceable(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	usage := svc_gateway.OpenAIUsage{InputTokens: 20, OutputTokens: 10}

	expectedCost, err := svc.InternalBillingService.CalculateCost("gpt-5.4", svc_gateway.UsageTokens{
		InputTokens:  20,
		OutputTokens: 10,
	}, 1.1)
	require.NoError(t, err)

	err = svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:     "resp_unpriceable_primary_upstream_fallback",
			Model:         "not-priceable-alias",
			BillingModel:  "not-priceable-alias",
			UpstreamModel: "gpt-5.4",
			Usage:         usage,
			Duration:      time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10},
		User:    &svc_contracts.User{ID: 20},
		Account: &svc_contracts.Account{ID: 30},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.InDelta(t, expectedCost.ActualCost, usageRepo.lastLog.ActualCost, 1e-12)
	require.True(t, usageRepo.lastLog.ActualCost > 0, "cost must not be zero")
	require.InDelta(t, expectedCost.ActualCost, userRepo.lastAmount, 1e-12)
}

func TestOpenAIGatewayServiceRecordUsage_UnpricedTokenModelFallsBackToZeroCostUsageLog(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_unpriceable_without_upstream",
			Model:     "not-priceable-alias",
			Usage:     svc_gateway.OpenAIUsage{InputTokens: 20, OutputTokens: 10},
			Duration:  time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 10},
		User:    &svc_contracts.User{ID: 20},
		Account: &svc_contracts.Account{ID: 30},
	})

	require.NoError(t, err)
	require.Equal(t, 1, usageRepo.calls)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "not-priceable-alias", usageRepo.lastLog.Model)
	require.Equal(t, 20, usageRepo.lastLog.InputTokens)
	require.Equal(t, 10, usageRepo.lastLog.OutputTokens)
	require.Zero(t, usageRepo.lastLog.TotalCost)
	require.Zero(t, usageRepo.lastLog.ActualCost)
	require.Equal(t, 0, userRepo.deductCalls)
	require.Equal(t, 0, subRepo.incrementCalls)
}

func TestOpenAIGatewayServiceRecordUsage_SubscriptionBillingSetsSubscriptionFields(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	subscription := &svc_contracts.UserSubscription{ID: 99}

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_subscription_billing",
			Usage:     svc_gateway.OpenAIUsage{InputTokens: 10, OutputTokens: 5},
			Model:     "gpt-5.1",
			Duration:  time.Second,
		},
		APIKey:       &svc_contracts.APIKey{ID: 100, GroupID: i64p(88), Group: &svc_contracts.Group{ID: 88, SubscriptionType: svc_administration.SubscriptionTypeSubscription, RateMultiplier: 1.0}},
		User:         &svc_contracts.User{ID: 200},
		Account:      &svc_contracts.Account{ID: 300},
		Subscription: subscription,
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, svc_contracts.BillingTypeSubscription, usageRepo.lastLog.BillingType)
	require.NotNil(t, usageRepo.lastLog.SubscriptionID)
	require.Equal(t, subscription.ID, *usageRepo.lastLog.SubscriptionID)
	require.Equal(t, 1, subRepo.incrementCalls)
	require.Equal(t, 0, userRepo.deductCalls)
}

func TestOpenAIGatewayServiceRecordUsage_SimpleModeSkipsBillingAfterPersist(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	svc.Cfg.RunMode = config.RunModeSimple

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_simple_mode",
			Usage:     svc_gateway.OpenAIUsage{InputTokens: 10, OutputTokens: 5},
			Model:     "gpt-5.1",
			Duration:  time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 1000},
		User:    &svc_contracts.User{ID: 2000},
		Account: &svc_contracts.Account{ID: 3000},
	})

	require.NoError(t, err)
	require.Equal(t, 1, usageRepo.calls)
	require.Equal(t, 0, userRepo.deductCalls)
	require.Equal(t, 0, subRepo.incrementCalls)
}

func TestOpenAIGatewayServiceRecordUsage_ImageOnlyUsageStillPersists(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:  "resp_image_only_usage",
			Model:      "gpt-image-2",
			ImageCount: 2,
			ImageSize:  "1K",
			Duration:   time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 1007},
		User:    &svc_contracts.User{ID: 2007},
		Account: &svc_contracts.Account{ID: 3007},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, 2, usageRepo.lastLog.ImageCount)
	require.NotNil(t, usageRepo.lastLog.ImageSize)
	require.Equal(t, "1K", *usageRepo.lastLog.ImageSize)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_contracts.BillingModeImage), *usageRepo.lastLog.BillingMode)
}

func TestOpenAIGatewayServiceRecordUsage_EmptyImageSizeDefaultsBeforeBillingAndPersistence(t *testing.T) {
	imagePrice2K := 0.31
	groupID := int64(1201)
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:  "resp_image_default_size",
			Model:      "gpt-image-2",
			ImageCount: 2,
			ImageSize:  "",
			Duration:   time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      11201,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:             groupID,
				RateMultiplier: 1.0,
				ImagePrice2K:   &imagePrice2K,
			},
		},
		User:    &svc_contracts.User{ID: 21201},
		Account: &svc_contracts.Account{ID: 31201},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, 2, usageRepo.lastLog.ImageCount)
	require.NotNil(t, usageRepo.lastLog.ImageSize)
	require.Equal(t, svc_contracts.ImageBillingSize2K, *usageRepo.lastLog.ImageSize)
	require.NotNil(t, usageRepo.lastLog.ImageSizeSource)
	require.Equal(t, svc_gateway.ImageSizeSourceDefault, *usageRepo.lastLog.ImageSizeSource)
	require.Nil(t, usageRepo.lastLog.ImageInputSize)
	require.Nil(t, usageRepo.lastLog.ImageOutputSize)
	require.InDelta(t, 0.62, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.62, usageRepo.lastLog.ActualCost, 1e-12)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_contracts.BillingModeImage), *usageRepo.lastLog.BillingMode)
}

func TestOpenAIGatewayServiceRecordUsage_OutputImageSizeWinsBeforeBillingAndPersistence(t *testing.T) {
	imagePrice1K := 0.11
	imagePrice4K := 0.44
	groupID := int64(1202)
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_image_output_size",
			Model:     "gpt-image-2",
			Usage: svc_gateway.OpenAIUsage{
				ImageCacheReadTokens: 40,
			},
			ImageCount:       1,
			ImageInputSize:   "1024x1024",
			ImageOutputSizes: []string{"3840x2160"},
			Duration:         time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      11202,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:             groupID,
				RateMultiplier: 1.0,
				ImagePrice1K:   &imagePrice1K,
				ImagePrice4K:   &imagePrice4K,
			},
		},
		User:    &svc_contracts.User{ID: 21202},
		Account: &svc_contracts.Account{ID: 31202},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.NotNil(t, usageRepo.lastLog.ImageSize)
	require.Equal(t, svc_contracts.ImageBillingSize4K, *usageRepo.lastLog.ImageSize)
	require.NotNil(t, usageRepo.lastLog.ImageInputSize)
	require.Equal(t, "1024x1024", *usageRepo.lastLog.ImageInputSize)
	require.NotNil(t, usageRepo.lastLog.ImageOutputSize)
	require.Equal(t, "3840x2160", *usageRepo.lastLog.ImageOutputSize)
	require.NotNil(t, usageRepo.lastLog.ImageSizeSource)
	require.Equal(t, svc_gateway.ImageSizeSourceOutput, *usageRepo.lastLog.ImageSizeSource)
	require.Equal(t, map[string]int{svc_contracts.ImageBillingSize4K: 1, "image_cache_read_tokens": 40}, usageRepo.lastLog.ImageSizeBreakdown)
	require.InDelta(t, 0.44, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.44, usageRepo.lastLog.ActualCost, 1e-12)
}

func TestOpenAIGatewayServiceRecordUsage_ImageUsesPerImageBillingEvenWithUsageTokens(t *testing.T) {
	imagePrice := 0.02
	groupID := int64(12)

	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID: "resp_image_per_request",
			Model:     "gpt-image-2",
			Usage: svc_gateway.OpenAIUsage{
				InputTokens:       1110,
				OutputTokens:      1756,
				ImageOutputTokens: 1756,
			},
			ImageCount: 2,
			ImageSize:  "1K",
			Duration:   time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      1008,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:             groupID,
				RateMultiplier: 1.0,
				ImagePrice1K:   &imagePrice,
			},
		},
		User:    &svc_contracts.User{ID: 2008},
		Account: &svc_contracts.Account{ID: 3008},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_contracts.BillingModeImage), *usageRepo.lastLog.BillingMode)
	require.Equal(t, 2, usageRepo.lastLog.ImageCount)
	require.InDelta(t, 0.04, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.04, usageRepo.lastLog.ActualCost, 1e-12)
	require.InDelta(t, 0.0, usageRepo.lastLog.InputCost, 1e-12)
	require.InDelta(t, 0.0, usageRepo.lastLog.OutputCost, 1e-12)
	require.InDelta(t, 0.0, usageRepo.lastLog.ImageOutputCost, 1e-12)
}

func TestOpenAIGatewayServiceRecordUsage_ImageSharedMultiplierPreservesExistingBehavior(t *testing.T) {
	imagePrice := 0.2
	groupID := int64(121)

	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:  "resp_image_shared_multiplier",
			Model:      "gpt-image-2",
			ImageCount: 1,
			ImageSize:  "1K",
			Duration:   time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      10121,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:                   groupID,
				RateMultiplier:       0.15,
				ImageRateIndependent: false,
				ImageRateMultiplier:  1,
				ImagePrice1K:         &imagePrice,
			},
		},
		User:    &svc_contracts.User{ID: 20121},
		Account: &svc_contracts.Account{ID: 30121},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.InDelta(t, 0.2, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.03, usageRepo.lastLog.ActualCost, 1e-12)
	require.InDelta(t, 0.15, usageRepo.lastLog.RateMultiplier, 1e-12)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_contracts.BillingModeImage), *usageRepo.lastLog.BillingMode)
}

func TestOpenAIGatewayServiceRecordUsage_ImageSharedMultiplierUsesUserGroupOverride(t *testing.T) {
	imagePrice := 0.5
	userRate := 0.2
	groupID := int64(125)

	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(
		usageRepo,
		&openAIRecordUsageUserRepoStub{},
		&openAIRecordUsageSubRepoStub{},
		&openAIUserGroupRateRepoStub{rate: &userRate},
	)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:  "resp_image_user_group_override",
			Model:      "gpt-image-2",
			ImageCount: 1,
			ImageSize:  "1K",
			Duration:   time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      10125,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:                   groupID,
				RateMultiplier:       0.15,
				ImageRateIndependent: false,
				ImageRateMultiplier:  1,
				ImagePrice1K:         &imagePrice,
			},
		},
		User:    &svc_contracts.User{ID: 20125},
		Account: &svc_contracts.Account{ID: 30125},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.InDelta(t, 0.5, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.1, usageRepo.lastLog.ActualCost, 1e-12)
	require.InDelta(t, 0.2, usageRepo.lastLog.RateMultiplier, 1e-12)
}

func TestOpenAIGatewayServiceRecordUsage_ImageIndependentMultiplierUsesImageRate(t *testing.T) {
	imagePrice := 0.2
	groupID := int64(122)

	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:  "resp_image_independent_multiplier",
			Model:      "gpt-image-2",
			ImageCount: 1,
			ImageSize:  "1K",
			Duration:   time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      10122,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:                   groupID,
				RateMultiplier:       0.15,
				ImageRateIndependent: true,
				ImageRateMultiplier:  1,
				ImagePrice1K:         &imagePrice,
			},
		},
		User:    &svc_contracts.User{ID: 20122},
		Account: &svc_contracts.Account{ID: 30122},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.InDelta(t, 0.2, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.2, usageRepo.lastLog.ActualCost, 1e-12)
	require.InDelta(t, 1.0, usageRepo.lastLog.RateMultiplier, 1e-12)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_contracts.BillingModeImage), *usageRepo.lastLog.BillingMode)
}

func TestGrokVideoBillingUsesSeparateVideoRateMultiplier(t *testing.T) {
	imagePrice2K := 0.4
	videoPrice480P := 0.08
	groupID := int64(126)

	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:    "video-request-123",
			ResponseID:   "video-request-123",
			Model:        "grok-imagine-video-1.5",
			BillingModel: "grok-imagine-video-1.5",
			// Pure video completion clears ImageCount (handler contract).
			ImageCount:           0,
			VideoCount:           1,
			VideoResolution:      svc_orchestration.VideoBillingResolution480P,
			VideoDurationSeconds: 1,
			Duration:             time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      10126,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:                   groupID,
				Platform:             svc_contracts.PlatformGrok,
				RateMultiplier:       0.15,
				ImageRateIndependent: true,
				ImageRateMultiplier:  0.5,
				ImagePrice2K:         &imagePrice2K,
				VideoRateIndependent: true,
				VideoRateMultiplier:  0.25,
				VideoPrice480P:       &videoPrice480P,
			},
		},
		User:    &svc_contracts.User{ID: 20126},
		Account: &svc_contracts.Account{ID: 30126, Platform: svc_contracts.PlatformGrok},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "grok-imagine-video-1.5", usageRepo.lastLog.Model)
	require.Equal(t, 0, usageRepo.lastLog.ImageCount)
	require.Nil(t, usageRepo.lastLog.ImageSize)
	require.InDelta(t, 0.08, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.02, usageRepo.lastLog.ActualCost, 1e-12)
	require.InDelta(t, 0.25, usageRepo.lastLog.RateMultiplier, 1e-12)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_gateway.BillingModeVideo), *usageRepo.lastLog.BillingMode)
	require.Equal(t, 1, usageRepo.lastLog.VideoCount)
	require.NotNil(t, usageRepo.lastLog.VideoResolution)
	require.Equal(t, svc_orchestration.VideoBillingResolution480P, *usageRepo.lastLog.VideoResolution)
	require.NotNil(t, usageRepo.lastLog.VideoDurationSeconds)
	require.Equal(t, 1, *usageRepo.lastLog.VideoDurationSeconds)
}

func TestOpenAIGatewayServiceRecordUsage_GrokVideoUsesDefaultRateCard(t *testing.T) {
	groupID := int64(1261)
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:       "video-default-rate-card",
			ResponseID:      "video-default-rate-card",
			Model:           "grok-imagine-video-1.5",
			BillingModel:    "grok-imagine-video-1.5",
			ImageCount:      0,
			VideoCount:      1,
			VideoResolution: svc_orchestration.VideoBillingResolution720P,
			Duration:        time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      101261,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:             groupID,
				Platform:       svc_contracts.PlatformGrok,
				RateMultiplier: 1,
			},
		},
		User:    &svc_contracts.User{ID: 201261},
		Account: &svc_contracts.Account{ID: 301261, Platform: svc_contracts.PlatformGrok},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Nil(t, usageRepo.lastLog.ImageSize)
	// 结果未携带 duration 时按上游默认 8 秒计费：0.14 USD/s × 8s。
	require.InDelta(t, 0.14*8, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.14*8, usageRepo.lastLog.ActualCost, 1e-12)
	require.Equal(t, 0, usageRepo.lastLog.ImageCount)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_gateway.BillingModeVideo), *usageRepo.lastLog.BillingMode)
	require.Equal(t, 1, usageRepo.lastLog.VideoCount)
	require.NotNil(t, usageRepo.lastLog.VideoDurationSeconds)
	require.Equal(t, svc_orchestration.VideoBillingDefaultDurationSeconds, *usageRepo.lastLog.VideoDurationSeconds)
}

func TestOpenAIGatewayServiceRecordUsage_GroupImagePriceOverridesChannelImagePrice(t *testing.T) {
	groupID := int64(127)
	channelPrice := 0.201
	groupImagePrice2K := 0.021
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
	svc.InternalResolver = newOpenAIImageChannelPricingResolverForTest(t, groupID, "grok-imagine-image-quality", channelPrice)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:    "resp_grok_image_group_price",
			Model:        "grok-imagine-image-quality",
			BillingModel: "grok-imagine-image-quality",
			ImageCount:   1,
			ImageSize:    svc_contracts.ImageBillingSize2K,
			Duration:     time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      10127,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:                   groupID,
				Platform:             svc_contracts.PlatformGrok,
				RateMultiplier:       1,
				ImageRateIndependent: true,
				ImageRateMultiplier:  1,
				ImagePrice2K:         &groupImagePrice2K,
			},
		},
		User:    &svc_contracts.User{ID: 20127},
		Account: &svc_contracts.Account{ID: 30127, Platform: svc_contracts.PlatformGrok},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, 1, usageRepo.lastLog.ImageCount)
	require.Equal(t, svc_contracts.ImageBillingSize2K, *usageRepo.lastLog.ImageSize)
	require.InDelta(t, 0.021, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.021, usageRepo.lastLog.ActualCost, 1e-12)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_contracts.BillingModeImage), *usageRepo.lastLog.BillingMode)
}

func TestOpenAIGatewayServiceRecordUsage_GroupVideoPriceOverridesChannelImagePrice(t *testing.T) {
	groupID := int64(128)
	channelPrice := 0.201
	groupVideoPrice720P := 0.037
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
	svc.InternalResolver = newOpenAIImageChannelPricingResolverForTest(t, groupID, "grok-imagine-video", channelPrice)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:            "resp_grok_video_group_price",
			Model:                "grok-imagine-video",
			BillingModel:         "grok-imagine-video",
			ImageCount:           0,
			VideoCount:           1,
			VideoResolution:      svc_orchestration.VideoBillingResolution720P,
			VideoDurationSeconds: 1,
			Duration:             time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      10128,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:                   groupID,
				Platform:             svc_contracts.PlatformGrok,
				RateMultiplier:       1,
				VideoRateIndependent: true,
				VideoRateMultiplier:  1,
				VideoPrice720P:       &groupVideoPrice720P,
			},
		},
		User:    &svc_contracts.User{ID: 20128},
		Account: &svc_contracts.Account{ID: 30128, Platform: svc_contracts.PlatformGrok},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, 0, usageRepo.lastLog.ImageCount)
	require.Nil(t, usageRepo.lastLog.ImageSize)
	require.InDelta(t, 0.037, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.037, usageRepo.lastLog.ActualCost, 1e-12)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_gateway.BillingModeVideo), *usageRepo.lastLog.BillingMode)
}

func TestOpenAIGatewayServiceRecordUsage_GroupVideoModelPriceOverridesFlatAndChannelPrice(t *testing.T) {
	groupID := int64(129)
	channelPrice := 0.201
	flatVideoPrice720P := 0.037
	modelVideoPrice720P := 0.123
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
	svc.InternalResolver = newOpenAIImageChannelPricingResolverForTest(t, groupID, "grok-imagine-video-1.5-preview", channelPrice)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:            "resp_grok_video_model_price",
			Model:                "grok-imagine-video-1.5-preview",
			BillingModel:         "grok-imagine-video-1.5-preview",
			ImageCount:           0,
			VideoCount:           1,
			VideoResolution:      svc_orchestration.VideoBillingResolution720P,
			VideoDurationSeconds: 2,
			Duration:             time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      10129,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:                   groupID,
				Platform:             svc_contracts.PlatformGrok,
				RateMultiplier:       1,
				VideoRateIndependent: true,
				VideoRateMultiplier:  1,
				VideoPrice720P:       &flatVideoPrice720P,
				VideoModelPrices: map[string]map[string]float64{
					svc_orchestration.VideoPriceFamilyGrokImagineVideo15: {svc_orchestration.VideoBillingResolution720P: modelVideoPrice720P},
				},
			},
		},
		User:    &svc_contracts.User{ID: 20129},
		Account: &svc_contracts.Account{ID: 30129, Platform: svc_contracts.PlatformGrok},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.InDelta(t, modelVideoPrice720P*2, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, modelVideoPrice720P*2, usageRepo.lastLog.ActualCost, 1e-12)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_gateway.BillingModeVideo), *usageRepo.lastLog.BillingMode)
}

func TestOpenAIGatewayServiceRecordUsage_HydratesGroupImagePriceWhenAuthSnapshotOmitsIt(t *testing.T) {
	groupID := int64(130)
	groupImagePrice2K := 0.021
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
	channelService := svc_orchestration.NewChannelService(nil, &openAIMediaPriceGroupRepoStub{group: &svc_contracts.Group{
		ID:             groupID,
		Platform:       svc_contracts.PlatformGrok,
		RateMultiplier: 1,
		ImagePrice2K:   &groupImagePrice2K,
	}}, nil, nil, nil)
	channelCache := newEmptyChannelCache()
	channelCache.loadedAt = time.Now()
	channelService = seedChannelService(channelService, channelCache)
	svc.InternalChannelService = channelService
	refreshed := svc.ApiKeyWithFreshGroupMediaPricing(context.Background(), &svc_contracts.APIKey{GroupID: i64p(groupID), Group: &svc_contracts.Group{ID: groupID}})
	require.NotNil(t, refreshed.Group.ImagePrice2K)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:    "resp_grok_image_hydrated_price",
			Model:        "grok-imagine-image-quality",
			BillingModel: "grok-imagine-image-quality",
			ImageCount:   1,
			ImageSize:    svc_contracts.ImageBillingSize2K,
			Duration:     time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      10130,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:             groupID,
				Platform:       svc_contracts.PlatformGrok,
				RateMultiplier: 1,
			},
		},
		User:    &svc_contracts.User{ID: 20130},
		Account: &svc_contracts.Account{ID: 30130, Platform: svc_contracts.PlatformGrok},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.InDelta(t, 0.021, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.021, usageRepo.lastLog.ActualCost, 1e-12)
	require.Equal(t, string(svc_contracts.BillingModeImage), *usageRepo.lastLog.BillingMode)
}

func TestOpenAIGatewayServiceRecordUsage_HydratesGroupVideoPriceWhenAuthSnapshotOmitsIt(t *testing.T) {
	groupID := int64(131)
	groupVideoPrice720P := 0.037
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
	channelService := svc_orchestration.NewChannelService(nil, &openAIMediaPriceGroupRepoStub{group: &svc_contracts.Group{
		ID:             groupID,
		Platform:       svc_contracts.PlatformGrok,
		RateMultiplier: 1,
		VideoPrice720P: &groupVideoPrice720P,
	}}, nil, nil, nil)
	channelCache := newEmptyChannelCache()
	channelCache.loadedAt = time.Now()
	channelService = seedChannelService(channelService, channelCache)
	svc.InternalChannelService = channelService
	refreshed := svc.ApiKeyWithFreshGroupMediaPricing(context.Background(), &svc_contracts.APIKey{GroupID: i64p(groupID), Group: &svc_contracts.Group{ID: groupID}})
	require.NotNil(t, refreshed.Group.VideoPrice720P)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:            "resp_grok_video_hydrated_price",
			Model:                "grok-imagine-video",
			BillingModel:         "grok-imagine-video",
			ImageCount:           0,
			VideoCount:           1,
			VideoResolution:      svc_orchestration.VideoBillingResolution720P,
			VideoDurationSeconds: 1,
			Duration:             time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      10131,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:             groupID,
				Platform:       svc_contracts.PlatformGrok,
				RateMultiplier: 1,
			},
		},
		User:    &svc_contracts.User{ID: 20131},
		Account: &svc_contracts.Account{ID: 30131, Platform: svc_contracts.PlatformGrok},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Nil(t, usageRepo.lastLog.ImageSize)
	require.InDelta(t, 0.037, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.037, usageRepo.lastLog.ActualCost, 1e-12)
	require.Equal(t, string(svc_gateway.BillingModeVideo), *usageRepo.lastLog.BillingMode)
}

// 视频请求命中渠道 token 计费时走 token 路径；此时行是 billing_mode='token'、image_count=1、
// image_size=NULL，必须携带 video_count>0 才能通过 usage_logs 的 image_size check 约束
// （迁移 172），否则整个计费事务会因约束违反而丢失。
func TestOpenAIGatewayServiceRecordUsage_GrokVideoWithTokenChannelPricingKeepsVideoMetadata(t *testing.T) {
	groupID := int64(132)
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
	svc.InternalResolver = newOpenAITokenImageChannelPricingResolverForTest(t, groupID, "grok-imagine-video")

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:            "resp_grok_video_token_channel",
			Model:                "grok-imagine-video",
			BillingModel:         "grok-imagine-video",
			ImageCount:           0,
			VideoCount:           1,
			VideoResolution:      svc_orchestration.VideoBillingResolution720P,
			VideoDurationSeconds: 5,
			Usage:                svc_gateway.OpenAIUsage{InputTokens: 100, OutputTokens: 200},
			Duration:             time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      10132,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:             groupID,
				Platform:       svc_contracts.PlatformGrok,
				RateMultiplier: 1,
			},
		},
		User:    &svc_contracts.User{ID: 20132},
		Account: &svc_contracts.Account{ID: 30132, Platform: svc_contracts.PlatformGrok},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_contracts.BillingModeToken), *usageRepo.lastLog.BillingMode)
	require.Nil(t, usageRepo.lastLog.ImageSize)
	require.Equal(t, 0, usageRepo.lastLog.ImageCount)
	require.Equal(t, 1, usageRepo.lastLog.VideoCount)
	require.NotNil(t, usageRepo.lastLog.VideoResolution)
	require.Equal(t, svc_orchestration.VideoBillingResolution720P, *usageRepo.lastLog.VideoResolution)
	require.NotNil(t, usageRepo.lastLog.VideoDurationSeconds)
	require.Equal(t, 5, *usageRepo.lastLog.VideoDurationSeconds)
}

func TestOpenAIGatewayServiceRecordUsage_ChannelImageBillingUsesImageCountAndSharedMultiplier(t *testing.T) {
	groupID := int64(123)
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
	svc.InternalResolver = newOpenAIImageChannelPricingResolverForTest(t, groupID, "gpt-image-2", 0.25)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:  "resp_image_channel_shared",
			Model:      "gpt-image-2",
			ImageCount: 3,
			ImageSize:  "1K",
			Duration:   time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      10123,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:                   groupID,
				RateMultiplier:       0.15,
				ImageRateIndependent: false,
				ImageRateMultiplier:  1,
			},
		},
		User:    &svc_contracts.User{ID: 20123},
		Account: &svc_contracts.Account{ID: 30123},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.InDelta(t, 0.75, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.1125, usageRepo.lastLog.ActualCost, 1e-12)
	require.InDelta(t, 0.15, usageRepo.lastLog.RateMultiplier, 1e-12)
	require.Equal(t, 3, usageRepo.lastLog.ImageCount)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_contracts.BillingModeImage), *usageRepo.lastLog.BillingMode)
}

func TestOpenAIGatewayServiceRecordUsage_ChannelImageBillingUsesImageCountAndIndependentMultiplier(t *testing.T) {
	groupID := int64(124)
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
	svc.InternalResolver = newOpenAIImageChannelPricingResolverForTest(t, groupID, "gpt-image-2", 0.25)

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:  "resp_image_channel_independent",
			Model:      "gpt-image-2",
			ImageCount: 3,
			ImageSize:  "1K",
			Duration:   time.Second,
		},
		APIKey: &svc_contracts.APIKey{
			ID:      10124,
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:                   groupID,
				RateMultiplier:       0.15,
				ImageRateIndependent: true,
				ImageRateMultiplier:  1,
			},
		},
		User:    &svc_contracts.User{ID: 20124},
		Account: &svc_contracts.Account{ID: 30124},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.InDelta(t, 0.75, usageRepo.lastLog.TotalCost, 1e-12)
	require.InDelta(t, 0.75, usageRepo.lastLog.ActualCost, 1e-12)
	require.InDelta(t, 1.0, usageRepo.lastLog.RateMultiplier, 1e-12)
	require.Equal(t, 3, usageRepo.lastLog.ImageCount)
	require.NotNil(t, usageRepo.lastLog.BillingMode)
	require.Equal(t, string(svc_contracts.BillingModeImage), *usageRepo.lastLog.BillingMode)
}

func newOpenAIImageChannelPricingResolverForTest(t *testing.T, groupID int64, model string, price float64) *svc_contracts.ModelPricingResolver {
	t.Helper()
	cache := newEmptyChannelCache()
	cache.pricingByGroupModel[channelModelKey{groupID: groupID, model: model}] = &svc_contracts.ChannelModelPricing{
		BillingMode:     svc_contracts.BillingModeImage,
		PerRequestPrice: &price,
	}
	cache.channelByGroupID[groupID] = &svc_gateway.Channel{ID: groupID, Status: svc_contracts.StatusActive}
	cache.groupPlatform[groupID] = ""
	cache.loadedAt = time.Now()
	cs := &svc_contracts.ChannelService{}
	cs = seedChannelService(cs, cache)
	return svc_gateway.NewModelPricingResolver(cs, svc_orchestration.NewBillingService(&config.Config{}, nil))
}

func newOpenAITokenImageChannelPricingResolverForTest(t *testing.T, groupID int64, model string) *svc_contracts.ModelPricingResolver {
	t.Helper()
	inputPrice := 3e-6
	outputPrice := 15e-6
	imageOutputPrice := 15e-6
	cache := newEmptyChannelCache()
	cache.pricingByGroupModel[channelModelKey{groupID: groupID, model: model}] = &svc_contracts.ChannelModelPricing{
		BillingMode:      svc_contracts.BillingModeToken,
		InputPrice:       &inputPrice,
		OutputPrice:      &outputPrice,
		ImageOutputPrice: &imageOutputPrice,
	}
	cache.channelByGroupID[groupID] = &svc_gateway.Channel{ID: groupID, Status: svc_contracts.StatusActive}
	cache.groupPlatform[groupID] = ""
	cache.loadedAt = time.Now()
	cs := &svc_contracts.ChannelService{}
	cs = seedChannelService(cs, cache)
	return svc_gateway.NewModelPricingResolver(cs, svc_orchestration.NewBillingService(&config.Config{}, nil))
}

func newOpenAITokenImageChannelPricingResolverWithTimeForTest(
	t *testing.T,
	groupID int64,
	model string,
	timePricing *svc_orchestration.ChannelTimePricing,
) *svc_contracts.ModelPricingResolver {
	t.Helper()
	resolver := newOpenAITokenImageChannelPricingResolverForTest(t, groupID, model)
	pricing := resolver.ChannelService().GetChannelModelPricing(context.Background(), groupID, model)
	require.NotNil(t, pricing)
	pricing.TimePricing = timePricing
	resolver = svc_gateway.NewModelPricingResolver(repriceChannelService(t, resolver.ChannelService(), groupID, model, pricing), resolver.BillingService())
	return resolver
}

type openAIMediaPriceGroupRepoStub struct {
	svc_contracts.GroupRepository
	group *svc_contracts.Group
	err   error
}

func (s *openAIMediaPriceGroupRepoStub) GetByIDLite(context.Context, int64) (*svc_contracts.Group, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.group, nil
}

func TestGatewayServiceCalculateRecordUsageCost_ChannelImageBillingUsesImageCount(t *testing.T) {
	groupID := int64(126)
	billingService := svc_orchestration.NewBillingService(&config.Config{}, nil)
	svc := &svc_gateway.GatewayService{
		InternalBillingService: billingService,
		InternalResolver:       newOpenAIImageChannelPricingResolverForTest(t, groupID, "gemini-image", 0.25),
	}

	cost := svc.CalculateRecordUsageCost(
		context.Background(),
		&svc_gateway.ForwardResult{Model: "gemini-image", ImageCount: 2, ImageSize: "1K"},
		&svc_contracts.APIKey{GroupID: i64p(groupID), Group: &svc_contracts.Group{ID: groupID}},
		"gemini-image",
		0.15,
		1.0,
		time.Time{},
	)

	require.NotNil(t, cost)
	require.Equal(t, string(svc_contracts.BillingModeImage), cost.BillingMode)
	require.InDelta(t, 0.5, cost.TotalCost, 1e-12)
	require.InDelta(t, 0.5, cost.ActualCost, 1e-12)
}

func TestGatewayServiceCalculateRecordUsageCost_ChannelImageBillingUsesSizeTier(t *testing.T) {
	groupID := int64(127)
	defaultPrice := 0.10
	price4K := 0.40
	cache := newEmptyChannelCache()
	cache.pricingByGroupModel[channelModelKey{groupID: groupID, model: "gemini-image"}] = &svc_contracts.ChannelModelPricing{
		BillingMode:     svc_contracts.BillingModeImage,
		PerRequestPrice: &defaultPrice,
		Intervals: []svc_contracts.PricingInterval{{
			TierLabel:       "4K",
			PerRequestPrice: &price4K,
		}},
	}
	cache.channelByGroupID[groupID] = &svc_gateway.Channel{ID: groupID, Status: svc_contracts.StatusActive}
	cache.loadedAt = time.Now()
	channelService := &svc_contracts.ChannelService{}
	channelService = seedChannelService(channelService, cache)

	svc := &svc_gateway.GatewayService{
		InternalBillingService: svc_orchestration.NewBillingService(&config.Config{}, nil),
		InternalResolver:       svc_gateway.NewModelPricingResolver(channelService, svc_orchestration.NewBillingService(&config.Config{}, nil)),
	}

	cost := svc.CalculateRecordUsageCost(
		context.Background(),
		&svc_gateway.ForwardResult{Model: "gemini-image", ImageCount: 2, ImageSize: "4K"},
		&svc_contracts.APIKey{GroupID: i64p(groupID), Group: &svc_contracts.Group{ID: groupID}},
		"gemini-image",
		1.0,
		1.0,
		time.Time{},
	)

	require.NotNil(t, cost)
	require.Equal(t, string(svc_contracts.BillingModeImage), cost.BillingMode)
	require.InDelta(t, 0.80, cost.TotalCost, 1e-12)
	require.InDelta(t, 0.80, cost.ActualCost, 1e-12)
}

func TestGatewayServiceCalculateRecordUsageCost_GroupImagePriceOverridesChannelImagePrice(t *testing.T) {
	groupID := int64(129)
	channelPrice := 0.25
	groupImagePrice2K := 0.021

	svc := &svc_gateway.GatewayService{
		InternalBillingService: svc_orchestration.NewBillingService(&config.Config{}, nil),
		InternalResolver:       newOpenAIImageChannelPricingResolverForTest(t, groupID, "gemini-image", channelPrice),
	}

	cost := svc.CalculateRecordUsageCost(
		context.Background(),
		&svc_gateway.ForwardResult{Model: "gemini-image", ImageCount: 2, ImageSize: svc_contracts.ImageBillingSize2K},
		&svc_contracts.APIKey{
			GroupID: i64p(groupID),
			Group: &svc_contracts.Group{
				ID:           groupID,
				ImagePrice2K: &groupImagePrice2K,
			},
		},
		"gemini-image",
		1.0,
		1.0,
		time.Time{},
	)

	require.NotNil(t, cost)
	require.Equal(t, string(svc_contracts.BillingModeImage), cost.BillingMode)
	require.InDelta(t, 0.042, cost.TotalCost, 1e-12)
	require.InDelta(t, 0.042, cost.ActualCost, 1e-12)
}

func TestRecordUsageKeepsCompactionSemanticFlagOrthogonalToTransport(t *testing.T) {
	logStub := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(logStub, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)

	apiKey := &svc_contracts.APIKey{ID: 20, UserID: 21, Group: &svc_contracts.Group{RateMultiplier: 1}}
	require.NoError(t, svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		NativeCompactionV2: true,
		Result: &svc_gateway.OpenAIForwardResult{
			Model:    "gpt-5",
			Stream:   true,
			Duration: time.Second,
			Usage:    svc_gateway.OpenAIUsage{InputTokens: 100, OutputTokens: 10},
		},
		APIKey:  apiKey,
		User:    &svc_contracts.User{ID: 21},
		Account: &svc_contracts.Account{ID: 22},
	}))

	require.NotNil(t, logStub.lastLog)
	require.True(t, logStub.lastLog.Stream)
	require.True(t, logStub.lastLog.NativeCompactionV2)
	require.Equal(t, svc_contracts.RequestTypeStream, svc_contracts.RequestTypeFromLegacy(logStub.lastLog.Stream, logStub.lastLog.OpenAIWSMode))
}

func TestRecordUsageMarksCyberRequestType(t *testing.T) {
	logStub := &openAIRecordUsageLogRepoStub{inserted: true}
	userStub := &openAIRecordUsageUserRepoStub{}
	subStub := &openAIRecordUsageSubRepoStub{}
	rateStub := &openAIUserGroupRateRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(logStub, userStub, subStub, rateStub)

	in := &svc_gateway.OpenAIRecordUsageInput{
		CyberBlocked:       true,
		NativeCompactionV2: true,
		Result: &svc_gateway.OpenAIForwardResult{
			Model:    "gpt-5",
			Duration: time.Second,
			Usage:    svc_gateway.OpenAIUsage{InputTokens: 100, OutputTokens: 0},
		},
		APIKey:  &svc_contracts.APIKey{ID: 2, Group: &svc_contracts.Group{RateMultiplier: 1}},
		User:    &svc_contracts.User{ID: 1},
		Account: &svc_contracts.Account{ID: 3},
	}
	require.NoError(t, svc.RecordUsage(context.Background(), in))
	require.NotNil(t, logStub.lastLog)
	require.Equal(t, svc_contracts.RequestTypeCyberBlocked, logStub.lastLog.RequestType)
	require.True(t, logStub.lastLog.NativeCompactionV2)
	require.Equal(t, 100, logStub.lastLog.InputTokens, "计费 token 不变(正常计费)")
}

func TestGatewayServiceCalculateRecordUsageCost_ChannelImageBillingNormalizesMissingSizeTier(t *testing.T) {
	groupID := int64(128)
	defaultPrice := 0.10
	price2K := 0.22
	cache := newEmptyChannelCache()
	cache.pricingByGroupModel[channelModelKey{groupID: groupID, model: "gemini-image"}] = &svc_contracts.ChannelModelPricing{
		BillingMode:     svc_contracts.BillingModeImage,
		PerRequestPrice: &defaultPrice,
		Intervals: []svc_contracts.PricingInterval{{
			TierLabel:       "2K",
			PerRequestPrice: &price2K,
		}},
	}
	cache.channelByGroupID[groupID] = &svc_gateway.Channel{ID: groupID, Status: svc_contracts.StatusActive}
	cache.loadedAt = time.Now()
	channelService := &svc_contracts.ChannelService{}
	channelService = seedChannelService(channelService, cache)

	svc := &svc_gateway.GatewayService{
		InternalBillingService: svc_orchestration.NewBillingService(&config.Config{}, nil),
		InternalResolver:       svc_gateway.NewModelPricingResolver(channelService, svc_orchestration.NewBillingService(&config.Config{}, nil)),
	}

	cost := svc.CalculateRecordUsageCost(
		context.Background(),
		&svc_gateway.ForwardResult{Model: "gemini-image", ImageCount: 2, ImageSize: ""},
		&svc_contracts.APIKey{GroupID: i64p(groupID), Group: &svc_contracts.Group{ID: groupID}},
		"gemini-image",
		1.0,
		1.0,
		time.Time{},
	)

	require.NotNil(t, cost)
	require.Equal(t, string(svc_contracts.BillingModeImage), cost.BillingMode)
	require.InDelta(t, 0.44, cost.TotalCost, 1e-12)
	require.InDelta(t, 0.44, cost.ActualCost, 1e-12)
}

func TestOpenAIGatewayServiceRecordUsage_ServiceTierDowngradedByUpstreamResponse(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	serviceTier := "priority"
	usage := svc_gateway.OpenAIUsage{InputTokens: 100, OutputTokens: 50}

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:                   "resp_service_tier_downgraded",
			ServiceTier:                 &serviceTier,
			UpstreamResponseServiceTier: "default",
			Usage:                       usage,
			Model:                       "gpt-5.4",
			Duration:                    time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 1017},
		User:    &svc_contracts.User{ID: 2017},
		Account: &svc_contracts.Account{ID: 3017, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.NotNil(t, usageRepo.lastLog.ServiceTier)
	require.Equal(t, "default", *usageRepo.lastLog.ServiceTier, "usage log must record the tier actually billed")

	baseCost, calcErr := svc.InternalBillingService.CalculateCost("gpt-5.4", svc_gateway.UsageTokens{InputTokens: 100, OutputTokens: 50}, 1.0)
	require.NoError(t, calcErr)
	require.InDelta(t, baseCost.TotalCost, usageRepo.lastLog.TotalCost, 1e-10, "a request served at default must not pay the priority price")
}

func TestOpenAIGatewayServiceRecordUsage_CodexDefaultEchoKeepsFastBilling(t *testing.T) {
	for _, accountType := range []string{svc_contracts.AccountTypeOAuth, svc_contracts.AccountTypeSetupToken} {
		t.Run(accountType, func(t *testing.T) {
			usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
			svc := newOpenAIRecordUsageServiceForTest(
				usageRepo,
				&openAIRecordUsageUserRepoStub{},
				&openAIRecordUsageSubRepoStub{},
				nil,
			)
			serviceTier := "priority"
			tokens := svc_gateway.UsageTokens{InputTokens: 100, OutputTokens: 50}

			err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
				Result: &svc_gateway.OpenAIForwardResult{
					RequestID:                   "resp_codex_default_echo",
					ServiceTier:                 &serviceTier,
					UpstreamResponseServiceTier: "default",
					Usage:                       svc_gateway.OpenAIUsage{InputTokens: tokens.InputTokens, OutputTokens: tokens.OutputTokens},
					Model:                       "gpt-5.6-sol",
					Duration:                    time.Second,
				},
				APIKey:  &svc_contracts.APIKey{ID: 1019},
				User:    &svc_contracts.User{ID: 2019},
				Account: &svc_contracts.Account{ID: 3019, Platform: svc_contracts.PlatformOpenAI, Type: accountType},
			})

			require.NoError(t, err)
			require.NotNil(t, usageRepo.lastLog)
			require.NotNil(t, usageRepo.lastLog.ServiceTier)
			require.Equal(t, "priority", *usageRepo.lastLog.ServiceTier)

			fastCost, calcErr := svc.InternalBillingService.CalculateCostWithServiceTier("gpt-5.6-sol", tokens, 1.0, "priority")
			require.NoError(t, calcErr)
			require.InDelta(t, fastCost.TotalCost, usageRepo.lastLog.TotalCost, 1e-10)
		})
	}
}

func TestOpenAIGatewayServiceRecordUsage_ShadowUsesParentCredentialTierContract(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(
		usageRepo,
		&openAIRecordUsageUserRepoStub{},
		&openAIRecordUsageSubRepoStub{},
		nil,
	)
	parentID := int64(9001)
	accountRepo := &openAIRecordUsageAccountRepoStub{account: &svc_contracts.Account{
		ID: parentID, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth,
	}}
	svc.InternalAccountRepo = accountRepo
	serviceTier := "priority"
	tokens := svc_gateway.UsageTokens{InputTokens: 100, OutputTokens: 50}

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:                   "resp_shadow_codex_default_echo",
			ServiceTier:                 &serviceTier,
			UpstreamResponseServiceTier: "default",
			Usage:                       svc_gateway.OpenAIUsage{InputTokens: tokens.InputTokens, OutputTokens: tokens.OutputTokens},
			Model:                       "gpt-5.6-sol",
			Duration:                    time.Second,
		},
		APIKey: &svc_contracts.APIKey{ID: 1020},
		User:   &svc_contracts.User{ID: 2020},
		Account: &svc_contracts.Account{
			ID: 3020, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
			ParentAccountID: &parentID,
		},
	})

	require.NoError(t, err)
	require.Equal(t, 1, accountRepo.calls)
	require.NotNil(t, usageRepo.lastLog)
	require.NotNil(t, usageRepo.lastLog.ServiceTier)
	require.Equal(t, "priority", *usageRepo.lastLog.ServiceTier)

	fastCost, calcErr := svc.InternalBillingService.CalculateCostWithServiceTier("gpt-5.6-sol", tokens, 1.0, "priority")
	require.NoError(t, calcErr)
	require.InDelta(t, fastCost.TotalCost, usageRepo.lastLog.TotalCost, 1e-10)
}

func TestOpenAIGatewayServiceRecordUsage_FreeOpenAIFastChargesStandard(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(
		usageRepo,
		&openAIRecordUsageUserRepoStub{},
		&openAIRecordUsageSubRepoStub{},
		nil,
	)
	svc.InternalResolver = svc_gateway.NewModelPricingResolver(nil, svc.InternalBillingService)
	groupID := int64(77)
	serviceTier := "priority"
	tokens := svc_gateway.UsageTokens{InputTokens: 100, OutputTokens: 50}
	inputPrice := 0.001
	outputPrice := 0.002
	fastMultiplier := 3.0
	apiKey := &svc_contracts.APIKey{
		ID:      1020,
		GroupID: &groupID,
		Group: &svc_contracts.Group{
			ID: groupID, Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive,
			Hydrated: true, RateMultiplier: 0.5, FreeOpenAIFast: true,
			ModelPricing: []svc_contracts.ChannelModelPricing{{
				Models:         []string{"gpt-5.6-sol"},
				BillingMode:    svc_contracts.BillingModeToken,
				InputPrice:     &inputPrice,
				OutputPrice:    &outputPrice,
				FastMultiplier: &fastMultiplier,
			}},
		},
	}

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:                   "resp_free_fast",
			ServiceTier:                 &serviceTier,
			UpstreamResponseServiceTier: "default",
			Usage:                       svc_gateway.OpenAIUsage{InputTokens: tokens.InputTokens, OutputTokens: tokens.OutputTokens},
			Model:                       "gpt-5.6-sol",
			Duration:                    time.Second,
		},
		APIKey:  apiKey,
		User:    &svc_contracts.User{ID: 2020},
		Account: &svc_contracts.Account{ID: 3020, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.NotNil(t, usageRepo.lastLog.ServiceTier)
	require.Equal(t, "priority", *usageRepo.lastLog.ServiceTier)
	require.InDelta(t, 0.5, usageRepo.lastLog.RateMultiplier, 1e-12)

	standardTotal := float64(tokens.InputTokens)*inputPrice + float64(tokens.OutputTokens)*outputPrice
	require.InDelta(t, standardTotal*fastMultiplier, usageRepo.lastLog.TotalCost, 1e-10)
	require.InDelta(t, standardTotal*0.5, usageRepo.lastLog.ActualCost, 1e-10)
}

func TestOpenAIGatewayServiceRecordUsage_FreeOpenAIFastMissingPricingRecordsZeroCostUsageLog(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(
		usageRepo,
		&openAIRecordUsageUserRepoStub{},
		&openAIRecordUsageSubRepoStub{},
		nil,
	)
	svc.InternalResolver = svc_gateway.NewModelPricingResolver(nil, svc.InternalBillingService)
	groupID := int64(78)
	serviceTier := "priority"
	apiKey := &svc_contracts.APIKey{
		ID:      1021,
		GroupID: &groupID,
		Group: &svc_contracts.Group{
			ID: groupID, Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive,
			Hydrated: true, RateMultiplier: 1, FreeOpenAIFast: true,
		},
	}

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:   "resp_free_fast_missing_pricing",
			ServiceTier: &serviceTier,
			Usage:       svc_gateway.OpenAIUsage{InputTokens: 1200, OutputTokens: 300},
			Model:       "pricing-missing-test-model",
			Duration:    time.Second,
		},
		APIKey:  apiKey,
		User:    &svc_contracts.User{ID: 2021},
		Account: &svc_contracts.Account{ID: 3021, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
	})

	require.NoError(t, err)
	require.Equal(t, 1, usageRepo.calls)
	require.NotNil(t, usageRepo.lastLog)
	require.Equal(t, "resp_free_fast_missing_pricing", usageRepo.lastLog.RequestID)
	require.Equal(t, 1200, usageRepo.lastLog.InputTokens)
	require.Equal(t, 300, usageRepo.lastLog.OutputTokens)
	require.NotNil(t, usageRepo.lastLog.ServiceTier)
	require.Equal(t, "priority", *usageRepo.lastLog.ServiceTier)
	require.Zero(t, usageRepo.lastLog.TotalCost)
	require.Zero(t, usageRepo.lastLog.ActualCost)
}

func TestGroupBillsOpenAIFastAtStandardRequiresOpenAIAccount(t *testing.T) {
	apiKey := &svc_contracts.APIKey{Group: &svc_contracts.Group{Platform: svc_contracts.PlatformComposite, FreeOpenAIFast: true}}

	require.True(t, svc_gateway.GroupBillsOpenAIFastAtStandard(
		apiKey,
		&svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth},
		"priority",
	))
	require.False(t, svc_gateway.GroupBillsOpenAIFastAtStandard(
		apiKey,
		&svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeAPIKey},
		"priority",
	))
}

func TestOpenAIGatewayServiceRecordUsage_ServiceTierNeverRaisedByUpstreamResponse(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	usage := svc_gateway.OpenAIUsage{InputTokens: 100, OutputTokens: 50}

	err := svc.RecordUsage(context.Background(), &svc_gateway.OpenAIRecordUsageInput{
		Result: &svc_gateway.OpenAIForwardResult{
			RequestID:                   "resp_service_tier_not_raised",
			UpstreamResponseServiceTier: "priority",
			Usage:                       usage,
			Model:                       "gpt-5.4",
			Duration:                    time.Second,
		},
		APIKey:  &svc_contracts.APIKey{ID: 1018},
		User:    &svc_contracts.User{ID: 2018},
		Account: &svc_contracts.Account{ID: 3018, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.Nil(t, usageRepo.lastLog.ServiceTier)

	baseCost, calcErr := svc.InternalBillingService.CalculateCost("gpt-5.4", svc_gateway.UsageTokens{InputTokens: 100, OutputTokens: 50}, 1.0)
	require.NoError(t, calcErr)
	require.InDelta(t, baseCost.TotalCost, usageRepo.lastLog.TotalCost, 1e-10)
}
