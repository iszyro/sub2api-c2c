package administration_test

import (
	context "context"
	xai "github.com/Wei-Shaw/sub2api/internal/pkg/xai"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	http "net/http"
	testing "testing"
	time "time"
)

type upstreamBillingProbeAdminRepo struct {
	*upstreamBillingProbeAccountRepo
}

func (r *upstreamBillingProbeAdminRepo) ListShadowsByParent(context.Context, int64) ([]*svc_contracts.Account, error) {
	return nil, nil
}

type accountBillingSettingsAdminRepo struct {
	*upstreamBillingProbeAccountRepo
	concurrentRate   *float64
	lastExplicitRate *float64
	updateCalls      int
}

func (r *accountBillingSettingsAdminRepo) UpdateWithAccountBillingSettings(
	_ context.Context,
	account *svc_contracts.Account,
	probeEnabled *bool,
	rateSyncEnabled *bool,
	rateMultiplier *float64,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	current := r.accounts[account.ID]
	if current == nil {
		return svc_contracts.ErrAccountNotFound
	}
	updated := *account
	updated.Credentials = svc_reporting.MergeMap(nil, account.Credentials)
	updated.Extra = svc_reporting.MergeMap(nil, account.Extra)
	if updated.Extra == nil {
		updated.Extra = make(map[string]any)
	}
	if probeEnabled != nil {
		updated.Extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey] = *probeEnabled
	}
	if rateSyncEnabled != nil {
		updated.Extra[svc_contracts.UpstreamBillingRateSyncEnabledExtraKey] = *rateSyncEnabled
	}
	switch {
	case rateMultiplier != nil:
		value := *rateMultiplier
		updated.RateMultiplier = &value
		r.lastExplicitRate = &value
	case r.concurrentRate != nil:
		value := *r.concurrentRate
		updated.RateMultiplier = &value
		r.lastExplicitRate = nil
	default:
		updated.RateMultiplier = svc_administration.CloneAccountValuePointer(current.RateMultiplier)
		r.lastExplicitRate = nil
	}
	r.accounts[account.ID] = &updated
	r.updateCalls++
	return nil
}

func TestUpdateAccountRoutesRateIntentThroughAtomicBillingUpdater(t *testing.T) {
	accountID := int64(109)
	initialRate := 0.1
	concurrentRate := 0.2
	repo := &accountBillingSettingsAdminRepo{
		upstreamBillingProbeAccountRepo: &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
			accountID: {
				ID:             accountID,
				Name:           "before",
				Platform:       svc_contracts.PlatformOpenAI,
				Type:           svc_contracts.AccountTypeAPIKey,
				Status:         svc_contracts.StatusActive,
				RateMultiplier: &initialRate,
				Extra: map[string]any{
					svc_contracts.UpstreamBillingProbeEnabledExtraKey:    true,
					svc_contracts.UpstreamBillingRateSyncEnabledExtraKey: true,
				},
			},
		}},
		concurrentRate: &concurrentRate,
	}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	updated, err := svc.UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{Name: "after"})
	require.NoError(t, err)
	require.Equal(t, 1, repo.updateCalls)
	require.Nil(t, repo.lastExplicitRate)
	require.Equal(t, concurrentRate, *updated.RateMultiplier)

	// 手工倍率只有在同步不再开启时才被接受，所以同一请求先关闭同步再设值
	// （同步仍开启时的手工倍率由 TestUpdateAccountRejectsManualRateWhileRateSyncEnabled 覆盖）。
	zero := 0.0
	syncDisabled := false
	updated, err = svc.UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		RateSyncEnabled: &syncDisabled,
		RateMultiplier:  &zero,
	})
	require.NoError(t, err)
	require.Equal(t, 2, repo.updateCalls)
	require.NotNil(t, repo.lastExplicitRate)
	require.Zero(t, *repo.lastExplicitRate)
	require.Zero(t, *updated.RateMultiplier)
}

