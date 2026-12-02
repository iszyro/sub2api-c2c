package gateway_test

import (
	context "context"
	errors "errors"
	fmt "fmt"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_accountusage "github.com/Wei-Shaw/sub2api/internal/service/accountusage"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	math "math"
	strconv "strconv"
	sync "sync"
	testing "testing"
	time "time"
)

type openAISnapshotCacheStub struct {
	svc_contracts.SchedulerCache
	snapshotAccounts []*svc_contracts.Account
	accountsByID     map[int64]*svc_contracts.Account
}

type schedulerTestOpenAIAccountRepo struct {
	svc_contracts.AccountRepository
	accounts []svc_contracts.Account
}

func (r schedulerTestOpenAIAccountRepo) GetByID(ctx context.Context, id int64) (*svc_contracts.Account, error) {
	for i := range r.accounts {
		if r.accounts[i].ID == id {
			return &r.accounts[i], nil
		}
	}
	return nil, errors.New("account not found")
}

func (r schedulerTestOpenAIAccountRepo) ListSchedulableByGroupIDAndPlatform(ctx context.Context, groupID int64, platform string) ([]svc_contracts.Account, error) {
	var result []svc_contracts.Account
	for _, acc := range r.accounts {
		if acc.Platform == platform {
			result = append(result, acc)
		}
	}
	return result, nil
}

func (r schedulerTestOpenAIAccountRepo) ListSchedulableByGroupID(ctx context.Context, groupID int64) ([]svc_contracts.Account, error) {
	return append([]svc_contracts.Account(nil), r.accounts...), nil
}

func (r schedulerTestOpenAIAccountRepo) ListModelAvailabilityCandidates(ctx context.Context, groupID *int64, _ []string, _ bool) ([]svc_contracts.Account, error) {
	return r.ListSchedulableByGroupID(ctx, *groupID)
}

func (r schedulerTestOpenAIAccountRepo) ListSchedulableByPlatform(ctx context.Context, platform string) ([]svc_contracts.Account, error) {
	var result []svc_contracts.Account
	for _, acc := range r.accounts {
		if acc.Platform == platform {
			result = append(result, acc)
		}
	}
	return result, nil
}

func (r schedulerTestOpenAIAccountRepo) ListSchedulableUngroupedByPlatform(ctx context.Context, platform string) ([]svc_contracts.Account, error) {
	return r.ListSchedulableByPlatform(ctx, platform)
}

type schedulerGroupAwareOpenAIAccountRepo struct {
	schedulerTestOpenAIAccountRepo
}

func (r schedulerGroupAwareOpenAIAccountRepo) ListSchedulableByGroupIDAndPlatform(ctx context.Context, groupID int64, platform string) ([]svc_contracts.Account, error) {
	var result []svc_contracts.Account
	for _, acc := range r.accounts {
		if acc.Platform == platform && svc_gateway.OpenAIStickyAccountMatchesGroup(&acc, &groupID) {
			result = append(result, acc)
		}
	}
	return result, nil
}

func (r schedulerGroupAwareOpenAIAccountRepo) ListSchedulableUngroupedByPlatform(ctx context.Context, platform string) ([]svc_contracts.Account, error) {
	var result []svc_contracts.Account
	for _, acc := range r.accounts {
		if acc.Platform == platform && svc_gateway.OpenAIStickyAccountMatchesGroup(&acc, nil) {
			result = append(result, acc)
		}
	}
	return result, nil
}

type schedulerTestConcurrencyCache struct {
	svc_contracts.ConcurrencyCache
	loadBatchErr    error
	loadMap         map[int64]*svc_contracts.AccountLoadInfo
	acquireResults  map[int64]bool
	waitCounts      map[int64]int
	skipDefaultLoad bool
	acquiredIDs     *[]int64
	releasedIDs     *[]int64
}

func (c schedulerTestConcurrencyCache) AcquireAccountSlot(ctx context.Context, accountID int64, maxConcurrency int, requestID string) (bool, error) {
	if c.acquiredIDs != nil {
		*c.acquiredIDs = append(*c.acquiredIDs, accountID)
	}
	if c.acquireResults != nil {
		if result, ok := c.acquireResults[accountID]; ok {
			return result, nil
		}
	}
	return true, nil
}

func (c schedulerTestConcurrencyCache) ReleaseAccountSlot(ctx context.Context, accountID int64, requestID string) error {
	if c.releasedIDs != nil {
		*c.releasedIDs = append(*c.releasedIDs, accountID)
	}
	return nil
}

func (c schedulerTestConcurrencyCache) GetAccountsLoadBatch(ctx context.Context, accounts []svc_contracts.AccountWithConcurrency) (map[int64]*svc_contracts.AccountLoadInfo, error) {
	if c.loadBatchErr != nil {
		return nil, c.loadBatchErr
	}
	out := make(map[int64]*svc_contracts.AccountLoadInfo, len(accounts))
	if c.skipDefaultLoad && c.loadMap != nil {
		for _, acc := range accounts {
			if load, ok := c.loadMap[acc.ID]; ok {
				out[acc.ID] = load
			}
		}
		return out, nil
	}
	for _, acc := range accounts {
		if c.loadMap != nil {
			if load, ok := c.loadMap[acc.ID]; ok {
				out[acc.ID] = load
				continue
			}
		}
		out[acc.ID] = &svc_contracts.AccountLoadInfo{AccountID: acc.ID, LoadRate: 0}
	}
	return out, nil
}

func (c schedulerTestConcurrencyCache) GetAccountWaitingCount(ctx context.Context, accountID int64) (int, error) {
	if c.waitCounts != nil {
		if count, ok := c.waitCounts[accountID]; ok {
			return count, nil
		}
	}
	return 0, nil
}

type schedulerTestGatewayCache struct {
	sessionBindings map[string]int64
	deletedSessions map[string]int
}

func (c *schedulerTestGatewayCache) GetSessionAccountID(ctx context.Context, groupID int64, sessionHash string) (int64, error) {
	if id, ok := c.sessionBindings[sessionHash]; ok {
		return id, nil
	}
	return 0, svc_gateway.ErrStickySessionNotFound
}

func (c *schedulerTestGatewayCache) SetSessionAccountID(ctx context.Context, groupID int64, sessionHash string, accountID int64, ttl time.Duration) error {
	if c.sessionBindings == nil {
		c.sessionBindings = make(map[string]int64)
	}
	c.sessionBindings[sessionHash] = accountID
	return nil
}

func (c *schedulerTestGatewayCache) RefreshSessionTTL(ctx context.Context, groupID int64, sessionHash string, ttl time.Duration) error {
	return nil
}

func (c *schedulerTestGatewayCache) DeleteSessionAccountID(ctx context.Context, groupID int64, sessionHash string) error {
	if c.sessionBindings == nil {
		return nil
	}
	if c.deletedSessions == nil {
		c.deletedSessions = make(map[string]int)
	}
	c.deletedSessions[sessionHash]++
	delete(c.sessionBindings, sessionHash)
	return nil
}

func (c *schedulerTestGatewayCache) SetGrokVideoPendingBilling(_ context.Context, _ string, _ []byte, _ time.Duration) error {
	return nil
}

func (c *schedulerTestGatewayCache) GetGrokVideoPendingBilling(_ context.Context, _ string) ([]byte, error) {
	return nil, nil
}

func (c *schedulerTestGatewayCache) ClaimGrokVideoBilled(_ context.Context, _ string, _ time.Duration) (bool, error) {
	return true, nil
}

func (c *schedulerTestGatewayCache) ReleaseGrokVideoBilled(_ context.Context, _ string) error {
	return nil
}

func (c *schedulerTestGatewayCache) SetReasoningContent(_ context.Context, _ string, _ string, _ time.Duration) error {
	return nil
}

func (c *schedulerTestGatewayCache) GetReasoningContent(_ context.Context, _ string) (string, error) {
	return "", svc_gateway.ErrReasoningContentNotFound
}

func newSchedulerTestOpenAIWSV2Config() *config.Config {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.Enabled = true
	cfg.Gateway.OpenAIWS.OAuthEnabled = true
	cfg.Gateway.OpenAIWS.APIKeyEnabled = true
	cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true
	cfg.Gateway.OpenAIWS.StickyResponseIDTTLSeconds = 3600
	return cfg
}

func newSchedulerTestSubscriptionPriorityConfig() *config.Config {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.LBTopK = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Priority = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Load = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Queue = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.ErrorRate = 0
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.TTFT = 0
	return cfg
}

type openAIAdvancedSchedulerSettingRepoStub struct {
	values map[string]string
}

func (s *openAIAdvancedSchedulerSettingRepoStub) Get(ctx context.Context, key string) (*svc_settings.Setting, error) {
	value, err := s.GetValue(ctx, key)
	if err != nil {
		return nil, err
	}
	return &svc_settings.Setting{Key: key, Value: value}, nil
}

func (s *openAIAdvancedSchedulerSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	if s == nil || s.values == nil {
		return "", svc_contracts.ErrSettingNotFound
	}
	value, ok := s.values[key]
	if !ok {
		return "", svc_contracts.ErrSettingNotFound
	}
	return value, nil
}

func (s *openAIAdvancedSchedulerSettingRepoStub) Set(context.Context, string, string) error {
	panic("unexpected call to Set")
}

func (s *openAIAdvancedSchedulerSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	result := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, err := s.GetValue(context.Background(), key); err == nil {
			result[key] = value
		}
	}
	return result, nil
}

func (s *openAIAdvancedSchedulerSettingRepoStub) SetMultiple(context.Context, map[string]string) error {
	panic("unexpected call to SetMultiple")
}

func (s *openAIAdvancedSchedulerSettingRepoStub) GetAll(context.Context) (map[string]string, error) {
	panic("unexpected call to GetAll")
}

func (s *openAIAdvancedSchedulerSettingRepoStub) Delete(context.Context, string) error {
	panic("unexpected call to Delete")
}

func newOpenAIAdvancedSchedulerRateLimitService(enabled string, values ...string) *svc_gateway.RateLimitService {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	repo := &openAIAdvancedSchedulerSettingRepoStub{
		values: map[string]string{},
	}
	if enabled != "" {
		repo.values[svc_contracts.OpenAIAdvancedSchedulerSettingKey] = enabled
	}
	if len(values) > 0 && values[0] != "" {
		repo.values[svc_contracts.SettingKeyOpenAIAdvancedSchedulerStickyWeightedEnabled] = values[0]
	}
	if len(values) > 1 && values[1] != "" {
		repo.values[svc_contracts.SettingKeyOpenAIAdvancedSchedulerSubscriptionPriorityEnabled] = values[1]
	}
	return &svc_gateway.RateLimitService{
		InternalSettingService: svc_settings.NewSettingService(repo, &config.Config{}),
	}
}

func (s *openAISnapshotCacheStub) GetSnapshot(ctx context.Context, bucket svc_orchestration.SchedulerBucket) ([]*svc_contracts.Account, bool, error) {
	if len(s.snapshotAccounts) == 0 {
		return nil, false, nil
	}
	out := make([]*svc_contracts.Account, 0, len(s.snapshotAccounts))
	for _, account := range s.snapshotAccounts {
		if account == nil {
			continue
		}
		cloned := *account
		out = append(out, &cloned)
	}
	return out, true, nil
}

func (s *openAISnapshotCacheStub) GetAccount(ctx context.Context, accountID int64) (*svc_contracts.Account, error) {
	if s.accountsByID == nil {
		return nil, nil
	}
	account := s.accountsByID[accountID]
	if account == nil {
		return nil, nil
	}
	cloned := *account
	return &cloned, nil
}

func TestOpenAIGatewayService_OpenAIAdvancedSchedulerRuntimeSettings_DBOverridesConfig(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
	defer svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.LBTopK = 11
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights = config.GatewayOpenAIWSSchedulerScoreWeights{
		Priority:         1,
		Load:             2,
		Queue:            3,
		ErrorRate:        4,
		TTFT:             5,
		Reset:            6,
		QuotaHeadroom:    7,
		UpstreamCost:     8,
		PreviousResponse: 9,
		SessionSticky:    10,
	}
	repo := &openAIAdvancedSchedulerSettingRepoStub{
		values: map[string]string{
			svc_contracts.OpenAIAdvancedSchedulerSettingKey:                       "true",
			svc_contracts.SettingKeyOpenAIAdvancedSchedulerLBTopK:                 "3",
			svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightPriority:         "2.5",
			svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightReset:            "0.25",
			svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightPreviousResponse: "12",
		},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		Cfg:                      cfg,
		InternalRateLimitService: &svc_gateway.RateLimitService{InternalSettingService: svc_settings.NewSettingService(repo, cfg)},
	}

	ctx := context.Background()
	require.Equal(t, 3, svc.OpenAIWSLBTopKForRequest(ctx))
	weights := svc.OpenAIWSSchedulerWeightsForRequest(ctx)
	require.Equal(t, 2.5, weights.Priority)
	require.Equal(t, 2.0, weights.Load)
	require.Equal(t, 8.0, weights.UpstreamCost)
	require.Equal(t, 0.25, weights.Reset)
	require.Equal(t, 12.0, weights.Previous)
	require.Equal(t, 10.0, weights.SessionSticky)
}

