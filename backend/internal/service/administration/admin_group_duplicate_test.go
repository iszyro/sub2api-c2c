//go:build unit

package administration_test

import (
	context "context"
	errors "errors"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	strings "strings"
	testing "testing"
	time "time"
	utf8 "unicode/utf8"
)

type duplicateGroupRepoStub struct {
	svc_contracts.GroupRepository
	nextID             int64
	groups             map[int64]*svc_contracts.Group
	names              map[string]struct{}
	byOperation        map[string]int64
	sourceBindings     map[int64][]svc_administration.AccountGroup
	createdBindings    map[int64][]svc_administration.AccountGroup
	createdFromSources []int64
	atomicCreateErr    error
}

func newDuplicateGroupRepoStub(source *svc_contracts.Group) *duplicateGroupRepoStub {
	repo := &duplicateGroupRepoStub{
		nextID:          100,
		groups:          make(map[int64]*svc_contracts.Group),
		names:           make(map[string]struct{}),
		byOperation:     make(map[string]int64),
		sourceBindings:  make(map[int64][]svc_administration.AccountGroup),
		createdBindings: make(map[int64][]svc_administration.AccountGroup),
	}
	if source != nil {
		repo.groups[source.ID] = source
		repo.names[source.Name] = struct{}{}
	}
	return repo
}

func cloneGroupForDuplicateTest(group *svc_contracts.Group) *svc_contracts.Group {
	if group == nil {
		return nil
	}
	cloned := *group
	cloned.DailyLimitUSD = svc_administration.CloneGroupValuePointer(group.DailyLimitUSD)
	cloned.WeeklyLimitUSD = svc_administration.CloneGroupValuePointer(group.WeeklyLimitUSD)
	cloned.MonthlyLimitUSD = svc_administration.CloneGroupValuePointer(group.MonthlyLimitUSD)
	cloned.ImagePrice1K = svc_administration.CloneGroupValuePointer(group.ImagePrice1K)
	cloned.ImagePrice2K = svc_administration.CloneGroupValuePointer(group.ImagePrice2K)
	cloned.ImagePrice4K = svc_administration.CloneGroupValuePointer(group.ImagePrice4K)
	cloned.VideoPrice480P = svc_administration.CloneGroupValuePointer(group.VideoPrice480P)
	cloned.VideoPrice720P = svc_administration.CloneGroupValuePointer(group.VideoPrice720P)
	cloned.VideoPrice1080P = svc_administration.CloneGroupValuePointer(group.VideoPrice1080P)
	cloned.WebSearchPricePerCall = svc_administration.CloneGroupValuePointer(group.WebSearchPricePerCall)
	cloned.FallbackGroupID = svc_administration.CloneGroupValuePointer(group.FallbackGroupID)
	cloned.FallbackGroupIDOnInvalidRequest = svc_administration.CloneGroupValuePointer(group.FallbackGroupIDOnInvalidRequest)
	cloned.ModelRouting = svc_administration.CloneGroupModelRouting(group.ModelRouting)
	cloned.SupportedModelScopes = append([]string(nil), group.SupportedModelScopes...)
	cloned.MessagesDispatchModelConfig = svc_administration.CloneGroupMessagesDispatchModelConfig(group.MessagesDispatchModelConfig)
	cloned.ModelAllowlist.Models = append([]string(nil), group.ModelAllowlist.Models...)
	cloned.AccountGroups = append([]svc_administration.AccountGroup(nil), group.AccountGroups...)
	return &cloned
}

func (r *duplicateGroupRepoStub) GetByID(_ context.Context, id int64) (*svc_contracts.Group, error) {
	group := r.groups[id]
	if group == nil {
		return nil, svc_contracts.ErrGroupNotFound
	}
	cloned := cloneGroupForDuplicateTest(group)
	cloned.Hydrated = true
	return cloned, nil
}

func (r *duplicateGroupRepoStub) FindByDuplicateOperationID(_ context.Context, operationID string) (*svc_contracts.Group, error) {
	id := r.byOperation[operationID]
	if id == 0 {
		return nil, nil
	}
	return cloneGroupForDuplicateTest(r.groups[id]), nil
}

