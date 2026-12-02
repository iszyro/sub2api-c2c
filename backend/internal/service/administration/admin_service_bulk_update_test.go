//go:build unit

package administration_test

import (
	context "context"
	errors "errors"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	http "net/http"
	reflect "reflect"
	testing "testing"
)

type accountRepoStubForBulkUpdate struct {
	accountRepoStub
	bulkUpdateErr       error
	bulkUpdateIDs       []int64
	bulkUpdateCalls     int
	lastBulkUpdate      svc_contracts.AccountBulkUpdate
	bindGroupErrByID    map[int64]error
	bindGroupsCalls     []int64
	bindGroupsByAccount map[int64][]int64
	createAccount       *svc_contracts.Account
	createID            int64
	createErr           error
	updatedAccounts     []*svc_contracts.Account
	updateErr           error
	getByIDsAccounts    []*svc_contracts.Account
	getByIDsErr         error
	getByIDsCalled      bool
	getByIDsIDs         []int64
	getByIDAccounts     map[int64]*svc_contracts.Account
	getByIDErrByID      map[int64]error
	getByIDCalled       []int64
	listByGroupData     map[int64][]svc_contracts.Account
	listByGroupErr      map[int64]error
	listData            []svc_contracts.Account
	listResult          *pagination.PaginationResult
	listErr             error
	listCalled          bool
	lastListParams      pagination.PaginationParams
	lastListFilters     struct {
		platform    string
		accountType string
		status      string
		search      string
		groupID     int64
		privacyMode string
	}
}

func (s *accountRepoStubForBulkUpdate) BulkUpdate(_ context.Context, ids []int64, updates svc_contracts.AccountBulkUpdate) (int64, error) {
	s.bulkUpdateCalls++
	s.bulkUpdateIDs = append([]int64{}, ids...)
	s.lastBulkUpdate = updates
	if s.bulkUpdateErr != nil {
		return 0, s.bulkUpdateErr
	}
	return int64(len(ids)), nil
}

func requireApplicationErrorReason(t *testing.T, err error, reason string) {
	t.Helper()
	var appErr *infraerrors.ApplicationError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, reason, appErr.Reason)
}

func (s *accountRepoStubForBulkUpdate) Create(_ context.Context, account *svc_contracts.Account) error {
	s.createAccount = account
	if s.createID > 0 {
		account.ID = s.createID
	}
	return s.createErr
}

func (s *accountRepoStubForBulkUpdate) Update(_ context.Context, account *svc_contracts.Account) error {
	s.updatedAccounts = append(s.updatedAccounts, account)
	return s.updateErr
}

func (s *accountRepoStubForBulkUpdate) BindGroups(_ context.Context, accountID int64, groupIDs []int64) error {
	s.bindGroupsCalls = append(s.bindGroupsCalls, accountID)
	if s.bindGroupsByAccount == nil {
		s.bindGroupsByAccount = make(map[int64][]int64)
	}
	s.bindGroupsByAccount[accountID] = append([]int64{}, groupIDs...)
	if err, ok := s.bindGroupErrByID[accountID]; ok {
		return err
	}
	return nil
}

func (s *accountRepoStubForBulkUpdate) GetByIDs(_ context.Context, ids []int64) ([]*svc_contracts.Account, error) {
	s.getByIDsCalled = true
	s.getByIDsIDs = append([]int64{}, ids...)
	if s.getByIDsErr != nil {
		return nil, s.getByIDsErr
	}
	return s.getByIDsAccounts, nil
}

func (s *accountRepoStubForBulkUpdate) GetByID(_ context.Context, id int64) (*svc_contracts.Account, error) {
	s.getByIDCalled = append(s.getByIDCalled, id)
	if err, ok := s.getByIDErrByID[id]; ok {
		return nil, err
	}
	if account, ok := s.getByIDAccounts[id]; ok {
		return account, nil
	}
	return nil, errors.New("account not found")
}