func TestOpenAIGatewayService_OpenAIAdvancedSchedulerRuntimeSettings_InvalidWeightSumsFallBackToConfig(t *testing.T) {
	base := config.GatewayOpenAIWSSchedulerScoreWeights{
		Priority: 1, Load: 2, Queue: 3, ErrorRate: 4, TTFT: 5, Reset: 6,
		QuotaHeadroom: 7, UpstreamCost: 8, PreviousResponse: 9, SessionSticky: 10,
	}
	maxFloat := strconv.FormatFloat(math.MaxFloat64, 'g', -1, 64)
	tests := []struct {
		name   string
		values map[string]string
	}{
		{
			name: "invalid single value",
			values: map[string]string{
				svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightPriority: "NaN",
			},
		},
		{
			name: "base sum overflow",
			values: map[string]string{
				svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightPriority: maxFloat,
				svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightLoad:     maxFloat,
			},
		},
		{
			name: "sticky total sum overflow",
			values: map[string]string{
				svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightPriority:         maxFloat,
				svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightPreviousResponse: maxFloat,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
			defer svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()
			tt.values[svc_contracts.OpenAIAdvancedSchedulerSettingKey] = "true"
			cfg := &config.Config{}
			cfg.Gateway.OpenAIWS.SchedulerScoreWeights = base
			repo := &openAIAdvancedSchedulerSettingRepoStub{values: tt.values}
			svc := &svc_gateway.OpenAIGatewayService{Cfg: cfg, InternalRateLimitService: &svc_gateway.RateLimitService{InternalSettingService: svc_settings.NewSettingService(repo, cfg)}}

			require.Equal(t, (&svc_gateway.OpenAIGatewayService{Cfg: cfg}).OpenAIWSSchedulerWeights(), svc.OpenAIWSSchedulerWeightsForRequest(context.Background()))
		})
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_DefaultDisabledUsesLegacyLoadAwareness(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(10106)
	accounts := []svc_contracts.Account{
		{
			ID:          36001,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    5,
		},
		{
			ID:          36002,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
		},
	}
	cfg := &config.Config{}
	cfg.Gateway.Scheduling.LoadBatchEnabled = false
	cache := &schedulerTestGatewayCache{}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      cache,
		Cfg:                        cfg,
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	store := svc.GetOpenAIWSStateStore()
	require.NoError(t, store.BindResponseAccount(ctx, groupID, "resp_disabled_001", 36001, time.Hour))
	require.False(t, svc.IsOpenAIAdvancedSchedulerEnabled(ctx))

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"resp_disabled_001",
		"",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(36002), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.False(t, decision.StickyPreviousHit)
}

// Regression: the legacy load-batch path had two bare ErrNoAvailableAccounts
// exits that bypassed the diagnostics added for both the advanced scheduler and
// the non-batched legacy selector. This is the default path when load batching
// is enabled, so quota auto-pause could still surface as an opaque 503.
func TestOpenAIGatewayService_SelectAccountWithScheduler_DefaultDisabled_LoadBatchReportsFilterReasons(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := svc_contracts.WithOpenAIQuotaAutoPauseSettings(context.Background(), svc_contracts.OpsOpenAIAccountQuotaAutoPauseSettings{DefaultThreshold7d: 0.9})
	groupID := int64(10107)
	quotaPaused := svc_contracts.Account{
		ID:          36003,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeOAuth,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Extra: map[string]any{
			"codex_7d_used_percent":  95.0,
			"codex_7d_reset_at":      time.Now().Add(24 * time.Hour).Format(time.RFC3339),
			"codex_usage_updated_at": time.Now().Add(-time.Minute).Format(time.RFC3339),
		},
	}
	mappingMiss := svc_contracts.Account{
		ID:          36004,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Credentials: map[string]any{
			"model_mapping": map[string]any{"gpt-4o": "gpt-4o"},
		},
	}
	excluded := svc_contracts.Account{
		ID:          36005,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
	}
	cfg := &config.Config{}
	cfg.Gateway.Scheduling.LoadBatchEnabled = true
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{quotaPaused, mappingMiss, excluded}},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	require.False(t, svc.IsOpenAIAdvancedSchedulerEnabled(ctx))
	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"",
		"gpt-5.4-mini",
		map[int64]struct{}{excluded.ID: {}},
		svc_gateway.OpenAIUpstreamTransportAny,
		false,
	)

	require.Error(t, err)
	require.ErrorIs(t, err, svc_gateway.ErrNoAvailableAccounts)
	require.Nil(t, selection)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.EqualError(t, err, "no available OpenAI accounts supporting model: gpt-5.4-mini (pool=3, filtered: excluded=1 model_not_supported=1 quota_auto_pause_7d=1)")
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_DefaultDisabled_RequiredWSV2_SkipsHTTPOnlyAccount(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(10108)
	accounts := []svc_contracts.Account{
		{
			ID:          36011,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
		},
		{
			ID:          36012,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    5,
			Extra: map[string]any{
				"openai_apikey_responses_websockets_v2_enabled": true,
			},
		},
	}
	cfg := newSchedulerTestOpenAIWSV2Config()
	cfg.Gateway.Scheduling.LoadBatchEnabled = false
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(36012), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_DefaultDisabled_RequiredWSV2_NoAvailableAccount(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(10109)
	accounts := []svc_contracts.Account{
		{
			ID:          36021,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
		},
	}
	cfg := newSchedulerTestOpenAIWSV2Config()
	cfg.Gateway.Scheduling.LoadBatchEnabled = false
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2,
		false,
	)
	require.ErrorContains(t, err, "no available OpenAI accounts")
	require.Nil(t, selection)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_DefaultDisabled_EmbeddingsSkipsChatOnlyAccount(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(10110)
	accounts := []svc_contracts.Account{
		{
			ID:          36031,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			Credentials: map[string]any{
				"openai_capabilities": []any{"chat_completions"},
			},
		},
		{
			ID:          36032,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    5,
			Credentials: map[string]any{
				"openai_capabilities": []any{"chat_completions", "embeddings"},
			},
		},
	}
	cfg := &config.Config{}
	cfg.Gateway.Scheduling.LoadBatchEnabled = false
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
		ctx,
		&groupID,
		"",
		"",
		"text-embedding-3-small",
		nil,
		svc_gateway.OpenAIUpstreamTransportHTTPSSE,
		svc_administration.OpenAIEndpointCapabilityEmbeddings,
		false,
		false,
		true,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(36032), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
}

func TestOpenAIGatewayService_SelectAccountForTokenCount_DoesNotAcquireGenerationSlot(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10115)
	acquiredIDs := make([]int64, 0)
	accounts := []svc_contracts.Account{
		{
			ID: 36501, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
			Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0,
			Credentials: map[string]any{"openai_capabilities": []any{"chat_completions"}},
		},
		{
			ID: 36502, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
			Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5,
			Credentials: map[string]any{"openai_capabilities": []any{"embeddings"}},
		},
		{
			ID: 36503, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeAPIKey,
			Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 10,
			Credentials: map[string]any{"openai_capabilities": []any{"chat_completions"}},
		},
		{
			ID: 36504, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
			Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 15,
			Credentials: map[string]any{
				"openai_capabilities": []any{"chat_completions"},
				"model_mapping":       map[string]any{"gpt-4o": "gpt-4o"},
			},
		},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:               &schedulerTestGatewayCache{},
		Cfg:                 &config.Config{},
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{
			acquireResults: map[int64]bool{36501: false},
			acquiredIDs:    &acquiredIDs,
		}),
	}

	account, err := svc.SelectAccountForTokenCount(
		ctx,
		&groupID,
		"",
		"gpt-5.1",
		svc_administration.OpenAIEndpointCapabilityChatCompletions,
		svc_contracts.PlatformOpenAI,
	)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(36501), account.ID)
	require.Empty(t, acquiredIDs, "token counting must not acquire a generation slot")
}

// 生图意图的 /v1/responses 请求要求 OpenAIEndpointCapabilityResponses：探测确认
// 不支持 Responses API 的 APIKey 账号必须被排除，避免 forward 阶段降级为无法生图
// 的 Chat Completions 直转（#4417）。
func TestOpenAIGatewayService_SelectAccountWithScheduler_ResponsesCapabilityExcludesUnsupportedAPIKey(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(10120)

	newSvc := func(accounts []svc_contracts.Account) *svc_gateway.OpenAIGatewayService {
		cfg := &config.Config{}
		cfg.Gateway.Scheduling.LoadBatchEnabled = false
		return &svc_gateway.OpenAIGatewayService{
			InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
			Cache:                      &schedulerTestGatewayCache{},
			Cfg:                        cfg,
			InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
		}
	}

	supported := svc_contracts.Account{
		ID: 37001, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0,
	}
	// 更高优先级但探测确认不支持 Responses——若门控失效会被优先选中。
	unsupported := svc_contracts.Account{
		ID: 37002, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5,
		Extra: map[string]any{"openai_responses_supported": false},
	}

	t.Run("生图意图仅选中支持 responses 的账号", func(t *testing.T) {
		svc := newSvc([]svc_contracts.Account{supported, unsupported})
		selection, _, err := svc.SelectAccountWithSchedulerForCapability(
			ctx, &groupID, "", "", "gpt-image-2", nil,
			svc_gateway.OpenAIUpstreamTransportAny, svc_orchestration.OpenAIEndpointCapabilityResponses,
			false, false, false,
		)
		require.NoError(t, err)
		require.NotNil(t, selection)
		require.NotNil(t, selection.Account)
		require.Equal(t, int64(37001), selection.Account.ID)
	})

	t.Run("仅有不支持 responses 的账号时生图意图无可用账号", func(t *testing.T) {
		svc := newSvc([]svc_contracts.Account{unsupported})
		selection, _, err := svc.SelectAccountWithSchedulerForCapability(
			ctx, &groupID, "", "", "gpt-image-2", nil,
			svc_gateway.OpenAIUpstreamTransportAny, svc_orchestration.OpenAIEndpointCapabilityResponses,
			false, false, false,
		)
		require.Error(t, err)
		require.Nil(t, selection)
	})

	t.Run("非生图路径仍可选中不支持 responses 的账号", func(t *testing.T) {
		svc := newSvc([]svc_contracts.Account{unsupported})
		selection, _, err := svc.SelectAccountWithSchedulerForCapability(
			ctx, &groupID, "", "", "gpt-5.1", nil,
			svc_gateway.OpenAIUpstreamTransportAny, svc_administration.OpenAIEndpointCapabilityChatCompletions,
			false, false, true,
		)
		require.NoError(t, err)
		require.NotNil(t, selection)
		require.NotNil(t, selection.Account)
		require.Equal(t, int64(37002), selection.Account.ID)
	})
}

