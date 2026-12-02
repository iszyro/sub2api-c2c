package gateway_test

import (
	context "context"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
	time "time"
)

type guardianAffinityGroupRepo struct {
	svc_contracts.GroupRepository
	group *svc_contracts.Group
	err   error
}

type guardianAffinityAccountRepo struct {
	schedulerGroupAwareOpenAIAccountRepo
	setErrorCalls int
}

func (r *guardianAffinityAccountRepo) SetError(context.Context, int64, string) error {
	r.setErrorCalls++
	return nil
}

func (r guardianAffinityGroupRepo) GetByID(context.Context, int64) (*svc_contracts.Group, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.group, nil
}

func (r guardianAffinityGroupRepo) GetByIDLite(context.Context, int64) (*svc_contracts.Group, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.group, nil
}

func guardianAffinityTestContext(t *testing.T, model, subagent, parentHeader, metadata string) context.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/openai/v1/responses", nil)
	c.Request.Header.Set(svc_gateway.OpenAISubagentHeader, subagent)
	if parentHeader != "" {
		c.Request.Header.Set(svc_gateway.CodexParentThreadIDHeader, parentHeader)
	}
	if metadata != "" {
		c.Request.Header.Set(svc_gateway.CodexTurnMetadataHeader, metadata)
	}
	return svc_gateway.WithOpenAIGuardianParentAffinity(context.Background(), c, nil, model)
}

func TestWithOpenAIGuardianParentAffinity_RequiresUnambiguousReviewLineage(t *testing.T) {
	parentID := "11111111-1111-4111-8111-111111111111"
	wantHash := svc_gateway.DeriveSessionHashFromSeed(parentID)

	for _, subagent := range []string{"guardian", "review", "GUARDIAN"} {
		t.Run(subagent, func(t *testing.T) {
			ctx := guardianAffinityTestContext(t, svc_gateway.CodexAutoReviewModel, subagent, parentID, `{"parent_thread_id":"`+parentID+`"}`)
			affinity, ok := svc_gateway.OpenAIGuardianParentAffinityFromContext(ctx)
			require.True(t, ok)
			require.Equal(t, wantHash, affinity.CurrentSessionHash)
		})
	}

	t.Run("metadata only", func(t *testing.T) {
		ctx := guardianAffinityTestContext(t, svc_gateway.CodexAutoReviewModel, "guardian", "", `{"parent_thread_id":"`+parentID+`"}`)
		_, ok := svc_gateway.OpenAIGuardianParentAffinityFromContext(ctx)
		require.True(t, ok)
	})

	t.Run("websocket envelope metadata", func(t *testing.T) {
		gin.SetMode(gin.TestMode)
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/openai/v1/responses", nil)
		body := []byte(`{"type":"response.create","response":{"model":"codex-auto-review","client_metadata":{"x-codex-turn-metadata":"{\"parent_thread_id\":\"` + parentID + `\",\"subagent_kind\":\"guardian\"}"}}}`)
		ctx := svc_gateway.WithOpenAIGuardianParentAffinity(context.Background(), c, body, svc_gateway.CodexAutoReviewModel)
		affinity, ok := svc_gateway.OpenAIGuardianParentAffinityFromContext(ctx)
		require.True(t, ok)
		require.Equal(t, wantHash, affinity.CurrentSessionHash)
	})

	for name, ctx := range map[string]context.Context{
		"ordinary model":       guardianAffinityTestContext(t, "gpt-5.6-sol", "guardian", parentID, ""),
		"ordinary subagent":    guardianAffinityTestContext(t, svc_gateway.CodexAutoReviewModel, "collab_spawn", parentID, ""),
		"missing parent":       guardianAffinityTestContext(t, svc_gateway.CodexAutoReviewModel, "guardian", "", ""),
		"conflicting lineage":  guardianAffinityTestContext(t, svc_gateway.CodexAutoReviewModel, "guardian", parentID, `{"parent_thread_id":"different-parent"}`),
		"conflicting subagent": guardianAffinityTestContext(t, svc_gateway.CodexAutoReviewModel, "guardian", parentID, `{"parent_thread_id":"`+parentID+`","subagent_kind":"collab_spawn"}`),
	} {
		t.Run(name, func(t *testing.T) {
			_, ok := svc_gateway.OpenAIGuardianParentAffinityFromContext(ctx)
			require.False(t, ok)
		})
	}
}