func (s *accountRepoStubForBulkUpdate) ListByGroup(_ context.Context, groupID int64) ([]svc_contracts.Account, error) {
	if err, ok := s.listByGroupErr[groupID]; ok {
		return nil, err
	}
	if rows, ok := s.listByGroupData[groupID]; ok {
		return rows, nil
	}
	return nil, nil
}

func (s *accountRepoStubForBulkUpdate) ListAllWithFilters(context.Context, string, string, string, string, int64, string) ([]svc_contracts.Account, error) {
	return nil, nil
}

func (s *accountRepoStubForBulkUpdate) ListWithFilters(_ context.Context, params pagination.PaginationParams, platform, accountType, status, search string, groupID int64, privacyMode string) ([]svc_contracts.Account, *pagination.PaginationResult, error) {
	s.listCalled = true
	s.lastListParams = params
	s.lastListFilters.platform = platform
	s.lastListFilters.accountType = accountType
	s.lastListFilters.status = status
	s.lastListFilters.search = search
	s.lastListFilters.groupID = groupID
	s.lastListFilters.privacyMode = privacyMode
	if s.listErr != nil {
		return nil, nil, s.listErr
	}
	if s.listResult != nil {
		return s.listData, s.listResult, nil
	}
	return s.listData, &pagination.PaginationResult{Total: int64(len(s.listData))}, nil
}

// TestAdminService_BulkUpdateAccounts_AllSuccessIDs 验证批量更新成功时返回 success_ids/failed_ids。
func TestAdminService_BulkUpdateAccounts_AllSuccessIDs(t *testing.T) {
	repo := &accountRepoStubForBulkUpdate{}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	schedulable := true
	input := &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs:  []int64{1, 2, 3},
		Schedulable: &schedulable,
	}

	result, err := svc.BulkUpdateAccounts(context.Background(), input)
	require.NoError(t, err)
	require.Equal(t, 3, result.Success)
	require.Equal(t, 0, result.Failed)
	require.ElementsMatch(t, []int64{1, 2, 3}, result.SuccessIDs)
	require.Empty(t, result.FailedIDs)
	require.Len(t, result.Results, 3)
}

func TestAdminService_BulkUpdateAccounts_RejectsRateChangeForSyncedAccounts(t *testing.T) {
	repo := &accountRepoStubForBulkUpdate{
		getByIDsAccounts: []*svc_contracts.Account{
			{
				ID: 1,
				Extra: map[string]any{
					svc_contracts.UpstreamBillingProbeEnabledExtraKey:    true,
					svc_contracts.UpstreamBillingRateSyncEnabledExtraKey: true,
				},
			},
			{ID: 2, Extra: map[string]any{}},
		},
	}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}
	rateMultiplier := 0.5

	result, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs:     []int64{1, 2},
		RateMultiplier: &rateMultiplier,
	})

	require.Nil(t, result)
	require.Error(t, err)
	var appErr *infraerrors.ApplicationError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, int32(http.StatusConflict), appErr.Code)
	require.Equal(t, "UPSTREAM_BILLING_RATE_SYNC_BULK_CONFLICT", appErr.Reason)
	require.Equal(t, "1", appErr.Metadata["count"])
	require.True(t, repo.getByIDsCalled)
	require.Empty(t, repo.bulkUpdateIDs, "rate conflict must be rejected before any write")
}

// TestAdminService_BulkUpdateAccounts_PartialFailureIDs 验证部分失败时 success_ids/failed_ids 正确。
func TestAdminService_BulkUpdateAccounts_PartialFailureIDs(t *testing.T) {
	repo := &accountRepoStubForBulkUpdate{
		bindGroupErrByID: map[int64]error{
			2: errors.New("bind failed"),
		},
	}
	svc := &svc_administration.AdminServiceImpl{
		InternalAccountRepo: repo,
		InternalGroupRepo:   &groupRepoStubForAdmin{getByID: &svc_contracts.Group{ID: 10, Name: "g10"}},
	}

	groupIDs := []int64{10}
	schedulable := false
	input := &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs:            []int64{1, 2, 3},
		GroupIDs:              &groupIDs,
		Schedulable:           &schedulable,
		SkipMixedChannelCheck: true,
	}

	result, err := svc.BulkUpdateAccounts(context.Background(), input)
	require.NoError(t, err)
	require.Equal(t, 2, result.Success)
	require.Equal(t, 1, result.Failed)
	require.ElementsMatch(t, []int64{1, 3}, result.SuccessIDs)
	require.ElementsMatch(t, []int64{2}, result.FailedIDs)
	require.Len(t, result.Results, 3)
}