func (r *duplicateGroupRepoStub) CreateFromSource(_ context.Context, group *svc_contracts.Group, sourceGroupID int64) error {
	if r.atomicCreateErr != nil {
		return r.atomicCreateErr
	}
	if group.DuplicateOperationID != "" {
		if _, exists := r.byOperation[group.DuplicateOperationID]; exists {
			return svc_administration.ErrGroupExists
		}
	}
	if _, exists := r.names[group.Name]; exists {
		return svc_administration.ErrGroupExists
	}
	r.nextID++
	group.ID = r.nextID
	group.CreatedAt = time.Now().UTC()
	group.UpdatedAt = group.CreatedAt
	bindings := append([]svc_administration.AccountGroup(nil), r.sourceBindings[sourceGroupID]...)
	for i := range bindings {
		bindings[i].GroupID = group.ID
	}
	group.AccountCount = int64(len(bindings))
	group.ActiveAccountCount = int64(len(bindings))
	r.createdBindings[group.ID] = bindings
	r.createdFromSources = append(r.createdFromSources, sourceGroupID)
	r.names[group.Name] = struct{}{}
	r.groups[group.ID] = cloneGroupForDuplicateTest(group)
	if group.DuplicateOperationID != "" {
		r.byOperation[group.DuplicateOperationID] = group.ID
	}
	return nil
}

func groupDuplicateTestPointer[T any](value T) *T { return &value }

