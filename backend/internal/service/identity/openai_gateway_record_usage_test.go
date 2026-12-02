package identity_test

import (
	context "context"

	testing "testing"

	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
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