func TestAdminService_BulkUpdateAccounts_NilGroupRepoReturnsError(t *testing.T) {
	repo := &accountRepoStubForBulkUpdate{}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	groupIDs := []int64{10}
	input := &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{1},
		GroupIDs:   &groupIDs,
	}

	result, err := svc.BulkUpdateAccounts(context.Background(), input)
	require.Nil(t, result)
	require.Error(t, err)
	require.Contains(t, err.Error(), "group repository not configured")
}

// TestAdminService_BulkUpdateAccounts_MixedChannelPreCheckBlocksOnExistingConflict verifies
// that the global pre-check detects a conflict with existing group members and returns an
// error before any DB write is performed.
func TestAdminService_BulkUpdateAccounts_MixedChannelPreCheckBlocksOnExistingConflict(t *testing.T) {
	repo := &accountRepoStubForBulkUpdate{
		getByIDsAccounts: []*svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformAntigravity},
		},
		// Group 10 already contains an Anthropic account.
		listByGroupData: map[int64][]svc_contracts.Account{
			10: {{ID: 99, Platform: svc_contracts.PlatformAnthropic}},
		},
	}
	svc := &svc_administration.AdminServiceImpl{
		InternalAccountRepo: repo,
		InternalGroupRepo:   &groupRepoStubForAdmin{getByID: &svc_contracts.Group{ID: 10, Name: "target-group"}},
	}

	groupIDs := []int64{10}
	input := &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{1},
		GroupIDs:   &groupIDs,
	}

	result, err := svc.BulkUpdateAccounts(context.Background(), input)
	require.Nil(t, result)
	require.Error(t, err)
	require.Contains(t, err.Error(), "mixed channel")
	// No BindGroups should have been called since the check runs before any write.
	require.Empty(t, repo.bindGroupsCalls)
}

func TestAdminServiceBulkUpdateAccounts_ResolvesIDsFromFilters(t *testing.T) {
	repo := &accountRepoStubForBulkUpdate{
		listData: []svc_contracts.Account{
			{ID: 7},
			{ID: 11},
		},
		listResult: &pagination.PaginationResult{Total: 2},
	}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	schedulable := true
	input := &svc_contracts.BulkUpdateAccountsInput{
		Schedulable: &schedulable,
	}

	filtersField := reflect.ValueOf(input).Elem().FieldByName("Filters")
	require.True(t, filtersField.IsValid(), "BulkUpdateAccountsInput should expose Filters for filter-target bulk update")
	require.Equal(t, reflect.Ptr, filtersField.Kind(), "BulkUpdateAccountsInput.Filters should be a pointer field")

	filtersValue := reflect.New(filtersField.Type().Elem())
	filtersValue.Elem().FieldByName("Platform").SetString(svc_contracts.PlatformOpenAI)
	filtersValue.Elem().FieldByName("Type").SetString(svc_contracts.AccountTypeOAuth)
	filtersValue.Elem().FieldByName("Status").SetString(svc_contracts.StatusActive)
	filtersValue.Elem().FieldByName("Group").SetString("12")
	filtersValue.Elem().FieldByName("PrivacyMode").SetString(svc_orchestration.PrivacyModeCFBlocked)
	filtersValue.Elem().FieldByName("Search").SetString("bulk-target")
	filtersField.Set(filtersValue)

	result, err := svc.BulkUpdateAccounts(context.Background(), input)
	require.NoError(t, err)
	require.True(t, repo.listCalled, "expected filter-target bulk update to resolve matching IDs via account list filters")
	require.Equal(t, svc_contracts.PlatformOpenAI, repo.lastListFilters.platform)
	require.Equal(t, svc_contracts.AccountTypeOAuth, repo.lastListFilters.accountType)
	require.Equal(t, svc_contracts.StatusActive, repo.lastListFilters.status)
	require.Equal(t, "bulk-target", repo.lastListFilters.search)
	require.Equal(t, int64(12), repo.lastListFilters.groupID)
	require.Equal(t, svc_orchestration.PrivacyModeCFBlocked, repo.lastListFilters.privacyMode)
	require.Equal(t, []int64{7, 11}, repo.bulkUpdateIDs)
	require.Equal(t, 2, result.Success)
	require.Equal(t, 0, result.Failed)
	require.Equal(t, []int64{7, 11}, result.SuccessIDs)
}