func TestCreateAccountDropsManagedUpstreamBillingProbeState(t *testing.T) {
	repo := &upstreamBillingProbeAccountRepo{}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	created, err := svc.CreateAccount(context.Background(), &svc_contracts.CreateAccountInput{
		Name:                 "upstream",
		Platform:             svc_contracts.PlatformOpenAI,
		Type:                 svc_contracts.AccountTypeAPIKey,
		Credentials:          map[string]any{"api_key": "sk-test"},
		SkipDefaultGroupBind: true,
		Extra: map[string]any{
			svc_contracts.UpstreamBillingProbeEnabledExtraKey:    true,
			svc_contracts.UpstreamBillingRateSyncEnabledExtraKey: true,
			svc_contracts.UpstreamBillingProbeExtraKey:           map[string]any{"status": "ok"},
		},
	})

	require.NoError(t, err)
	require.NotContains(t, created.Extra, svc_contracts.UpstreamBillingProbeEnabledExtraKey)
	require.NotContains(t, created.Extra, svc_contracts.UpstreamBillingRateSyncEnabledExtraKey)
	require.NotContains(t, created.Extra, svc_contracts.UpstreamBillingProbeExtraKey)
}

func TestCreateAccountAcceptsDedicatedUpstreamBillingProbeSetting(t *testing.T) {
	enabled := true
	repo := &upstreamBillingProbeAccountRepo{}
	created, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).CreateAccount(context.Background(), &svc_contracts.CreateAccountInput{
		Name:                 "upstream",
		Platform:             svc_contracts.PlatformOpenAI,
		Type:                 svc_contracts.AccountTypeAPIKey,
		Credentials:          map[string]any{"api_key": "sk-test"},
		ProbeEnabled:         &enabled,
		SkipDefaultGroupBind: true,
	})

	require.NoError(t, err)
	require.Equal(t, true, created.Extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey])

	_, err = (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).CreateAccount(context.Background(), &svc_contracts.CreateAccountInput{
		Name:                 "oauth",
		Platform:             svc_contracts.PlatformOpenAI,
		Type:                 svc_contracts.AccountTypeOAuth,
		Credentials:          map[string]any{"access_token": "token"},
		ProbeEnabled:         &enabled,
		SkipDefaultGroupBind: true,
	})
	require.ErrorIs(t, err, svc_contracts.ErrUpstreamBillingProbeAccountInvalid)
}

func TestUpdateAccountPreservesManagedUpstreamBillingProbeStateForUnrelatedEdit(t *testing.T) {
	accountID := int64(110)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:       accountID,
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeAPIKey,
			Status:   svc_contracts.StatusActive,
			Extra: map[string]any{
				svc_contracts.UpstreamBillingProbeEnabledExtraKey:    true,
				svc_contracts.UpstreamBillingRateSyncEnabledExtraKey: true,
				svc_contracts.UpstreamBillingProbeExtraKey:           map[string]any{"status": "ok"},
			},
		},
	}}

	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}
	updated, err := svc.UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		Extra: map[string]any{"custom": "value"},
	})

	require.NoError(t, err)
	require.Equal(t, true, updated.Extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey])
	require.Equal(t, true, updated.Extra[svc_contracts.UpstreamBillingRateSyncEnabledExtraKey])
	require.Contains(t, updated.Extra, svc_contracts.UpstreamBillingProbeExtraKey)
	require.Equal(t, "value", updated.Extra["custom"])
}

func TestUpdateAccountPreservesGrokBillingSnapshotForUnrelatedEdit(t *testing.T) {
	accountID := int64(112)
	billing := &xai.BillingSummary{
		StatusCode:       http.StatusForbidden,
		WeeklyStatusCode: http.StatusForbidden,
	}
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:       accountID,
			Platform: svc_contracts.PlatformGrok,
			Type:     svc_contracts.AccountTypeOAuth,
			Status:   svc_contracts.StatusActive,
			Extra:    map[string]any{svc_contracts.GrokBillingExtraKey: billing},
		},
	}}

	updated, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		Extra: map[string]any{"custom": "value"},
	})

	require.NoError(t, err)
	require.Equal(t, billing, updated.Extra[svc_contracts.GrokBillingExtraKey])
	require.Equal(t, "value", updated.Extra["custom"])
	eligible, reason := updated.GrokMediaGenerationEligibility()
	require.False(t, eligible)
	require.Equal(t, "billing_forbidden", reason)
}

func TestUpdateAccountPreservesProbeSnapshotWhenIdentityValuesAreUnchanged(t *testing.T) {
	accountID := int64(119)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:       accountID,
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeAPIKey,
			Status:   svc_contracts.StatusActive,
			Credentials: map[string]any{
				"api_key":  "sk-existing",
				"base_url": "https://upstream.example",
				svc_contracts.CredKeyHeaderOverrideEnabled: true,
				svc_contracts.CredKeyHeaderOverrides:       map[string]any{"x-route": "stable"},
			},
			Extra: map[string]any{
				svc_contracts.UpstreamBillingProbeEnabledExtraKey: true,
				svc_contracts.UpstreamBillingProbeExtraKey:        map[string]any{"status": "ok"},
			},
		},
	}}

	updated, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		Credentials: map[string]any{
			"base_url": "https://upstream.example",
			svc_contracts.CredKeyHeaderOverrideEnabled: true,
			svc_contracts.CredKeyHeaderOverrides:       map[string]any{"x-route": "stable"},
		},
	})

	require.NoError(t, err)
	require.Contains(t, updated.Extra, svc_contracts.UpstreamBillingProbeExtraKey)
}