func TestOpenAIGatewayService_GuardianParentAffinitySelectsParentAccountAcrossSchedulers(t *testing.T) {
	parentID := "22222222-2222-4222-8222-222222222222"
	parentHash := svc_gateway.DeriveSessionHashFromSeed(parentID)
	groupID := int64(102001)

	for _, mode := range []struct {
		name           string
		advanced       string
		stickyWeighted string
	}{
		{name: "legacy", advanced: "false"},
		{name: "advanced", advanced: "true"},
		{name: "advanced sticky weighted", advanced: "true", stickyWeighted: "true"},
	} {
		t.Run(mode.name, func(t *testing.T) {
			accounts := []svc_contracts.Account{
				{
					ID: 39001, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth,
					Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 10,
					GroupIDs: []int64{groupID}, Credentials: map[string]any{"plan_type": "team"},
				},
				{
					ID: 39002, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth,
					Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0,
					GroupIDs: []int64{groupID}, Credentials: map[string]any{"plan_type": "team"},
				},
			}
			cfg := &config.Config{}
			cfg.Gateway.OpenAIWS.LBTopK = 2
			cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{"openai:" + parentHash: 39001}}
			svc := &svc_gateway.OpenAIGatewayService{
				InternalAccountRepo:        schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}},
				Cache:                      cache,
				Cfg:                        cfg,
				InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService(mode.advanced, mode.stickyWeighted),
				InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{acquireResults: map[int64]bool{39001: true, 39002: true}}),
			}

			ctx := guardianAffinityTestContext(t, svc_gateway.CodexAutoReviewModel, "guardian", parentID, "")
			selection, decision, err := svc.SelectAccountWithScheduler(
				ctx, &groupID, "", "guardian-child-session", svc_gateway.CodexAutoReviewModel,
				nil, svc_gateway.OpenAIUpstreamTransportAny, false,
			)
			require.NoError(t, err)
			require.NotNil(t, selection)
			require.Equal(t, int64(39001), selection.Account.ID)
			require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerGuardianParent, decision.Layer)
			require.Zero(t, cache.deletedSessions["openai:"+parentHash])
			if selection.ReleaseFunc != nil {
				selection.ReleaseFunc()
			}
		})
	}
}

func TestOpenAIGatewayService_GuardianParentAffinityFallsBackWithoutCrossGroupOrFailoverBypass(t *testing.T) {
	parentID := "33333333-3333-4333-8333-333333333333"
	parentHash := svc_gateway.DeriveSessionHashFromSeed(parentID)
	groupID := int64(102011)
	otherGroupID := int64(102012)

	for name, excluded := range map[string]map[int64]struct{}{
		"parent moved out of group":              nil,
		"parent excluded after upstream failure": {39011: {}},
	} {
		t.Run(name, func(t *testing.T) {
			parentGroups := []int64{groupID}
			if excluded == nil {
				parentGroups = []int64{otherGroupID}
			}
			accounts := []svc_contracts.Account{
				{ID: 39011, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: parentGroups, Credentials: map[string]any{"plan_type": "team"}},
				{ID: 39012, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5, GroupIDs: []int64{groupID}, Credentials: map[string]any{"plan_type": "team"}},
			}
			cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{"openai:" + parentHash: 39011}}
			svc := &svc_gateway.OpenAIGatewayService{
				InternalAccountRepo:        schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}},
				Cache:                      cache,
				Cfg:                        &config.Config{},
				InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
				InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{acquireResults: map[int64]bool{39011: true, 39012: true}}),
			}

			ctx := guardianAffinityTestContext(t, svc_gateway.CodexAutoReviewModel, "guardian", parentID, "")
			selection, _, err := svc.SelectAccountWithScheduler(
				ctx, &groupID, "", "guardian-fallback-child", svc_gateway.CodexAutoReviewModel,
				excluded, svc_gateway.OpenAIUpstreamTransportAny, false,
			)
			require.NoError(t, err)
			require.NotNil(t, selection)
			require.Equal(t, int64(39012), selection.Account.ID)
			require.Zero(t, cache.deletedSessions["openai:"+parentHash], "a child request must never delete its parent's binding")
			if selection.ReleaseFunc != nil {
				selection.ReleaseFunc()
			}
		})
	}
}