func TestAdminServiceBulkUpdateAccounts_NormalizesOpenAISettings(t *testing.T) {
	repo := &accountRepoStubForBulkUpdate{getByIDsAccounts: []*svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
		{ID: 2, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
	}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	result, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{1, 2},
		Credentials: map[string]any{
			svc_administration.OpenAIEndpointCapabilitiesCredentialKey: []any{"chat_completions", "embeddings"},
		},
		Extra: map[string]any{
			svc_contracts.OpenAILongContextBillingEnabledKey: true,
			"openai_responses_mode":                          "auto",
		},
	})

	require.NoError(t, err)
	require.Equal(t, 2, result.Success)
	require.Zero(t, result.LongContextInheritedCount)
	require.Equal(t, 1, repo.bulkUpdateCalls)
	require.Contains(t, repo.lastBulkUpdate.Credentials, svc_administration.OpenAIEndpointCapabilitiesCredentialKey)
	require.Nil(t, repo.lastBulkUpdate.Credentials[svc_administration.OpenAIEndpointCapabilitiesCredentialKey])
	require.Equal(t, true, repo.lastBulkUpdate.Extra[svc_contracts.OpenAILongContextBillingEnabledKey])
	require.Contains(t, repo.lastBulkUpdate.Extra, "openai_responses_mode")
	require.Nil(t, repo.lastBulkUpdate.Extra["openai_responses_mode"])
}

func TestAdminServiceBulkUpdateAccounts_AcceptsLongContextAccountTypes(t *testing.T) {
	for _, accountType := range []string{svc_contracts.AccountTypeOAuth, svc_contracts.AccountTypeSetupToken, svc_contracts.AccountTypeAPIKey} {
		t.Run(accountType, func(t *testing.T) {
			repo := &accountRepoStubForBulkUpdate{getByIDsAccounts: []*svc_contracts.Account{{
				ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: accountType,
			}}}
			svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

			result, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
				AccountIDs: []int64{1},
				Extra:      map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: false},
			})

			require.NoError(t, err)
			require.Equal(t, 1, result.Success)
			require.Equal(t, 1, repo.bulkUpdateCalls)
		})
	}
}

func TestAdminServiceBulkUpdateAccounts_EmbeddingsOnlyResetsResponsesMode(t *testing.T) {
	repo := &accountRepoStubForBulkUpdate{getByIDsAccounts: []*svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
	}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	_, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{1},
		Credentials: map[string]any{
			svc_administration.OpenAIEndpointCapabilitiesCredentialKey: []string{"embeddings"},
		},
	})

	require.NoError(t, err)
	require.Equal(t, []string{"embeddings"}, repo.lastBulkUpdate.Credentials[svc_administration.OpenAIEndpointCapabilitiesCredentialKey])
	require.Contains(t, repo.lastBulkUpdate.Extra, "openai_responses_mode")
	require.Nil(t, repo.lastBulkUpdate.Extra["openai_responses_mode"])
}

