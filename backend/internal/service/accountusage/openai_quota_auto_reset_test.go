package accountusage_test

import (
	context "context"
	json "encoding/json"
	errors "errors"
	svc_accountusage "github.com/Wei-Shaw/sub2api/internal/service/accountusage"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	sync "sync"
	atomic "sync/atomic"
	testing "testing"
	time "time"
)

func TestNormalizeOpenAIAutoResetCreditExtra(t *testing.T) {
	t.Run("历史账号默认关闭", func(t *testing.T) {
		account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
		config := svc_accountusage.ResolveOpenAIAutoResetCreditConfig(account)
		require.False(t, config.Enabled)
		require.Equal(t, 1.0, config.Threshold5h)
		require.Equal(t, 1.0, config.Threshold7d)
	})

	t.Run("开启时补齐两个百分百阈值并剥离运行态", func(t *testing.T) {
		extra, err := svc_administration.NormalizeOpenAIAutoResetCreditExtra(svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeOAuth, false, map[string]any{
			svc_contracts.OpenAIAutoResetCreditEnabledExtraKey: true,
			svc_contracts.OpenAIAutoResetCreditStateExtraKey:   map[string]any{"status": "success"},
		})
		require.NoError(t, err)
		require.Equal(t, 1.0, extra[svc_contracts.OpenAIAutoResetCredit5hThresholdExtraKey])
		require.Equal(t, 1.0, extra[svc_contracts.OpenAIAutoResetCredit7dThresholdExtraKey])
		require.NotContains(t, extra, svc_contracts.OpenAIAutoResetCreditStateExtraKey)
	})

	t.Run("阈值和账号类型严格校验", func(t *testing.T) {
		_, err := svc_administration.NormalizeOpenAIAutoResetCreditExtra(svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeOAuth, false, map[string]any{
			svc_contracts.OpenAIAutoResetCreditEnabledExtraKey:     true,
			svc_contracts.OpenAIAutoResetCredit5hThresholdExtraKey: 0.0009,
		})
		require.Error(t, err)

		_, err = svc_administration.NormalizeOpenAIAutoResetCreditExtra(svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeOAuth, true, map[string]any{
			svc_contracts.OpenAIAutoResetCreditEnabledExtraKey: true,
		})
		require.Error(t, err)
	})
}

func TestShouldAutoPauseOpenAIAccountByQuota_AutoResetCreditStates(t *testing.T) {
	now := time.Now().UTC()
	baseExtra := map[string]any{
		svc_contracts.OpenAIAutoResetCreditEnabledExtraKey:     true,
		svc_contracts.OpenAIAutoResetCredit5hThresholdExtraKey: 1.0,
		svc_contracts.OpenAIAutoResetCredit7dThresholdExtraKey: 1.0,
		"auto_pause_5h_threshold":                              0.8,
		"auto_pause_7d_disabled":                               true,
		"codex_5h_used_percent":                                90.0,
		"codex_usage_updated_at":                               now.Format(time.RFC3339),
		"codex_5h_reset_at":                                    now.Add(time.Hour).Format(time.RFC3339),
	}

	t.Run("卡状态未知时暂停并触发异步查询", func(t *testing.T) {
		account := &svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Extra: svc_administration.CloneOpenAIAutoResetExtra(baseExtra)}
		paused, decision := svc_accountusage.ShouldAutoPauseOpenAIAccountByQuota(context.Background(), account)
		require.True(t, paused)
		require.Equal(t, "quota_auto_reset_credit_check_5h", decision.InternalReason)
	})

	t.Run("明确有卡时允许继续到用卡阈值", func(t *testing.T) {
		extra := svc_administration.CloneOpenAIAutoResetExtra(baseExtra)
		extra[svc_contracts.OpenAIAutoResetCreditStateExtraKey] = svc_accountusage.OpenAIAutoResetCreditState{
			Status: svc_accountusage.OpenAIAutoResetStatusAvailable, AvailableCount: 1, CheckedAt: now.Format(time.RFC3339),
		}
		account := &svc_contracts.Account{ID: 2, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Extra: extra}
		paused, _ := svc_accountusage.ShouldAutoPauseOpenAIAccountByQuota(context.Background(), account)
		require.False(t, paused)
	})

	t.Run("达到用卡阈值后即使有卡也退出调度", func(t *testing.T) {
		extra := svc_administration.CloneOpenAIAutoResetExtra(baseExtra)
		extra["codex_5h_used_percent"] = 100.0
		extra[svc_contracts.OpenAIAutoResetCreditStateExtraKey] = svc_accountusage.OpenAIAutoResetCreditState{
			Status: svc_accountusage.OpenAIAutoResetStatusAvailable, AvailableCount: 1, CheckedAt: now.Format(time.RFC3339),
		}
		account := &svc_contracts.Account{ID: 3, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Extra: extra}
		paused, decision := svc_accountusage.ShouldAutoPauseOpenAIAccountByQuota(context.Background(), account)
		require.True(t, paused)
		require.Equal(t, "quota_auto_reset_pending_5h", decision.InternalReason)
	})

	t.Run("自然窗口重置后清除动态阻塞", func(t *testing.T) {
		extra := svc_administration.CloneOpenAIAutoResetExtra(baseExtra)
		extra["codex_5h_used_percent"] = 100.0
		extra["codex_5h_reset_at"] = now.Add(-time.Second).Format(time.RFC3339)
		extra[svc_contracts.OpenAIAutoResetCreditStateExtraKey] = svc_accountusage.OpenAIAutoResetCreditState{
			Status: svc_accountusage.OpenAIAutoResetStatusFailed, TriggerWindow: "5h", ErrorCode: "RESET_FAILED",
		}
		account := &svc_contracts.Account{ID: 4, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Extra: extra}
		paused, _ := svc_accountusage.ShouldAutoPauseOpenAIAccountByQuota(context.Background(), account)
		require.False(t, paused)
	})
}

