//go:build unit

package gateway_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	testing "testing"
	time "time"
)

type snapshotHydrationCache struct {
	snapshot []*svc_contracts.Account
	accounts map[int64]*svc_contracts.Account
}

func (c *snapshotHydrationCache) GetSnapshot(ctx context.Context, bucket svc_orchestration.SchedulerBucket) ([]*svc_contracts.Account, bool, error) {
	return c.snapshot, true, nil
}

func (c *snapshotHydrationCache) CaptureBucketWriteToken(ctx context.Context, bucket svc_orchestration.SchedulerBucket) (svc_orchestration.SchedulerBucketWriteToken, error) {
	return svc_orchestration.SchedulerBucketWriteToken{Bucket: bucket, Epoch: 1}, nil
}

func (c *snapshotHydrationCache) SetSnapshot(ctx context.Context, bucket svc_orchestration.SchedulerBucket, token svc_orchestration.SchedulerBucketWriteToken, accounts []svc_contracts.Account) error {
	return nil
}

func (c *snapshotHydrationCache) RetireBucket(ctx context.Context, bucket svc_orchestration.SchedulerBucket) error {
	return nil
}

func (c *snapshotHydrationCache) ReopenBucket(ctx context.Context, bucket svc_orchestration.SchedulerBucket) (svc_orchestration.SchedulerBucketWriteToken, error) {
	return svc_orchestration.SchedulerBucketWriteToken{Bucket: bucket, Epoch: 1}, nil
}

func (c *snapshotHydrationCache) TryAcquireGroupLifecycleLease(context.Context, int64, time.Duration) (svc_orchestration.SchedulerGroupLifecycleLease, bool, error) {
	return svc_orchestration.SchedulerGroupLifecycleLease{}, false, nil
}

func (c *snapshotHydrationCache) ReleaseGroupLifecycleLease(context.Context, svc_orchestration.SchedulerGroupLifecycleLease) error {
	return nil
}

func (c *snapshotHydrationCache) GetAccount(ctx context.Context, accountID int64) (*svc_contracts.Account, error) {
	if c.accounts == nil {
		return nil, nil
	}
	return c.accounts[accountID], nil
}

func (c *snapshotHydrationCache) SetAccount(ctx context.Context, account *svc_contracts.Account) error {
	return nil
}

func (c *snapshotHydrationCache) DeleteAccount(ctx context.Context, accountID int64) error {
	return nil
}

func (c *snapshotHydrationCache) UpdateLastUsed(ctx context.Context, updates map[int64]time.Time) error {
	return nil
}

func (c *snapshotHydrationCache) TryLockBucket(ctx context.Context, bucket svc_orchestration.SchedulerBucket, ttl time.Duration) (bool, error) {
	return true, nil
}

func (c *snapshotHydrationCache) UnlockBucket(ctx context.Context, bucket svc_orchestration.SchedulerBucket) error {
	return nil
}

func (c *snapshotHydrationCache) ListBuckets(ctx context.Context) ([]svc_orchestration.SchedulerBucket, error) {
	return nil, nil
}

func (c *snapshotHydrationCache) GetOutboxWatermark(ctx context.Context) (int64, error) {
	return 0, nil
}

func (c *snapshotHydrationCache) SetOutboxWatermark(ctx context.Context, id int64) error {
	return nil
}

func TestOpenAISelectAccountWithLoadAwareness_HydratesSelectedAccountFromSchedulerSnapshot(t *testing.T) {
	cache := &snapshotHydrationCache{
		snapshot: []*svc_contracts.Account{
			{
				ID:          1,
				Platform:    svc_contracts.PlatformOpenAI,
				Type:        svc_contracts.AccountTypeAPIKey,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Concurrency: 1,
				Priority:    1,
				Credentials: map[string]any{
					"model_mapping": map[string]any{
						"gpt-4": "gpt-4",
					},
				},
			},
		},
		accounts: map[int64]*svc_contracts.Account{
			1: {
				ID:          1,
				Platform:    svc_contracts.PlatformOpenAI,
				Type:        svc_contracts.AccountTypeAPIKey,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Concurrency: 1,
				Priority:    1,
				Credentials: map[string]any{
					"api_key":       "sk-live",
					"model_mapping": map[string]any{"gpt-4": "gpt-4"},
				},
			},
		},
	}

	schedulerSnapshot := svc_orchestration.NewSchedulerSnapshotService(cache, nil, nil, nil, nil)
	groupID := int64(2)
	svc := &svc_gateway.OpenAIGatewayService{
		SchedulerSnapshot: schedulerSnapshot,
		Cache:             &stubGatewayCache{},
	}

	selection, err := svc.SelectAccountWithLoadAwareness(context.Background(), &groupID, "", "gpt-4", nil)
	if err != nil {
		t.Fatalf("SelectAccountWithLoadAwareness error: %v", err)
	}
	if selection == nil || selection.Account == nil {
		t.Fatalf("expected selected account")
	}
	if got := selection.Account.GetOpenAIApiKey(); got != "sk-live" {
		t.Fatalf("expected hydrated api key, got %q", got)
	}
}

