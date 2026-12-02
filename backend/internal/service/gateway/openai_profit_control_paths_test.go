package gateway_test

import (
	context "context"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	ctxkey "github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	svc_accountusage "github.com/Wei-Shaw/sub2api/internal/service/accountusage"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func profitControlWSAccount(id int64, rate float64, now time.Time) svc_contracts.Account {
	account := upstreamCostTestAccount(id, svc_contracts.UpstreamBillingProbeStatusOK, rate, now.Add(-time.Minute), 30*time.Minute)
	profitControlTestAccountWithRate(account, rate)
	account.Status = svc_contracts.StatusActive
	account.Schedulable = true
	account.Concurrency = 2
	account.Extra["openai_apikey_responses_websockets_v2_enabled"] = true
	return *account
}

// previous_response_id 粘连：利润不合格 → 跳过复用但不删绑定；倍率恢复 → 重新粘连。
func TestProfitControl_PreviousResponseStickyVetoKeepsBinding(t *testing.T) {
	ctx := profitControlTestCtx(profitControlTestGroup(23, 0.5, 0))
	groupID := int64(23)
	now := time.Now()
	expensive := profitControlWSAccount(31, 0.8, now)

	cache := &stubGatewayCache{}
	store := svc_gateway.NewOpenAIWSStateStore(cache)
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        stubOpenAIAccountRepo{accounts: []svc_contracts.Account{expensive}},
		Cache:                      cache,
		Cfg:                        newOpenAIWSV2TestConfig(),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(stubConcurrencyCache{}),
		OpenaiWSStateStore:         store,
	}
	require.NoError(t, store.BindResponseAccount(ctx, groupID, "resp_profit", expensive.ID, time.Hour))

	selection, err := svc.SelectAccountByPreviousResponseID(ctx, &groupID, "resp_profit", "gpt-5.1", nil, false)
	require.NoError(t, err)
	require.Nil(t, selection, "上游倍率 0.8 超过阈值 0.5 的账号不应继续命中 previous_response_id 粘连")

	// 利润不合格与 quota auto-pause 同为暂时状态：绑定必须保留。
	boundAccountID, getErr := store.GetResponseAccount(ctx, groupID, "resp_profit")
	require.NoError(t, getErr)
	require.Equal(t, expensive.ID, boundAccountID)

	// 上游倍率回落（探测刷新）后同一绑定重新可用。
	recovered := profitControlWSAccount(31, 0.3, time.Now())
	svc.InternalAccountRepo = stubOpenAIAccountRepo{accounts: []svc_contracts.Account{recovered}}
	selection, err = svc.SelectAccountByPreviousResponseID(ctx, &groupID, "resp_profit", "gpt-5.1", nil, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.Equal(t, recovered.ID, selection.Account.ID)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

// legacy 引擎（高级调度器关闭）：候选过滤、全排除错误语义与既有语义一致。
func TestProfitControl_LegacyEngineFiltersCandidates(t *testing.T) {
	now := time.Now()
	cheap := upstreamCostTestAccount(41, svc_contracts.UpstreamBillingProbeStatusOK, 0.3, now.Add(-time.Minute), 30*time.Minute)
	expensive := upstreamCostTestAccount(42, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute)
	profitControlTestAccountWithRate(cheap, 0.3)
	profitControlTestAccountWithRate(expensive, 0.8)
	for _, account := range []*svc_contracts.Account{cheap, expensive} {
		account.Status = svc_contracts.StatusActive
		account.Schedulable = true
		account.Concurrency = 2
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        stubOpenAIAccountRepo{accounts: []svc_contracts.Account{*cheap, *expensive}},
		Cfg:                        &config.Config{},
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("false"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(stubConcurrencyCache{}),
	}
	groupID := int64(7)

	t.Run("legacy path only admits profitable accounts", func(t *testing.T) {
		ctx := profitControlTestCtx(profitControlTestGroup(groupID, 0.5, 0))
		for i := 0; i < 5; i++ {
			selection, _, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
			require.NoError(t, err)
			require.NotNil(t, selection)
			require.Equal(t, cheap.ID, selection.Account.ID)
			if selection.ReleaseFunc != nil {
				selection.ReleaseFunc()
			}
		}
	})

	t.Run("legacy path all excluded returns standard error", func(t *testing.T) {
		ctx := profitControlTestCtx(profitControlTestGroup(groupID, 0.7, 0.1))
		selection, _, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
		require.Nil(t, selection)
		require.Error(t, err)
		require.True(t, errors.Is(err, svc_gateway.ErrNoAvailableAccounts))
	})

	t.Run("legacy path keeps official behavior when gate disabled", func(t *testing.T) {
		group := profitControlTestGroup(groupID, 0.7, 0.1)
		group.ProfitControlEnabled = false
		selection, _, err := svc.SelectAccountWithScheduler(profitControlTestCtx(group), &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
		require.NoError(t, err)
		require.NotNil(t, selection)
		if selection.ReleaseFunc != nil {
			selection.ReleaseFunc()
		}
	})
}

// failover：可盈利账号因失败被排除后，剩余不合格账号不得被"放回"候选。
func TestProfitControl_FailoverDoesNotReadmitExcluded(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	defer svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	now := time.Now()
	cheap := upstreamCostTestAccount(51, svc_contracts.UpstreamBillingProbeStatusOK, 0.3, now.Add(-time.Minute), 30*time.Minute)
	expensive := upstreamCostTestAccount(52, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute)
	profitControlTestAccountWithRate(cheap, 0.3)
	profitControlTestAccountWithRate(expensive, 0.8)
	for _, account := range []*svc_contracts.Account{cheap, expensive} {
		account.Status = svc_contracts.StatusActive
		account.Schedulable = true
		account.Concurrency = 2
	}
	cache := &upstreamCostTrackingConcurrencyCache{loadMap: map[int64]*svc_contracts.AccountLoadInfo{
		cheap.ID:     {AccountID: cheap.ID},
		expensive.ID: {AccountID: expensive.ID},
	}}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{*cheap, *expensive}},
		Cfg:                        &config.Config{},
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(cache),
	}
	groupID := int64(7)
	ctx := profitControlTestCtx(profitControlTestGroup(groupID, 0.5, 0))

	// 模拟 failover：上一轮失败的 cheap 已进入 excludedIDs，仅剩 expensive 不合格。
	excluded := map[int64]struct{}{cheap.ID: {}}
	selection, _, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "", "gpt-test", excluded, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.Nil(t, selection, "failover 后不得回收利润不合格账号")
	require.Error(t, err)
	require.True(t, errors.Is(err, svc_gateway.ErrNoAvailableAccounts))
	require.Contains(t, err.Error(), svc_contracts.OpenAIProfitFilterReasonThreshold+"=1")
}

// 抢槽后终检：候选构建后才变得不合格的账号（状态竞态）在取得槽位前被拦截。
func TestProfitControl_PostSlotRecheckVetoes(t *testing.T) {
	now := time.Now()
	expensive := upstreamCostTestAccount(61, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute)
	profitControlTestAccountWithRate(expensive, 0.8)
	expensive.Status = svc_contracts.StatusActive
	expensive.Schedulable = true
	expensive.Concurrency = 2

	cache := &upstreamCostTrackingConcurrencyCache{}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: &svc_gateway.OpenAIGatewayService{
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(cache),
	}}
	ctx := context.WithValue(context.Background(), svc_contracts.OpenAIProfitControlGateCtxKey{}, &svc_contracts.OpenAIProfitControlGate{
		Threshold:         0.5,
		InternalPricingAt: now,
	})
	selectionOrder := []svc_gateway.OpenAIAccountCandidateScore{{
		InternalAccount: expensive,
		LoadInfo:        &svc_contracts.AccountLoadInfo{AccountID: expensive.ID},
	}}

	selection, _, err := scheduler.TryAcquireOpenAISelectionOrder(ctx, svc_gateway.OpenAIAccountScheduleRequest{Platform: svc_contracts.PlatformOpenAI}, selectionOrder)
	require.NoError(t, err)
	require.Nil(t, selection, "抢槽终检必须拦截候选构建后才不合格的账号")
	require.Equal(t, cache.totalAcquires(), cache.releaseCount(expensive.ID), "被拦截账号不得泄漏并发槽位")
}