func TestUpdateAccountInvalidatesProbeSnapshotWhenUpstreamIdentityChanges(t *testing.T) {
	tests := []struct {
		name        string
		input       *svc_contracts.UpdateAccountInput
		wantEnabled bool
	}{
		{
			name:        "api key",
			input:       &svc_contracts.UpdateAccountInput{Credentials: map[string]any{"api_key": "sk-new"}},
			wantEnabled: true,
		},
		{
			name:        "base url",
			input:       &svc_contracts.UpdateAccountInput{Credentials: map[string]any{"base_url": "https://new.example"}},
			wantEnabled: true,
		},
		{
			name: "header override",
			input: &svc_contracts.UpdateAccountInput{Credentials: map[string]any{
				svc_contracts.CredKeyHeaderOverrideEnabled: true,
				svc_contracts.CredKeyHeaderOverrides:       map[string]any{"x-route": "new"},
			}},
			wantEnabled: true,
		},
		{
			name:        "account type",
			input:       &svc_contracts.UpdateAccountInput{Type: svc_contracts.AccountTypeOAuth},
			wantEnabled: false,
		},
	}

	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountID := int64(120 + i)
			repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
				accountID: {
					ID:       accountID,
					Platform: svc_contracts.PlatformOpenAI,
					Type:     svc_contracts.AccountTypeAPIKey,
					Status:   svc_contracts.StatusActive,
					Credentials: map[string]any{
						"api_key":  "sk-old",
						"base_url": "https://old.example",
					},
					Extra: map[string]any{
						svc_contracts.UpstreamBillingProbeEnabledExtraKey:    true,
						svc_contracts.UpstreamBillingRateSyncEnabledExtraKey: true,
						svc_contracts.UpstreamBillingProbeExtraKey:           map[string]any{"status": "ok"},
					},
				},
			}}

			updated, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccount(context.Background(), accountID, tt.input)

			require.NoError(t, err)
			require.NotContains(t, updated.Extra, svc_contracts.UpstreamBillingProbeExtraKey)
			if tt.wantEnabled {
				require.Equal(t, true, updated.Extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey])
			} else {
				require.NotContains(t, updated.Extra, svc_contracts.UpstreamBillingProbeEnabledExtraKey)
				require.NotContains(t, updated.Extra, svc_contracts.UpstreamBillingRateSyncEnabledExtraKey)
			}
		})
	}
}

func TestUpdateAccountInvalidatesProbeSnapshotWhenProxyChanges(t *testing.T) {
	accountID := int64(140)
	oldProxyID := int64(7)
	newProxyID := int64(8)
	baseRepo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:          accountID,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Credentials: map[string]any{"api_key": "sk-test"},
			ProxyID:     &oldProxyID,
			Extra: map[string]any{
				svc_contracts.UpstreamBillingProbeEnabledExtraKey: true,
				svc_contracts.UpstreamBillingProbeExtraKey:        map[string]any{"status": "ok"},
			},
		},
	}}

	updated, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: &upstreamBillingProbeAdminRepo{baseRepo}}).UpdateAccount(
		context.Background(),
		accountID,
		&svc_contracts.UpdateAccountInput{ProxyID: &newProxyID},
	)

	require.NoError(t, err)
	require.Equal(t, newProxyID, *updated.ProxyID)
	require.NotContains(t, updated.Extra, svc_contracts.UpstreamBillingProbeExtraKey)
}

func TestUpdateAccountPreservesProbeSnapshotWhenProxyIsUnchanged(t *testing.T) {
	accountID := int64(141)
	existingProxyID := int64(7)
	unchangedProxyID := int64(7)
	baseRepo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:          accountID,
			Platform:    svc_contracts.PlatformOpenAI,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Credentials: map[string]any{"api_key": "sk-test"},
			ProxyID:     &existingProxyID,
			Extra: map[string]any{
				svc_contracts.UpstreamBillingProbeEnabledExtraKey: true,
				svc_contracts.UpstreamBillingProbeExtraKey:        map[string]any{"status": "ok"},
			},
		},
	}}

	updated, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: &upstreamBillingProbeAdminRepo{baseRepo}}).UpdateAccount(
		context.Background(),
		accountID,
		&svc_contracts.UpdateAccountInput{ProxyID: &unchangedProxyID},
	)

	require.NoError(t, err)
	require.Contains(t, updated.Extra, svc_contracts.UpstreamBillingProbeExtraKey)
}