func TestDuplicateGroupCopiesConfigurationDeeplyAndResetsRuntimeState(t *testing.T) {
	createdAt := time.Date(2026, time.July, 1, 2, 3, 4, 0, time.UTC)
	source := &svc_contracts.Group{
		ID:                           41,
		Name:                         "高级订阅",
		Description:                  "configuration",
		Platform:                     svc_contracts.PlatformOpenAI,
		RateMultiplier:               1.75,
		PeakRateEnabled:              true,
		PeakStart:                    "09:00",
		PeakEnd:                      "18:00",
		PeakRateMultiplier:           1.2,
		IsExclusive:                  true,
		Status:                       svc_contracts.StatusActive,
		Hydrated:                     true,
		SubscriptionType:             svc_administration.SubscriptionTypeSubscription,
		DailyLimitUSD:                groupDuplicateTestPointer(11.0),
		WeeklyLimitUSD:               groupDuplicateTestPointer(22.0),
		MonthlyLimitUSD:              groupDuplicateTestPointer(33.0),
		DefaultValidityDays:          91,
		AllowImageGeneration:         true,
		AllowBatchImageGeneration:    true,
		ImageRateIndependent:         true,
		ImageRateMultiplier:          1.4,
		ImagePrice1K:                 groupDuplicateTestPointer(0.01),
		ImagePrice2K:                 groupDuplicateTestPointer(0.02),
		ImagePrice4K:                 groupDuplicateTestPointer(0.04),
		BatchImageDiscountMultiplier: 0.4,
		BatchImageHoldMultiplier:     0.7,
		VideoRateIndependent:         true,
		VideoRateMultiplier:          2.1,
		VideoPrice480P:               groupDuplicateTestPointer(0.1),
		VideoPrice720P:               groupDuplicateTestPointer(0.2),
		VideoPrice1080P:              groupDuplicateTestPointer(0.3),
		VideoModelPrices: map[string]map[string]float64{
			svc_orchestration.VideoPriceFamilyGrokImagineVideo15: {svc_orchestration.VideoBillingResolution720P: 0.14},
		},
		WebSearchPricePerCall:           groupDuplicateTestPointer(0.005),
		ClaudeCodeOnly:                  true,
		FallbackGroupID:                 groupDuplicateTestPointer(int64(7)),
		FallbackGroupIDOnInvalidRequest: groupDuplicateTestPointer(int64(8)),
		ModelRouting:                    map[string][]int64{"gpt-*": {13, 17}},
		ModelRoutingEnabled:             true,
		MCPXMLInject:                    true,
		SupportedModelScopes:            []string{"claude", "gemini_text"},
		SortOrder:                       9,
		AllowMessagesDispatch:           true,
		AllowLive:                       true,
		ForceOpenAIFast:                 true,
		FreeOpenAIFast:                  true,
		RequireOAuthOnly:                true,
		RequirePrivacySet:               true,
		DefaultMappedModel:              "gpt-5.4",
		MessagesDispatchModelConfig: svc_contracts.OpenAIMessagesDispatchModelConfig{
			OpusMappedModel:    "gpt-5.4",
			SonnetMappedModel:  "gpt-5.3",
			HaikuMappedModel:   "gpt-5-mini",
			ExactModelMappings: map[string]string{"claude-special": "gpt-special"},
		},
		ModelAllowlist:              svc_contracts.GroupModelAllowlist{Enabled: true, Models: []string{"gpt-5.4", "gpt-5-mini"}},
		RPMLimit:                    99,
		MaxReasoningEffort:          "medium",
		MaxReasoningEffortOverLimit: svc_contracts.ReasoningEffortOverLimitDeny,
		ReasoningEffortMappings:     []svc_contracts.ReasoningEffortMapping{{From: "max", To: "xhigh"}},
		CreatedAt:                   createdAt,
		UpdatedAt:                   createdAt,
		AccountCount:                12,
		ActiveAccountCount:          8,
		RateLimitedAccountCount:     2,
		DuplicateOperationID:        "old-operation-must-not-copy",
		AccountGroups:               []svc_administration.AccountGroup{{AccountID: 13, GroupID: 41, Priority: 37}},
	}
	repo := newDuplicateGroupRepoStub(source)
	repo.sourceBindings[source.ID] = []svc_administration.AccountGroup{
		{AccountID: 13, GroupID: source.ID, Priority: 37},
		{AccountID: 17, GroupID: source.ID, Priority: 8},
	}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo, GroupDuplicateRepo: repo}

	duplicate, err := svc.DuplicateGroup(context.Background(), source.ID, "admin:7", "stable-key")

	require.NoError(t, err)
	require.NotEqual(t, source.ID, duplicate.ID)
	require.Equal(t, "高级订阅 (Copy)", duplicate.Name)
	require.Equal(t, svc_administration.DuplicateGroupInactiveStatus, duplicate.Status)
	require.True(t, duplicate.Hydrated, "the duplicate response is reloaded with derived counts")
	require.Equal(t, source.Description, duplicate.Description)
	require.Equal(t, source.Platform, duplicate.Platform)
	require.Equal(t, source.RateMultiplier, duplicate.RateMultiplier)
	require.Equal(t, source.PeakRateMultiplier, duplicate.PeakRateMultiplier)
	require.Equal(t, source.DefaultValidityDays, duplicate.DefaultValidityDays)
	require.Equal(t, source.ImagePrice4K, duplicate.ImagePrice4K)
	require.Equal(t, source.VideoModelPrices, duplicate.VideoModelPrices)
	require.Equal(t, source.WebSearchPricePerCall, duplicate.WebSearchPricePerCall)
	require.Equal(t, source.FallbackGroupID, duplicate.FallbackGroupID)
	require.Equal(t, source.ModelRouting, duplicate.ModelRouting)
	require.Equal(t, source.MessagesDispatchModelConfig, duplicate.MessagesDispatchModelConfig)
	require.Equal(t, source.ForceOpenAIFast, duplicate.ForceOpenAIFast)
	require.Equal(t, source.FreeOpenAIFast, duplicate.FreeOpenAIFast)
	require.Equal(t, source.ModelAllowlist, duplicate.ModelAllowlist)
	require.Equal(t, source.RPMLimit, duplicate.RPMLimit)
	require.Equal(t, source.MaxReasoningEffort, duplicate.MaxReasoningEffort)
	require.Equal(t, source.MaxReasoningEffortOverLimit, duplicate.MaxReasoningEffortOverLimit)
	require.Equal(t, source.ReasoningEffortMappings, duplicate.ReasoningEffortMappings)
	require.EqualValues(t, 2, duplicate.AccountCount)
	require.EqualValues(t, 2, duplicate.ActiveAccountCount)
	require.NotEmpty(t, duplicate.DuplicateOperationID)
	require.Equal(t, []int64{source.ID}, repo.createdFromSources)
	require.Equal(t, []svc_administration.AccountGroup{
		{AccountID: 13, GroupID: duplicate.ID, Priority: 37},
		{AccountID: 17, GroupID: duplicate.ID, Priority: 8},
	}, repo.createdBindings[duplicate.ID])

	duplicate.ModelRouting["gpt-*"][0] = 999
	duplicate.VideoModelPrices[svc_orchestration.VideoPriceFamilyGrokImagineVideo15][svc_orchestration.VideoBillingResolution720P] = 999
	duplicate.SupportedModelScopes[0] = "changed"
	duplicate.MessagesDispatchModelConfig.ExactModelMappings["claude-special"] = "changed"
	duplicate.ModelAllowlist.Models[0] = "changed"
	duplicate.ReasoningEffortMappings[0].To = "changed"
	*duplicate.DailyLimitUSD = 999
	require.Equal(t, int64(13), source.ModelRouting["gpt-*"][0])
	require.Equal(t, 0.14, source.VideoModelPrices[svc_orchestration.VideoPriceFamilyGrokImagineVideo15][svc_orchestration.VideoBillingResolution720P])
	require.Equal(t, "claude", source.SupportedModelScopes[0])
	require.Equal(t, "gpt-special", source.MessagesDispatchModelConfig.ExactModelMappings["claude-special"])
	require.Equal(t, "gpt-5.4", source.ModelAllowlist.Models[0])
	require.Equal(t, "xhigh", source.ReasoningEffortMappings[0].To)
	require.Equal(t, 11.0, *source.DailyLimitUSD)
}

