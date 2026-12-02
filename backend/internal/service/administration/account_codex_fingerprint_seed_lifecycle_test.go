package administration_test

import (
	context "context"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

const userSuppliedCodexFingerprintSeed = "22222222-2222-4222-8222-222222222222"

func requireValidCodexFingerprintSeed(t *testing.T, extra map[string]any) string {
	t.Helper()
	seed, ok := svc_contracts.CodexFingerprintSeed(extra)
	require.True(t, ok, "expected valid canonical Codex fingerprint seed")
	return seed
}

func TestAdminCreateAccountStripsUserSeedAndCreatesFreshSeedWhenEnabled(t *testing.T) {
	repo := &upstreamBillingProbeAccountRepo{}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	created, err := svc.CreateAccount(context.Background(), &svc_contracts.CreateAccountInput{
		Name:                 "codex-oauth",
		Platform:             svc_contracts.PlatformOpenAI,
		Type:                 svc_contracts.AccountTypeOAuth,
		SkipDefaultGroupBind: true,
		Extra: map[string]any{
			svc_orchestration.CodexFingerprintModeExtraKey:  "session",
			svc_administration.CodexFingerprintSeedExtraKey: userSuppliedCodexFingerprintSeed,
		},
	})

	require.NoError(t, err)
	seed := requireValidCodexFingerprintSeed(t, created.Extra)
	require.NotEqual(t, userSuppliedCodexFingerprintSeed, seed)
	require.Equal(t, "session", created.Extra[svc_orchestration.CodexFingerprintModeExtraKey])
}

func TestAdminUpdateAccountPreservesExistingSeedAndStripsUserSeed(t *testing.T) {
	accountID := int64(201)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:       accountID,
			Name:     "before",
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeOAuth,
			Status:   svc_contracts.StatusActive,
			Extra: map[string]any{
				svc_orchestration.CodexFingerprintModeExtraKey:  "session",
				svc_administration.CodexFingerprintSeedExtraKey: testCodexFingerprintSeed,
			},
		},
	}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	updated, err := svc.UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		Extra: map[string]any{
			svc_orchestration.CodexFingerprintModeExtraKey:  "full",
			svc_administration.CodexFingerprintSeedExtraKey: userSuppliedCodexFingerprintSeed,
			"custom": "value",
		},
	})

	require.NoError(t, err)
	require.Equal(t, testCodexFingerprintSeed, requireValidCodexFingerprintSeed(t, updated.Extra))
	require.Equal(t, "full", updated.Extra[svc_orchestration.CodexFingerprintModeExtraKey])
	require.Equal(t, "value", updated.Extra["custom"])
}

func TestAdminUpdateAccountInitializesSeedWhenFullEditEnables(t *testing.T) {
	accountID := int64(202)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:       accountID,
			Name:     "before",
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeOAuth,
			Status:   svc_contracts.StatusActive,
			Extra: map[string]any{
				svc_orchestration.CodexFingerprintModeExtraKey:  "off",
				svc_administration.CodexFingerprintSeedExtraKey: "not-a-seed",
			},
		},
	}}

	updated, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		Extra: map[string]any{svc_orchestration.CodexFingerprintModeExtraKey: "device"},
	})

	require.NoError(t, err)
	require.NotEqual(t, "not-a-seed", requireValidCodexFingerprintSeed(t, updated.Extra))
	require.Equal(t, "device", updated.Extra[svc_orchestration.CodexFingerprintModeExtraKey])
}

func TestAdminUpdateAccountDisableReenablePreservesValidSeed(t *testing.T) {
	accountID := int64(203)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:       accountID,
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeOAuth,
			Status:   svc_contracts.StatusActive,
			Extra: map[string]any{
				svc_orchestration.CodexFingerprintModeExtraKey:  "session",
				svc_administration.CodexFingerprintSeedExtraKey: testCodexFingerprintSeed,
			},
		},
	}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	disabled, err := svc.UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		Extra: map[string]any{svc_orchestration.CodexFingerprintModeExtraKey: "off"},
	})
	require.NoError(t, err)
	require.Equal(t, testCodexFingerprintSeed, requireValidCodexFingerprintSeed(t, disabled.Extra))

	reenabled, err := svc.UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		Extra: map[string]any{svc_orchestration.CodexFingerprintModeExtraKey: "session"},
	})
	require.NoError(t, err)
	require.Equal(t, testCodexFingerprintSeed, requireValidCodexFingerprintSeed(t, reenabled.Extra))
}

func TestAdminUpdateAccountExtraStripsSeedAndLeavesAtomicEnsureToRepository(t *testing.T) {
	accountID := int64(204)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:       accountID,
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeOAuth,
			Extra:    map[string]any{},
		},
	}}

	err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccountExtra(context.Background(), accountID, map[string]any{
		svc_orchestration.CodexFingerprintModeExtraKey:  "device",
		svc_administration.CodexFingerprintSeedExtraKey: userSuppliedCodexFingerprintSeed,
	})

	require.NoError(t, err)
	require.Len(t, repo.updates[accountID], 1)
	require.Equal(t, "device", repo.updates[accountID][0][svc_orchestration.CodexFingerprintModeExtraKey])
	require.NotContains(t, repo.updates[accountID][0], svc_administration.CodexFingerprintSeedExtraKey)
}