func TestNotifyOpenAIAutoResetFromScheduler_CoolsDownPerAccount(t *testing.T) {
	svc := &svc_accountusage.OpenAIQuotaAutoResetService{Ctx: context.Background(), InternalQueue: make(chan int64, 8)}
	svc_accountusage.SetOpenAIAutoResetNotifier(svc)
	t.Cleanup(func() { svc_accountusage.ClearOpenAIAutoResetNotifier(svc) })

	const accountA, accountB int64 = 9_900_001, 9_900_002
	t.Cleanup(func() {
		svc_accountusage.OpenAIAutoResetSchedulerNotifiedAt.Delete(accountA)
		svc_accountusage.OpenAIAutoResetSchedulerNotifiedAt.Delete(accountB)
	})
	drain := func() []int64 {
		var got []int64
		for {
			select {
			case id := <-svc.InternalQueue:
				svc.InternalPending.Delete(id)
				got = append(got, id)
			default:
				return got
			}
		}
	}

	base := time.Now()
	require.True(t, svc_accountusage.NotifyOpenAIAutoResetFromSchedulerAt(accountA, base))
	require.Equal(t, []int64{accountA}, drain())

	require.False(t, svc_accountusage.NotifyOpenAIAutoResetFromSchedulerAt(accountA, base.Add(10*time.Second)), "冷却期内同一账号不重复通知")
	require.Empty(t, drain())

	require.True(t, svc_accountusage.NotifyOpenAIAutoResetFromSchedulerAt(accountB, base.Add(10*time.Second)), "冷却按账号独立")
	require.Equal(t, []int64{accountB}, drain())

	require.True(t, svc_accountusage.NotifyOpenAIAutoResetFromSchedulerAt(accountA, base.Add(svc_accountusage.OpenAIAutoResetSchedulerNotifyCooldown)))
	require.Equal(t, []int64{accountA}, drain())
}

func TestSelectOpenAIAutoResetCandidate_FailsClosed(t *testing.T) {
	candidates := []svc_accountusage.OpenAIAutoResetCreditCandidate{
		{ID: "later", ExpiresAt: "2026-09-02T00:00:00Z"},
		{ID: "earlier", ExpiresAt: "2026-09-01T00:00:00Z"},
	}
	selected, err := svc_accountusage.SelectOpenAIAutoResetCandidate(candidates, 2, nil, "cycle-a")
	require.NoError(t, err)
	require.Equal(t, "earlier", selected.ID)

	_, err = svc_accountusage.SelectOpenAIAutoResetCandidate([]svc_accountusage.OpenAIAutoResetCreditCandidate{
		{ExpiresAt: "2026-09-01T00:00:00Z"},
	}, 1, nil, "cycle-a")
	require.Error(t, err)

	_, err = svc_accountusage.SelectOpenAIAutoResetCandidate(candidates, 2, &svc_accountusage.OpenAIAutoResetCreditState{
		AttemptCycleHash: "cycle-a", AttemptCreditHash: svc_accountusage.ShortOpenAIAutoResetHash("missing"),
	}, "cycle-a")
	require.Error(t, err, "模糊结果后原卡消失时不得切换下一张卡")
}