func TestUpdateAccountAcceptsProbeEnabledAndRejectsInjectedSnapshot(t *testing.T) {
	accountID := int64(111)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:       accountID,
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeAPIKey,
			Status:   svc_contracts.StatusActive,
			Extra:    map[string]any{},
		},
	}}

	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}
	updated, err := svc.UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		Extra: map[string]any{
			svc_contracts.UpstreamBillingProbeEnabledExtraKey:    true,
			svc_contracts.UpstreamBillingRateSyncEnabledExtraKey: true,
			svc_contracts.UpstreamBillingProbeExtraKey:           map[string]any{"status": "ok"},
		},
	})

	require.NoError(t, err)
	require.Equal(t, true, updated.Extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey])
	require.NotContains(t, updated.Extra, svc_contracts.UpstreamBillingRateSyncEnabledExtraKey)
	require.NotContains(t, updated.Extra, svc_contracts.UpstreamBillingProbeExtraKey)
}

func TestUpdateAccountRateSyncControlsProbeAndManualMode(t *testing.T) {
	accountID := int64(151)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:       accountID,
			Platform: svc_contracts.PlatformGemini,
			Type:     svc_contracts.AccountTypeAPIKey,
			Status:   svc_contracts.StatusActive,
			Extra:    map[string]any{},
		},
	}}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	syncEnabled := true
	updated, err := svc.UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		RateSyncEnabled: &syncEnabled,
	})
	require.NoError(t, err)
	require.Equal(t, true, updated.Extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey])
	require.Equal(t, true, updated.Extra[svc_contracts.UpstreamBillingRateSyncEnabledExtraKey])

	syncEnabled = false
	updated, err = svc.UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		RateSyncEnabled: &syncEnabled,
	})
	require.NoError(t, err)
	require.Equal(t, true, updated.Extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey])
	require.Equal(t, false, updated.Extra[svc_contracts.UpstreamBillingRateSyncEnabledExtraKey])
}

// 单账号编辑必须和批量路径语义一致：同步开启时倍率归上游所有，手工值会在下一次
// 成功探测时被覆盖，因此直接拒绝而不是静默接受。
func TestUpdateAccountRejectsManualRateWhileRateSyncEnabled(t *testing.T) {
	newRepo := func(accountID int64, extra map[string]any) *upstreamBillingProbeAccountRepo {
		initialRate := 0.25
		return &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
			accountID: {
				ID:             accountID,
				Platform:       svc_contracts.PlatformOpenAI,
				Type:           svc_contracts.AccountTypeAPIKey,
				Status:         svc_contracts.StatusActive,
				RateMultiplier: &initialRate,
				Extra:          extra,
			},
		}}
	}
	manualRate := 3.5
	syncEnabled := map[string]any{
		svc_contracts.UpstreamBillingProbeEnabledExtraKey:    true,
		svc_contracts.UpstreamBillingRateSyncEnabledExtraKey: true,
	}

	t.Run("sync enabled rejects manual rate", func(t *testing.T) {
		accountID := int64(153)
		repo := newRepo(accountID, svc_reporting.MergeMap(nil, syncEnabled))

		_, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
			RateMultiplier: &manualRate,
		})

		require.ErrorIs(t, err, svc_contracts.ErrUpstreamBillingRateSyncConflict)
		require.Equal(t, 0.25, *repo.accounts[accountID].RateMultiplier)
	})

	t.Run("enabling sync in the same request rejects manual rate", func(t *testing.T) {
		accountID := int64(154)
		repo := newRepo(accountID, map[string]any{})
		enable := true

		_, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
			RateSyncEnabled: &enable,
			RateMultiplier:  &manualRate,
		})

		require.ErrorIs(t, err, svc_contracts.ErrUpstreamBillingRateSyncConflict)
		require.Equal(t, 0.25, *repo.accounts[accountID].RateMultiplier)
	})

	// 用户显式收回所有权：同一请求关闭同步并改倍率必须放行。
	t.Run("disabling sync in the same request allows manual rate", func(t *testing.T) {
		accountID := int64(155)
		repo := newRepo(accountID, svc_reporting.MergeMap(nil, syncEnabled))
		disable := false

		updated, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
			RateSyncEnabled: &disable,
			RateMultiplier:  &manualRate,
		})

		require.NoError(t, err)
		require.Equal(t, false, updated.Extra[svc_contracts.UpstreamBillingRateSyncEnabledExtraKey])
		require.NotNil(t, updated.RateMultiplier)
		require.Equal(t, manualRate, *updated.RateMultiplier)
	})

	t.Run("sync disabled allows manual rate", func(t *testing.T) {
		accountID := int64(156)
		repo := newRepo(accountID, map[string]any{svc_contracts.UpstreamBillingProbeEnabledExtraKey: true})

		updated, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
			RateMultiplier: &manualRate,
		})

		require.NoError(t, err)
		require.NotNil(t, updated.RateMultiplier)
		require.Equal(t, manualRate, *updated.RateMultiplier)
	})
}

