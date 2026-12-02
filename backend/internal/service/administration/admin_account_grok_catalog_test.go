package administration_test

import (
	context "context"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestUpdateAccountKeepsGrokCatalogManagedByDatabase(t *testing.T) {
	freshModels := map[string]any{
		"models":     []string{"fresh-model"},
		"fetched_at": "2026-10-25T12:00:00Z",
	}
	freshMetadata := map[string]any{
		"models": map[string]any{"fresh-model": map[string]any{"id": "fresh-model"}},
	}
	failedSnapshot := map[string]any{
		"models":     []string{"fresh-model"},
		"fetched_at": "2026-10-25T12:00:00Z",
		"last_attempt": map[string]any{
			"started_at":  "2026-10-25T13:00:00Z",
			"finished_at": "2026-10-25T13:00:01Z",
			"status":      "failed",
			"error_code":  "transport",
		},
	}
	oldModels := map[string]any{
		"models":     []string{"old-model"},
		"fetched_at": "2026-10-24T12:00:00Z",
	}
	oldMetadata := map[string]any{
		"models": map[string]any{"old-model": map[string]any{"id": "old-model"}},
	}

	tests := []struct {
		name         string
		accountType  string
		credentials  map[string]any
		storedExtra  map[string]any
		inputExtra   map[string]any
		inputCreds   map[string]any
		wantModels   any
		wantMetadata any
		wantBaseURL  string
	}{
		{
			name:        "oauth stale form does not replace fresh snapshot or metadata",
			accountType: svc_contracts.AccountTypeOAuth,
			credentials: map[string]any{"access_token": "token-keep"},
			storedExtra: map[string]any{
				svc_contracts.GrokObservedModelsExtraKey:    freshModels,
				svc_contracts.UpstreamModelMetadataExtraKey: freshMetadata,
			},
			inputExtra: map[string]any{
				"grok_client_tool_cache_enabled":            true,
				svc_contracts.GrokObservedModelsExtraKey:    oldModels,
				svc_contracts.UpstreamModelMetadataExtraKey: oldMetadata,
			},
			wantModels:   freshModels,
			wantMetadata: freshMetadata,
		},
		{
			name:        "apikey form opened without keys does not delete them",
			accountType: svc_contracts.AccountTypeAPIKey,
			credentials: map[string]any{"api_key": "sk-keep", "base_url": "https://api.example.test/v1"},
			storedExtra: map[string]any{
				svc_contracts.GrokObservedModelsExtraKey:    freshModels,
				svc_contracts.UpstreamModelMetadataExtraKey: freshMetadata,
			},
			inputExtra: map[string]any{
				"grok_client_tool_cache_enabled": true,
			},
			wantModels:   freshModels,
			wantMetadata: freshMetadata,
		},
		{
			name:        "injected catalog is ignored when the account has none",
			accountType: svc_contracts.AccountTypeOAuth,
			credentials: map[string]any{"access_token": "token-keep"},
			storedExtra: map[string]any{"note": "keep"},
			inputExtra: map[string]any{
				"note":                                   "from-form",
				svc_contracts.GrokObservedModelsExtraKey: oldModels,
				svc_contracts.UpstreamModelMetadataExtraKey: oldMetadata,
			},
		},
		{
			name:        "failed attempt is not rolled back to an older success",
			accountType: svc_contracts.AccountTypeAPIKey,
			credentials: map[string]any{"api_key": "sk-keep"},
			storedExtra: map[string]any{
				svc_contracts.GrokObservedModelsExtraKey:    failedSnapshot,
				svc_contracts.UpstreamModelMetadataExtraKey: freshMetadata,
			},
			inputExtra: map[string]any{
				svc_contracts.GrokObservedModelsExtraKey:    oldModels,
				svc_contracts.UpstreamModelMetadataExtraKey: oldMetadata,
			},
			wantModels:   failedSnapshot,
			wantMetadata: freshMetadata,
		},
		{
			name:        "changing the saved endpoint keeps the old success",
			accountType: svc_contracts.AccountTypeOAuth,
			credentials: map[string]any{
				"access_token": "token-keep",
				"base_url":     "https://old.example.test/v1",
			},
			storedExtra: map[string]any{
				svc_contracts.GrokObservedModelsExtraKey:    freshModels,
				svc_contracts.UpstreamModelMetadataExtraKey: freshMetadata,
			},
			inputExtra: map[string]any{
				svc_contracts.GrokObservedModelsExtraKey: nil,
			},
			inputCreds: map[string]any{
				"base_url": "https://new.example.test/v1",
			},
			wantModels:   freshModels,
			wantMetadata: freshMetadata,
			wantBaseURL:  "https://new.example.test/v1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const accountID = int64(25)
			repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
				accountID: {
					ID:          accountID,
					Name:        "grok",
					Platform:    svc_contracts.PlatformGrok,
					Type:        tt.accountType,
					Status:      svc_contracts.StatusActive,
					Credentials: tt.credentials,
					Extra:       tt.storedExtra,
				},
			}}

			got, err := (&svc_administration.AdminServiceImpl{InternalAccountRepo: repo}).UpdateAccount(context.Background(), accountID, &svc_contracts.UpdateAccountInput{
				Extra:       tt.inputExtra,
				Credentials: tt.inputCreds,
			})
			require.NoError(t, err)
			if tt.wantModels == nil {
				require.NotContains(t, got.Extra, svc_contracts.GrokObservedModelsExtraKey)
			} else {
				require.Equal(t, tt.wantModels, got.Extra[svc_contracts.GrokObservedModelsExtraKey])
			}
			if tt.wantMetadata == nil {
				require.NotContains(t, got.Extra, svc_contracts.UpstreamModelMetadataExtraKey)
			} else {
				require.Equal(t, tt.wantMetadata, got.Extra[svc_contracts.UpstreamModelMetadataExtraKey])
			}
			if _, ok := tt.inputExtra["grok_client_tool_cache_enabled"]; ok {
				require.Equal(t, true, got.Extra["grok_client_tool_cache_enabled"])
			}
			if tt.wantBaseURL != "" {
				require.Equal(t, tt.wantBaseURL, got.GetCredential("base_url"))
				require.Equal(t, "token-keep", got.GetCredential("access_token"))
				oldScope, scopeErr := svc_contracts.NewGrokCatalogScope(accountID, tt.accountType, "https://old.example.test/v1/models")
				require.NoError(t, scopeErr)
				current, scopeErr := svc_contracts.NewGrokCatalogScope(accountID, tt.accountType, "https://new.example.test/v1/models")
				require.NoError(t, scopeErr)
				snapshot := svc_contracts.ParseGrokObservedModels(got.Extra)
				require.NotNil(t, snapshot)
				snapshot.Scope = oldScope
				diag := svc_accounttest.EvaluateGrokModelDiagnostics(got, current, snapshot, time.Date(2026, 10, 25, 18, 0, 0, 0, time.UTC))
				require.Equal(t, "source_changed", diag.State)
				require.Equal(t, []string{"fresh-model"}, diag.Models)
			}
		})
	}
}