func TestDuplicateGroupRecoversSameOperationAndScopesByAdmin(t *testing.T) {
	source := &svc_contracts.Group{ID: 9, Name: "team", Platform: svc_contracts.PlatformAnthropic, Status: svc_contracts.StatusActive}
	repo := newDuplicateGroupRepoStub(source)
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo, GroupDuplicateRepo: repo}
	ctx := context.Background()

	first, err := svc.DuplicateGroup(ctx, source.ID, "admin:7", "same-key")
	require.NoError(t, err)
	retry, err := svc.DuplicateGroup(ctx, source.ID, "admin:7", "same-key")
	require.NoError(t, err)
	recovered, err := svc.RecoverDuplicateGroup(ctx, source.ID, "admin:7", "same-key")
	require.NoError(t, err)
	otherAdmin, err := svc.DuplicateGroup(ctx, source.ID, "admin:8", "same-key")
	require.NoError(t, err)

	require.Equal(t, first.ID, retry.ID)
	require.Equal(t, first.ID, recovered.ID)
	require.NotEqual(t, first.ID, otherAdmin.ID)
	require.Equal(t, "team (Copy 2)", otherAdmin.Name)
}

func TestDuplicateGroupAdvancesNameAndTruncatesUnicodeByRunes(t *testing.T) {
	source := &svc_contracts.Group{ID: 12, Name: "team", Platform: svc_contracts.PlatformAnthropic, Status: svc_contracts.StatusActive}
	repo := newDuplicateGroupRepoStub(source)
	repo.names["team (Copy)"] = struct{}{}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo, GroupDuplicateRepo: repo}

	duplicate, err := svc.DuplicateGroup(context.Background(), source.ID, "admin:1", "")
	require.NoError(t, err)
	require.Equal(t, "team (Copy 2)", duplicate.Name)

	unicodeName := svc_administration.DuplicateGroupName(strings.Repeat("组", 100), 23)
	require.Equal(t, svc_administration.MaxGroupNameRunes, utf8.RuneCountInString(unicodeName))
	require.True(t, strings.HasSuffix(unicodeName, " (Copy 23)"))
}

func TestDuplicateGroupAtomicCreateFailureReturnsNoCopy(t *testing.T) {
	source := &svc_contracts.Group{ID: 15, Name: "team", Platform: svc_contracts.PlatformAnthropic, Status: svc_contracts.StatusActive}
	repo := newDuplicateGroupRepoStub(source)
	repo.atomicCreateErr = errors.New("binding insert failed")
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo, GroupDuplicateRepo: repo}

	duplicate, err := svc.DuplicateGroup(context.Background(), source.ID, "admin:1", "key")

	require.ErrorContains(t, err, "binding insert failed")
	require.Nil(t, duplicate)
	require.Len(t, repo.groups, 1)
	require.Empty(t, repo.byOperation)
}