// alpha/search 调度必须同时放行 OAuth 与 APIKey 账号：v0.1.157 曾因 OAuth-only
// 门控把 APIKey 账号从候选池剔除，纯 APIKey 分组的独立搜索请求在选号阶段就
// 报无可用账号，Codex 网页搜索整体失效（转发层其实一直支持 APIKey 路径）。
func TestOpenAIGatewayService_SelectAccountWithScheduler_AlphaSearchAllowsAPIKeyAccount(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(10125)
	accounts := []svc_contracts.Account{
		{
			ID:          38001,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
		},
	}
	cfg := &config.Config{}
	cfg.Gateway.Scheduling.LoadBatchEnabled = false
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, _, err := svc.SelectAccountWithSchedulerForCapability(
		ctx,
		&groupID,
		"",
		"",
		"gpt-5.6-sol",
		nil,
		svc_gateway.OpenAIUpstreamTransportHTTPSSE,
		svc_orchestration.OpenAIEndpointCapabilityAlphaSearch,
		false,
		false,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(38001), selection.Account.ID)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_DefaultDisabled_AllowsGrokChatAccount(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(10113)
	accounts := []svc_contracts.Account{
		{
			ID:          36041,
			Platform:    svc_contracts.PlatformGrok,
			Type:        svc_contracts.AccountTypeOAuth,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
		},
	}
	cfg := &config.Config{}
	cfg.Gateway.Scheduling.LoadBatchEnabled = false
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
		ctx,
		&groupID,
		"",
		"",
		"grok-4.3",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		svc_administration.OpenAIEndpointCapabilityChatCompletions,
		false,
		false,
		false,
		svc_contracts.PlatformGrok,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(36041), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_GrokMediaCapabilityFiltersIneligibleAccounts(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(10114)
	ineligible := svc_contracts.Account{
		ID: 36051, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5,
		Extra: map[string]any{svc_administration.GrokMediaEligibleExtraKey: false},
	}
	eligible := svc_contracts.Account{
		ID: 36052, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0,
		Extra: map[string]any{svc_administration.GrokMediaEligibleExtraKey: true},
	}
	newService := func(accounts []svc_contracts.Account) *svc_gateway.OpenAIGatewayService {
		cfg := &config.Config{}
		cfg.Gateway.Scheduling.LoadBatchEnabled = false
		return &svc_gateway.OpenAIGatewayService{
			InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
			Cache:                      &schedulerTestGatewayCache{},
			Cfg:                        cfg,
			InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
		}
	}

	t.Run("media generation skips higher priority ineligible account", func(t *testing.T) {
		selection, _, err := newService([]svc_contracts.Account{ineligible, eligible}).SelectAccountWithSchedulerForCapability(
			ctx, &groupID, "", "", "grok-imagine-video", nil,
			svc_gateway.OpenAIUpstreamTransportHTTPSSE, svc_accountusage.OpenAIEndpointCapabilityGrokMediaGeneration,
			false, false, false, svc_contracts.PlatformGrok,
		)

		require.NoError(t, err)
		require.NotNil(t, selection)
		require.NotNil(t, selection.Account)
		require.Equal(t, eligible.ID, selection.Account.ID)
	})

	t.Run("media generation fails closed when all accounts are ineligible", func(t *testing.T) {
		selection, _, err := newService([]svc_contracts.Account{ineligible}).SelectAccountWithSchedulerForCapability(
			ctx, &groupID, "", "", "grok-imagine-video", nil,
			svc_gateway.OpenAIUpstreamTransportHTTPSSE, svc_accountusage.OpenAIEndpointCapabilityGrokMediaGeneration,
			false, false, false, svc_contracts.PlatformGrok,
		)

		require.Error(t, err)
		require.ErrorIs(t, err, svc_gateway.ErrNoAvailableAccounts)
		require.Nil(t, selection)
	})

	t.Run("chat remains routable on media-ineligible account", func(t *testing.T) {
		selection, _, err := newService([]svc_contracts.Account{ineligible}).SelectAccountWithSchedulerForCapability(
			ctx, &groupID, "", "", "grok-4.3", nil,
			svc_gateway.OpenAIUpstreamTransportHTTPSSE, svc_administration.OpenAIEndpointCapabilityChatCompletions,
			false, false, false, svc_contracts.PlatformGrok,
		)

		require.NoError(t, err)
		require.NotNil(t, selection)
		require.NotNil(t, selection.Account)
		require.Equal(t, ineligible.ID, selection.Account.ID)
	})
}

// Regression #4599: when the advanced scheduler's load-balance initial filter
// drops every candidate, the resulting "no available OpenAI accounts" error must
// carry per-reason exclusion counts. Previously all filter branches were silent
// (debug logs at best), so a 503 with excluded_account_count=0 could not be
// diagnosed from the error alone.
func TestOpenAIGatewayService_SelectAccountWithScheduler_NoAvailableErrorReportsQuotaAutoPauseExclusion(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := svc_contracts.WithOpenAIQuotaAutoPauseSettings(context.Background(), svc_contracts.OpsOpenAIAccountQuotaAutoPauseSettings{DefaultThreshold7d: 0.9})
	groupID := int64(101201)
	accounts := []svc_contracts.Account{
		{
			ID:          38101,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeOAuth,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Extra: map[string]any{
				"codex_7d_used_percent":  95.0,
				"codex_7d_reset_at":      time.Now().Add(24 * time.Hour).Format(time.RFC3339),
				"codex_usage_updated_at": time.Now().Add(-time.Minute).Format(time.RFC3339),
			},
		},
	}
	cfg := &config.Config{}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx, &groupID, "", "", "gpt-5.4-mini", nil, svc_gateway.OpenAIUpstreamTransportAny, false,
	)
	require.Error(t, err)
	require.ErrorIs(t, err, svc_gateway.ErrNoAvailableAccounts)
	require.Nil(t, selection)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.EqualError(t, err, "no available OpenAI accounts supporting model: gpt-5.4-mini (pool=1, filtered: quota_auto_pause_7d=1)")
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_NoAvailableErrorReportsModelNotSupported(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(101202)
	// OAuth account with empty model_mapping: foreign-family models (grok-*)
	// are not servable by Codex upstream (#3662) and are dropped by the filter.
	accounts := []svc_contracts.Account{
		{
			ID:          38111,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeOAuth,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
		},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        &config.Config{},
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, _, err := svc.SelectAccountWithScheduler(
		ctx, &groupID, "", "", "grok-4.5", nil, svc_gateway.OpenAIUpstreamTransportAny, false,
	)
	require.Error(t, err)
	require.ErrorIs(t, err, svc_gateway.ErrNoAvailableAccounts)
	require.Nil(t, selection)
	require.EqualError(t, err, "no available OpenAI accounts supporting model: grok-4.5 (pool=1, filtered: model_not_supported=1)")
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_NoAvailableErrorAggregatesReasonsDeterministically(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := svc_contracts.WithOpenAIQuotaAutoPauseSettings(context.Background(), svc_contracts.OpsOpenAIAccountQuotaAutoPauseSettings{DefaultThreshold7d: 0.9})
	groupID := int64(101203)
	quotaPaused := svc_contracts.Account{
		ID:          38121,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeOAuth,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Extra: map[string]any{
			"codex_7d_used_percent":  95.0,
			"codex_7d_reset_at":      time.Now().Add(24 * time.Hour).Format(time.RFC3339),
			"codex_usage_updated_at": time.Now().Add(-time.Minute).Format(time.RFC3339),
		},
	}
	mappingMiss := svc_contracts.Account{
		ID:          38122,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Credentials: map[string]any{
			"model_mapping": map[string]any{"gpt-4o": "gpt-4o"},
		},
	}
	excluded := svc_contracts.Account{
		ID:          38123,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{quotaPaused, mappingMiss, excluded}},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        &config.Config{},
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, _, err := svc.SelectAccountWithScheduler(
		ctx, &groupID, "", "", "gpt-5.4-mini", map[int64]struct{}{38123: {}}, svc_gateway.OpenAIUpstreamTransportAny, false,
	)
	require.Error(t, err)
	require.ErrorIs(t, err, svc_gateway.ErrNoAvailableAccounts)
	require.Nil(t, selection)
	// Reasons are sorted lexicographically, so the message is deterministic.
	require.EqualError(t, err, "no available OpenAI accounts supporting model: gpt-5.4-mini (pool=3, filtered: excluded=1 model_not_supported=1 quota_auto_pause_7d=1)")
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_NoAvailableErrorReportsEmptyPool(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(101204)
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        &config.Config{},
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, _, err := svc.SelectAccountWithScheduler(
		ctx, &groupID, "", "", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false,
	)
	require.Error(t, err)
	require.ErrorIs(t, err, svc_gateway.ErrNoAvailableAccounts)
	require.Nil(t, selection)
	require.EqualError(t, err, "no available OpenAI accounts supporting model: gpt-5.1 (pool=0)")
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_EnabledUsesAdvancedPreviousResponseRouting(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(10107)
	accounts := []svc_contracts.Account{
		{
			ID:          37001,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    5,
			Extra: map[string]any{
				"openai_apikey_responses_websockets_v2_enabled": true,
			},
		},
		{
			ID:          37002,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
		},
	}
	cfg := &config.Config{}
	cfg.Gateway.Scheduling.LoadBatchEnabled = false
	cfg.Gateway.OpenAIWS.Enabled = true
	cfg.Gateway.OpenAIWS.OAuthEnabled = true
	cfg.Gateway.OpenAIWS.APIKeyEnabled = true
	cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true
	cfg.Gateway.OpenAIWS.StickyResponseIDTTLSeconds = 3600
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	store := svc.GetOpenAIWSStateStore()
	require.NoError(t, store.BindResponseAccount(ctx, groupID, "resp_enabled_001", 37001, time.Hour))
	require.True(t, svc.IsOpenAIAdvancedSchedulerEnabled(ctx))

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"resp_enabled_001",
		"",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(37001), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerPreviousResponse, decision.Layer)
	require.True(t, decision.StickyPreviousHit)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_StickyWeightedSessionInTopKUsesStickyFirst(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(101071)
	accounts := []svc_contracts.Account{
		{
			ID:          37101,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    100,
			GroupIDs:    []int64{groupID},
		},
		{
			ID:          37102,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			GroupIDs:    []int64{groupID},
		},
	}
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.LBTopK = 2
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Priority = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Load = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Queue = 0.7
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.ErrorRate = 0.8
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.TTFT = 0.5
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.SessionSticky = 3
	cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{
		"openai:session_hash_weighted_topk": 37101,
	}}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      cache,
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true", "true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"session_hash_weighted_topk",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(37101), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.True(t, decision.StickySessionHit)
	require.Equal(t, 2, decision.TopK)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_AccountModelRouteOnlyUsesClaimingAccount(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(1010711)
	owner := svc_contracts.Account{
		ID: 371011, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 10,
		GroupIDs:    []int64{groupID},
		Credentials: map[string]any{"model_mapping": map[string]any{"team-alias": "gpt-5.1"}},
	}
	nonOwner := svc_contracts.Account{
		ID: 371012, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0,
		GroupIDs: []int64{groupID},
	}
	repo := schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{owner, nonOwner}}
	ownership, err := (&svc_gateway.GatewayService{InternalAccountRepo: repo}).ResolveCompositeModelOwnership(ctx, groupID, "team-alias")
	require.NoError(t, err)
	require.Equal(t, svc_gateway.CompositeModelOwnership{TargetPlatform: svc_contracts.PlatformOpenAI, Matched: true}, ownership)
	ctx = svc_gateway.WithCompositeRouteDecision(ctx, svc_contracts.CompositeRouteDecision{
		Matched: true, Source: svc_contracts.CompositeRouteSourceAccount, GroupID: groupID,
		PublicModel: "team-alias", TargetPlatform: ownership.TargetPlatform, UpstreamModel: "team-alias",
	})

	for _, tt := range []struct {
		name            string
		sessionHash     string
		sessionBindings map[string]int64
	}{
		{name: "initial filter excludes non owner"},
		{name: "non owner sticky hit is rejected", sessionHash: "non-owner", sessionBindings: map[string]int64{"openai:non-owner": nonOwner.ID}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Gateway.Scheduling.LoadBatchEnabled = false
			svc := &svc_gateway.OpenAIGatewayService{
				InternalAccountRepo:        repo,
				Cache:                      &schedulerTestGatewayCache{sessionBindings: tt.sessionBindings},
				Cfg:                        cfg,
				InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
				InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
			}

			selection, _, selectErr := svc.SelectAccountWithScheduler(
				ctx, &groupID, "", tt.sessionHash, "team-alias", nil, svc_gateway.OpenAIUpstreamTransportAny, false,
			)
			require.NoError(t, selectErr)
			require.NotNil(t, selection)
			require.NotNil(t, selection.Account)
			require.Equal(t, owner.ID, selection.Account.ID)
			if selection.ReleaseFunc != nil {
				selection.ReleaseFunc()
			}
		})
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_AccountModelRouteDBRecheckFailsOverToOwner(t *testing.T) {
	ctx := context.Background()
	groupID := int64(1010712)
	mapping := map[string]any{"model_mapping": map[string]any{"team-alias": "gpt-5.1"}}
	stalePrimary := &svc_contracts.Account{
		ID: 371021, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0,
		GroupIDs: []int64{groupID}, Credentials: mapping,
	}
	staleBackup := &svc_contracts.Account{
		ID: 371022, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 10,
		GroupIDs: []int64{groupID}, Credentials: mapping,
	}
	dbPrimary := *stalePrimary
	dbPrimary.Credentials = nil
	dbBackup := *staleBackup
	repo := schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{dbPrimary, dbBackup}}
	ctx = svc_gateway.WithCompositeRouteDecision(ctx, svc_contracts.CompositeRouteDecision{
		Matched: true, Source: svc_contracts.CompositeRouteSourceAccount, GroupID: groupID,
		PublicModel: "team-alias", TargetPlatform: svc_contracts.PlatformOpenAI, UpstreamModel: "team-alias",
	})
	acquiredIDs, releasedIDs := []int64{}, []int64{}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:      repo,
		Cfg:                      &config.Config{RunMode: config.RunModeStandard},
		InternalRateLimitService: newOpenAIAdvancedSchedulerRateLimitService("true"),
		SchedulerSnapshot: svc_orchestration.NewSchedulerSnapshotService(&openAISnapshotCacheStub{
			snapshotAccounts: []*svc_contracts.Account{stalePrimary, staleBackup},
			accountsByID:     map[int64]*svc_contracts.Account{stalePrimary.ID: stalePrimary, staleBackup.ID: staleBackup},
		}, nil, nil, nil, nil),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{
			acquiredIDs: &acquiredIDs, releasedIDs: &releasedIDs,
		}),
	}

	selection, _, err := svc.SelectAccountWithScheduler(
		ctx, &groupID, "", "", "team-alias", nil, svc_gateway.OpenAIUpstreamTransportAny, false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, dbBackup.ID, selection.Account.ID)
	if svc_gateway.ContainsInt64(acquiredIDs, dbPrimary.ID) {
		require.Contains(t, releasedIDs, dbPrimary.ID)
	}
	require.Contains(t, acquiredIDs, dbBackup.ID)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_StickyWeightedPreviousRequiresMovableContext(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(101072)
	accounts := []svc_contracts.Account{
		{
			ID:          37111,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    100,
			GroupIDs:    []int64{groupID},
			Extra: map[string]any{
				"openai_apikey_responses_websockets_v2_enabled": true,
			},
		},
		{
			ID:          37112,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			GroupIDs:    []int64{groupID},
			Extra: map[string]any{
				"openai_apikey_responses_websockets_v2_enabled": true,
			},
		},
	}
	cfg := newSchedulerTestOpenAIWSV2Config()
	cfg.Gateway.OpenAIWS.LBTopK = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Priority = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Load = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Queue = 0.7
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.ErrorRate = 0.8
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.TTFT = 0.5
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true", "true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}
	store := svc.GetOpenAIWSStateStore()
	require.NoError(t, store.BindResponseAccount(ctx, groupID, "resp_weighted_unmovable", 37111, time.Hour))

	selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
		ctx,
		&groupID,
		"resp_weighted_unmovable",
		"",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		svc_administration.OpenAIEndpointCapabilityChatCompletions,
		false,
		false,
		true,
		svc_contracts.PlatformOpenAI,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(37111), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerPreviousResponse, decision.Layer)
	require.True(t, decision.StickyPreviousHit)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}

	selection, decision, err = svc.SelectAccountWithSchedulerForCapability(
		ctx,
		&groupID,
		"resp_weighted_unmovable",
		"",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		svc_administration.OpenAIEndpointCapabilityChatCompletions,
		false,
		true,
		true,
		svc_contracts.PlatformOpenAI,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(37112), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.False(t, decision.StickyPreviousHit)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_PreviousResponseCompactUnsupportedDeletesBinding(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(101073)
	accounts := []svc_contracts.Account{
		{
			ID:          37121,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			GroupIDs:    []int64{groupID},
			Extra: map[string]any{
				"openai_apikey_responses_websockets_v2_enabled": true,
				"openai_compact_mode":                           svc_orchestration.OpenAICompactModeForceOff,
			},
		},
		{
			ID:          37122,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    10,
			GroupIDs:    []int64{groupID},
			Extra: map[string]any{
				"openai_apikey_responses_websockets_v2_enabled": true,
				"openai_compact_mode":                           svc_orchestration.OpenAICompactModeForceOn,
			},
		},
	}
	cfg := newSchedulerTestOpenAIWSV2Config()
	cfg.Gateway.OpenAIWS.LBTopK = 2
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Priority = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Load = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Queue = 0.7
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.ErrorRate = 0.8
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.TTFT = 0.5
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}
	store := svc.GetOpenAIWSStateStore()
	require.NoError(t, store.BindResponseAccount(ctx, groupID, "resp_compact_unsupported", 37121, time.Hour))

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"resp_compact_unsupported",
		"",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		true,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(37122), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.False(t, decision.StickyPreviousHit)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}

	accountID, err := store.GetResponseAccount(ctx, groupID, "resp_compact_unsupported")
	require.NoError(t, err)
	require.Zero(t, accountID)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_Enabled_EmbeddingsSkipsChatOnlyAccount(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(10111)
	accounts := []svc_contracts.Account{
		{
			ID:          37011,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			Credentials: map[string]any{
				"openai_capabilities": []any{"chat_completions"},
			},
		},
		{
			ID:          37012,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    5,
			Credentials: map[string]any{
				"openai_capabilities": []any{"chat_completions", "embeddings"},
			},
		},
	}
	cfg := &config.Config{}
	cfg.Gateway.Scheduling.LoadBatchEnabled = false
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
		ctx,
		&groupID,
		"",
		"",
		"text-embedding-3-small",
		nil,
		svc_gateway.OpenAIUpstreamTransportHTTPSSE,
		svc_administration.OpenAIEndpointCapabilityEmbeddings,
		false,
		false,
		true,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(37012), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.Equal(t, 1, decision.CandidateCount)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_Enabled_EmbeddingsSkipsChatOnlyStickyBindings(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(10112)
	accounts := []svc_contracts.Account{
		{
			ID:          37021,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			Credentials: map[string]any{
				"openai_capabilities": []any{"chat_completions"},
			},
			Extra: map[string]any{
				"openai_apikey_responses_websockets_v2_enabled": true,
			},
		},
		{
			ID:          37022,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    5,
			Credentials: map[string]any{
				"openai_capabilities": []any{"chat_completions", "embeddings"},
			},
			Extra: map[string]any{
				"openai_apikey_responses_websockets_v2_enabled": true,
			},
		},
	}
	cfg := newSchedulerTestOpenAIWSV2Config()
	cfg.Gateway.Scheduling.LoadBatchEnabled = false
	cache := &schedulerTestGatewayCache{
		sessionBindings: map[string]int64{
			"openai:session_hash_embeddings": 37021,
		},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      cache,
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}
	store := svc.GetOpenAIWSStateStore()
	require.NoError(t, store.BindResponseAccount(ctx, groupID, "resp_embeddings_chat_only", 37021, time.Hour))

	selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
		ctx,
		&groupID,
		"resp_embeddings_chat_only",
		"session_hash_embeddings",
		"text-embedding-3-small",
		nil,
		svc_gateway.OpenAIUpstreamTransportHTTPSSE,
		svc_administration.OpenAIEndpointCapabilityEmbeddings,
		false,
		false,
		true,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(37022), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.False(t, decision.StickyPreviousHit)
	require.False(t, decision.StickySessionHit)
	require.Equal(t, int64(37022), cache.sessionBindings["openai:session_hash_embeddings"])
}

func TestOpenAIGatewayService_OpenAIAccountSchedulerMetrics_DisabledNoOp(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	svc := &svc_gateway.OpenAIGatewayService{}
	ttft := 120
	svc.ReportOpenAIAccountScheduleResult(&svc_contracts.Account{ID: 10}, "", true, &ttft)
	svc.RecordOpenAIAccountSwitch()

	snapshot := svc.SnapshotOpenAIAccountSchedulerMetrics()
	require.Equal(t, svc_gateway.OpenAIAccountSchedulerMetricsSnapshot{}, snapshot)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SkipsQuarantinedSharedProxy(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	proxyA := int64(4698)
	proxyB := int64(4699)
	accounts := []svc_contracts.Account{
		{ID: 469801, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, ProxyID: &proxyA},
		{ID: 469802, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, ProxyID: &proxyA},
		{ID: 469803, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5, ProxyID: &proxyB},
	}
	cfg := &config.Config{}
	cfg.Gateway.Scheduling.LoadBatchEnabled = false
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cfg:                        cfg,
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
		OpenaiProxyStreamCircuit: svc_gateway.NewOpenAIProxyStreamCircuit(svc_gateway.OpenAIProxyStreamCircuitSettings{
			InternalFailureThreshold: 1,
			FailureWindow:            time.Minute,
			QuarantineTTL:            10 * time.Minute,
			MaxEntries:               16,
		}),
	}
	svc.OpenaiProxyStreamCircuit.RecordFailure(proxyA, time.Now())

	selection, _, err := svc.SelectAccountWithScheduler(
		context.Background(), nil, "", "", "gpt-5.6-sol", nil, svc_gateway.OpenAIUpstreamTransportAny, false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(469803), selection.Account.ID)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_FailsOpenWhenAllProxiesQuarantined(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	// Every schedulable account shares the quarantined proxy: the circuit must
	// degrade to a preference instead of zeroing out capacity (#5056).
	proxyA := int64(5056)
	accounts := []svc_contracts.Account{
		{ID: 505601, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, ProxyID: &proxyA},
		{ID: 505602, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5, ProxyID: &proxyA},
	}
	cfg := &config.Config{}
	cfg.Gateway.Scheduling.LoadBatchEnabled = false
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cfg:                        cfg,
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
		OpenaiProxyStreamCircuit: svc_gateway.NewOpenAIProxyStreamCircuit(svc_gateway.OpenAIProxyStreamCircuitSettings{
			InternalFailureThreshold: 1,
			FailureWindow:            time.Minute,
			QuarantineTTL:            10 * time.Minute,
			MaxEntries:               16,
		}),
	}
	tripped, _ := svc.OpenaiProxyStreamCircuit.RecordFailure(proxyA, time.Now())
	require.True(t, tripped)

	selection, _, err := svc.SelectAccountWithScheduler(
		context.Background(), nil, "", "", "gpt-5.6-sol", nil, svc_gateway.OpenAIUpstreamTransportAny, false,
	)
	require.NoError(t, err, "quarantine must fail open instead of returning no available accounts")
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.NotNil(t, selection.Account.ProxyID)
	require.Equal(t, proxyA, *selection.Account.ProxyID)
	require.True(t, svc.OpenaiProxyStreamCircuit.IsBlocked(proxyA, time.Now()),
		"fail-open must not clear the quarantine; only a completed stream or TTL expiry does")
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SessionStickyRateLimitedAccountFallsBackToFreshCandidate(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10101)
	rateLimitedUntil := time.Now().Add(30 * time.Minute)
	staleSticky := &svc_contracts.Account{ID: 31001, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}}
	staleBackup := &svc_contracts.Account{ID: 31002, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5, GroupIDs: []int64{groupID}}
	freshSticky := &svc_contracts.Account{ID: 31001, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}, RateLimitResetAt: &rateLimitedUntil}
	freshBackup := &svc_contracts.Account{ID: 31002, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5, GroupIDs: []int64{groupID}}
	cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{"openai:session_hash_rate_limited": 31001}}
	snapshotCache := &openAISnapshotCacheStub{snapshotAccounts: []*svc_contracts.Account{staleSticky, staleBackup}, accountsByID: map[int64]*svc_contracts.Account{31001: freshSticky, 31002: freshBackup}}
	snapshotService := svc_orchestration.NewSchedulerSnapshotService(snapshotCache, nil, nil, nil, nil)
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{*freshSticky, *freshBackup}},
		Cache:                      cache,
		Cfg:                        &config.Config{},
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		SchedulerSnapshot:          snapshotService,
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "session_hash_rate_limited", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(31002), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
}