func TestUpdateAccountRejectsSyncWithExplicitlyDisabledProbe(t *testing.T) {
	accountID := int64(152)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:       accountID,
			Platform: svc_contracts.PlatformAnthropic,
			Type:     svc_contracts.AccountTypeAPIKey,
			Status:   svc_contracts.StatusActive,
		},
	}}
	probeEnabled := false
	syncEnabled := true

	_, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		ProbeEnabled:    &probeEnabled,
		RateSyncEnabled: &syncEnabled,
	})

	require.Error(t, err)
	require.Empty(t, repo.updates[accountID])
}

func TestUpdateAccountExplicitProbeDisableUsesDedicatedExtraUpdate(t *testing.T) {
	accountID := int64(113)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:       accountID,
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeAPIKey,
			Status:   svc_contracts.StatusActive,
			Extra: map[string]any{
				svc_contracts.UpstreamBillingProbeEnabledExtraKey: true,
				svc_contracts.UpstreamBillingProbeExtraKey:        map[string]any{"status": "ok"},
			},
		},
	}}

	_, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		Extra: map[string]any{svc_contracts.UpstreamBillingProbeEnabledExtraKey: false},
	})

	require.NoError(t, err)
	require.Len(t, repo.updates[accountID], 1)
	require.Equal(t, false, repo.updates[accountID][0][svc_contracts.UpstreamBillingProbeEnabledExtraKey])
	require.Equal(t, false, repo.updates[accountID][0][svc_contracts.UpstreamBillingRateSyncEnabledExtraKey])
}

func TestUpdateAccountExplicitUnchangedProbeEnabledStillUsesDedicatedExtraUpdate(t *testing.T) {
	accountID := int64(114)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:       accountID,
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeAPIKey,
			Status:   svc_contracts.StatusActive,
			Extra:    map[string]any{svc_contracts.UpstreamBillingProbeEnabledExtraKey: true},
		},
	}}

	_, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		Extra: map[string]any{svc_contracts.UpstreamBillingProbeEnabledExtraKey: true},
	})

	require.NoError(t, err)
	require.Len(t, repo.updates[accountID], 1)
	require.Equal(t, true, repo.updates[accountID][0][svc_contracts.UpstreamBillingProbeEnabledExtraKey])
}

func TestUpdateAccountRejectsInvalidProbeEnabled(t *testing.T) {
	accountID := int64(112)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {
			ID:       accountID,
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeAPIKey,
			Status:   svc_contracts.StatusActive,
			Extra:    map[string]any{},
		},
	}}

	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}
	_, err := svc.UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		Extra: map[string]any{svc_contracts.UpstreamBillingProbeEnabledExtraKey: "true"},
	})

	require.Error(t, err)
}

func TestUpdateAccountExtraDropsManagedBillingProbeFields(t *testing.T) {
	accountID := int64(153)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: {ID: accountID, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
	}}

	err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccountExtra(context.Background(), accountID, map[string]any{
		"custom": "value",
		svc_contracts.UpstreamBillingProbeEnabledExtraKey:    true,
		svc_contracts.UpstreamBillingRateSyncEnabledExtraKey: true,
		svc_contracts.UpstreamBillingProbeExtraKey:           map[string]any{"status": "ok"},
	})

	require.NoError(t, err)
	require.Equal(t, "value", repo.accounts[accountID].Extra["custom"])
	require.NotContains(t, repo.accounts[accountID].Extra, svc_contracts.UpstreamBillingProbeEnabledExtraKey)
	require.NotContains(t, repo.accounts[accountID].Extra, svc_contracts.UpstreamBillingRateSyncEnabledExtraKey)
	require.NotContains(t, repo.accounts[accountID].Extra, svc_contracts.UpstreamBillingProbeExtraKey)
}