func TestBulkUpdateAccountsDoesNotPrewriteCodexSeed(t *testing.T) {
	repo := &upstreamBillingProbeAccountRepo{}

	result, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{301, 302},
		Extra: map[string]any{
			svc_orchestration.CodexFingerprintModeExtraKey:  "session",
			svc_administration.CodexFingerprintSeedExtraKey: userSuppliedCodexFingerprintSeed,
		},
	})

	require.NoError(t, err)
	require.Equal(t, 2, result.Success)
	require.Empty(t, repo.updates, "bulk enable must not loop through UpdateExtra before BulkUpdate")
	require.Len(t, repo.bulkUpdates, 1)
	require.True(t, repo.bulkUpdates[0].EnsureCodexFingerprintSeed)
	require.Equal(t, "session", repo.bulkUpdates[0].Extra[svc_orchestration.CodexFingerprintModeExtraKey])
	require.NotContains(t, repo.bulkUpdates[0].Extra, svc_administration.CodexFingerprintSeedExtraKey)
}

type codexSeedDuplicateRepo struct {
	*upstreamBillingProbeAccountRepo
}

func (r *codexSeedDuplicateRepo) CreateWithAccountGroups(ctx context.Context, account *svc_contracts.Account, _ []svc_administration.AccountGroup) error {
	return r.Create(ctx, account)
}

func TestDuplicateAccountDoesNotCopyCodexFingerprintSeed(t *testing.T) {
	ctx := context.Background()
	repo := &codexSeedDuplicateRepo{upstreamBillingProbeAccountRepo: &upstreamBillingProbeAccountRepo{accounts: make(map[int64]*svc_contracts.Account)}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo, AccountDuplicateRepo: repo}
	source := &svc_contracts.Account{
		Name:     "source",
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Extra: map[string]any{
			svc_orchestration.CodexFingerprintModeExtraKey:  "session",
			svc_administration.CodexFingerprintSeedExtraKey: testCodexFingerprintSeed,
		},
	}
	require.NoError(t, repo.Create(ctx, source))

	duplicate, err := svc.DuplicateAccount(ctx, source.ID, "admin:1", "")

	require.NoError(t, err)
	require.NotEqual(t, source.ID, duplicate.ID)
	require.NotContains(t, duplicate.Extra, svc_administration.CodexFingerprintSeedExtraKey)
	require.Equal(t, "session", duplicate.Extra[svc_orchestration.CodexFingerprintModeExtraKey])
}

func TestDuplicateCreatePathMintsFreshSeedWhenEligible(t *testing.T) {
	extra, err := svc_administration.DuplicateAccountExtra(map[string]any{
		svc_orchestration.CodexFingerprintModeExtraKey:  "session",
		svc_administration.CodexFingerprintSeedExtraKey: testCodexFingerprintSeed,
	})
	require.NoError(t, err)

	account, err := svc_contracts.BuildAccountForCreate(&svc_contracts.CreateAccountInput{
		Name:     "eligible-copy",
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeOAuth,
		Extra:    extra,
	}, extra)

	require.NoError(t, err)
	require.NotEqual(t, testCodexFingerprintSeed, requireValidCodexFingerprintSeed(t, account.Extra))
	require.Equal(t, "session", account.Extra[svc_orchestration.CodexFingerprintModeExtraKey])
}

func TestAccountServiceCreateAndUpdateCodexSeedLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := &upstreamBillingProbeAccountRepo{accounts: make(map[int64]*svc_contracts.Account)}
	svc := svc_orchestration.NewAccountService(repo, nil)

	created, err := svc.Create(ctx, svc_orchestration.CreateAccountRequest{
		Name:     "legacy-create",
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeOAuth,
		Extra: map[string]any{
			svc_orchestration.CodexFingerprintModeExtraKey:  "session",
			svc_administration.CodexFingerprintSeedExtraKey: userSuppliedCodexFingerprintSeed,
		},
	})
	require.NoError(t, err)
	createdSeed := requireValidCodexFingerprintSeed(t, created.Extra)
	require.NotEqual(t, userSuppliedCodexFingerprintSeed, createdSeed)

	updateSeed := userSuppliedCodexFingerprintSeed
	updated, err := svc.Update(ctx, created.ID, svc_orchestration.UpdateAccountRequest{
		Extra: &map[string]any{
			svc_orchestration.CodexFingerprintModeExtraKey:  "full",
			svc_administration.CodexFingerprintSeedExtraKey: updateSeed,
		},
	})
	require.NoError(t, err)
	require.Equal(t, createdSeed, requireValidCodexFingerprintSeed(t, updated.Extra))
	require.Equal(t, "full", updated.Extra[svc_orchestration.CodexFingerprintModeExtraKey])
}