func TestAdminServiceBulkUpdateAccounts_RejectsInvalidOpenAISettingValuesBeforeWrite(t *testing.T) {
	tests := []struct {
		name        string
		credentials map[string]any
		extra       map[string]any
		reason      string
	}{
		{name: "long context type", extra: map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: "true"}, reason: "OPENAI_LONG_CONTEXT_BILLING_INVALID"},
		{name: "empty capabilities", credentials: map[string]any{svc_administration.OpenAIEndpointCapabilitiesCredentialKey: []any{}}, reason: "OPENAI_ENDPOINT_CAPABILITIES_INVALID"},
		{name: "unknown capability", credentials: map[string]any{svc_administration.OpenAIEndpointCapabilitiesCredentialKey: []any{"responses"}}, reason: "OPENAI_ENDPOINT_CAPABILITIES_INVALID"},
		{name: "capabilities type", credentials: map[string]any{svc_administration.OpenAIEndpointCapabilitiesCredentialKey: "chat_completions"}, reason: "OPENAI_ENDPOINT_CAPABILITIES_INVALID"},
		{name: "responses mode", extra: map[string]any{"openai_responses_mode": "sometimes"}, reason: "OPENAI_RESPONSES_MODE_INVALID"},
		{name: "responses type", extra: map[string]any{"openai_responses_mode": true}, reason: "OPENAI_RESPONSES_MODE_INVALID"},
		{
			name:        "embeddings conflict",
			credentials: map[string]any{svc_administration.OpenAIEndpointCapabilitiesCredentialKey: []any{"embeddings"}},
			extra:       map[string]any{"openai_responses_mode": "force_responses"},
			reason:      "OPENAI_RESPONSES_MODE_INVALID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &accountRepoStubForBulkUpdate{}
			svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}
			result, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
				AccountIDs:  []int64{1},
				Credentials: tt.credentials,
				Extra:       tt.extra,
			})
			require.Nil(t, result)
			requireApplicationErrorReason(t, err, tt.reason)
			require.Zero(t, repo.bulkUpdateCalls)
		})
	}
}

func TestAdminServiceBulkUpdateAccounts_RejectsInvalidOpenAITargetsBeforeWrite(t *testing.T) {
	tests := []struct {
		name     string
		accounts []*svc_contracts.Account
		input    *svc_contracts.BulkUpdateAccountsInput
	}{
		{
			name:     "missing account",
			accounts: []*svc_contracts.Account{{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}},
			input: &svc_contracts.BulkUpdateAccountsInput{
				AccountIDs: []int64{1, 2},
				Extra:      map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: true},
			},
		},
		{
			name:     "mixed platform long context",
			accounts: []*svc_contracts.Account{{ID: 1, Platform: svc_contracts.PlatformAnthropic, Type: svc_contracts.AccountTypeOAuth}},
			input: &svc_contracts.BulkUpdateAccountsInput{
				AccountIDs: []int64{1},
				Extra:      map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: true},
			},
		},
		{
			name:     "oauth endpoint capabilities",
			accounts: []*svc_contracts.Account{{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}},
			input: &svc_contracts.BulkUpdateAccountsInput{
				AccountIDs:  []int64{1},
				Credentials: map[string]any{svc_administration.OpenAIEndpointCapabilitiesCredentialKey: nil},
			},
		},
		{
			name:     "unsupported OpenAI long context account type",
			accounts: []*svc_contracts.Account{{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeServiceAccount}},
			input: &svc_contracts.BulkUpdateAccountsInput{
				AccountIDs: []int64{1},
				Extra:      map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: true},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &accountRepoStubForBulkUpdate{getByIDsAccounts: tt.accounts}
			svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}
			result, err := svc.BulkUpdateAccounts(context.Background(), tt.input)
			require.Nil(t, result)
			requireApplicationErrorReason(t, err, "OPENAI_BULK_TARGET_INVALID")
			require.Zero(t, repo.bulkUpdateCalls)
		})
	}
}