func TestOpenAIGatewayService_GuardianParentHashCollisionPreservesParentBinding(t *testing.T) {
	parentID := "44444444-4444-4444-8444-444444444444"
	parentHash := svc_gateway.DeriveSessionHashFromSeed(parentID)
	groupID := int64(102021)
	otherGroupID := int64(102022)

	for _, advanced := range []string{"false", "true"} {
		t.Run(map[string]string{"false": "legacy", "true": "advanced"}[advanced], func(t *testing.T) {
			accounts := []svc_contracts.Account{
				{ID: 39021, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{otherGroupID}, Credentials: map[string]any{"plan_type": "team"}},
				{ID: 39022, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5, GroupIDs: []int64{groupID}, Credentials: map[string]any{"plan_type": "team"}},
			}
			cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{"openai:" + parentHash: 39021}}
			svc := &svc_gateway.OpenAIGatewayService{
				InternalAccountRepo:        schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}},
				Cache:                      cache,
				Cfg:                        &config.Config{},
				InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService(advanced),
				InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{acquireResults: map[int64]bool{39021: true, 39022: true}}),
			}

			ctx := guardianAffinityTestContext(t, svc_gateway.CodexAutoReviewModel, "guardian", parentID, "")
			selection, _, err := svc.SelectAccountWithScheduler(
				ctx, &groupID, "", parentHash, svc_gateway.CodexAutoReviewModel,
				nil, svc_gateway.OpenAIUpstreamTransportAny, false,
			)
			require.NoError(t, err)
			require.NotNil(t, selection)
			require.Equal(t, int64(39022), selection.Account.ID)
			require.NoError(t, svc.BindStickySessionAfterProfitAdmission(ctx, &groupID, parentHash, selection.Account.ID))
			require.Equal(t, int64(39021), cache.sessionBindings["openai:"+parentHash])
			require.Zero(t, cache.deletedSessions["openai:"+parentHash])
			if selection.ReleaseFunc != nil {
				selection.ReleaseFunc()
			}
		})
	}
}

func TestOpenAIGatewayService_GuardianParentAffinityHonorsRequiredPrivacy(t *testing.T) {
	parentID := "55555555-5555-4555-8555-555555555555"
	parentHash := svc_gateway.DeriveSessionHashFromSeed(parentID)
	groupID := int64(102031)

	for _, advanced := range []string{"false", "true"} {
		t.Run(map[string]string{"false": "legacy", "true": "advanced"}[advanced], func(t *testing.T) {
			accounts := []svc_contracts.Account{
				{ID: 39031, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 0, GroupIDs: []int64{groupID}, Credentials: map[string]any{"plan_type": "team"}},
				{ID: 39032, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5, GroupIDs: []int64{groupID}, Credentials: map[string]any{"plan_type": "team"}, Extra: map[string]any{"privacy_mode": svc_orchestration.PrivacyModeTrainingOff}},
			}
			repo := &guardianAffinityAccountRepo{schedulerGroupAwareOpenAIAccountRepo: schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}}}
			cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{"openai:" + parentHash: 39031}}
			svc := &svc_gateway.OpenAIGatewayService{
				InternalAccountRepo:        repo,
				Cache:                      cache,
				Cfg:                        &config.Config{},
				InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService(advanced),
				InternalConcurrencyService: svc_orchestration.NewConcurrencyService(schedulerTestConcurrencyCache{acquireResults: map[int64]bool{39031: true, 39032: true}}),
				SchedulerSnapshot: svc_orchestration.NewSchedulerSnapshotService(nil, nil, repo,
					guardianAffinityGroupRepo{group: &svc_contracts.Group{ID: groupID, Name: "privacy", RequirePrivacySet: true}}, nil),
			}

			ctx := guardianAffinityTestContext(t, svc_gateway.CodexAutoReviewModel, "guardian", parentID, "")
			selection, _, err := svc.SelectAccountWithScheduler(
				ctx, &groupID, "", "guardian-privacy-child", svc_gateway.CodexAutoReviewModel,
				nil, svc_gateway.OpenAIUpstreamTransportAny, false,
			)
			require.NoError(t, err)
			require.NotNil(t, selection)
			require.Equal(t, int64(39032), selection.Account.ID)
			require.Zero(t, repo.setErrorCalls, "a group-scoped privacy gate must not globally error a shared account")
			require.False(t, svc.IsOpenAIAccountRequestRuntimeBlocked(&accounts[0], svc_gateway.CodexAutoReviewModel))
			if selection.ReleaseFunc != nil {
				selection.ReleaseFunc()
			}
		})
	}
}