func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_AutoPauseBy5hThreshold(t *testing.T) {
	ctx := context.Background()
	primary := svc_contracts.Account{
		ID:          35001,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Priority:    0,
		Extra: map[string]any{
			"codex_5h_used_percent":   95.0,
			"auto_pause_5h_threshold": 0.95,
		},
	}
	secondary := svc_contracts.Account{ID: 35002, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{primary, secondary}}, Cfg: &config.Config{}}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(35002), account.ID)
}

func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_AllowsBelow5hThreshold(t *testing.T) {
	ctx := context.Background()
	primary := svc_contracts.Account{
		ID:          35101,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Priority:    0,
		Extra: map[string]any{
			"codex_5h_used_percent":   80.0,
			"auto_pause_5h_threshold": 0.95,
		},
	}
	secondary := svc_contracts.Account{ID: 35102, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{primary, secondary}}, Cfg: &config.Config{}}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(35101), account.ID)
}

func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_AutoPauseBy7dThreshold(t *testing.T) {
	ctx := context.Background()
	primary := svc_contracts.Account{
		ID:          35201,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Priority:    0,
		Extra: map[string]any{
			"codex_7d_used_percent":   95.0,
			"auto_pause_7d_threshold": 0.95,
		},
	}
	secondary := svc_contracts.Account{ID: 35202, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{primary, secondary}}, Cfg: &config.Config{}}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(35202), account.ID)
}

func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_UnconfiguredThresholdKeepsLegacyBehavior(t *testing.T) {
	ctx := context.Background()
	primary := svc_contracts.Account{ID: 35301, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, Extra: map[string]any{"codex_5h_used_percent": 99.0, "codex_7d_used_percent": 99.0}}
	secondary := svc_contracts.Account{ID: 35302, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{primary, secondary}}, Cfg: &config.Config{}}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(35301), account.ID)
}

func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_UsesGlobalDefaultThreshold(t *testing.T) {
	ctx := svc_contracts.WithOpenAIQuotaAutoPauseSettings(context.Background(), svc_contracts.OpsOpenAIAccountQuotaAutoPauseSettings{DefaultThreshold5h: 0.95})
	primary := svc_contracts.Account{
		ID:          35401,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Priority:    0,
		Extra: map[string]any{
			"codex_5h_used_percent": 95.0,
		},
	}
	secondary := svc_contracts.Account{ID: 35402, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{primary, secondary}}, Cfg: &config.Config{}}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(35402), account.ID)
}

// Regression: a per-account explicit-disable flag exempts the account from auto-pause
// even when a global default threshold is set. Without this, "leave threshold blank"
// silently falls back to global default and admins have no way to whitelist a single
// account.
func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_PerAccountDisableOverridesGlobalDefault(t *testing.T) {
	ctx := svc_contracts.WithOpenAIQuotaAutoPauseSettings(context.Background(), svc_contracts.OpsOpenAIAccountQuotaAutoPauseSettings{DefaultThreshold5h: 0.95})
	// Account has high usage AND no per-account threshold (would normally fall back to
	// the global default and get paused), but the explicit disable flag is set.
	primary := svc_contracts.Account{
		ID:          35701,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Priority:    0,
		Extra: map[string]any{
			"codex_5h_used_percent":  99.0,
			"auto_pause_5h_disabled": true,
		},
	}
	secondary := svc_contracts.Account{ID: 35702, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{primary, secondary}}, Cfg: &config.Config{}}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(35701), account.ID)
}

// Disable is per-window: disabling only 5h must still allow 7d auto-pause to fire.
func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_PerWindowDisableScoped(t *testing.T) {
	ctx := context.Background()
	primary := svc_contracts.Account{
		ID:          35801,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Priority:    0,
		Extra: map[string]any{
			"codex_5h_used_percent":   99.0,
			"codex_7d_used_percent":   99.0,
			"auto_pause_5h_disabled":  true,
			"auto_pause_7d_threshold": 0.95,
		},
	}
	secondary := svc_contracts.Account{ID: 35802, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{primary, secondary}}, Cfg: &config.Config{}}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(35802), account.ID, "7d auto-pause must still fire even though 5h is disabled")
}

func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_StaleUsageWindowResetSkipsPause(t *testing.T) {
	ctx := context.Background()
	// Usage is over threshold but the window's reset time has already passed, so the
	// cached percentage is stale (the real window rolled over) and the account must NOT
	// stay paused — otherwise it could be skipped forever with no traffic to refresh it.
	primary := svc_contracts.Account{
		ID:          35501,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Priority:    0,
		Extra: map[string]any{
			"codex_5h_used_percent":   99.0,
			"auto_pause_5h_threshold": 0.95,
			"codex_5h_reset_at":       time.Now().Add(-time.Minute).Format(time.RFC3339),
		},
	}
	secondary := svc_contracts.Account{ID: 35502, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{primary, secondary}}, Cfg: &config.Config{}}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(35501), account.ID)
}

func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_FreshUsageWindowStillPauses(t *testing.T) {
	ctx := context.Background()
	// Same as above but the window has not reset yet, so the account stays paused.
	primary := svc_contracts.Account{
		ID:          35601,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Priority:    0,
		Extra: map[string]any{
			"codex_5h_used_percent":   99.0,
			"auto_pause_5h_threshold": 0.95,
			"codex_5h_reset_at":       time.Now().Add(time.Hour).Format(time.RFC3339),
		},
	}
	secondary := svc_contracts.Account{ID: 35602, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{primary, secondary}}, Cfg: &config.Config{}}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(35602), account.ID)
}

// Issue #2994: an account poisoned with an inflated used% (e.g. from the reverted #2918
// inversion) gets excluded from scheduling, and a paused account never receives traffic to
// refresh its snapshot. When the snapshot is stale (codex_usage_updated_at older than the
// staleness bound) the account must be allowed a request so it can self-heal from the real
// response headers when no valid future window reset is known.
func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_StaleUsageSnapshotSkipsPause_Issue2994(t *testing.T) {
	ctx := context.Background()
	primary := svc_contracts.Account{
		ID:          35701,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Priority:    0,
		Extra: map[string]any{
			"codex_5h_used_percent":   99.0,
			"auto_pause_5h_threshold": 0.95,
			// No reset time is known, so stale snapshot self-heal applies.
			// Snapshot is stale: older than openAICodexAutoPauseStaleAfter (2h).
			"codex_usage_updated_at": time.Now().Add(-3 * time.Hour).Format(time.RFC3339),
		},
	}
	secondary := svc_contracts.Account{ID: 35702, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{primary, secondary}}, Cfg: &config.Config{}}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(35701), account.ID)
}

// Issue #2994 guardrail: a genuinely-exhausted account whose snapshot was refreshed recently
// (codex_usage_updated_at fresh) must STILL be auto-paused. The stale self-heal must not let a
// real 99%-used account escape pause.
func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_FreshExhaustedSnapshotStillPauses_Issue2994(t *testing.T) {
	ctx := context.Background()
	primary := svc_contracts.Account{
		ID:          35801,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Priority:    0,
		Extra: map[string]any{
			"codex_5h_used_percent":   99.0,
			"auto_pause_5h_threshold": 0.95,
			"codex_5h_reset_at":       time.Now().Add(time.Hour).Format(time.RFC3339),
			// Snapshot refreshed 1 minute ago: not stale, so the account stays paused.
			"codex_usage_updated_at": time.Now().Add(-time.Minute).Format(time.RFC3339),
		},
	}
	secondary := svc_contracts.Account{ID: 35802, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5}
	svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{primary, secondary}}, Cfg: &config.Config{}}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(35802), account.ID)
}

func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_SkipsFreshlyRateLimitedSnapshotCandidate(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10102)
	rateLimitedUntil := time.Now().Add(30 * time.Minute)
	stalePrimary := &svc_contracts.Account{ID: 32001, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}}
	staleSecondary := &svc_contracts.Account{ID: 32002, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5, GroupIDs: []int64{groupID}}
	freshPrimary := &svc_contracts.Account{ID: 32001, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}, RateLimitResetAt: &rateLimitedUntil}
	freshSecondary := &svc_contracts.Account{ID: 32002, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5, GroupIDs: []int64{groupID}}
	snapshotCache := &openAISnapshotCacheStub{snapshotAccounts: []*svc_contracts.Account{stalePrimary, staleSecondary}, accountsByID: map[int64]*svc_contracts.Account{32001: freshPrimary, 32002: freshSecondary}}
	snapshotService := svc_orchestration.NewSchedulerSnapshotService(snapshotCache, nil, nil, nil, nil)
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:      schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{*freshPrimary, *freshSecondary}},
		Cfg:                      &config.Config{},
		InternalRateLimitService: newOpenAIAdvancedSchedulerRateLimitService("true"),
		SchedulerSnapshot:        snapshotService,
	}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, &groupID, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(32002), account.ID)
}