func TestAdminServiceBulkUpdateAccounts_ForcedResponsesRequiresChatCapability(t *testing.T) {
	repo := &accountRepoStubForBulkUpdate{getByIDsAccounts: []*svc_contracts.Account{{
		ID:       1,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			svc_administration.OpenAIEndpointCapabilitiesCredentialKey: []any{"embeddings"},
		},
	}}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	result, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{1},
		Extra:      map[string]any{"openai_responses_mode": "force_chat_completions"},
	})

	require.Nil(t, result)
	requireApplicationErrorReason(t, err, "OPENAI_BULK_TARGET_INVALID")
	require.Zero(t, repo.bulkUpdateCalls)
}

func TestAdminServiceBulkUpdateAccounts_ForcedResponsesAcceptsChatCapabilityUpdate(t *testing.T) {
	repo := &accountRepoStubForBulkUpdate{getByIDsAccounts: []*svc_contracts.Account{{
		ID:       1,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			svc_administration.OpenAIEndpointCapabilitiesCredentialKey: []any{"embeddings"},
		},
	}}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	_, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{1},
		Credentials: map[string]any{
			svc_administration.OpenAIEndpointCapabilitiesCredentialKey: []any{"chat_completions"},
		},
		Extra: map[string]any{"openai_responses_mode": "force_responses"},
	})

	require.NoError(t, err)
	require.Equal(t, 1, repo.bulkUpdateCalls)
}

func TestAdminServiceBulkUpdateAccounts_ReportsLongContextShadowInheritance(t *testing.T) {
	parentID := int64(1)
	repo := &accountRepoStubForBulkUpdate{getByIDsAccounts: []*svc_contracts.Account{
		{ID: parentID, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth},
		{ID: 2, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, ParentAccountID: &parentID},
	}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	result, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{parentID, 2},
		Extra:      map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: true},
	})

	require.NoError(t, err)
	require.Equal(t, 1, result.LongContextInheritedCount)
	require.Equal(t, 1, repo.bulkUpdateCalls)
}

func TestAdminServiceBulkUpdateAccounts_RequiresParentForShadowOnlyLongContextUpdate(t *testing.T) {
	parentID := int64(10)
	repo := &accountRepoStubForBulkUpdate{getByIDsAccounts: []*svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, ParentAccountID: &parentID},
		{ID: 2, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, ParentAccountID: &parentID},
	}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	result, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{1, 2},
		Extra:      map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: true},
	})

	require.Nil(t, result)
	requireApplicationErrorReason(t, err, "OPENAI_LONG_CONTEXT_PARENT_REQUIRED")
	require.Zero(t, repo.bulkUpdateCalls)
}

func TestAdminServiceBulkUpdateAccounts_ShadowLongContextAllowsOtherUpdates(t *testing.T) {
	parentID := int64(10)
	repo := &accountRepoStubForBulkUpdate{getByIDsAccounts: []*svc_contracts.Account{{
		ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, ParentAccountID: &parentID,
	}}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}
	status := svc_contracts.StatusDisabled

	result, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{1},
		Status:     status,
		Extra:      map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: false},
	})

	require.NoError(t, err)
	require.Equal(t, 1, result.LongContextInheritedCount)
	require.Equal(t, 1, repo.bulkUpdateCalls)
	require.NotNil(t, repo.lastBulkUpdate.Status)
	require.Equal(t, status, *repo.lastBulkUpdate.Status)
}

func TestAdminServiceBulkUpdateAccounts_ValidatesFilterResolvedOpenAITargets(t *testing.T) {
	repo := &accountRepoStubForBulkUpdate{
		listData:         []svc_contracts.Account{{ID: 7}},
		listResult:       &pagination.PaginationResult{Total: 1},
		getByIDsAccounts: []*svc_contracts.Account{{ID: 7, Platform: svc_contracts.PlatformAnthropic, Type: svc_contracts.AccountTypeOAuth}},
	}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	result, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		Filters: &svc_contracts.BulkUpdateAccountFilters{Platform: svc_contracts.PlatformOpenAI},
		Extra:   map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: true},
	})

	require.Nil(t, result)
	requireApplicationErrorReason(t, err, "OPENAI_BULK_TARGET_INVALID")
	require.Equal(t, []int64{7}, repo.getByIDsIDs)
	require.Zero(t, repo.bulkUpdateCalls)
}