func TestOpenAIQuotaAutoResetService_AssessesIndependentWindows(t *testing.T) {
	service := &svc_accountusage.OpenAIQuotaAutoResetService{}
	account := &svc_contracts.Account{Extra: map[string]any{
		"auto_pause_5h_disabled": true,
		"auto_pause_7d_disabled": true,
	}}
	config := svc_accountusage.OpenAIAutoResetCreditConfig{Enabled: true, Threshold5h: 0.8, Threshold7d: 0.9}
	tests := []struct {
		name       string
		fiveHour   float64
		sevenDay   float64
		wantWindow string
	}{
		{name: "5h", fiveHour: 0.8, sevenDay: 0.2, wantWindow: "5h"},
		{name: "7d", fiveHour: 0.2, sevenDay: 0.9, wantWindow: "7d"},
		{name: "同时触发", fiveHour: 0.95, sevenDay: 0.95, wantWindow: "5h+7d"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assessment := service.BuildAssessment(account, config, test.fiveHour, test.sevenDay)
			require.True(t, assessment.ResetReached)
			require.Equal(t, test.wantWindow, assessment.InternalTriggerWindow)
		})
	}
}

type autoResetTestAccountRepo struct {
	svc_contracts.AccountRepository
	mu      sync.Mutex
	account *svc_contracts.Account
}

func (r *autoResetTestAccountRepo) GetByID(_ context.Context, id int64) (*svc_contracts.Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	copy := *r.account
	copy.Extra = svc_administration.CloneOpenAIAutoResetExtra(r.account.Extra)
	return &copy, nil
}

func (r *autoResetTestAccountRepo) UpdateExtra(_ context.Context, id int64, updates map[string]any) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.account.Extra == nil {
		r.account.Extra = make(map[string]any)
	}
	for key, value := range updates {
		r.account.Extra[key] = value
	}
	return nil
}

type autoResetTestQuota struct {
	usage        *svc_accountusage.OpenAIQuotaUsage
	resetCalls   atomic.Int32
	resetEntered chan struct{}
	releaseReset chan struct{}
	enterOnce    sync.Once
	mu           sync.Mutex
	resetArgs    [][2]string
	failFirst    bool
	queryCalls   atomic.Int32
	queryErr     error
}

func (q *autoResetTestQuota) QueryUsage(context.Context, int64) (*svc_accountusage.OpenAIQuotaUsage, error) {
	q.queryCalls.Add(1)
	if q.queryErr != nil {
		return nil, q.queryErr
	}
	copy := *q.usage
	return &copy, nil
}

func (q *autoResetTestQuota) CacheResetCreditsSnapshot(context.Context, int64, *svc_accountusage.OpenAIRateLimitResetCredits) error {
	return nil
}

func (q *autoResetTestQuota) CachePostResetSnapshot(context.Context, int64, *svc_accountusage.OpenAIQuotaUsage) error {
	return nil
}

func (q *autoResetTestQuota) ResetCreditTargeted(_ context.Context, _ int64, creditID, redeemRequestID string) (*svc_accountusage.OpenAIQuotaResetResult, error) {
	if creditID == "" || redeemRequestID == "" {
		panic("targeted reset identifiers must be present")
	}
	call := q.resetCalls.Add(1)
	q.mu.Lock()
	q.resetArgs = append(q.resetArgs, [2]string{creditID, redeemRequestID})
	q.mu.Unlock()
	if q.failFirst && call == 1 {
		return nil, context.DeadlineExceeded
	}
	if q.resetEntered != nil {
		q.enterOnce.Do(func() { close(q.resetEntered) })
	}
	if q.releaseReset != nil {
		<-q.releaseReset
	}
	return &svc_accountusage.OpenAIQuotaResetResult{Code: "ok", WindowsReset: 2}, nil
}

type autoResetTestRecoverer struct{}

func (autoResetTestRecoverer) RecoverAccountState(context.Context, int64, svc_contracts.AccountRecoveryOptions) (*svc_contracts.SuccessfulTestRecoveryResult, error) {
	return &svc_contracts.SuccessfulTestRecoveryResult{ClearedRateLimit: true}, nil
}

