//go:build unit

package administration_test

import (
	context "context"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	http "net/http"
	testing "testing"
)

func TestAccountIsOpenAILongContextBillingEnabled(t *testing.T) {
	tests := []struct {
		name    string
		account *svc_contracts.Account
		want    bool
	}{
		{name: "nil account is disabled", account: nil, want: false},
		{name: "non OpenAI account is disabled", account: &svc_contracts.Account{Platform: svc_contracts.PlatformGrok}, want: false},
		{name: "missing extra defaults disabled", account: &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI}, want: false},
		{name: "missing key defaults disabled", account: &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Extra: map[string]any{}}, want: false},
		{name: "explicit true is enabled", account: &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Extra: map[string]any{"openai_long_context_billing_enabled": true}}, want: true},
		{name: "explicit false is disabled", account: &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Extra: map[string]any{"openai_long_context_billing_enabled": false}}, want: false},
		{name: "malformed value is disabled", account: &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Extra: map[string]any{"openai_long_context_billing_enabled": "false"}}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.account.IsOpenAILongContextBillingEnabled())
		})
	}
}

func TestNormalizeOpenAILongContextBillingExtra(t *testing.T) {
	t.Run("OpenAI missing key persists disabled default", func(t *testing.T) {
		extra, err := svc_contracts.NormalizeOpenAILongContextBillingExtra(svc_contracts.PlatformOpenAI, nil)

		require.NoError(t, err)
		require.Equal(t, false, extra["openai_long_context_billing_enabled"])
	})

	t.Run("OpenAI explicit false is preserved", func(t *testing.T) {
		extra, err := svc_contracts.NormalizeOpenAILongContextBillingExtra(svc_contracts.PlatformOpenAI, map[string]any{"openai_long_context_billing_enabled": false})

		require.NoError(t, err)
		require.Equal(t, false, extra["openai_long_context_billing_enabled"])
	})

	t.Run("OpenAI malformed value is rejected", func(t *testing.T) {
		_, err := svc_contracts.NormalizeOpenAILongContextBillingExtra(svc_contracts.PlatformOpenAI, map[string]any{"openai_long_context_billing_enabled": "false"})

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	})

	t.Run("non OpenAI extra is unchanged", func(t *testing.T) {
		extra, err := svc_contracts.NormalizeOpenAILongContextBillingExtra(svc_contracts.PlatformGrok, nil)

		require.NoError(t, err)
		require.Nil(t, extra)
	})

	t.Run("non OpenAI malformed value is ignored", func(t *testing.T) {
		extra := map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: "provider-owned"}
		normalized, err := svc_contracts.NormalizeOpenAILongContextBillingExtra(svc_contracts.PlatformAnthropic, extra)

		require.NoError(t, err)
		require.Equal(t, extra, normalized)
	})
}

type longContextBillingRepoStub struct {
	accountRepoStub
	account          *svc_contracts.Account
	accounts         []*svc_contracts.Account
	createdAccount   *svc_contracts.Account
	updateExtraCalls int
	bulkUpdateCalls  int
}

func (r *longContextBillingRepoStub) Create(_ context.Context, account *svc_contracts.Account) error {
	account.ID = 1
	r.account = account
	r.createdAccount = account
	return nil
}

func (r *longContextBillingRepoStub) GetByID(_ context.Context, _ int64) (*svc_contracts.Account, error) {
	return r.account, nil
}

func (r *longContextBillingRepoStub) GetByIDs(_ context.Context, _ []int64) ([]*svc_contracts.Account, error) {
	if r.accounts != nil {
		return r.accounts, nil
	}
	if r.account == nil {
		return nil, nil
	}
	return []*svc_contracts.Account{r.account}, nil
}

func (r *longContextBillingRepoStub) Update(_ context.Context, account *svc_contracts.Account) error {
	r.account = account
	return nil
}

func (r *longContextBillingRepoStub) UpdateExtra(_ context.Context, _ int64, _ map[string]any) error {
	r.updateExtraCalls++
	return nil
}

func (r *longContextBillingRepoStub) BulkUpdate(_ context.Context, _ []int64, _ svc_contracts.AccountBulkUpdate) (int64, error) {
	r.bulkUpdateCalls++
	return 1, nil
}

func TestAdminServiceCreateAccountDefaultsOpenAILongContextBillingDisabled(t *testing.T) {
	repo := &longContextBillingRepoStub{}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	account, err := svc.CreateAccount(context.Background(), &svc_contracts.CreateAccountInput{
		Name:                 "openai-account",
		Platform:             svc_contracts.PlatformOpenAI,
		Type:                 svc_contracts.AccountTypeAPIKey,
		Credentials:          map[string]any{"api_key": "test"},
		SkipDefaultGroupBind: true,
	})

	require.NoError(t, err)
	require.Same(t, account, repo.createdAccount)
	require.Equal(t, false, account.Extra[svc_contracts.OpenAILongContextBillingEnabledKey])
}

func TestAdminServiceCreateAccountRejectsMalformedOpenAILongContextBillingValue(t *testing.T) {
	repo := &longContextBillingRepoStub{}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	account, err := svc.CreateAccount(context.Background(), &svc_contracts.CreateAccountInput{
		Platform: svc_contracts.PlatformOpenAI,
		Extra:    map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: "false"},
	})

	require.Nil(t, account)
	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	require.Nil(t, repo.createdAccount)
}