func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_ModelRateLimitOnlySkipsThatModel(t *testing.T) {
	ctx := context.Background()
	resetAt := time.Now().Add(30 * time.Minute).Format(time.RFC3339)
	primary := svc_contracts.Account{
		ID:          32101,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Priority:    0,
		Extra: map[string]any{
			svc_contracts.ModelRateLimitsKey: map[string]any{
				"gpt-5.4": map[string]any{
					"rate_limit_reset_at": resetAt,
				},
			},
		},
	}
	secondary := svc_contracts.Account{
		ID:          32102,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Priority:    5,
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{primary, secondary}},
		Cfg:                 &config.Config{},
	}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gpt-5.4", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(32102), account.ID)

	account, err = svc.SelectAccountForModelWithExclusions(ctx, nil, "", "gpt-5.3", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(32101), account.ID)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SessionStickyDBRuntimeRecheckSkipsStaleCachedAccount(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10103)
	rateLimitedUntil := time.Now().Add(30 * time.Minute)
	staleSticky := &svc_contracts.Account{ID: 33001, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}}
	staleBackup := &svc_contracts.Account{ID: 33002, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5, GroupIDs: []int64{groupID}}
	dbSticky := svc_contracts.Account{ID: 33001, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}, RateLimitResetAt: &rateLimitedUntil}
	dbBackup := svc_contracts.Account{ID: 33002, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5, GroupIDs: []int64{groupID}}
	cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{"openai:session_hash_db_runtime_recheck": 33001}}
	snapshotCache := &openAISnapshotCacheStub{
		snapshotAccounts: []*svc_contracts.Account{staleSticky, staleBackup},
		accountsByID:     map[int64]*svc_contracts.Account{33001: staleSticky, 33002: staleBackup},
	}
	snapshotService := svc_orchestration.NewSchedulerSnapshotService(snapshotCache, nil, nil, nil, nil)
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{dbSticky, dbBackup}},
		Cache:                      cache,
		Cfg:                        &config.Config{},
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		SchedulerSnapshot:          snapshotService,
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "session_hash_db_runtime_recheck", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(33002), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
}

func TestOpenAIGatewayService_SelectAccountForModelWithExclusions_DBRuntimeRecheckSkipsStaleCachedCandidate(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10104)
	rateLimitedUntil := time.Now().Add(30 * time.Minute)
	stalePrimary := &svc_contracts.Account{ID: 34001, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}}
	staleSecondary := &svc_contracts.Account{ID: 34002, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5, GroupIDs: []int64{groupID}}
	dbPrimary := svc_contracts.Account{ID: 34001, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}, RateLimitResetAt: &rateLimitedUntil}
	dbSecondary := svc_contracts.Account{ID: 34002, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5, GroupIDs: []int64{groupID}}
	snapshotCache := &openAISnapshotCacheStub{
		snapshotAccounts: []*svc_contracts.Account{stalePrimary, staleSecondary},
		accountsByID:     map[int64]*svc_contracts.Account{34001: stalePrimary, 34002: staleSecondary},
	}
	snapshotService := svc_orchestration.NewSchedulerSnapshotService(snapshotCache, nil, nil, nil, nil)
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:      schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{dbPrimary, dbSecondary}},
		Cfg:                      &config.Config{},
		InternalRateLimitService: newOpenAIAdvancedSchedulerRateLimitService("true"),
		SchedulerSnapshot:        snapshotService,
	}

	account, err := svc.SelectAccountForModelWithExclusions(ctx, &groupID, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(34002), account.ID)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_DBFreshGroupRecheckReleasesMovedAccount(t *testing.T) {
	ctx := context.Background()
	groupID, otherGroupID := int64(10105), int64(10106)
	stalePrimary := &svc_contracts.Account{ID: 34101, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}}
	staleBackup := &svc_contracts.Account{ID: 34102, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 10, GroupIDs: []int64{groupID}}
	dbPrimary := *stalePrimary
	dbPrimary.GroupIDs = []int64{otherGroupID}
	dbBackup := *staleBackup
	snapshotCache := &openAISnapshotCacheStub{
		snapshotAccounts: []*svc_contracts.Account{stalePrimary, staleBackup},
		accountsByID:     map[int64]*svc_contracts.Account{stalePrimary.ID: stalePrimary, staleBackup.ID: staleBackup},
	}
	acquiredIDs, releasedIDs := []int64{}, []int64{}
	cfg := &config.Config{RunMode: config.RunModeStandard}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{dbPrimary, dbBackup}},
		Cfg:                 cfg,
		SchedulerSnapshot:   svc_orchestration.NewSchedulerSnapshotService(snapshotCache, nil, nil, nil, nil),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{
			acquiredIDs: &acquiredIDs,
			releasedIDs: &releasedIDs,
		}),
	}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: svc}

	selection, _, err := scheduler.TryAcquireOpenAISelectionOrder(ctx, svc_gateway.OpenAIAccountScheduleRequest{
		GroupID: &groupID, Platform: svc_contracts.PlatformOpenAI, RequestedModel: "gpt-5.1",
	}, []svc_gateway.OpenAIAccountCandidateScore{
		{InternalAccount: stalePrimary, LoadInfo: &svc_contracts.AccountLoadInfo{AccountID: stalePrimary.ID}},
		{InternalAccount: staleBackup, LoadInfo: &svc_contracts.AccountLoadInfo{AccountID: staleBackup.ID}},
	})
	require.NoError(t, err)
	require.Equal(t, staleBackup.ID, selection.Account.ID)
	require.Equal(t, []int64{stalePrimary.ID, staleBackup.ID}, acquiredIDs)
	require.Equal(t, []int64{stalePrimary.ID}, releasedIDs)
	selection.ReleaseFunc()
}

func TestOpenAIGatewayService_SelectAccountWithLoadAwareness_DBFreshGroupRecheckWaitsOnValidAccount(t *testing.T) {
	ctx := context.Background()
	groupID, otherGroupID := int64(10107), int64(10108)
	stalePrimary := &svc_contracts.Account{ID: 34201, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}}
	staleBackup := &svc_contracts.Account{ID: 34202, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 10, GroupIDs: []int64{groupID}}
	dbPrimary := *stalePrimary
	dbPrimary.GroupIDs = []int64{otherGroupID}
	dbBackup := *staleBackup
	snapshotCache := &openAISnapshotCacheStub{
		snapshotAccounts: []*svc_contracts.Account{stalePrimary, staleBackup},
		accountsByID:     map[int64]*svc_contracts.Account{stalePrimary.ID: stalePrimary, staleBackup.ID: staleBackup},
	}
	cfg := &config.Config{RunMode: config.RunModeStandard}
	cfg.Gateway.Scheduling.LoadBatchEnabled = true
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{dbPrimary, dbBackup}},
		Cfg:                 cfg,
		SchedulerSnapshot:   svc_orchestration.NewSchedulerSnapshotService(snapshotCache, nil, nil, nil, nil),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{
			acquireResults: map[int64]bool{staleBackup.ID: false},
		}),
	}

	selection, err := svc.SelectAccountWithLoadAwareness(ctx, &groupID, "", "gpt-5.1", nil)
	require.NoError(t, err)
	require.NotNil(t, selection.WaitPlan)
	require.Equal(t, staleBackup.ID, selection.Account.ID)
	require.Equal(t, staleBackup.ID, selection.WaitPlan.AccountID)
}