// 倍率恢复：探测刷新回落到阈值内后，此前被排除的账号重新参与调度。
func TestProfitControl_RateRecoveryReadmitsAccount(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	defer svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	now := time.Now()
	expensive := upstreamCostTestAccount(71, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute)
	profitControlTestAccountWithRate(expensive, 0.8)
	expensive.Status = svc_contracts.StatusActive
	expensive.Schedulable = true
	expensive.Concurrency = 2
	cache := &upstreamCostTrackingConcurrencyCache{loadMap: map[int64]*svc_contracts.AccountLoadInfo{
		expensive.ID: {AccountID: expensive.ID},
	}}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{*expensive}},
		Cfg:                        &config.Config{},
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(cache),
	}
	groupID := int64(7)
	ctx := profitControlTestCtx(profitControlTestGroup(groupID, 0.5, 0))

	selection, _, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.Nil(t, selection)
	require.Error(t, err)

	// 同步/手工写回：账号倍率回落到 0.3（阈值 0.5 内）后自动恢复参与。
	recovered := upstreamCostTestAccount(71, svc_contracts.UpstreamBillingProbeStatusOK, 0.3, time.Now().Add(-time.Minute), 30*time.Minute)
	profitControlTestAccountWithRate(recovered, 0.3)
	recovered.Status = svc_contracts.StatusActive
	recovered.Schedulable = true
	recovered.Concurrency = 2
	svc.InternalAccountRepo = schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{*recovered}}

	selection, _, err = svc.SelectAccountWithScheduler(ctx, &groupID, "", "", "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.Equal(t, recovered.ID, selection.Account.ID)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

type profitControlUserRateRepo struct {
	svc_contracts.UserGroupRateRepository
	rate *float64
}

func (r profitControlUserRateRepo) GetByUserAndGroup(context.Context, int64, int64) (*float64, error) {
	return r.rate, nil
}

// D 必须取请求用户的真实倍率：有用户覆盖时用覆盖值，绝不退回分组默认。
func TestProfitControl_GateUsesUserOverrideRate(t *testing.T) {
	override := 0.5
	svc := &svc_gateway.OpenAIGatewayService{
		UserGroupRateResolver: svc_gateway.NewUserGroupRateResolver(
			profitControlUserRateRepo{rate: &override}, nil, time.Minute, nil, "test.profit",
		),
	}
	groupID := int64(7)
	group := profitControlTestGroup(groupID, 0, 0)
	group.RateMultiplier = 2.0

	ctx := context.WithValue(profitControlTestCtx(group), ctxkey.UserID, int64(42))
	gate := svc.ResolveOpenAIProfitControlGate(ctx, &groupID)
	require.NotNil(t, gate)
	require.InDelta(t, 0.5, gate.Threshold, 1e-12, "阈值必须基于用户覆盖倍率 0.5，而不是分组默认 2.0")

	// 无用户身份（内部调用）时按分组默认倍率计算。
	gate = svc.ResolveOpenAIProfitControlGate(profitControlTestCtx(group), &groupID)
	require.NotNil(t, gate)
	require.InDelta(t, 2.0, gate.Threshold, 1e-12)
}

type profitControlGroupRepo struct {
	svc_contracts.GroupRepository
	group *svc_contracts.Group
}

func (r profitControlGroupRepo) GetByIDLite(context.Context, int64) (*svc_contracts.Group, error) {
	return r.group, nil
}

// GetByID 故意 panic：利润门只需要分组配置，不需要 GetByID 附带的账号计数
// 聚合查询。装门走 GetByID 会在 composite/模型路由/fallback 的每次装门（WS
// 每 turn 一次）上多打一条聚合，且发生在「是否启用利润控制」判定之前。
func (r profitControlGroupRepo) GetByID(context.Context, int64) (*svc_contracts.Group, error) {
	panic("profit control gate must read groups via GetByIDLite (no account-count aggregation)")
}

// composite 路由：门配置取被调度成员分组，D 取请求真实计费分组（ctx 认证分组）。
func TestProfitControl_CompositeUsesBillingGroupRate(t *testing.T) {
	memberGroupID := int64(7)
	memberGroup := profitControlTestGroup(memberGroupID, 0.5, 0)
	memberGroup.RateMultiplier = 99 // 若 D 误取成员分组倍率，阈值会是 49.5

	billingGroup := &svc_contracts.Group{
		ID:             1001,
		Platform:       svc_contracts.PlatformComposite,
		Status:         svc_contracts.StatusActive,
		Hydrated:       true,
		RateMultiplier: 1.0,
	}
	svc := &svc_gateway.OpenAIGatewayService{
		SchedulerSnapshot: svc_orchestration.NewSchedulerSnapshotService(nil, nil, nil, profitControlGroupRepo{group: memberGroup}, nil),
	}

	ctx := profitControlTestCtx(billingGroup)
	gate := svc.ResolveOpenAIProfitControlGate(ctx, &memberGroupID)
	require.NotNil(t, gate)
	require.InDelta(t, 0.5, gate.Threshold, 1e-12, "D 必须来自计费分组（composite 父分组）倍率 1.0")
}

// legacy 引擎与 DB recheck 共用的资格判定直接覆盖利润门。
func TestProfitControl_EligibilityFunctionVetoes(t *testing.T) {
	now := time.Now()
	gateCtx := context.WithValue(context.Background(), svc_contracts.OpenAIProfitControlGateCtxKey{}, &svc_contracts.OpenAIProfitControlGate{
		Threshold:         0.5,
		InternalPricingAt: now,
	})
	cheap := upstreamCostTestAccount(81, svc_contracts.UpstreamBillingProbeStatusOK, 0.3, now.Add(-time.Minute), 30*time.Minute)
	expensive := upstreamCostTestAccount(82, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute)
	profitControlTestAccountWithRate(cheap, 0.3)
	profitControlTestAccountWithRate(expensive, 0.8)
	for _, account := range []*svc_contracts.Account{cheap, expensive} {
		account.Status = svc_contracts.StatusActive
		account.Schedulable = true
	}

	require.True(t, svc_accountusage.IsOpenAICompatibleAccountEligibleForRequest(gateCtx, cheap, svc_contracts.PlatformOpenAI, "", false, ""))
	require.False(t, svc_accountusage.IsOpenAICompatibleAccountEligibleForRequest(gateCtx, expensive, svc_contracts.PlatformOpenAI, "", false, ""))
	// 无门时保持既有行为。
	require.True(t, svc_accountusage.IsOpenAICompatibleAccountEligibleForRequest(context.Background(), expensive, svc_contracts.PlatformOpenAI, "", false, ""))
}

// legacy 引擎粘性写回（评审 M-Legacy 回归）：门下选号阶段不得直写粘性——
// 终检否决的账号不能成为新绑定；无门保持官方 eager 绑定与原 TTL 语义。
func TestProfitControl_LegacyEngineDefersStickyBindingUnderGate(t *testing.T) {
	now := time.Now()
	cheap := upstreamCostTestAccount(45, svc_contracts.UpstreamBillingProbeStatusOK, 0.3, now.Add(-time.Minute), 30*time.Minute)
	expensive := upstreamCostTestAccount(46, svc_contracts.UpstreamBillingProbeStatusOK, 0.8, now.Add(-time.Minute), 30*time.Minute)
	profitControlTestAccountWithRate(cheap, 0.3)
	profitControlTestAccountWithRate(expensive, 0.8)
	for _, account := range []*svc_contracts.Account{cheap, expensive} {
		account.Status = svc_contracts.StatusActive
		account.Schedulable = true
		account.Concurrency = 2
	}
	groupID := int64(9)
	const sessionHash = "legacy-sticky"
	newSvc := func(bindings map[string]int64) (*svc_gateway.OpenAIGatewayService, *schedulerTestGatewayCache) {
		cache := &schedulerTestGatewayCache{sessionBindings: bindings}
		return &svc_gateway.OpenAIGatewayService{
			InternalAccountRepo:        stubOpenAIAccountRepo{accounts: []svc_contracts.Account{*cheap, *expensive}},
			Cfg:                        &config.Config{},
			InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("false"),
			InternalConcurrencyService: svc_orchestration.NewConcurrencyService(stubConcurrencyCache{}),
			Cache:                      cache,
		}, cache
	}

	t.Run("gated selection defers binding to terminal admission", func(t *testing.T) {
		svc, cache := newSvc(map[string]int64{})
		ctx := profitControlTestCtx(profitControlTestGroup(groupID, 0.5, 0))
		selection, _, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", sessionHash, "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
		require.NoError(t, err)
		require.NotNil(t, selection)
		require.Equal(t, cheap.ID, selection.Account.ID)
		require.Empty(t, cache.sessionBindings, "门下 legacy 选号阶段不得直写粘性绑定")
		require.True(t, selection.ProfitGateActive(), "legacy 选号结果同样携带门")
		if selection.ReleaseFunc != nil {
			selection.ReleaseFunc()
		}
	})

	t.Run("ungated selection keeps official eager binding", func(t *testing.T) {
		svc, cache := newSvc(map[string]int64{})
		group := profitControlTestGroup(groupID, 0.5, 0)
		group.ProfitControlEnabled = false
		selection, _, err := svc.SelectAccountWithScheduler(profitControlTestCtx(group), &groupID, "", sessionHash, "gpt-test", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
		require.NoError(t, err)
		require.NotNil(t, selection)
		require.NotEmpty(t, cache.sessionBindings, "无门时 legacy 选号保持官方 eager 绑定")
		if selection.ReleaseFunc != nil {
			selection.ReleaseFunc()
		}
	})
}