func TestAdminServiceUpdateAccountPreservesOpenAILongContextBillingOptOutWhenOmitted(t *testing.T) {
	repo := &longContextBillingRepoStub{account: &svc_contracts.Account{
		ID:       1,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeOAuth,
		Extra:    map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: false},
	}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	account, err := svc.UpdateAccount(context.Background(), 1, &svc_contracts.UpdateAccountInput{Extra: map[string]any{}})

	require.NoError(t, err)
	require.Equal(t, false, account.Extra[svc_contracts.OpenAILongContextBillingEnabledKey])
}

func TestAdminServiceUpdateAccountAllowsExplicitCodexImportOptIn(t *testing.T) {
	repo := &longContextBillingRepoStub{account: &svc_contracts.Account{
		ID:          1,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{"access_token": "old-token"},
		Extra: map[string]any{
			svc_contracts.OpenAILongContextBillingEnabledKey: false,
			"import_source": "codex_session",
		},
	}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	account, err := svc.UpdateAccount(context.Background(), 1, &svc_contracts.UpdateAccountInput{
		Credentials: map[string]any{"access_token": "new-token"},
		Extra: map[string]any{
			svc_contracts.OpenAILongContextBillingEnabledKey: true,
			"import_source": "codex_session",
		},
	})

	require.NoError(t, err)
	require.Equal(t, true, account.Extra[svc_contracts.OpenAILongContextBillingEnabledKey])
}

func TestAdminServiceUpdateAccountAllowsExplicitOptInOutsideCodexImport(t *testing.T) {
	repo := &longContextBillingRepoStub{account: &svc_contracts.Account{
		ID:       1,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeOAuth,
		Extra: map[string]any{
			svc_contracts.OpenAILongContextBillingEnabledKey: false,
			"import_source": "codex_session",
		},
	}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	account, err := svc.UpdateAccount(context.Background(), 1, &svc_contracts.UpdateAccountInput{Extra: map[string]any{
		svc_contracts.OpenAILongContextBillingEnabledKey: true,
		"import_source": "codex_session",
	}})

	require.NoError(t, err)
	require.Equal(t, true, account.Extra[svc_contracts.OpenAILongContextBillingEnabledKey])
}

func TestAdminServiceUpdateAccountRejectsMalformedOpenAILongContextBillingValue(t *testing.T) {
	repo := &longContextBillingRepoStub{account: &svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformOpenAI}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	account, err := svc.UpdateAccount(context.Background(), 1, &svc_contracts.UpdateAccountInput{Extra: map[string]any{
		svc_contracts.OpenAILongContextBillingEnabledKey: 1,
	}})

	require.Nil(t, account)
	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
}

func TestAdminServiceUpdateAccountExtraRejectsMalformedOpenAILongContextBillingValue(t *testing.T) {
	repo := &longContextBillingRepoStub{account: &svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformOpenAI}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	err := svc.UpdateAccountExtra(context.Background(), 1, map[string]any{
		svc_contracts.OpenAILongContextBillingEnabledKey: "true",
	})

	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	require.Zero(t, repo.updateExtraCalls)
}

func TestAdminServiceUpdateAccountExtraAllowsProviderOwnedValueForNonOpenAIAccount(t *testing.T) {
	repo := &longContextBillingRepoStub{account: &svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformAnthropic}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	err := svc.UpdateAccountExtra(context.Background(), 1, map[string]any{
		svc_contracts.OpenAILongContextBillingEnabledKey: "provider-owned",
	})

	require.NoError(t, err)
	require.Equal(t, 1, repo.updateExtraCalls)
}

func TestAdminServiceBulkUpdateAccountsRejectsMalformedOpenAILongContextBillingValue(t *testing.T) {
	repo := &longContextBillingRepoStub{account: &svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformOpenAI}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	result, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{1},
		Extra:      map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: []bool{true}},
	})

	require.Nil(t, result)
	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	require.Zero(t, repo.bulkUpdateCalls)
}

func TestAdminServiceBulkUpdateAccountsRejectsOpenAILongContextKeyForNonOpenAIAccounts(t *testing.T) {
	repo := &longContextBillingRepoStub{account: &svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformGrok}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	result, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{1},
		Extra:      map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: true},
	})

	require.Nil(t, result)
	var appErr *infraerrors.ApplicationError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, "OPENAI_BULK_TARGET_INVALID", appErr.Reason)
	require.Zero(t, repo.bulkUpdateCalls)
}

func TestAdminServiceBulkUpdateAccountsRejectsMalformedValueForMixedTargetsIncludingOpenAI(t *testing.T) {
	repo := &longContextBillingRepoStub{accounts: []*svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformGrok},
		{ID: 2, Platform: svc_contracts.PlatformOpenAI},
	}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	result, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{1, 2},
		Extra:      map[string]any{svc_contracts.OpenAILongContextBillingEnabledKey: "malformed"},
	})

	require.Nil(t, result)
	require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
	require.Zero(t, repo.bulkUpdateCalls)
}