func TestOpenAIQuotaAutoResetService_ConcurrentInstancesConsumeOnce(t *testing.T) {
	now := time.Now().UTC()
	account := &svc_contracts.Account{
		ID: 99, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth,
		Status: svc_contracts.StatusActive, Schedulable: true,
		Extra: map[string]any{
			svc_contracts.OpenAIAutoResetCreditEnabledExtraKey:     true,
			svc_contracts.OpenAIAutoResetCredit5hThresholdExtraKey: 1.0,
			svc_contracts.OpenAIAutoResetCredit7dThresholdExtraKey: 1.0,
			"codex_5h_used_percent":                                100.0,
			"codex_7d_used_percent":                                10.0,
			"codex_usage_updated_at":                               now.Format(time.RFC3339),
			"codex_5h_reset_at":                                    now.Add(time.Hour).Format(time.RFC3339),
			"codex_7d_reset_at":                                    now.Add(24 * time.Hour).Format(time.RFC3339),
		},
	}
	repo := &autoResetTestAccountRepo{account: account}
	usage := &svc_accountusage.OpenAIQuotaUsage{
		FetchedAt: now.Unix(),
		RateLimit: &svc_accountusage.OpenAIRateLimit{
			PrimaryWindow:   &svc_accountusage.OpenAIRateLimitWindow{UsedPercent: 100, LimitWindowSeconds: 5 * 60 * 60, ResetAfterSeconds: 3600, ResetAt: now.Add(time.Hour).Unix()},
			SecondaryWindow: &svc_accountusage.OpenAIRateLimitWindow{UsedPercent: 10, LimitWindowSeconds: 7 * 24 * 60 * 60, ResetAfterSeconds: 86400, ResetAt: now.Add(24 * time.Hour).Unix()},
		},
		RateLimitResetCredits: &svc_accountusage.OpenAIRateLimitResetCredits{
			AvailableCount: 1,
			Credits:        []svc_accountusage.OpenAIRateLimitResetCreditDetail{{ExpiresAt: now.Add(48 * time.Hour).Format(time.RFC3339)}},
		},
		InternalAutoResetCandidates: []svc_accountusage.OpenAIAutoResetCreditCandidate{{ID: "credit-sensitive-id", ExpiresAt: now.Add(48 * time.Hour).Format(time.RFC3339)}},
	}
	quota := &autoResetTestQuota{usage: usage, resetEntered: make(chan struct{}), releaseReset: make(chan struct{})}
	idempotencyRepo := newInMemoryIdempotencyRepo()
	config := svc_orchestration.DefaultIdempotencyConfig()
	config.ObserveOnly = false
	config.ProcessingTimeout = time.Second
	serviceA := svc_accountusage.NewOpenAIQuotaAutoResetService(repo, quota, autoResetTestRecoverer{}, svc_orchestration.NewIdempotencyCoordinator(idempotencyRepo, config), nil, nil, nil)
	serviceB := svc_accountusage.NewOpenAIQuotaAutoResetService(repo, quota, autoResetTestRecoverer{}, svc_orchestration.NewIdempotencyCoordinator(idempotencyRepo, config), nil, nil, nil)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_ = serviceA.EvaluateAccount(context.Background(), account.ID)
	}()
	<-quota.resetEntered
	go func() {
		defer wg.Done()
		_ = serviceB.EvaluateAccount(context.Background(), account.ID)
	}()
	time.Sleep(50 * time.Millisecond)
	close(quota.releaseReset)
	wg.Wait()

	require.Equal(t, int32(1), quota.resetCalls.Load())
	repo.mu.Lock()
	state := svc_accountusage.OpenAIAutoResetStateFromExtra(repo.account.Extra)
	repo.mu.Unlock()
	require.NotNil(t, state)
	require.Equal(t, svc_accountusage.OpenAIAutoResetStatusSuccess, state.Status)
	encodedState, err := json.Marshal(state)
	require.NoError(t, err)
	require.NotContains(t, string(encodedState), "credit-sensitive-id")
}