func TestOpenAIGatewayService_PreviousResponseHonorsGroupAndRequiredPrivacy(t *testing.T) {
	groupID := int64(3904)

	tests := []struct {
		name         string
		boundAccount svc_contracts.Account
		groupErr     error
	}{
		{
			name: "privacy unset",
			boundAccount: svc_contracts.Account{
				ID: 39041, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
				Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1,
				GroupIDs: []int64{groupID},
				Extra:    map[string]any{"openai_apikey_responses_websockets_v2_enabled": true},
			},
		},
		{
			name: "privacy policy lookup error fails closed",
			boundAccount: svc_contracts.Account{
				ID: 39041, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
				Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1,
				GroupIDs: []int64{groupID},
				Extra:    map[string]any{"openai_apikey_responses_websockets_v2_enabled": true},
			},
			groupErr: errors.New("group repository unavailable"),
		},
		{
			name: "different group",
			boundAccount: svc_contracts.Account{
				ID: 39041, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
				Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1,
				GroupIDs: []int64{groupID + 1},
				Extra: map[string]any{
					"openai_apikey_responses_websockets_v2_enabled": true,
					"privacy_mode": svc_orchestration.PrivacyModeTrainingOff,
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fallback := svc_contracts.Account{
				ID: 39042, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
				Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 5,
				GroupIDs: []int64{groupID},
				Extra: map[string]any{
					"openai_apikey_responses_websockets_v2_enabled": true,
					"privacy_mode": svc_orchestration.PrivacyModeTrainingOff,
				},
			}
			accounts := []svc_contracts.Account{tc.boundAccount, fallback}
			repo := &guardianAffinityAccountRepo{schedulerGroupAwareOpenAIAccountRepo: schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}}}
			cache := &schedulerTestGatewayCache{}
			store := svc_gateway.NewOpenAIWSStateStore(cache)
			groupRepo := guardianAffinityGroupRepo{
				group: &svc_contracts.Group{
					ID: groupID, Name: "privacy-required", Platform: svc_contracts.PlatformOpenAI,
					Status: svc_contracts.StatusActive, RequirePrivacySet: true,
				},
				err: tc.groupErr,
			}
			svc := &svc_gateway.OpenAIGatewayService{
				InternalAccountRepo:        repo,
				Cache:                      cache,
				Cfg:                        &config.Config{},
				InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
				InternalConcurrencyService: svc_orchestration.NewConcurrencyService(&schedulerTestConcurrencyCache{}),
				OpenaiWSStateStore:         store,
				SchedulerSnapshot: svc_orchestration.NewSchedulerSnapshotService(nil, nil, repo,
					groupRepo, nil),
			}
			responseID := "resp_privacy_guard"
			require.NoError(t, store.BindResponseAccount(context.Background(), groupID, responseID, tc.boundAccount.ID, time.Hour))

			directSelection, directErr := svc.SelectAccountByPreviousResponseID(
				context.Background(), &groupID, responseID, svc_gateway.CodexAutoReviewModel, nil, false,
			)
			require.NoError(t, directErr)
			require.Nil(t, directSelection, "the previous-response helper must enforce fresh group/privacy state")

			selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
				context.Background(), &groupID, responseID, "", svc_gateway.CodexAutoReviewModel,
				nil, svc_gateway.OpenAIUpstreamTransportAny, svc_orchestration.OpenAIEndpointCapabilityResponses,
				false, false, true,
			)
			require.NoError(t, err)
			require.NotNil(t, selection)
			require.Equal(t, fallback.ID, selection.Account.ID)
			require.NotEqual(t, svc_contracts.OpenAIAccountScheduleLayerPreviousResponse, decision.Layer)
			require.Zero(t, repo.setErrorCalls)
			require.False(t, svc.IsOpenAIAccountRequestRuntimeBlocked(&accounts[0], svc_gateway.CodexAutoReviewModel))
			boundAccountID, getErr := store.GetResponseAccount(context.Background(), groupID, responseID)
			require.NoError(t, getErr)
			require.Equal(t, tc.boundAccount.ID, boundAccountID, "transient policy misses must preserve the response binding")
			if selection.ReleaseFunc != nil {
				selection.ReleaseFunc()
			}
		})
	}
}