func TestBulkUpdateAccountsDropsManagedUpstreamBillingProbeState(t *testing.T) {
	repo := &upstreamBillingProbeAccountRepo{}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}
	input := &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{1},
		Extra: map[string]any{
			"custom": "value",
			svc_contracts.UpstreamBillingProbeEnabledExtraKey:    true,
			svc_contracts.UpstreamBillingRateSyncEnabledExtraKey: true,
			svc_contracts.UpstreamBillingProbeExtraKey:           map[string]any{"status": "ok"},
		},
	}

	result, err := svc.BulkUpdateAccounts(context.Background(), input)

	require.NoError(t, err)
	require.Equal(t, 1, result.Success)
	require.Len(t, repo.bulkUpdates, 1)
	require.Equal(t, "value", repo.bulkUpdates[0].Extra["custom"])
	require.NotContains(t, repo.bulkUpdates[0].Extra, svc_contracts.UpstreamBillingProbeEnabledExtraKey)
	require.NotContains(t, repo.bulkUpdates[0].Extra, svc_contracts.UpstreamBillingRateSyncEnabledExtraKey)
	require.NotContains(t, repo.bulkUpdates[0].Extra, svc_contracts.UpstreamBillingProbeExtraKey)
}

func TestBulkUpdateAccountsAcceptsDedicatedUpstreamBillingProbeSetting(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		t.Run(map[bool]string{true: "enable", false: "disable"}[enabled], func(t *testing.T) {
			repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
				1: {ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
				2: {ID: 2, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
			}}

			result, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
				AccountIDs:   []int64{1, 2},
				ProbeEnabled: &enabled,
			})

			require.NoError(t, err)
			require.Equal(t, 2, result.Success)
			require.Len(t, repo.bulkUpdates, 1)
			require.Equal(t, enabled, repo.bulkUpdates[0].Extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey])
			if !enabled {
				require.Equal(t, false, repo.bulkUpdates[0].Extra[svc_contracts.UpstreamBillingRateSyncEnabledExtraKey])
			}
			require.NotNil(t, repo.bulkUpdates[0].ProbeEnabled)
			require.Equal(t, enabled, *repo.bulkUpdates[0].ProbeEnabled)
		})
	}
}

func TestBulkUpdateAccountsRejectsProbeSettingForIneligibleTargetBeforeWrite(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		t.Run(map[bool]string{true: "enable", false: "disable"}[enabled], func(t *testing.T) {
			repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
				1: {ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
				2: {ID: 2, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth},
			}}

			_, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
				AccountIDs:   []int64{1, 2},
				ProbeEnabled: &enabled,
			})

			require.ErrorIs(t, err, svc_contracts.ErrUpstreamBillingProbeAccountInvalid)
			require.Empty(t, repo.bulkUpdates)
		})
	}
}

func TestBulkUpdateAccountsRejectsProbeSettingWhenTargetIsMissing(t *testing.T) {
	enabled := true
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		1: {ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
	}}

	_, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs:   []int64{1, 2},
		ProbeEnabled: &enabled,
	})

	require.ErrorIs(t, err, svc_contracts.ErrAccountNotFound)
	require.Empty(t, repo.bulkUpdates)
}

func TestBulkUpdateAccountsInvalidatesProbeSnapshotForIdentityCredentials(t *testing.T) {
	repo := &upstreamBillingProbeAccountRepo{}
	input := &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs:  []int64{1},
		Credentials: map[string]any{"api_key": "sk-new"},
	}

	result, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).BulkUpdateAccounts(context.Background(), input)

	require.NoError(t, err)
	require.Equal(t, 1, result.Success)
	require.Len(t, repo.bulkUpdates, 1)
	require.Contains(t, repo.bulkUpdates[0].Extra, svc_contracts.UpstreamBillingProbeExtraKey)
	require.Nil(t, repo.bulkUpdates[0].Extra[svc_contracts.UpstreamBillingProbeExtraKey])
}