func TestOpenAIQuotaAutoResetService_TimeoutRetryReusesRequestBody(t *testing.T) {
	now := time.Now().UTC()
	account := &svc_contracts.Account{
		ID: 100, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth,
		Status: svc_contracts.StatusActive, Schedulable: true,
		Extra: map[string]any{
			svc_contracts.OpenAIAutoResetCreditEnabledExtraKey:     true,
			svc_contracts.OpenAIAutoResetCredit5hThresholdExtraKey: 1.0,
			svc_contracts.OpenAIAutoResetCredit7dThresholdExtraKey: 1.0,
			"codex_5h_used_percent":                                100.0,
			"codex_usage_updated_at":                               now.Format(time.RFC3339),
			"codex_5h_reset_at":                                    now.Add(time.Hour).Format(time.RFC3339),
		},
	}
	repo := &autoResetTestAccountRepo{account: account}
	expiresAt := now.Add(48 * time.Hour).Format(time.RFC3339)
	quota := &autoResetTestQuota{
		failFirst: true,
		usage: &svc_accountusage.OpenAIQuotaUsage{
			FetchedAt: now.Unix(),
			RateLimit: &svc_accountusage.OpenAIRateLimit{
				PrimaryWindow: &svc_accountusage.OpenAIRateLimitWindow{UsedPercent: 100, LimitWindowSeconds: 5 * 60 * 60, ResetAfterSeconds: 3600, ResetAt: now.Add(time.Hour).Unix()},
			},
			RateLimitResetCredits: &svc_accountusage.OpenAIRateLimitResetCredits{
				AvailableCount: 1,
				Credits:        []svc_accountusage.OpenAIRateLimitResetCreditDetail{{ExpiresAt: expiresAt}},
			},
			InternalAutoResetCandidates: []svc_accountusage.OpenAIAutoResetCreditCandidate{{ID: "retry-credit", ExpiresAt: expiresAt}},
		},
	}
	idempotencyConfig := svc_orchestration.DefaultIdempotencyConfig()
	idempotencyConfig.ObserveOnly = false
	idempotencyConfig.FailedRetryBackoff = 0
	service := svc_accountusage.NewOpenAIQuotaAutoResetService(
		repo,
		quota,
		autoResetTestRecoverer{},
		svc_orchestration.NewIdempotencyCoordinator(newInMemoryIdempotencyRepo(), idempotencyConfig),
		nil, nil, nil,
	)

	require.Error(t, service.EvaluateAccount(context.Background(), account.ID))
	require.NoError(t, service.EvaluateAccount(context.Background(), account.ID))
	quota.mu.Lock()
	args := append([][2]string(nil), quota.resetArgs...)
	quota.mu.Unlock()
	require.Len(t, args, 2)
	require.Equal(t, args[0], args[1], "超时重试必须复用相同 credit_id 与 redeem_request_id")
}

// newResetThresholdTestFixture 构造一个 7d 用量已过用卡阈值、处于停调中的账号。
func newResetThresholdTestFixture(t *testing.T, state *svc_accountusage.OpenAIAutoResetCreditState, availableCredits int) (*svc_accountusage.OpenAIQuotaAutoResetService, *autoResetTestAccountRepo, *autoResetTestQuota) {
	t.Helper()
	now := time.Now().UTC()
	extra := map[string]any{
		svc_contracts.OpenAIAutoResetCreditEnabledExtraKey:     true,
		svc_contracts.OpenAIAutoResetCredit5hThresholdExtraKey: 0.95,
		svc_contracts.OpenAIAutoResetCredit7dThresholdExtraKey: 0.95,
		"codex_7d_used_percent":                                99.0,
		"codex_usage_updated_at":                               now.Format(time.RFC3339),
		"codex_7d_reset_at":                                    now.Add(48 * time.Hour).Format(time.RFC3339),
	}
	if state != nil {
		extra[svc_contracts.OpenAIAutoResetCreditStateExtraKey] = state
	}
	account := &svc_contracts.Account{ID: 501, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Extra: extra}
	repo := &autoResetTestAccountRepo{account: account}
	quota := &autoResetTestQuota{usage: &svc_accountusage.OpenAIQuotaUsage{
		FetchedAt: now.Unix(),
		RateLimit: &svc_accountusage.OpenAIRateLimit{
			SecondaryWindow: &svc_accountusage.OpenAIRateLimitWindow{UsedPercent: 99, LimitWindowSeconds: 7 * 24 * 60 * 60, ResetAfterSeconds: 48 * 3600, ResetAt: now.Add(48 * time.Hour).Unix()},
		},
		RateLimitResetCredits: &svc_accountusage.OpenAIRateLimitResetCredits{AvailableCount: availableCredits},
	}}
	idempotencyConfig := svc_orchestration.DefaultIdempotencyConfig()
	idempotencyConfig.ObserveOnly = false
	service := svc_accountusage.NewOpenAIQuotaAutoResetService(repo, quota, autoResetTestRecoverer{},
		svc_orchestration.NewIdempotencyCoordinator(newInMemoryIdempotencyRepo(), idempotencyConfig), nil, nil, nil)
	return service, repo, quota
}