func TestOpenAIGatewayService_RecheckSelectedOpenAIAccountFromDB_SimpleModeUsesFullPool(t *testing.T) {
	grouped := svc_contracts.Account{ID: 34301, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, GroupIDs: []int64{99}}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{grouped}},
		Cfg:                 &config.Config{RunMode: config.RunModeSimple},
		SchedulerSnapshot:   svc_orchestration.NewSchedulerSnapshotService(&openAISnapshotCacheStub{}, nil, nil, nil, nil),
	}
	requestedGroupID := int64(100)

	for _, groupID := range []*int64{nil, &requestedGroupID} {
		fresh := svc.RecheckSelectedOpenAIAccountFromDB(context.Background(), &grouped, groupID, svc_contracts.PlatformOpenAI, "gpt-5.1", false, "")
		require.NotNil(t, fresh)
		require.Equal(t, grouped.ID, fresh.ID)
	}

	ungrouped := grouped
	ungrouped.ID++
	ungrouped.GroupIDs = nil
	standardSvc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo: schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{grouped, ungrouped}},
		Cfg:                 &config.Config{RunMode: config.RunModeStandard},
		SchedulerSnapshot:   svc_orchestration.NewSchedulerSnapshotService(&openAISnapshotCacheStub{}, nil, nil, nil, nil),
	}
	require.Nil(t, standardSvc.RecheckSelectedOpenAIAccountFromDB(context.Background(), &grouped, nil, svc_contracts.PlatformOpenAI, "gpt-5.1", false, ""))
	require.NotNil(t, standardSvc.RecheckSelectedOpenAIAccountFromDB(context.Background(), &ungrouped, nil, svc_contracts.PlatformOpenAI, "gpt-5.1", false, ""))
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_PreviousResponseSticky(t *testing.T) {
	ctx := context.Background()
	groupID := int64(9)
	account := svc_contracts.Account{
		ID:          1001,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 2,
		Extra: map[string]any{
			"openai_apikey_responses_websockets_v2_enabled": true,
		},
	}
	cache := &schedulerTestGatewayCache{}
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.Enabled = true
	cfg.Gateway.OpenAIWS.OAuthEnabled = true
	cfg.Gateway.OpenAIWS.APIKeyEnabled = true
	cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true
	cfg.Gateway.OpenAIWS.StickySessionTTLSeconds = 1800
	cfg.Gateway.OpenAIWS.StickyResponseIDTTLSeconds = 3600

	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{account}},
		Cache:                      cache,
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	store := svc.GetOpenAIWSStateStore()
	require.NoError(t, store.BindResponseAccount(ctx, groupID, "resp_prev_001", account.ID, time.Hour))

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"resp_prev_001",
		"session_hash_001",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, account.ID, selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerPreviousResponse, decision.Layer)
	require.True(t, decision.StickyPreviousHit)
	require.Equal(t, account.ID, cache.sessionBindings["openai:session_hash_001"])
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SessionSticky(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10)
	account := svc_contracts.Account{
		ID:          2001,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeOAuth,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		GroupIDs:    []int64{groupID},
	}
	cache := &schedulerTestGatewayCache{
		sessionBindings: map[string]int64{
			"openai:session_hash_abc": account.ID,
		},
	}

	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{account}},
		Cache:                      cache,
		Cfg:                        &config.Config{},
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"session_hash_abc",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, account.ID, selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerSessionSticky, decision.Layer)
	require.True(t, decision.StickySessionHit)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SessionStickyBusyKeepsSticky(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10100)
	accounts := []svc_contracts.Account{
		{
			ID:          21001,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			GroupIDs:    []int64{groupID},
		},
		{
			ID:          21002,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    9,
			GroupIDs:    []int64{groupID},
		},
	}
	cache := &schedulerTestGatewayCache{
		sessionBindings: map[string]int64{
			"openai:session_hash_sticky_busy": 21001,
		},
	}
	cfg := &config.Config{}
	cfg.Gateway.Scheduling.StickySessionMaxWaiting = 2
	cfg.Gateway.Scheduling.StickySessionWaitTimeout = 45 * time.Second
	cfg.Gateway.OpenAIScheduler.StickyEscapeEnabled = false
	cfg.Gateway.OpenAIScheduler.StickyEscapeTTFTMs = 15000
	cfg.Gateway.OpenAIScheduler.StickyEscapeErrorRate = 0.5
	cfg.Gateway.OpenAIWS.Enabled = true
	cfg.Gateway.OpenAIWS.APIKeyEnabled = true
	cfg.Gateway.OpenAIWS.OAuthEnabled = true
	cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true

	concurrencyCache := schedulerTestConcurrencyCache{
		acquireResults: map[int64]bool{
			21001: false, // sticky 账号已满
			21002: true,  // 若回退负载均衡会命中该账号（本测试要求不能切换）
		},
		waitCounts: map[int64]int{
			21001: 999,
		},
		loadMap: map[int64]*svc_contracts.AccountLoadInfo{
			21001: {AccountID: 21001, LoadRate: 90, WaitingCount: 9},
			21002: {AccountID: 21002, LoadRate: 1, WaitingCount: 0},
		},
	}

	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      cache,
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrencyCache),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"session_hash_sticky_busy",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(21001), selection.Account.ID, "busy sticky account should remain selected")
	require.False(t, selection.Acquired)
	require.NotNil(t, selection.WaitPlan)
	require.Equal(t, int64(21001), selection.WaitPlan.AccountID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerSessionSticky, decision.Layer)
	require.True(t, decision.StickySessionHit)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SessionStickyEscapeByTTFT(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10101)
	accounts := []svc_contracts.Account{
		{
			ID:          21101,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			GroupIDs:    []int64{groupID},
		},
		{
			ID:          21102,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    1,
			GroupIDs:    []int64{groupID},
		},
	}
	cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{"openai:session_hash_sticky_ttft": 21101}}
	cfg := &config.Config{}
	cfg.Gateway.OpenAIScheduler.StickyEscapeEnabled = true
	cfg.Gateway.OpenAIScheduler.StickyEscapeTTFTMs = 15000
	cfg.Gateway.OpenAIScheduler.StickyEscapeErrorRate = 0.5
	concurrencyCache := schedulerTestConcurrencyCache{acquireResults: map[int64]bool{21102: true}}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      cache,
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrencyCache),
		OpenaiAccountStats:         svc_gateway.NewOpenAIAccountRuntimeStats(),
	}
	fastTTFT := 14999
	svc.OpenaiAccountStats.Report(21101, true, &fastTTFT)
	stableTTFT := 14999
	svc.OpenaiAccountStats.Report(21101, true, &stableTTFT)

	selection, decision, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "session_hash_sticky_ttft", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(21101), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerSessionSticky, decision.Layer)
	require.True(t, decision.StickySessionHit)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}

	slowTTFT := 20000
	for i := 0; i < 3; i++ {
		svc.OpenaiAccountStats.Report(21101, true, &slowTTFT)
	}

	selection, decision, err = svc.SelectAccountWithScheduler(ctx, &groupID, "", "session_hash_sticky_ttft", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(21102), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.False(t, decision.StickySessionHit)
	require.Equal(t, int64(21101), cache.sessionBindings["openai:session_hash_sticky_ttft"])
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SessionStickyEscapeByErrorRate(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10102)
	accounts := []svc_contracts.Account{
		{ID: 21201, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}},
		{ID: 21202, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 1, GroupIDs: []int64{groupID}},
	}
	cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{"openai:session_hash_sticky_error_rate": 21201}}
	cfg := &config.Config{}
	cfg.Gateway.OpenAIScheduler.StickyEscapeEnabled = true
	cfg.Gateway.OpenAIScheduler.StickyEscapeTTFTMs = 15000
	cfg.Gateway.OpenAIScheduler.StickyEscapeErrorRate = 0.5
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      cache,
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{acquireResults: map[int64]bool{21202: true}}),
		OpenaiAccountStats:         svc_gateway.NewOpenAIAccountRuntimeStats(),
	}
	for i := 0; i < 3; i++ {
		svc.OpenaiAccountStats.Report(21201, false, nil)
	}
	selection, decision, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "session_hash_sticky_error_rate", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(21201), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerSessionSticky, decision.Layer)
	require.True(t, decision.StickySessionHit)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
	for i := 0; i < 2; i++ {
		svc.OpenaiAccountStats.Report(21201, false, nil)
	}

	selection, decision, err = svc.SelectAccountWithScheduler(ctx, &groupID, "", "session_hash_sticky_error_rate", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(21202), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.False(t, decision.StickySessionHit)
	require.Equal(t, int64(21201), cache.sessionBindings["openai:session_hash_sticky_error_rate"])
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SessionStickyBusyEscapes(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10103)
	accounts := []svc_contracts.Account{
		{ID: 21301, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}},
		{ID: 21302, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 1, GroupIDs: []int64{groupID}},
	}
	cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{"openai:session_hash_sticky_busy_escape": 21301}}
	cfg := &config.Config{}
	cfg.Gateway.OpenAIScheduler.StickyEscapeEnabled = true
	cfg.Gateway.OpenAIScheduler.StickyEscapeTTFTMs = 15000
	cfg.Gateway.OpenAIScheduler.StickyEscapeErrorRate = 0.5
	cfg.Gateway.Scheduling.StickySessionMaxWaiting = 2
	cfg.Gateway.Scheduling.StickySessionWaitTimeout = 45 * time.Second
	concurrencyCache := schedulerTestConcurrencyCache{
		acquireResults: map[int64]bool{21301: false, 21302: true},
		waitCounts:     map[int64]int{21301: 999},
		loadMap: map[int64]*svc_contracts.AccountLoadInfo{
			21301: {AccountID: 21301, LoadRate: 95, WaitingCount: 9},
			21302: {AccountID: 21302, LoadRate: 1, WaitingCount: 0},
		},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      cache,
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrencyCache),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "session_hash_sticky_busy_escape", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(21302), selection.Account.ID)
	require.Nil(t, selection.WaitPlan)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.False(t, decision.StickySessionHit)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SessionStickyEscapeDisabledKeepsLegacyBehavior(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10104)
	accounts := []svc_contracts.Account{
		{ID: 21401, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}},
		{ID: 21402, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 1, GroupIDs: []int64{groupID}},
	}
	cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{"openai:session_hash_sticky_disabled": 21401}}
	cfg := &config.Config{}
	cfg.Gateway.OpenAIScheduler.StickyEscapeEnabled = false
	cfg.Gateway.OpenAIScheduler.StickyEscapeTTFTMs = 15000
	cfg.Gateway.OpenAIScheduler.StickyEscapeErrorRate = 0.5
	cfg.Gateway.Scheduling.StickySessionMaxWaiting = 2
	cfg.Gateway.Scheduling.StickySessionWaitTimeout = 45 * time.Second
	concurrencyCache := schedulerTestConcurrencyCache{
		acquireResults: map[int64]bool{21401: false, 21402: true},
		waitCounts:     map[int64]int{21401: 999},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      cache,
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrencyCache),
		OpenaiAccountStats:         svc_gateway.NewOpenAIAccountRuntimeStats(),
	}
	slowTTFT := 20000
	svc.OpenaiAccountStats.Report(21401, true, &slowTTFT)
	for i := 0; i < 5; i++ {
		svc.OpenaiAccountStats.Report(21401, false, nil)
	}

	selection, decision, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "session_hash_sticky_disabled", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(21401), selection.Account.ID)
	require.NotNil(t, selection.WaitPlan)
	require.Equal(t, int64(21401), selection.WaitPlan.AccountID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerSessionSticky, decision.Layer)
	require.True(t, decision.StickySessionHit)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SubscriptionPriorityChoosesSubscriptionPoolFirst(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10120)
	cheapAPIKey := upstreamCostTestAccount(21602, svc_contracts.UpstreamBillingProbeStatusOK, 0.01, time.Now().Add(-time.Minute), 30*time.Minute)
	cheapAPIKey.Status = svc_contracts.StatusActive
	cheapAPIKey.Schedulable = true
	cheapAPIKey.Concurrency = 1
	cheapAPIKey.Priority = 0
	cheapAPIKey.GroupIDs = []int64{groupID}
	accounts := []svc_contracts.Account{
		{
			ID:          21601,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeOAuth,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    10,
			GroupIDs:    []int64{groupID},
			Credentials: map[string]any{"plan_type": "plus"},
		},
		*cheapAPIKey,
	}
	concurrencyCache := schedulerTestConcurrencyCache{
		acquireResults: map[int64]bool{21601: true, 21602: true},
		loadMap: map[int64]*svc_contracts.AccountLoadInfo{
			21601: {AccountID: 21601, LoadRate: 90, WaitingCount: 1},
			21602: {AccountID: 21602, LoadRate: 0, WaitingCount: 0},
		},
	}
	cfg := newSchedulerTestSubscriptionPriorityConfig()
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.UpstreamCost = 100
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true", "", "true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrencyCache),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "session_subscription_first", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(21601), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.Equal(t, 1, decision.TopK)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SubscriptionPriorityFallsBackWhenSubscriptionFull(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10121)
	accounts := []svc_contracts.Account{
		{
			ID:          21611,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeOAuth,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			GroupIDs:    []int64{groupID},
			Credentials: map[string]any{"plan_type": "team"},
		},
		{
			ID:          21612,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    9,
			GroupIDs:    []int64{groupID},
		},
	}
	concurrencyCache := schedulerTestConcurrencyCache{
		acquireResults: map[int64]bool{21611: false, 21612: true},
		loadMap: map[int64]*svc_contracts.AccountLoadInfo{
			21611: {AccountID: 21611, LoadRate: 0, WaitingCount: 0},
			21612: {AccountID: 21612, LoadRate: 90, WaitingCount: 1},
		},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        newSchedulerTestSubscriptionPriorityConfig(),
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true", "", "true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrencyCache),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "session_subscription_fallback", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(21612), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.True(t, selection.Acquired)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SubscriptionPriorityDisabledUsesScore(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10122)
	accounts := []svc_contracts.Account{
		{
			ID:          21621,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeOAuth,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    10,
			GroupIDs:    []int64{groupID},
			Credentials: map[string]any{"plan_type": "pro"},
		},
		{
			ID:          21622,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			GroupIDs:    []int64{groupID},
		},
	}
	concurrencyCache := schedulerTestConcurrencyCache{
		acquireResults: map[int64]bool{21621: true, 21622: true},
		loadMap: map[int64]*svc_contracts.AccountLoadInfo{
			21621: {AccountID: 21621, LoadRate: 90, WaitingCount: 1},
			21622: {AccountID: 21622, LoadRate: 0, WaitingCount: 0},
		},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        newSchedulerTestSubscriptionPriorityConfig(),
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true", "", "false"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrencyCache),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "session_subscription_disabled", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(21622), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_UsesAccountPriorityWithinGroupPool(t *testing.T) {
	ctx := context.Background()
	groupID := int64(10123)
	accounts := []svc_contracts.Account{
		{
			ID:          21631,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    1,
			AccountGroups: []svc_administration.AccountGroup{
				{AccountID: 21631, GroupID: groupID, Priority: 100},
			},
			GroupIDs: []int64{groupID},
		},
		{
			ID:          21632,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    100000,
			AccountGroups: []svc_administration.AccountGroup{
				{AccountID: 21632, GroupID: groupID, Priority: 1},
			},
			GroupIDs: []int64{groupID},
		},
	}
	cfg := newSchedulerTestSubscriptionPriorityConfig()
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Load = 0
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Queue = 0
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "session_group_priority", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(21631), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIAccountScheduler_SkipsAccountBlockedForRequestedModel(t *testing.T) {
	now := time.Now()
	account := &svc_contracts.Account{ID: 21633, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	svc := &svc_gateway.OpenAIGatewayService{OpenaiModelTransient: svc_gateway.NewOpenAIAccountModelTransientState(128)}
	svc.OpenaiModelTransient.RecordFailure(account.ID, "gpt-5.5", now)
	svc.OpenaiModelTransient.RecordFailure(account.ID, "gpt-5.5", now.Add(time.Millisecond))
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{Service: svc}

	require.False(t, scheduler.IsAccountRequestCompatible(context.Background(), account, svc_gateway.OpenAIAccountScheduleRequest{RequestedModel: "gpt-5.5"}))
	require.True(t, scheduler.IsAccountRequestCompatible(context.Background(), account, svc_gateway.OpenAIAccountScheduleRequest{RequestedModel: "gpt-5.6-sol"}))
}

func TestReportOpenAIAccountScheduleResult_SuccessClearsModelTransientState(t *testing.T) {
	svc := &svc_gateway.OpenAIGatewayService{OpenaiModelTransient: svc_gateway.NewOpenAIAccountModelTransientState(128)}
	now := time.Now()
	svc.OpenaiModelTransient.RecordFailure(21636, "gpt-5.5", now)
	svc.OpenaiModelTransient.RecordFailure(21636, "gpt-5.5", now.Add(time.Millisecond))
	require.True(t, svc.OpenaiModelTransient.IsBlocked(21636, "gpt-5.5", now.Add(2*time.Millisecond)))

	svc.ReportOpenAIAccountScheduleResult(&svc_contracts.Account{ID: 21636}, "gpt-5.5", true, nil)

	require.False(t, svc.OpenaiModelTransient.IsBlocked(21636, "gpt-5.5", now.Add(2*time.Millisecond)))
}

func TestDefaultOpenAIAccountScheduler_ShouldEscapeStickyAccount_ThresholdBoundary(t *testing.T) {
	stats := svc_gateway.NewOpenAIAccountRuntimeStats()
	accountID := int64(21501)
	ttft := 15000
	stats.Report(accountID, true, &ttft)
	stats.Report(accountID, false, nil)
	stats.Report(accountID, true, nil)
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{InternalStats: stats}

	reason, errorRate, observedTTFT, shouldEscape := scheduler.ShouldEscapeStickyAccount(accountID, svc_gateway.OpenAIStickyEscapeConfig{
		InternalEnabled:   true,
		TtftMs:            15000,
		InternalErrorRate: 0.5,
	})
	require.False(t, shouldEscape)
	require.Empty(t, reason)
	require.InDelta(t, 0.16, errorRate, 1e-9)
	require.InDelta(t, 15000, observedTTFT, 1e-9)

	for i := 0; i < 4; i++ {
		stats.Report(accountID, false, nil)
	}
	reason, errorRate, _, shouldEscape = scheduler.ShouldEscapeStickyAccount(accountID, svc_gateway.OpenAIStickyEscapeConfig{
		InternalEnabled:   true,
		TtftMs:            15000,
		InternalErrorRate: 1,
	})
	require.False(t, shouldEscape)
	require.Empty(t, reason)
	reason, errorRate, observedTTFT, shouldEscape = scheduler.ShouldEscapeStickyAccount(accountID, svc_gateway.OpenAIStickyEscapeConfig{
		InternalEnabled:   true,
		TtftMs:            15000,
		InternalErrorRate: errorRate,
	})
	require.False(t, shouldEscape)
	require.Empty(t, reason)
	require.InDelta(t, 0.655936, errorRate, 1e-9)
	require.InDelta(t, 15000, observedTTFT, 1e-9)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SessionSticky_ForceHTTP(t *testing.T) {
	ctx := context.Background()
	groupID := int64(1010)
	account := svc_contracts.Account{
		ID:          2101,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeOAuth,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		GroupIDs:    []int64{groupID},
		Extra: map[string]any{
			"openai_ws_force_http": true,
		},
	}
	cache := &schedulerTestGatewayCache{
		sessionBindings: map[string]int64{
			"openai:session_hash_force_http": account.ID,
		},
	}

	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{account}},
		Cache:                      cache,
		Cfg:                        &config.Config{},
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"session_hash_force_http",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, account.ID, selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerSessionSticky, decision.Layer)
	require.True(t, decision.StickySessionHit)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_RequiredWSV2_SkipsStickyHTTPAccount(t *testing.T) {
	ctx := context.Background()
	groupID := int64(1011)
	accounts := []svc_contracts.Account{
		{
			ID:          2201,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			GroupIDs:    []int64{groupID},
		},
		{
			ID:          2202,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    5,
			GroupIDs:    []int64{groupID},
			Extra: map[string]any{
				"openai_apikey_responses_websockets_v2_enabled": true,
			},
		},
	}
	cache := &schedulerTestGatewayCache{
		sessionBindings: map[string]int64{
			"openai:session_hash_ws_only": 2201,
		},
	}
	cfg := newSchedulerTestOpenAIWSV2Config()

	// 构造“HTTP-only 账号负载更低”的场景，验证 required transport 会强制过滤。
	concurrencyCache := schedulerTestConcurrencyCache{
		loadMap: map[int64]*svc_contracts.AccountLoadInfo{
			2201: {AccountID: 2201, LoadRate: 0, WaitingCount: 0},
			2202: {AccountID: 2202, LoadRate: 90, WaitingCount: 5},
		},
	}

	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      cache,
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrencyCache),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"session_hash_ws_only",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(2202), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.False(t, decision.StickySessionHit)
	require.Equal(t, 1, decision.CandidateCount)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_ClearsStickyAccountOutsideGroup(t *testing.T) {
	ctx := context.Background()
	groupID := int64(1013)
	accounts := []svc_contracts.Account{
		{
			ID:          2401,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
		},
		{
			ID:          2402,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    5,
			AccountGroups: []svc_administration.AccountGroup{
				{AccountID: 2402, GroupID: groupID},
			},
		},
	}
	cache := &schedulerTestGatewayCache{
		sessionBindings: map[string]int64{
			"openai:session_hash_removed_group": 2401,
		},
	}

	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}},
		Cache:                      cache,
		Cfg:                        &config.Config{},
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"session_hash_removed_group",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(2402), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.False(t, decision.StickySessionHit)
	require.Equal(t, 1, cache.deletedSessions["openai:session_hash_removed_group"])
	require.Equal(t, int64(2402), cache.sessionBindings["openai:session_hash_removed_group"])
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_RequiredWSV2_NoAvailableAccount(t *testing.T) {
	ctx := context.Background()
	groupID := int64(1012)
	accounts := []svc_contracts.Account{
		{
			ID:          2301,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeOAuth,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
		},
	}

	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        newSchedulerTestOpenAIWSV2Config(),
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2,
		false,
	)
	require.Error(t, err)
	require.Nil(t, selection)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.Equal(t, 0, decision.CandidateCount)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_LoadBalanceTopKFallback(t *testing.T) {
	ctx := context.Background()
	groupID := int64(11)
	accounts := []svc_contracts.Account{
		{
			ID:          3001,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
		},
		{
			ID:          3002,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
		},
		{
			ID:          3003,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
		},
	}

	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.LBTopK = 2
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Priority = 0.4
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Load = 1.0
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Queue = 1.0
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.ErrorRate = 0.2
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.TTFT = 0.1

	concurrencyCache := schedulerTestConcurrencyCache{
		loadMap: map[int64]*svc_contracts.AccountLoadInfo{
			3001: {AccountID: 3001, LoadRate: 95, WaitingCount: 8},
			3002: {AccountID: 3002, LoadRate: 20, WaitingCount: 1},
			3003: {AccountID: 3003, LoadRate: 10, WaitingCount: 0},
		},
		acquireResults: map[int64]bool{
			3003: false, // top1 失败，必须回退到 top-K 的下一候选
			3002: true,
		},
	}

	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrencyCache),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(3002), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	require.Equal(t, 3, decision.CandidateCount)
	require.Equal(t, 2, decision.TopK)
	require.Greater(t, decision.LoadSkew, 0.0)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

// Regression: TopK initial filter must drop quota-auto-paused accounts. Otherwise
// the candidate pool is filled with paused accounts, healthy accounts fall outside
// TopK, and the scheduler returns "no available accounts" even though healthy ones
// exist.
func TestOpenAIGatewayService_SelectAccountWithScheduler_LoadBalanceTopKExcludesQuotaPaused(t *testing.T) {
	ctx := context.Background()
	groupID := int64(110)
	accounts := []svc_contracts.Account{
		{
			ID:          37001,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			Extra: map[string]any{
				"codex_5h_used_percent":   96.0,
				"auto_pause_5h_threshold": 0.95,
			},
		},
		{
			ID:          37002,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    5,
		},
	}

	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.LBTopK = 1 // TopK=1 makes the bug fatal: paused account would crowd out the healthy one entirely
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Priority = 0.4
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Load = 1.0
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Queue = 1.0

	concurrencyCache := schedulerTestConcurrencyCache{
		loadMap: map[int64]*svc_contracts.AccountLoadInfo{
			37001: {AccountID: 37001, LoadRate: 5, WaitingCount: 0},
			37002: {AccountID: 37002, LoadRate: 5, WaitingCount: 0},
		},
		acquireResults: map[int64]bool{
			37002: true,
		},
	}

	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrencyCache),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(37002), selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	// Only the healthy account should ever enter the candidate pool; the paused one
	// must be filtered out at the initial-filter stage.
	require.Equal(t, 1, decision.CandidateCount)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestOpenAIGatewayService_OpenAIAccountSchedulerMetrics(t *testing.T) {
	ctx := context.Background()
	groupID := int64(12)
	account := svc_contracts.Account{
		ID:          4001,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		GroupIDs:    []int64{groupID},
	}
	cache := &schedulerTestGatewayCache{
		sessionBindings: map[string]int64{
			"openai:session_hash_metrics": account.ID,
		},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{account}},
		Cache:                      cache,
		Cfg:                        &config.Config{},
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}

	selection, _, err := svc.SelectAccountWithScheduler(ctx, &groupID, "", "session_hash_metrics", "gpt-5.1", nil, svc_gateway.OpenAIUpstreamTransportAny, false)
	require.NoError(t, err)
	require.NotNil(t, selection)
	svc.ReportOpenAIAccountScheduleResult(&account, "", true, intPtrForTest(120))
	svc.RecordOpenAIAccountSwitch()

	snapshot := svc.SnapshotOpenAIAccountSchedulerMetrics()
	require.GreaterOrEqual(t, snapshot.SelectTotal, int64(1))
	require.GreaterOrEqual(t, snapshot.StickySessionHitTotal, int64(1))
	require.GreaterOrEqual(t, snapshot.AccountSwitchTotal, int64(1))
	require.GreaterOrEqual(t, snapshot.SchedulerLatencyMsAvg, float64(0))
	require.GreaterOrEqual(t, snapshot.StickyHitRatio, 0.0)
	require.GreaterOrEqual(t, snapshot.RuntimeStatsAccountCount, 1)
}