func TestOpenAINewAcquiredSelectionResult_ReleasesSlotWhenHydrationFails(t *testing.T) {
	cache := &snapshotHydrationCache{
		accounts: map[int64]*svc_contracts.Account{},
	}
	schedulerSnapshot := svc_orchestration.NewSchedulerSnapshotService(cache, nil, stubOpenAIAccountRepo{}, nil, nil)
	svc := &svc_gateway.OpenAIGatewayService{
		SchedulerSnapshot: schedulerSnapshot,
	}
	releaseCalls := 0

	selection, err := svc.NewAcquiredSelectionResult(context.Background(), &svc_contracts.Account{ID: 1001}, func() {
		releaseCalls++
	})

	if err == nil {
		t.Fatalf("expected hydration error")
	}
	if selection != nil {
		t.Fatalf("expected nil selection on hydration error")
	}
	if releaseCalls != 1 {
		t.Fatalf("expected release to be called once, got %d", releaseCalls)
	}
}

func TestGatewaySelectAccountWithLoadAwareness_HydratesSelectedAccountFromSchedulerSnapshot(t *testing.T) {
	cache := &snapshotHydrationCache{
		snapshot: []*svc_contracts.Account{
			{
				ID:          9,
				Platform:    svc_contracts.PlatformAnthropic,
				Type:        svc_contracts.AccountTypeAPIKey,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Concurrency: 1,
				Priority:    1,
			},
		},
		accounts: map[int64]*svc_contracts.Account{
			9: {
				ID:          9,
				Platform:    svc_contracts.PlatformAnthropic,
				Type:        svc_contracts.AccountTypeAPIKey,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Concurrency: 1,
				Priority:    1,
				Credentials: map[string]any{
					"api_key": "anthropic-live-key",
				},
			},
		},
	}

	schedulerSnapshot := svc_orchestration.NewSchedulerSnapshotService(cache, nil, nil, nil, nil)
	svc := &svc_gateway.GatewayService{
		SchedulerSnapshot: schedulerSnapshot,
		Cache:             &mockGatewayCacheForPlatform{},
		Cfg:               testConfig(),
	}

	result, err := svc.SelectAccountWithLoadAwareness(context.Background(), nil, "", "claude-3-5-sonnet-20241022", nil, "", 0)
	if err != nil {
		t.Fatalf("SelectAccountWithLoadAwareness error: %v", err)
	}
	if result == nil || result.Account == nil {
		t.Fatalf("expected selected account")
	}
	if got := result.Account.GetCredential("api_key"); got != "anthropic-live-key" {
		t.Fatalf("expected hydrated api key, got %q", got)
	}
}

func TestGatewaySelectAccountWithLoadAwareness_SkipsAntigravityGeminiFamilyRateLimitedSnapshot(t *testing.T) {
	resetAt := time.Now().Add(10 * time.Minute).Format(time.RFC3339)
	cache := &snapshotHydrationCache{
		snapshot: []*svc_contracts.Account{
			{
				ID:          1,
				Platform:    svc_contracts.PlatformAntigravity,
				Type:        svc_contracts.AccountTypeOAuth,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Concurrency: 1,
				Priority:    1,
				AccountGroups: []svc_administration.AccountGroup{
					{AccountID: 1, GroupID: 22},
				},
				GroupIDs: []int64{22},
				Extra: map[string]any{
					"mixed_scheduling": true,
					svc_contracts.ModelRateLimitsKey: map[string]any{
						svc_gateway.AntigravityGeminiModelRateLimitKey: map[string]any{
							"rate_limit_reset_at": resetAt,
						},
					},
				},
			},
			{
				ID:          2,
				Platform:    svc_contracts.PlatformAntigravity,
				Type:        svc_contracts.AccountTypeOAuth,
				Status:      svc_contracts.StatusActive,
				Schedulable: true,
				Concurrency: 1,
				Priority:    2,
				AccountGroups: []svc_administration.AccountGroup{
					{AccountID: 2, GroupID: 22},
				},
				GroupIDs: []int64{22},
				Extra: map[string]any{
					"mixed_scheduling": true,
				},
			},
		},
		accounts: map[int64]*svc_contracts.Account{
			1: {ID: 1, Platform: svc_contracts.PlatformAntigravity, Type: svc_contracts.AccountTypeOAuth},
			2: {ID: 2, Platform: svc_contracts.PlatformAntigravity, Type: svc_contracts.AccountTypeOAuth},
		},
	}
	groupID := int64(22)
	svc := &svc_gateway.GatewayService{
		SchedulerSnapshot: svc_orchestration.NewSchedulerSnapshotService(cache, nil, nil, nil, nil),
		InternalGroupRepo: &mockGroupRepoForGateway{
			groups: map[int64]*svc_contracts.Group{
				groupID: {
					ID:       groupID,
					Platform: svc_contracts.PlatformGemini,
					Status:   svc_contracts.StatusActive,
					Hydrated: true,
				},
			},
		},
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(&mockConcurrencyCache{}),
		Cfg: &config.Config{
			Gateway: config.GatewayConfig{
				Scheduling: config.GatewaySchedulingConfig{
					LoadBatchEnabled:         true,
					StickySessionMaxWaiting:  3,
					StickySessionWaitTimeout: time.Second,
					FallbackWaitTimeout:      time.Second,
					FallbackMaxWaiting:       10,
				},
			},
		},
	}

	result, err := svc.SelectAccountWithLoadAwareness(context.Background(), &groupID, "", "gemini-3-flash-preview", nil, "", 0)
	if err != nil {
		t.Fatalf("SelectAccountWithLoadAwareness error: %v", err)
	}
	if result == nil || result.Account == nil {
		t.Fatalf("expected selected account")
	}
	if result.Account.ID != 2 {
		t.Fatalf("expected scheduler to skip Gemini-family limited antigravity account 1, got %d", result.Account.ID)
	}
}