func (r *autoResetTestAccountRepo) setExtraForTest(key string, value any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.account.Extra[key] = value
}

func (r *autoResetTestAccountRepo) stateForTest() *svc_accountusage.OpenAIAutoResetCreditState {
	r.mu.Lock()
	defer r.mu.Unlock()
	return svc_accountusage.OpenAIAutoResetStateFromExtra(r.account.Extra)
}

func TestOpenAIQuotaAutoResetService_ResetThresholdSkipsRequeryWhileNoCreditIsFresh(t *testing.T) {
	now := time.Now().UTC()
	service, repo, quota := newResetThresholdTestFixture(t, &svc_accountusage.OpenAIAutoResetCreditState{
		Status: svc_accountusage.OpenAIAutoResetStatusNoCredit, TriggerWindow: "7d", CheckedAt: now.Format(time.RFC3339), ErrorCode: "NO_RESET_CREDIT",
	}, 0)

	for i := 0; i < 3; i++ {
		require.NoError(t, service.EvaluateAccount(context.Background(), 501))
	}
	require.Zero(t, quota.queryCalls.Load(), "10 分钟内已确认无卡，调度通知不应再触发上游查询")

	stale := now.Add(-svc_accountusage.OpenAIAutoResetSnapshotTTL - time.Minute).Format(time.RFC3339)
	repo.setExtraForTest(svc_contracts.OpenAIAutoResetCreditStateExtraKey, &svc_accountusage.OpenAIAutoResetCreditState{
		Status: svc_accountusage.OpenAIAutoResetStatusNoCredit, TriggerWindow: "7d", CheckedAt: stale, ErrorCode: "NO_RESET_CREDIT",
	})
	repo.setExtraForTest("codex_usage_updated_at", stale)
	require.NoError(t, service.EvaluateAccount(context.Background(), 501))
	require.Equal(t, int32(1), quota.queryCalls.Load(), "无卡结论过期后应重新查询，以便发现新发放的卡")
	require.Equal(t, svc_accountusage.OpenAIAutoResetStatusNoCredit, repo.stateForTest().Status)
}

func TestOpenAIQuotaAutoResetService_ResetThresholdStillQueriesWhenCreditAvailable(t *testing.T) {
	now := time.Now().UTC()
	service, _, quota := newResetThresholdTestFixture(t, &svc_accountusage.OpenAIAutoResetCreditState{
		Status: svc_accountusage.OpenAIAutoResetStatusAvailable, AvailableCount: 1, TriggerWindow: "7d", CheckedAt: now.Format(time.RFC3339),
	}, 0)

	require.NoError(t, service.EvaluateAccount(context.Background(), 501))
	require.Equal(t, int32(1), quota.queryCalls.Load(), "有卡时到达用卡阈值必须立即查询并进入用卡流程")
}

func TestOpenAIQuotaAutoResetService_QueryFailureBacksOffBeforeRetry(t *testing.T) {
	service, repo, quota := newResetThresholdTestFixture(t, nil, 0)
	quota.queryErr = errors.New("upstream EOF")

	require.Error(t, service.EvaluateAccount(context.Background(), 501))
	require.Equal(t, int32(1), quota.queryCalls.Load())
	state := repo.stateForTest()
	require.Equal(t, svc_accountusage.OpenAIAutoResetStatusFailed, state.Status)
	require.Equal(t, "RESET_CREDIT_QUERY_FAILED", state.ErrorCode)

	for i := 0; i < 3; i++ {
		require.NoError(t, service.EvaluateAccount(context.Background(), 501))
	}
	require.Equal(t, int32(1), quota.queryCalls.Load(), "查询失败后一分钟内不应重复打上游")

	state.LastResultAt = time.Now().UTC().Add(-svc_accountusage.OpenAIAutoResetQueryFailureRetryAfter - time.Second).Format(time.RFC3339)
	repo.setExtraForTest(svc_contracts.OpenAIAutoResetCreditStateExtraKey, state)
	quota.queryErr = nil
	require.NoError(t, service.EvaluateAccount(context.Background(), 501))
	require.Equal(t, int32(2), quota.queryCalls.Load(), "重试间隔过后应恢复查询")
	require.Equal(t, svc_accountusage.OpenAIAutoResetStatusNoCredit, repo.stateForTest().Status)
}