func intPtrForTest(v int) *int {
	return &v
}

func TestOpenAIAccountRuntimeStats_ReportAndSnapshot(t *testing.T) {
	stats := svc_gateway.NewOpenAIAccountRuntimeStats()
	stats.Report(1001, true, nil)
	firstTTFT := 100
	stats.Report(1001, false, &firstTTFT)
	secondTTFT := 200
	stats.Report(1001, false, &secondTTFT)

	errorRate, ttft, hasTTFT := stats.InternalSnapshot(1001)
	require.True(t, hasTTFT)
	require.InDelta(t, 0.36, errorRate, 1e-9)
	require.InDelta(t, 120.0, ttft, 1e-9)
	require.Equal(t, 1, stats.InternalSize())
}

func TestOpenAIAccountRuntimeStats_ReportConcurrent(t *testing.T) {
	stats := svc_gateway.NewOpenAIAccountRuntimeStats()

	const (
		accountCount = 4
		workers      = 16
		iterations   = 800
	)
	var wg sync.WaitGroup
	wg.Add(workers)
	for worker := 0; worker < workers; worker++ {
		worker := worker
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				accountID := int64(i%accountCount + 1)
				success := (i+worker)%3 != 0
				ttft := 80 + (i+worker)%40
				stats.Report(accountID, success, &ttft)
			}
		}()
	}
	wg.Wait()

	require.Equal(t, accountCount, stats.InternalSize())
	for accountID := int64(1); accountID <= accountCount; accountID++ {
		errorRate, ttft, hasTTFT := stats.InternalSnapshot(accountID)
		require.GreaterOrEqual(t, errorRate, 0.0)
		require.LessOrEqual(t, errorRate, 1.0)
		require.True(t, hasTTFT)
		require.Greater(t, ttft, 0.0)
	}
}

func TestSelectTopKOpenAICandidates(t *testing.T) {
	candidates := []svc_gateway.OpenAIAccountCandidateScore{
		{
			InternalAccount: &svc_contracts.Account{ID: 11, Priority: 2},
			LoadInfo:        &svc_contracts.AccountLoadInfo{LoadRate: 10, WaitingCount: 1},
			InternalScore:   10.0,
		},
		{
			InternalAccount: &svc_contracts.Account{ID: 12, Priority: 1},
			LoadInfo:        &svc_contracts.AccountLoadInfo{LoadRate: 20, WaitingCount: 1},
			InternalScore:   9.5,
		},
		{
			InternalAccount: &svc_contracts.Account{ID: 13, Priority: 1},
			LoadInfo:        &svc_contracts.AccountLoadInfo{LoadRate: 30, WaitingCount: 0},
			InternalScore:   10.0,
		},
		{
			InternalAccount: &svc_contracts.Account{ID: 14, Priority: 0},
			LoadInfo:        &svc_contracts.AccountLoadInfo{LoadRate: 40, WaitingCount: 0},
			InternalScore:   8.0,
		},
	}

	top2 := svc_gateway.SelectTopKOpenAICandidates(candidates, 2)
	require.Len(t, top2, 2)
	require.Equal(t, int64(13), top2[0].InternalAccount.ID)
	require.Equal(t, int64(11), top2[1].InternalAccount.ID)

	topAll := svc_gateway.SelectTopKOpenAICandidates(candidates, 8)
	require.Len(t, topAll, len(candidates))
	require.Equal(t, int64(13), topAll[0].InternalAccount.ID)
	require.Equal(t, int64(11), topAll[1].InternalAccount.ID)
	require.Equal(t, int64(12), topAll[2].InternalAccount.ID)
	require.Equal(t, int64(14), topAll[3].InternalAccount.ID)
}