func TestBulkUpdateAccountsInvalidatesProbeSnapshotForProxyUpdate(t *testing.T) {
	proxyID := int64(9)
	baseRepo := &upstreamBillingProbeAccountRepo{}
	input := &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{1},
		ProxyID:    &proxyID,
	}

	result, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: &upstreamBillingProbeAdminRepo{baseRepo}}).BulkUpdateAccounts(context.Background(), input)

	require.NoError(t, err)
	require.Equal(t, 1, result.Success)
	require.Len(t, baseRepo.bulkUpdates, 1)
	require.Contains(t, baseRepo.bulkUpdates[0].Extra, svc_contracts.UpstreamBillingProbeExtraKey)
	require.Nil(t, baseRepo.bulkUpdates[0].Extra[svc_contracts.UpstreamBillingProbeExtraKey])
}

func TestBulkUpdateAccountsKeepsProbeSnapshotForUnrelatedCredentials(t *testing.T) {
	repo := &upstreamBillingProbeAccountRepo{}
	input := &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs:  []int64{1},
		Credentials: map[string]any{"model_mapping": map[string]any{"gpt-old": "gpt-new"}},
	}

	_, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).BulkUpdateAccounts(context.Background(), input)

	require.NoError(t, err)
	require.Len(t, repo.bulkUpdates, 1)
	require.NotContains(t, repo.bulkUpdates[0].Extra, svc_contracts.UpstreamBillingProbeExtraKey)
}

func openCodeGoAdminUsageAccount(id int64, apiKey string) *svc_contracts.Account {
	previousAttempt := time.Date(2026, time.August, 15, 8, 0, 0, 0, time.UTC)
	return &svc_contracts.Account{
		ID:       id,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Status:   svc_contracts.StatusActive,
		Credentials: map[string]any{
			"api_key":  apiKey,
			"base_url": "https://opencode.ai/zen/go/v1",
		},
		Extra: map[string]any{
			svc_contracts.OpenCodeGoUsageAutoRefreshExtraKey: true,
			svc_contracts.OpenCodeGoUsageSnapshotExtraKey: &svc_settings.OpenCodeGoUsageSnapshot{
				Status:        svc_settings.OpenCodeGoUsageStatusOK,
				LastAttemptAt: previousAttempt,
				NextRefreshAt: previousAttempt.Add(time.Hour),
			},
		},
	}
}

// 普通账号编辑（脱敏 extra 不带受管键）不得丢 OpenCode Go 受管状态。
func TestUpdateAccountPreservesOpenCodeGoManagedStateForUnrelatedEdit(t *testing.T) {
	accountID := int64(210)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: openCodeGoAdminUsageAccount(accountID, "sk-1"),
	}}

	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}
	updated, err := svc.UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		Extra: map[string]any{"custom": "value"},
	})

	require.NoError(t, err)
	require.Equal(t, true, updated.Extra[svc_contracts.OpenCodeGoUsageAutoRefreshExtraKey])
	snapshot, ok := updated.Extra[svc_contracts.OpenCodeGoUsageSnapshotExtraKey].(*svc_settings.OpenCodeGoUsageSnapshot)
	require.True(t, ok)
	require.Equal(t, svc_settings.OpenCodeGoUsageStatusOK, snapshot.Status)
	require.Equal(t, "value", updated.Extra["custom"])
}

// 客户端在 extra 里伪造受管键必须被丢弃，以数据库中的受管状态为准。
func TestUpdateAccountRejectsInjectedOpenCodeGoManagedKeys(t *testing.T) {
	accountID := int64(211)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: openCodeGoAdminUsageAccount(accountID, "sk-1"),
	}}

	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}
	updated, err := svc.UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
		Extra: map[string]any{
			svc_contracts.OpenCodeGoUsageAutoRefreshExtraKey: false,
			svc_contracts.OpenCodeGoUsageSnapshotExtraKey:    map[string]any{"status": "forged"},
			"custom": "value",
		},
	})

	require.NoError(t, err)
	require.Equal(t, true, updated.Extra[svc_contracts.OpenCodeGoUsageAutoRefreshExtraKey])
	snapshot, ok := updated.Extra[svc_contracts.OpenCodeGoUsageSnapshotExtraKey].(*svc_settings.OpenCodeGoUsageSnapshot)
	require.True(t, ok)
	require.Equal(t, svc_settings.OpenCodeGoUsageStatusOK, snapshot.Status)
	require.Equal(t, "value", updated.Extra["custom"])
}