func TestOpenAIGatewayService_PreviousResponseSimpleModeIgnoresGroupMembership(t *testing.T) {
	groupID := int64(3905)
	bound := svc_contracts.Account{
		ID: 39051, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1,
		GroupIDs: []int64{groupID + 1},
		Extra:    map[string]any{"openai_apikey_responses_websockets_v2_enabled": true},
	}
	fallback := svc_contracts.Account{
		ID: 39052, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Status: svc_contracts.StatusActive, Schedulable: true, Concurrency: 1, Priority: 10,
		GroupIDs: []int64{groupID},
		Extra:    map[string]any{"openai_apikey_responses_websockets_v2_enabled": true},
	}
	accounts := []svc_contracts.Account{bound, fallback}
	repo := &guardianAffinityAccountRepo{schedulerGroupAwareOpenAIAccountRepo: schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}}}
	cache := &schedulerTestGatewayCache{}
	store := svc_gateway.NewOpenAIWSStateStore(cache)
	cfg := &config.Config{RunMode: config.RunModeSimple}
	svc := &svc_gateway.OpenAIGatewayService{
		InternalAccountRepo:        repo,
		Cache:                      cache,
		Cfg:                        cfg,
		InternalRateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		InternalConcurrencyService: svc_orchestration.NewConcurrencyService(&schedulerTestConcurrencyCache{}),
		OpenaiWSStateStore:         store,
		SchedulerSnapshot: svc_orchestration.NewSchedulerSnapshotService(nil, nil, repo,
			guardianAffinityGroupRepo{group: &svc_contracts.Group{
				ID: groupID, Name: "simple-mode", Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive,
			}}, nil),
	}
	responseID := "resp_simple_mode_cross_group"
	require.NoError(t, store.BindResponseAccount(context.Background(), groupID, responseID, bound.ID, time.Hour))

	directSelection, err := svc.SelectAccountByPreviousResponseID(
		context.Background(), &groupID, responseID, svc_gateway.CodexAutoReviewModel, nil, false,
	)
	require.NoError(t, err)
	require.NotNil(t, directSelection)
	require.Equal(t, bound.ID, directSelection.Account.ID)
	if directSelection.ReleaseFunc != nil {
		directSelection.ReleaseFunc()
	}

	selection, decision, err := svc.SelectAccountWithSchedulerForCapability(
		context.Background(), &groupID, responseID, "", svc_gateway.CodexAutoReviewModel,
		nil, svc_gateway.OpenAIUpstreamTransportAny, svc_orchestration.OpenAIEndpointCapabilityResponses,
		false, false, true,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.Equal(t, bound.ID, selection.Account.ID)
	require.Equal(t, svc_contracts.OpenAIAccountScheduleLayerPreviousResponse, decision.Layer)
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}