func TestBuildOpenAIWeightedSelectionOrder_DeterministicBySessionSeed(t *testing.T) {
	candidates := []svc_gateway.OpenAIAccountCandidateScore{
		{
			InternalAccount: &svc_contracts.Account{ID: 101},
			LoadInfo:        &svc_contracts.AccountLoadInfo{LoadRate: 10, WaitingCount: 0},
			InternalScore:   4.2,
		},
		{
			InternalAccount: &svc_contracts.Account{ID: 102},
			LoadInfo:        &svc_contracts.AccountLoadInfo{LoadRate: 30, WaitingCount: 1},
			InternalScore:   3.5,
		},
		{
			InternalAccount: &svc_contracts.Account{ID: 103},
			LoadInfo:        &svc_contracts.AccountLoadInfo{LoadRate: 50, WaitingCount: 2},
			InternalScore:   2.1,
		},
	}
	req := svc_gateway.OpenAIAccountScheduleRequest{
		GroupID:        int64PtrForTest(99),
		SessionHash:    "session_seed_fixed",
		RequestedModel: "gpt-5.1",
	}

	first := svc_gateway.BuildOpenAIWeightedSelectionOrder(candidates, req)
	second := svc_gateway.BuildOpenAIWeightedSelectionOrder(candidates, req)
	require.Len(t, first, len(candidates))
	require.Len(t, second, len(candidates))
	for i := range first {
		require.Equal(t, first[i].InternalAccount.ID, second[i].InternalAccount.ID)
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_LoadBalanceDistributesAcrossSessions(t *testing.T) {
	ctx := context.Background()
	groupID := int64(15)
	accounts := []svc_contracts.Account{
		{
			ID:          5101,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 3,
			Priority:    0,
		},
		{
			ID:          5102,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 3,
			Priority:    0,
		},
		{
			ID:          5103,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 3,
			Priority:    0,
		},
	}
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.LBTopK = 3
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Priority = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Load = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Queue = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.ErrorRate = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.TTFT = 1

	concurrencyCache := schedulerTestConcurrencyCache{
		loadMap: map[int64]*svc_contracts.AccountLoadInfo{
			5101: {AccountID: 5101, LoadRate: 20, WaitingCount: 1},
			5102: {AccountID: 5102, LoadRate: 20, WaitingCount: 1},
			5103: {AccountID: 5103, LoadRate: 20, WaitingCount: 1},
		},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{sessionBindings: map[string]int64{}},
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrencyCache),
	}

	selected := make(map[int64]int, len(accounts))
	for i := 0; i < 60; i++ {
		sessionHash := fmt.Sprintf("session_hash_lb_%d", i)
		selection, decision, err := svc.SelectAccountWithScheduler(
			ctx,
			&groupID,
			"",
			sessionHash,
			"gpt-5.1",
			nil,
			svc_gateway.OpenAIUpstreamTransportAny,
			false,
		)
		require.NoError(t, err)
		require.NotNil(t, selection)
		require.NotNil(t, selection.Account)
		require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
		selected[selection.Account.ID]++
		if selection.ReleaseFunc != nil {
			selection.ReleaseFunc()
		}
	}

	// 多 session 应该能打散到多个账号，避免“恒定单账号命中”。
	require.GreaterOrEqual(t, len(selected), 2)
}

func TestDeriveOpenAISelectionSeed_NoAffinityAddsEntropy(t *testing.T) {
	req := svc_gateway.OpenAIAccountScheduleRequest{
		RequestedModel: "gpt-5.1",
	}
	seed1 := svc_gateway.DeriveOpenAISelectionSeed(req)
	time.Sleep(1 * time.Millisecond)
	seed2 := svc_gateway.DeriveOpenAISelectionSeed(req)
	require.NotZero(t, seed1)
	require.NotZero(t, seed2)
	require.NotEqual(t, seed1, seed2)
}

func TestBuildOpenAIWeightedSelectionOrder_HandlesInvalidScores(t *testing.T) {
	candidates := []svc_gateway.OpenAIAccountCandidateScore{
		{
			InternalAccount: &svc_contracts.Account{ID: 901},
			LoadInfo:        &svc_contracts.AccountLoadInfo{LoadRate: 5, WaitingCount: 0},
			InternalScore:   math.NaN(),
		},
		{
			InternalAccount: &svc_contracts.Account{ID: 902},
			LoadInfo:        &svc_contracts.AccountLoadInfo{LoadRate: 5, WaitingCount: 0},
			InternalScore:   math.Inf(1),
		},
		{
			InternalAccount: &svc_contracts.Account{ID: 903},
			LoadInfo:        &svc_contracts.AccountLoadInfo{LoadRate: 5, WaitingCount: 0},
			InternalScore:   -1,
		},
	}
	req := svc_gateway.OpenAIAccountScheduleRequest{
		SessionHash: "seed_invalid_scores",
	}

	order := svc_gateway.BuildOpenAIWeightedSelectionOrder(candidates, req)
	require.Len(t, order, len(candidates))
	seen := map[int64]struct{}{}
	for _, item := range order {
		seen[item.InternalAccount.ID] = struct{}{}
	}
	require.Len(t, seen, len(candidates))
}

func TestOpenAISelectionRNG_SeedZeroStillWorks(t *testing.T) {
	rng := svc_gateway.NewOpenAISelectionRNG(0)
	v1 := rng.NextUint64()
	v2 := rng.NextUint64()
	require.NotEqual(t, v1, v2)
	require.GreaterOrEqual(t, rng.NextFloat64(), 0.0)
	require.Less(t, rng.NextFloat64(), 1.0)
}

func TestOpenAIAccountCandidateHeap_PushPopAndInvalidType(t *testing.T) {
	h := svc_gateway.OpenAIAccountCandidateHeap{}
	h.Push(svc_gateway.OpenAIAccountCandidateScore{
		InternalAccount: &svc_contracts.Account{ID: 7001},
		LoadInfo:        &svc_contracts.AccountLoadInfo{LoadRate: 0, WaitingCount: 0},
		InternalScore:   1.0,
	})
	require.Equal(t, 1, h.Len())
	popped, ok := h.Pop().(svc_gateway.OpenAIAccountCandidateScore)
	require.True(t, ok)
	require.Equal(t, int64(7001), popped.InternalAccount.ID)
	require.Equal(t, 0, h.Len())

	require.Panics(t, func() {
		h.Push("bad_element_type")
	})
}

func TestClamp01_AllBranches(t *testing.T) {
	require.Equal(t, 0.0, svc_contracts.Clamp01(-0.2))
	require.Equal(t, 1.0, svc_contracts.Clamp01(1.3))
	require.Equal(t, 0.5, svc_contracts.Clamp01(0.5))
}

func TestCalcLoadSkewByMoments_Branches(t *testing.T) {
	require.Equal(t, 0.0, svc_gateway.CalcLoadSkewByMoments(1, 1, 1))
	// variance < 0 分支：sumSquares/count - mean^2 为负值时应钳制为 0。
	require.Equal(t, 0.0, svc_gateway.CalcLoadSkewByMoments(1, 0, 2))
	require.GreaterOrEqual(t, svc_gateway.CalcLoadSkewByMoments(6, 20, 3), 0.0)
}

func TestDefaultOpenAIAccountScheduler_ReportSwitchAndSnapshot(t *testing.T) {
	schedulerAny := svc_gateway.NewDefaultOpenAIAccountScheduler(&svc_gateway.OpenAIGatewayService{}, nil)
	scheduler, ok := schedulerAny.(*svc_gateway.DefaultOpenAIAccountScheduler)
	require.True(t, ok)

	ttft := 100
	scheduler.ReportResult(1001, true, &ttft)
	scheduler.ReportSwitch()
	scheduler.Metrics.RecordSelect(svc_gateway.OpenAIAccountScheduleDecision{
		Layer:             svc_contracts.OpenAIAccountScheduleLayerLoadBalance,
		LatencyMs:         8,
		LoadSkew:          0.5,
		StickyPreviousHit: true,
	})
	scheduler.Metrics.RecordSelect(svc_gateway.OpenAIAccountScheduleDecision{
		Layer:            svc_contracts.OpenAIAccountScheduleLayerSessionSticky,
		LatencyMs:        6,
		LoadSkew:         0.2,
		StickySessionHit: true,
	})

	snapshot := scheduler.SnapshotMetrics()
	require.Equal(t, int64(2), snapshot.SelectTotal)
	require.Equal(t, int64(1), snapshot.StickyPreviousHitTotal)
	require.Equal(t, int64(1), snapshot.StickySessionHitTotal)
	require.Equal(t, int64(1), snapshot.LoadBalanceSelectTotal)
	require.Equal(t, int64(1), snapshot.AccountSwitchTotal)
	require.Greater(t, snapshot.SchedulerLatencyMsAvg, 0.0)
	require.Greater(t, snapshot.StickyHitRatio, 0.0)
	require.Greater(t, snapshot.LoadSkewAvg, 0.0)
}

func TestOpenAIGatewayService_SchedulerWrappersAndDefaults(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	svc := &svc_gateway.OpenAIGatewayService{}
	ttft := 120
	svc.ReportOpenAIAccountScheduleResult(&svc_contracts.Account{ID: 10}, "", true, &ttft)
	svc.RecordOpenAIAccountSwitch()
	snapshot := svc.SnapshotOpenAIAccountSchedulerMetrics()
	require.Equal(t, svc_gateway.OpenAIAccountSchedulerMetricsSnapshot{}, snapshot)
	require.Equal(t, 7, svc.OpenAIWSLBTopK())
	require.Equal(t, svc_gateway.OpenaiStickySessionTTL, svc.OpenAIWSSessionStickyTTL())

	defaultWeights := svc.OpenAIWSSchedulerWeights()
	require.Equal(t, 1.0, defaultWeights.Priority)
	require.Equal(t, 1.0, defaultWeights.Load)
	require.Equal(t, 0.7, defaultWeights.Queue)
	require.Equal(t, 0.8, defaultWeights.ErrorRate)
	require.Equal(t, 0.5, defaultWeights.TTFT)

	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.LBTopK = 9
	cfg.Gateway.OpenAIWS.StickySessionTTLSeconds = 180
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Priority = 0.2
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Load = 0.3
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Queue = 0.4
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.ErrorRate = 0.5
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.TTFT = 0.6
	svcWithCfg := &svc_gateway.OpenAIGatewayService{Cfg: cfg}

	require.Equal(t, 9, svcWithCfg.OpenAIWSLBTopK())
	require.Equal(t, 180*time.Second, svcWithCfg.OpenAIWSSessionStickyTTL())
	customWeights := svcWithCfg.OpenAIWSSchedulerWeights()
	require.Equal(t, 0.2, customWeights.Priority)
	require.Equal(t, 0.3, customWeights.Load)
	require.Equal(t, 0.4, customWeights.Queue)
	require.Equal(t, 0.5, customWeights.ErrorRate)
	require.Equal(t, 0.6, customWeights.TTFT)
}

func TestDefaultOpenAIAccountScheduler_IsAccountTransportCompatible_Branches(t *testing.T) {
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{}
	require.True(t, scheduler.IsAccountTransportCompatible(nil, svc_gateway.OpenAIUpstreamTransportAny))
	require.True(t, scheduler.IsAccountTransportCompatible(nil, svc_gateway.OpenAIUpstreamTransportHTTPSSE))
	require.False(t, scheduler.IsAccountTransportCompatible(nil, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2))
	require.False(t, scheduler.IsAccountTransportCompatible(nil, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2Ingress))

	cfg := newSchedulerTestOpenAIWSV2Config()
	scheduler.Service = &svc_gateway.OpenAIGatewayService{Cfg: cfg}
	account := &svc_contracts.Account{
		ID:          8801,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Concurrency: 1,
		Extra: map[string]any{
			"openai_apikey_responses_websockets_v2_enabled": true,
		},
	}
	require.True(t, scheduler.IsAccountTransportCompatible(account, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2))
	require.True(t, scheduler.IsAccountTransportCompatible(account, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2Ingress))

	cfg.Gateway.OpenAIWS.ModeRouterV2Enabled = true
	account.Extra["openai_apikey_responses_websockets_v2_mode"] = svc_gateway.OpenAIWSIngressModeHTTPBridge
	require.False(t, scheduler.IsAccountTransportCompatible(account, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2))
	require.True(t, scheduler.IsAccountTransportCompatible(account, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2Ingress))

	account.Extra["openai_apikey_responses_websockets_v2_mode"] = svc_gateway.OpenAIWSIngressModeOff
	require.False(t, scheduler.IsAccountTransportCompatible(account, svc_gateway.OpenAIUpstreamTransportResponsesWebsocketV2Ingress))
}

func int64PtrForTest(v int64) *int64 {
	return &v
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_StickyWeightedFallbackSkipsOutOfGroupStickyAccount(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(101081)
	otherGroupID := int64(101082)
	accounts := []svc_contracts.Account{
		{
			ID:          38001,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    10,
			GroupIDs:    []int64{groupID},
		},
		{
			// 会话粘连绑定指向的账号已被移出请求分组（绑定 TTL 内账号改组的场景）。
			ID:          38002,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			GroupIDs:    []int64{otherGroupID},
		},
	}
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.LBTopK = 2
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Priority = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Load = 1
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.Queue = 0.7
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.ErrorRate = 0.8
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.TTFT = 0.5
	cfg.Gateway.OpenAIWS.SchedulerScoreWeights.SessionSticky = 3
	cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{
		"openai:session_weighted_out_of_group": 38002,
	}}
	concurrencyCache := schedulerTestConcurrencyCache{
		acquireResults: map[int64]bool{38001: false, 38002: true},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}},
		Cache:                      cache,
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true", "true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrencyCache),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"session_weighted_out_of_group",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	// 组内唯一候选 38001 满并发：必须返回其等待计划，绝不能把请求泄漏到组外的粘连账号 38002。
	require.Equal(t, int64(38001), selection.Account.ID)
	require.False(t, selection.Acquired)
	require.NotNil(t, selection.WaitPlan)
	require.Equal(t, int64(38001), selection.WaitPlan.AccountID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
	// 失效的粘连绑定应被清理，避免后续请求反复走同一条泄漏路径。
	require.Positive(t, cache.deletedSessions["openai:session_weighted_out_of_group"])
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_SubscriptionPriorityWaitsOnBusySubscriptionWhenRegularUnusable(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(101091)
	accounts := []svc_contracts.Account{
		{
			// 订阅账号：支持 compact，但并发已满（busy-but-waitable）。
			ID:          38011,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeOAuth,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    0,
			GroupIDs:    []int64{groupID},
			Credentials: map[string]any{"plan_type": "team"},
			Extra:       map[string]any{"openai_compact_supported": true},
		},
		{
			// 常规账号：明确不支持 compact，无法服务本次请求。
			ID:          38012,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Schedulable: true,
			Concurrency: 1,
			Priority:    9,
			GroupIDs:    []int64{groupID},
			Extra:       map[string]any{"openai_compact_supported": false},
		},
	}
	concurrencyCache := schedulerTestConcurrencyCache{
		acquireResults: map[int64]bool{38011: false, 38012: true},
	}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        schedulerTestOpenAIAccountRepo{accounts: accounts},
		Cache:                      &schedulerTestGatewayCache{},
		Cfg:                        newSchedulerTestSubscriptionPriorityConfig(),
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true", "", "true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(concurrencyCache),
	}

	selection, decision, err := svc.SelectAccountWithScheduler(
		ctx,
		&groupID,
		"",
		"session_subscription_wait",
		"gpt-5.1",
		nil,
		svc_gateway.OpenAIUpstreamTransportAny,
		true,
	)
	// 常规池无可用候选时，忙碌的订阅账号应产生等待计划，而不是直接返回 no available accounts。
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, int64(38011), selection.Account.ID)
	require.False(t, selection.Acquired)
	require.NotNil(t, selection.WaitPlan)
	require.Equal(t, int64(38011), selection.WaitPlan.AccountID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerLoadBalance, decision.Layer)
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_LegacyAccountModelRouteExcludesNonOwner(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(1010713)
	owner := svc_contracts.Account{
		ID: 371031, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 10,
		GroupIDs:    []int64{groupID},
		Credentials: map[string]any{"model_mapping": map[string]any{"team-alias": "gpt-5.1"}},
		// WS transport must be resolvable for the websocket sub-case so the
		// ownership filter, not transport admission, is the behavior under test.
		Extra: map[string]any{"responses_websockets_v2_enabled": true},
	}
	nonOwner := svc_contracts.Account{
		ID: 371032, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0,
		GroupIDs: []int64{groupID},
		Extra:    map[string]any{"responses_websockets_v2_enabled": true},
	}
	repo := schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{owner, nonOwner}}
	ownership, err := (&svc_gateway.GatewayService{InternalAccountRepo: repo}).ResolveCompositeModelOwnership(ctx, groupID, "team-alias")
	require.NoError(t, err)
	require.Equal(t, svc_gateway.CompositeModelOwnership{TargetPlatform: svc_contracts.PlatformOpenAI, Matched: true}, ownership)
	ctx = svc_gateway.WithCompositeRouteDecision(ctx, svc_contracts.CompositeRouteDecision{
		Matched: true, Source: svc_contracts.CompositeRouteSourceAccount, GroupID: groupID,
		PublicModel: "team-alias", TargetPlatform: ownership.TargetPlatform, UpstreamModel: "team-alias",
	})

	for _, tt := range []struct {
		name              string
		requiredTransport svc_gateway.OpenAIUpstreamTransport
		sessionHash       string
		sessionBindings   map[string]int64
	}{
		{name: "initial filter excludes non owner", requiredTransport: svc_gateway.OpenAIUpstreamTransportAny},
		{name: "initial filter excludes non owner for websocket transport", requiredTransport: svc_gateway.OpenAIUpstreamTransportResponsesWebsocket},
		{name: "non owner sticky hit is rejected", requiredTransport: svc_gateway.OpenAIUpstreamTransportAny, sessionHash: "non-owner", sessionBindings: map[string]int64{"openai:non-owner": nonOwner.ID}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Gateway.OpenAIWS.Enabled = true
			cfg.Gateway.OpenAIWS.APIKeyEnabled = true
			cfg.Gateway.OpenAIWS.ResponsesWebsockets = true
			svc := &svc_gateway.OpenAIGatewayService{
				InternalAccountRepo:        repo,
				Cache:                      &schedulerTestGatewayCache{sessionBindings: tt.sessionBindings},
				Cfg:                        cfg,
				InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("false"),
				InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{}),
			}
			require.Nil(t, svc.GetOpenAIAccountScheduler(ctx), "test precondition: advanced scheduler disabled")

			selection, _, selectErr := svc.SelectAccountWithScheduler(
				ctx, &groupID, "", tt.sessionHash, "team-alias", nil, tt.requiredTransport, false,
			)
			require.NoError(t, selectErr)
			require.NotNil(t, selection)
			require.NotNil(t, selection.Account)
			require.Equal(t, owner.ID, selection.Account.ID)
			if selection.ReleaseFunc != nil {
				selection.ReleaseFunc()
			}
		})
	}
}

func TestOpenAIGatewayService_SelectAccountWithScheduler_LegacyAccountModelRouteDBRecheckFailsOverToOwner(t *testing.T) {
	svc_gateway.ResetOpenAIAdvancedSchedulerSettingCacheForTest()

	ctx := context.Background()
	groupID := int64(1010714)
	mapping := map[string]any{"model_mapping": map[string]any{"team-alias": "gpt-5.1"}}
	stalePrimary := &svc_contracts.Account{
		ID: 371041, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0,
		GroupIDs: []int64{groupID}, Credentials: mapping,
	}
	staleBackup := &svc_contracts.Account{
		ID: 371042, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 10,
		GroupIDs: []int64{groupID}, Credentials: mapping,
	}
	dbPrimary := *stalePrimary
	dbPrimary.Credentials = nil
	dbBackup := *staleBackup
	repo := schedulerTestOpenAIAccountRepo{accounts: []svc_contracts.Account{dbPrimary, dbBackup}}
	ctx = svc_gateway.WithCompositeRouteDecision(ctx, svc_contracts.CompositeRouteDecision{
		Matched: true, Source: svc_contracts.CompositeRouteSourceAccount, GroupID: groupID,
		PublicModel: "team-alias", TargetPlatform: svc_contracts.PlatformOpenAI, UpstreamModel: "team-alias",
	})
	acquiredIDs, releasedIDs := []int64{}, []int64{}
	cfg := &config.Config{RunMode: config.RunModeStandard}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:      repo,
		Cfg:                      cfg,
		InternalRateLimitService: newOpenAIAdvancedSchedulerRateLimitService("false"),
		SchedulerSnapshot: svc_orchestration.NewSchedulerSnapshotService(&openAISnapshotCacheStub{
			snapshotAccounts: []*svc_contracts.Account{stalePrimary, staleBackup},
			accountsByID:     map[int64]*svc_contracts.Account{stalePrimary.ID: stalePrimary, staleBackup.ID: staleBackup},
		}, nil, nil, nil, nil),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{
			acquiredIDs: &acquiredIDs, releasedIDs: &releasedIDs,
		}),
	}
	require.Nil(t, svc.GetOpenAIAccountScheduler(ctx), "test precondition: advanced scheduler disabled")

	selection, _, err := svc.SelectAccountWithScheduler(
		ctx, &groupID, "", "", "team-alias", nil, svc_gateway.OpenAIUpstreamTransportAny, false,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, dbBackup.ID, selection.Account.ID)
	if svc_gateway.ContainsInt64(acquiredIDs, dbPrimary.ID) {
		require.Contains(t, releasedIDs, dbPrimary.ID)
	}
	require.Contains(t, acquiredIDs, dbBackup.ID)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}