// OpenCode 身份改变（api_key / base_url / type）必须清除旧受管状态，防止跨组污染。
func TestUpdateAccountClearsOpenCodeGoManagedStateWhenIdentityChanges(t *testing.T) {
	tests := []struct {
		name  string
		input *svc_contracts.UpdateAccountInput
	}{
		{name: "api key", input: &svc_contracts.UpdateAccountInput{Credentials: map[string]any{"api_key": "sk-new"}}},
		{name: "base url", input: &svc_contracts.UpdateAccountInput{Credentials: map[string]any{"base_url": "https://api.openai.com/v1"}}},
		{name: "type", input: &svc_contracts.UpdateAccountInput{Type: svc_contracts.AccountTypeOAuth}},
	}

	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accountID := int64(220 + i)
			repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
				accountID: openCodeGoAdminUsageAccount(accountID, "sk-1"),
			}}

			updated, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccount(context.Background(), accountID, tt.input)

			require.NoError(t, err)
			require.NotContains(t, updated.Extra, svc_contracts.OpenCodeGoUsageAutoRefreshExtraKey)
			require.NotContains(t, updated.Extra, svc_contracts.OpenCodeGoUsageSnapshotExtraKey)
		})
	}
}

// UpdateAccountExtra 是 key 级合并入口，伪造的受管键必须被剥离。
func TestUpdateAccountExtraDropsOpenCodeGoManagedKeys(t *testing.T) {
	accountID := int64(230)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: openCodeGoAdminUsageAccount(accountID, "sk-1"),
	}}

	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}
	err := svc.UpdateAccountExtra(context.Background(), accountID, map[string]any{
		svc_contracts.OpenCodeGoUsageAutoRefreshExtraKey: false,
		svc_contracts.OpenCodeGoUsageSnapshotExtraKey:    map[string]any{"status": "forged"},
		"custom": "value",
	})

	require.NoError(t, err)
	require.Len(t, repo.updates[accountID], 1)
	persisted := repo.updates[accountID][0]
	require.NotContains(t, persisted, svc_contracts.OpenCodeGoUsageAutoRefreshExtraKey)
	require.NotContains(t, persisted, svc_contracts.OpenCodeGoUsageSnapshotExtraKey)
	require.Equal(t, "value", persisted["custom"])
}

// 批量更新同样不得接受伪造的受管键。
func TestBulkUpdateAccountsDropsOpenCodeGoManagedKeys(t *testing.T) {
	accountID := int64(240)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		accountID: openCodeGoAdminUsageAccount(accountID, "sk-1"),
	}}

	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}
	_, err := svc.BulkUpdateAccounts(context.Background(), &svc_contracts.BulkUpdateAccountsInput{
		AccountIDs: []int64{accountID},
		Extra: map[string]any{
			svc_contracts.OpenCodeGoUsageAutoRefreshExtraKey: false,
			svc_contracts.OpenCodeGoUsageSnapshotExtraKey:    map[string]any{"status": "forged"},
			"custom": "value",
		},
	})

	require.NoError(t, err)
	require.Len(t, repo.bulkUpdates, 1)
	require.NotContains(t, repo.bulkUpdates[0].Extra, svc_contracts.OpenCodeGoUsageAutoRefreshExtraKey)
	require.NotContains(t, repo.bulkUpdates[0].Extra, svc_contracts.OpenCodeGoUsageSnapshotExtraKey)
	require.Equal(t, "value", repo.bulkUpdates[0].Extra["custom"])
}

// 创建入口不接受伪造的受管键。
func TestCreateAccountDropsOpenCodeGoManagedKeys(t *testing.T) {
	repo := &upstreamBillingProbeAccountRepo{}
	svc := &svc_administration.AdminServiceImpl{InternalAccountRepo: repo}

	created, err := svc.CreateAccount(context.Background(), &svc_contracts.CreateAccountInput{
		Name:                 "opencode",
		Platform:             svc_contracts.PlatformOpenAI,
		Type:                 svc_contracts.AccountTypeAPIKey,
		Credentials:          map[string]any{"api_key": "sk-1", "base_url": "https://opencode.ai/zen/go/v1"},
		SkipDefaultGroupBind: true,
		Extra: map[string]any{
			svc_contracts.OpenCodeGoUsageAutoRefreshExtraKey: true,
			svc_contracts.OpenCodeGoUsageSnapshotExtraKey:    map[string]any{"status": "forged"},
			"custom": "value",
		},
	})

	require.NoError(t, err)
	require.NotContains(t, created.Extra, svc_contracts.OpenCodeGoUsageAutoRefreshExtraKey)
	require.NotContains(t, created.Extra, svc_contracts.OpenCodeGoUsageSnapshotExtraKey)
	require.Equal(t, "value", created.Extra["custom"])
}
