package gateway_test

import (
	context "context"
	json "encoding/json"
	errors "errors"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestCodexCatalogUsesAntigravityCapabilitiesInGeminiMixedGroup(t *testing.T) {
	const groupID int64 = 93
	account := svc_contracts.Account{
		ID: 25, Platform: svc_contracts.PlatformAntigravity, Type: svc_contracts.AccountTypeOAuth,
		Extra: map[string]any{"mixed_scheduling": true},
		Credentials: map[string]any{"model_mapping": map[string]any{
			"gemini-custom": "gemini-3.8-flash-high",
		}},
	}
	reasoning := true
	account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{
		Models: map[string]svc_contracts.UpstreamModelMetadata{"gemini-3.8-flash-high": {
			ID: "gemini-3.8-flash-high", Reasoning: &reasoning,
			DefaultReasoningLevel: "high", SupportedReasoningLevels: []string{"high"},
			InputModalities: []string{"text", "image"}, ContextWindow: 1_048_576,
			MaxOutputTokens: 65_536,
		}},
	})
	svc := &svc_gateway.GatewayService{InternalAccountRepo: codexModelsVisibilityAccountRepo{
		byGroup: map[int64][]svc_contracts.Account{groupID: {account}},
	}}
	for _, platform := range []string{svc_contracts.PlatformAntigravity, svc_contracts.PlatformComposite, svc_contracts.PlatformGemini} {
		t.Run(platform, func(t *testing.T) {
			body, err := svc.BuildCodexModelsManifestForGroup(context.Background(),
				&svc_contracts.Group{ID: groupID, Platform: platform}, "", []string{"gemini-custom"})
			require.NoError(t, err)
			model := decodeCodexManifestModels(t, body)[0]
			require.Equal(t, "gemini-custom", model["slug"])
			require.Equal(t, float64(1_048_576), model["context_window"])
			require.Equal(t, []any{"text", "image"}, model["input_modalities"])
			require.Equal(t, []string{"high"}, effortsFromManifestModel(t, model))
		})
	}
}

func TestCodexCatalogGeminiCapabilitiesExcludeNonMixedAntigravityAccounts(t *testing.T) {
	const groupID int64 = 94
	reasoning := true
	native := svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"model_mapping": map[string]any{"gemini-custom": "gemini-3.8-flash-high"}},
	}
	native.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{
		Models: map[string]svc_contracts.UpstreamModelMetadata{"gemini-3.8-flash-high": {
			ID: "gemini-3.8-flash-high", Reasoning: &reasoning,
			SupportedReasoningLevels: []string{"high"}, InputModalities: []string{"text", "image"},
			ContextWindow: 1_048_576,
		}},
	})
	for _, extra := range []map[string]any{nil, {"mixed_scheduling": false}} {
		// A peer lacking capabilities would narrow the catalog if included.
		peer := svc_contracts.Account{ID: 2, Platform: svc_contracts.PlatformAntigravity, Type: svc_contracts.AccountTypeOAuth,
			Extra: extra, Credentials: native.Credentials}
		svc := &svc_gateway.GatewayService{InternalAccountRepo: codexModelsVisibilityAccountRepo{
			byGroup: map[int64][]svc_contracts.Account{groupID: {native, peer}},
		}}
		body, err := svc.BuildCodexModelsManifestForGroup(context.Background(),
			&svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformGemini}, "", []string{"gemini-custom"})
		require.NoError(t, err)
		model := decodeCodexManifestModels(t, body)[0]
		require.Equal(t, float64(1_048_576), model["context_window"])
		require.Equal(t, []any{"text", "image"}, model["input_modalities"])
		require.Equal(t, []string{"high"}, effortsFromManifestModel(t, model))
	}
}

func TestAstraUltraCatalogPreservesWorkflowMetadata(t *testing.T) {
	// Ultra is a Codex workflow. Its inference effort must survive catalog sync,
	// aliases and group generation instead of silently falling back to max.
	_, metadata, err := svc_accounttest.ExtractUpstreamModelCatalog([]byte(`{"models":[{
		"slug":"gpt-6-astra","supported_reasoning_levels":[{"effort":"high"},{"effort":"ultra"}],
		"multi_agent_reasoning_effort":"high","multi_agent_version":"v2"
	}]}`), false)
	require.NoError(t, err)
	account := svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{
		"base_url": "https://relay.example/v1", "model_mapping": map[string]any{"public-astra": "gpt-6-astra"},
	}}
	account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{Models: metadata})
	body, err := svc_gateway.BuildCodexModelsManifestForAccounts(svc_contracts.PlatformOpenAI, []string{"public-astra"}, []svc_contracts.Account{account}, nil, nil, true)
	require.NoError(t, err)
	model := decodeCodexManifestModels(t, body)[0]
	require.Equal(t, "high", model["multi_agent_reasoning_effort"])
	require.Equal(t, "v2", model["multi_agent_version"])
	require.Equal(t, []string{"high", "ultra"}, effortsFromManifestModel(t, model))

	peer := svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Credentials: account.Credentials}
	body, err = svc_gateway.BuildCodexModelsManifestForAccounts(svc_contracts.PlatformOpenAI, []string{"public-astra"}, []svc_contracts.Account{account, peer}, nil, nil, true)
	require.NoError(t, err)
	model = decodeCodexManifestModels(t, body)[0]
	require.Nil(t, model["multi_agent_reasoning_effort"], "do not advertise one account's override for all peers")
	require.Nil(t, model["multi_agent_version"])
}

func TestAstraUltraCatalogPreservesExplicitWorkflowOverrides(t *testing.T) {
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"base_url": "https://relay.example/v1"}}
	for _, fields := range []string{
		`"multi_agent_reasoning_effort":"high","multi_agent_version":"v1"`,
		`"multi_agent_reasoning_effort":null,"multi_agent_version":null`,
	} {
		for _, source := range []string{
			`{"models":[{"slug":"gpt-6-astra",` + fields + `}]}`,
			`{"data":[{"id":"gpt-6-astra",` + fields + `}]}`,
		} {
			converted := svc_gateway.ConvertOpenAIModelListToCodexManifestForAccount([]byte(source), account)
			body, err := svc_gateway.CompleteAPIKeyCodexModelsManifestMetadata(converted, true, account)
			require.NoError(t, err)
			model := decodeCodexManifestModels(t, body)[0]
			var expected map[string]any
			require.NoError(t, json.Unmarshal([]byte(`{`+fields+`}`), &expected))
			for key, value := range expected {
				require.Contains(t, model, key)
				require.Equal(t, value, model[key])
			}
		}
	}
}

func TestAstraCodexToolCapabilitiesUseAccountScopeAndSharedDeclarations(t *testing.T) {
	newAccount := func(baseURL string) svc_contracts.Account {
		return svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{
			"base_url": baseURL, "model_mapping": map[string]any{"public-astra": "gpt-6-astra"},
		}}
	}
	official := newAccount("https://api.openai.com/v1")
	custom := newAccount("https://relay.example/v1")
	bridge := newAccount("https://bridge.example/v1")
	bridge.Extra = map[string]any{"openai_responses_supported": false}
	for _, tt := range []struct {
		name     string
		accounts []svc_contracts.Account
		search   bool
	}{
		{"official fallback", []svc_contracts.Account{official}, true},
		{"custom host has no guessed capability", []svc_contracts.Account{custom}, false},
		{"missing peer capability", []svc_contracts.Account{official, custom}, false},
		{"implemented chat bridge", []svc_contracts.Account{bridge}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body, err := svc_gateway.BuildCodexModelsManifestForAccounts(svc_contracts.PlatformOpenAI, []string{"public-astra"}, tt.accounts, nil, nil, true)
			require.NoError(t, err)
			model := decodeCodexManifestModels(t, body)[0]
			require.Equal(t, "public-astra", model["slug"])
			require.Equal(t, tt.search, model["supports_search_tool"])
			require.Equal(t, false, model["use_responses_lite"])
			if tt.name == "official fallback" {
				require.Equal(t, "freeform", model["apply_patch_tool_type"])
				require.Equal(t, "3000", model["comp_hash"])
			}
		})
	}
	custom.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{Models: map[string]svc_contracts.UpstreamModelMetadata{
		"gpt-6-astra": {CodexToolCapabilities: map[string]json.RawMessage{
			"supports_search_tool": json.RawMessage("true"), "apply_patch_tool_type": json.RawMessage("null"),
			"comp_hash": json.RawMessage(`"3000"`), "tool_mode": json.RawMessage("null"), "use_responses_lite": json.RawMessage("false"),
		}},
	}})
	body, err := svc_gateway.BuildCodexModelsManifestForAccounts(svc_contracts.PlatformOpenAI, []string{"public-astra"}, []svc_contracts.Account{official, custom}, nil, nil, true)
	require.NoError(t, err)
	model := decodeCodexManifestModels(t, body)[0]
	require.Equal(t, true, model["supports_search_tool"])
	require.Nil(t, model["apply_patch_tool_type"], "conflicting tool protocols must not be advertised")
	require.Equal(t, "3000", model["comp_hash"])
}

func TestCodexToolCapabilitiesNeverAdvertiseNullServiceTiers(t *testing.T) {
	newAccount := func(id int64, tiers string) svc_contracts.Account {
		account := svc_contracts.Account{ID: id, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{
			"base_url": "https://relay.example/v1", "model_mapping": map[string]any{"gpt-6-sol": "gpt-6-sol"},
		}}
		if tiers != "" {
			account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{Models: map[string]svc_contracts.UpstreamModelMetadata{
				"gpt-6-sol": {CodexToolCapabilities: map[string]json.RawMessage{"service_tiers": json.RawMessage(tiers)}},
			}})
		}
		return account
	}
	for _, tt := range []struct {
		name     string
		accounts []svc_contracts.Account
	}{
		{"conflicting peer tiers", []svc_contracts.Account{newAccount(1, `[{"id":"priority"}]`), newAccount(2, `[]`)}},
		{"undeclared peer tiers", []svc_contracts.Account{newAccount(1, `[{"id":"priority"}]`), newAccount(2, "")}},
		{"explicit null tiers", []svc_contracts.Account{newAccount(1, "null")}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body, err := svc_gateway.BuildCodexModelsManifestForAccounts(svc_contracts.PlatformOpenAI, []string{"gpt-6-sol"}, tt.accounts, nil, nil, true)
			require.NoError(t, err)
			model := decodeCodexManifestModels(t, body)[0]
			require.Equal(t, []any{}, model["service_tiers"])
		})
	}

	merged := svc_gateway.IntersectUpstreamModelMetadata("gpt-6-sol", []svc_contracts.UpstreamModelMetadata{
		{CodexToolCapabilities: map[string]json.RawMessage{"service_tiers": json.RawMessage(`[{"id":"priority"}]`)}},
		{CodexToolCapabilities: map[string]json.RawMessage{"service_tiers": json.RawMessage(`[]`)}},
	})
	require.JSONEq(t, `[]`, string(merged.CodexToolCapabilities["service_tiers"]))
}

func TestAstraCodexToolCapabilitiesPreserveLiveNullAndFalse(t *testing.T) {
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"base_url": "https://api.openai.com/v1"}}
	account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{Models: map[string]svc_contracts.UpstreamModelMetadata{
		"gpt-6-astra": {CodexToolCapabilities: map[string]json.RawMessage{
			"supports_search_tool": json.RawMessage("true"), "apply_patch_tool_type": json.RawMessage(`"freeform"`),
			"comp_hash": json.RawMessage(`"3000"`), "tool_mode": json.RawMessage(`"code_mode_only"`),
		}},
	}})
	for _, source := range []string{
		`{"models":[{"slug":"gpt-6-astra","supports_search_tool":false,"apply_patch_tool_type":null,"tool_mode":null}]}`,
		`{"data":[{"id":"gpt-6-astra","supports_search_tool":false,"apply_patch_tool_type":null,"tool_mode":null}]}`,
	} {
		converted := svc_gateway.ConvertOpenAIModelListToCodexManifestForAccount([]byte(source), account)
		body, err := svc_gateway.ApplySyncedAPIKeyCodexModelMetadata(converted, account, source[2:6] == "data")
		require.NoError(t, err)
		body, err = svc_gateway.CompleteAPIKeyCodexModelsManifestMetadata(body, true, account)
		require.NoError(t, err)
		model := decodeCodexManifestModels(t, body)[0]
		require.Equal(t, false, model["supports_search_tool"])
		require.Nil(t, model["apply_patch_tool_type"])
		require.Nil(t, model["tool_mode"])
		require.Equal(t, "3000", model["comp_hash"])
	}
	fields := make(map[string]json.RawMessage)
	svc_contracts.ApplyCodexToolCapabilities(fields, map[string]json.RawMessage{
		"supports_search_tool": json.RawMessage(`"true"`), "comp_hash": json.RawMessage(`{"unexpected":true}`),
		"model_messages": json.RawMessage(`"do not persist prompts"`),
	}, true)
	require.Empty(t, fields)
}

// Scenario: mixed groups prefer capability metadata synced for the routed account.
func TestBuildCodexModelsManifestForGroupUsesSyncedAccountMetadata(t *testing.T) {
	t.Parallel()

	const groupID int64 = 735
	account := svc_contracts.Account{
		ID:       25,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url":      "https://opencode.ai/zen/v1",
			"model_mapping": map[string]any{"x-preview-f-free": "x-preview-f-free"},
		},
		Extra: map[string]any{
			svc_contracts.UpstreamModelMetadataExtraKey: map[string]any{
				"source": "models.dev",
				"models": map[string]any{
					"x-preview-f-free": map[string]any{
						"id":                         "x-preview-f-free",
						"display_name":               "Ox Alpha Free (Unlimited)",
						"description":                "Stealth reasoning model",
						"reasoning":                  true,
						"supported_reasoning_levels": []any{"low", "high", "max"},
						"input_modalities":           []any{"text", "image"},
						"context_window":             float64(1_000_000),
						"max_output_tokens":          float64(131_072),
					},
				},
			},
		},
	}
	svc := &svc_gateway.GatewayService{InternalAccountRepo: codexModelsVisibilityAccountRepo{byGroup: map[int64][]svc_contracts.Account{
		groupID: {account},
	}}}

	body, err := svc.BuildCodexModelsManifestForGroup(
		context.Background(),
		&svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformComposite},
		"",
		[]string{"x-preview-f-free"},
	)
	require.NoError(t, err)

	models := decodeCodexManifestModels(t, body)
	require.Len(t, models, 1)
	require.Equal(t, "Ox Alpha Free (Unlimited)", models[0]["display_name"])
	require.Equal(t, "low", models[0]["default_reasoning_level"])
	require.Equal(t, []string{"low", "high", "max"}, effortsFromManifestModel(t, models[0]))
	require.Equal(t, []any{"text", "image"}, models[0]["input_modalities"])
	require.EqualValues(t, 1_000_000, models[0]["context_window"])
}

type openCodeGoCodexCatalogRepo struct {
	svc_contracts.AccountRepository
	groupID   int64
	accounts  []svc_contracts.Account
	platforms []string
}

func (r *openCodeGoCodexCatalogRepo) ListSchedulableByGroupID(_ context.Context, _ int64) ([]svc_contracts.Account, error) {
	return nil, nil
}

func (r *openCodeGoCodexCatalogRepo) ListModelAvailabilityCandidates(_ context.Context, groupID *int64, platforms []string, _ bool) ([]svc_contracts.Account, error) {
	r.platforms = append([]string(nil), platforms...)
	if groupID == nil || *groupID != r.groupID {
		return nil, nil
	}
	for _, platform := range platforms {
		if platform == svc_contracts.PlatformOpenCodeGo {
			return append([]svc_contracts.Account(nil), r.accounts...), nil
		}
	}
	return nil, nil
}

// Scenario: OpenCode Go accounts contribute synced capabilities to a Composite
// manifest only when they are selected by the catalog candidate query.
func TestBuildCodexModelsManifestForGroupMergesOpenCodeGoSyncedMetadata(t *testing.T) {
	t.Parallel()

	const groupID int64 = 742
	const publicModel = "oc/muse-spark-1.3-contributor"
	const upstreamModel = "muse-spark-1.3-contributor"

	reasoning := true
	account := svc_contracts.Account{
		ID:       43,
		Platform: svc_contracts.PlatformOpenCodeGo,
		Type:     svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url":      "https://opencode.ai/zen/go/v1",
			"model_mapping": map[string]any{publicModel: upstreamModel},
		},
	}
	account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{Models: map[string]svc_contracts.UpstreamModelMetadata{
		upstreamModel: {
			ID:                       upstreamModel,
			Reasoning:                &reasoning,
			DefaultReasoningLevel:    "medium",
			SupportedReasoningLevels: []string{"minimal", "low", "medium", "high", "xhigh"},
			InputModalities:          []string{"text", "image"},
			ContextWindow:            1_048_576,
		},
	}})
	repo := &openCodeGoCodexCatalogRepo{groupID: groupID, accounts: []svc_contracts.Account{account}}
	svc := &svc_gateway.GatewayService{InternalAccountRepo: repo}

	body, err := svc.BuildCodexModelsManifestForGroup(
		context.Background(),
		&svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformComposite},
		"",
		[]string{publicModel},
	)
	require.NoError(t, err)
	require.Contains(t, repo.platforms, svc_contracts.PlatformOpenCodeGo)

	models := decodeCodexManifestModels(t, body)
	require.Len(t, models, 1)
	require.Equal(t, []any{"text", "image"}, models[0]["input_modalities"])
	require.Equal(t, "medium", models[0]["default_reasoning_level"])
	require.Equal(t, []string{"minimal", "low", "medium", "high", "xhigh"}, effortsFromManifestModel(t, models[0]))
	require.EqualValues(t, 1_048_576, models[0]["context_window"])
}

// Scenario: an explicitly non-reasoning model remains directly selectable in Codex.
func TestBuildCodexModelsManifestForGroupUsesNoneForExplicitNonReasoningMetadata(t *testing.T) {
	t.Parallel()

	const groupID int64 = 737
	reasoning := false
	account := svc_contracts.Account{
		ID: 28, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url":      "https://provider.example/v1",
			"model_mapping": map[string]any{"company-coding-model": "company-coding-model"},
		},
	}
	account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{Models: map[string]svc_contracts.UpstreamModelMetadata{
		"company-coding-model": {
			ID: "company-coding-model", Reasoning: &reasoning,
			InputModalities: []string{"text"}, ContextWindow: 64_000,
		},
	}})
	svc := &svc_gateway.GatewayService{InternalAccountRepo: codexModelsVisibilityAccountRepo{byGroup: map[int64][]svc_contracts.Account{
		groupID: {account},
	}}}

	body, err := svc.BuildCodexModelsManifestForGroup(
		context.Background(), &svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformComposite}, "", []string{"company-coding-model"},
	)
	require.NoError(t, err)
	models := decodeCodexManifestModels(t, body)
	require.Len(t, models, 1)
	require.Equal(t, "none", models[0]["default_reasoning_level"])
	require.Equal(t, []string{"none"}, effortsFromManifestModel(t, models[0]))
}

func TestBuildCodexModelsManifestForGroupAdvertisesSearchOnlyForChatBridgeRoutes(t *testing.T) {
	t.Parallel()

	newAccount := func(id int64, nativeResponses bool) svc_contracts.Account {
		return svc_contracts.Account{
			ID: id, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
			Credentials: map[string]any{
				"base_url":      "https://provider.example/v1",
				"model_mapping": map[string]any{"company-coding-model": "company-coding-model"},
			},
			Extra: map[string]any{"openai_responses_supported": nativeResponses},
		}
	}

	for _, tc := range []struct {
		name     string
		accounts []svc_contracts.Account
		want     bool
	}{
		{name: "chat bridge", accounts: []svc_contracts.Account{newAccount(80, false)}, want: true},
		{name: "native responses", accounts: []svc_contracts.Account{newAccount(81, true)}, want: false},
		{name: "mixed routes", accounts: []svc_contracts.Account{newAccount(82, false), newAccount(83, true)}, want: false},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			body, err := svc_gateway.BuildCodexModelsManifestForAccounts(
				svc_contracts.PlatformOpenAI, []string{"company-coding-model"}, tc.accounts, nil, nil, true,
			)
			require.NoError(t, err)
			models := decodeCodexManifestModels(t, body)
			require.Len(t, models, 1)
			require.Equal(t, tc.want, models[0]["supports_search_tool"])
		})
	}
}

func TestCompleteAPIKeyCodexManifestSearchCapabilityPreservesUpstreamAndFailsClosed(t *testing.T) {
	t.Parallel()

	nativeAccount := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url": "https://provider.example/v1",
		},
		Extra: map[string]any{"openai_responses_supported": true},
	}
	body, err := svc_gateway.CompleteAPIKeyCodexModelsManifestMetadata([]byte(`{"models":[
		{"slug":"explicit","supports_search_tool":true},
		{"slug":"missing"}
	]}`), true, nativeAccount)
	require.NoError(t, err)
	models := decodeCodexManifestModels(t, body)
	require.Equal(t, true, models[0]["supports_search_tool"])
	require.Equal(t, false, models[1]["supports_search_tool"])

	chatAccount := &svc_contracts.Account{
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url": "https://provider.example/v1",
		},
		Extra: map[string]any{"openai_responses_supported": false},
	}
	body, err = svc_gateway.CompleteAPIKeyCodexModelsManifestMetadata(
		[]byte(`{"models":[
			{"slug":"explicit-disabled","supports_search_tool":false},
			{"slug":"generated"}
		]}`), true, chatAccount,
	)
	require.NoError(t, err)
	models = decodeCodexManifestModels(t, body)
	require.Equal(t, false, models[0]["supports_search_tool"])
	require.Equal(t, true, models[1]["supports_search_tool"])
}

// Scenario: multiple schedulable accounts advertise only their shared capabilities.
func TestBuildCodexModelsManifestForGroupIntersectsSyncedAccountMetadata(t *testing.T) {
	t.Parallel()

	const groupID int64 = 736
	reasoning := true
	newAccount := func(id int64, levels, modalities []string, contextWindow int64) svc_contracts.Account {
		account := svc_contracts.Account{
			ID: id, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
			Credentials: map[string]any{
				"base_url":      "https://provider.example/v1",
				"model_mapping": map[string]any{"shared-model": "shared-model"},
			},
		}
		account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{Models: map[string]svc_contracts.UpstreamModelMetadata{
			"shared-model": {
				ID: "shared-model", Reasoning: &reasoning,
				SupportedReasoningLevels: levels,
				InputModalities:          modalities,
				ContextWindow:            contextWindow,
			},
		}})
		return account
	}
	svc := &svc_gateway.GatewayService{InternalAccountRepo: codexModelsVisibilityAccountRepo{byGroup: map[int64][]svc_contracts.Account{
		groupID: {
			newAccount(26, []string{"low", "high"}, []string{"text", "image"}, 256_000),
			newAccount(27, []string{"high", "max"}, []string{"text"}, 128_000),
		},
	}}}

	body, err := svc.BuildCodexModelsManifestForGroup(
		context.Background(), &svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformComposite}, "", []string{"shared-model"},
	)
	require.NoError(t, err)
	models := decodeCodexManifestModels(t, body)
	require.Len(t, models, 1)
	require.Equal(t, []string{"high"}, effortsFromManifestModel(t, models[0]))
	require.Equal(t, "high", models[0]["default_reasoning_level"])
	require.Equal(t, []any{"text"}, models[0]["input_modalities"])
	require.EqualValues(t, 128_000, models[0]["context_window"])
}

// Scenario: the same public alias may target different models on one platform when complete snapshots can be intersected.
func TestBuildCodexModelsManifestForGroupIntersectsDifferentMappedTargetsWithoutLeakingAlias(t *testing.T) {
	t.Parallel()

	const groupID int64 = 739
	reasoning := true
	newAccount := func(id int64, target, displayName, description string, levels, modalities []string, contextWindow int64) svc_contracts.Account {
		account := svc_contracts.Account{
			ID: id, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
			Credentials: map[string]any{
				"base_url":      "https://provider.example/v1",
				"model_mapping": map[string]any{"my-coder": target},
			},
		}
		account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{Models: map[string]svc_contracts.UpstreamModelMetadata{
			target: {
				ID: target, DisplayName: displayName, Description: description, Reasoning: &reasoning,
				SupportedReasoningLevels: levels,
				InputModalities:          modalities,
				ContextWindow:            contextWindow,
			},
		}})
		return account
	}
	openAIAccount := newAccount(
		31,
		"gpt-5.6-sol",
		"GPT-5.6 Sol",
		"OpenAI upstream model",
		[]string{"low", "medium", "high", "xhigh"},
		[]string{"text", "image"},
		272_000,
	)
	arkAccount := newAccount(
		32,
		"glm-5.3",
		"GLM 5.3",
		"Ark upstream model",
		[]string{"low", "medium", "high"},
		[]string{"text"},
		1_000_000,
	)

	for _, accounts := range [][]svc_contracts.Account{{openAIAccount, arkAccount}, {arkAccount, openAIAccount}} {
		svc := &svc_gateway.GatewayService{InternalAccountRepo: codexModelsVisibilityAccountRepo{byGroup: map[int64][]svc_contracts.Account{
			groupID: accounts,
		}}}
		body, err := svc.BuildCodexModelsManifestForGroup(
			context.Background(), &svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformOpenAI}, "", []string{"my-coder"},
		)
		require.NoError(t, err)
		models := decodeCodexManifestModels(t, body)
		require.Len(t, models, 1)
		require.Equal(t, "my-coder", models[0]["slug"])
		require.Equal(t, "my-coder", models[0]["display_name"])
		require.Equal(t, "Custom model routed through Sub2API.", models[0]["description"])
		require.Equal(t, []string{"low", "medium", "high"}, effortsFromManifestModel(t, models[0]))
		require.Equal(t, []any{"text"}, models[0]["input_modalities"])
		require.EqualValues(t, 272_000, models[0]["context_window"])
	}
}

// Scenario: accounts that leave the current scheduling pool only because of
// transient state still participate in capability intersection.
func TestBuildCodexModelsManifestForGroupIntersectsTransientlyUnschedulableMappedAccounts(t *testing.T) {
	t.Parallel()

	const groupID int64 = 741
	schedulable := newCodexCatalogMappedAccount(
		41,
		"gpt-5.6-sol",
		"GPT-5.6 Sol",
		[]string{"low", "medium", "high", "xhigh"},
		[]string{"text", "image"},
		1_000_000,
		true,
		nil,
	)
	transientlyUnschedulable := newCodexCatalogMappedAccount(
		42,
		"glm-5.3",
		"GLM 5.3",
		[]string{"low", "medium", "high"},
		[]string{"text"},
		272_000,
		true,
		map[string]any{"exclusive-model": "exclusive-upstream"},
	)
	svc := &svc_gateway.GatewayService{InternalAccountRepo: splitCodexModelsAccountRepo{
		schedulable: map[int64][]svc_contracts.Account{groupID: {schedulable}},
		catalog:     map[int64][]svc_contracts.Account{groupID: {schedulable, transientlyUnschedulable}},
	}}

	body, err := svc.BuildCodexModelsManifestForGroup(
		context.Background(), &svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformOpenAI}, "", []string{"my-coder"},
	)
	require.NoError(t, err)
	models := decodeCodexManifestModels(t, body)
	require.Len(t, models, 1)
	require.Equal(t, "my-coder", models[0]["slug"])
	require.Equal(t, "my-coder", models[0]["display_name"])
	require.Equal(t, []string{"low", "medium", "high"}, effortsFromManifestModel(t, models[0]))
	require.Equal(t, []any{"text"}, models[0]["input_modalities"])
	require.EqualValues(t, 272_000, models[0]["context_window"])
}

// Scenario: a persistently disabled account cannot narrow the advertised contract.
func TestBuildCodexModelsManifestForGroupIgnoresPersistentlyDisabledMappedAccounts(t *testing.T) {
	t.Parallel()

	const groupID int64 = 742
	remaining := newCodexCatalogMappedAccount(
		41,
		"gpt-5.6-sol",
		"GPT-5.6 Sol",
		[]string{"low", "medium", "high", "xhigh"},
		[]string{"text", "image"},
		1_000_000,
		true,
		nil,
	)
	disabled := newCodexCatalogMappedAccount(
		42,
		"glm-5.3",
		"GLM 5.3",
		[]string{"low", "medium", "high"},
		[]string{"text"},
		272_000,
		false,
		nil,
	)
	svc := &svc_gateway.GatewayService{InternalAccountRepo: splitCodexModelsAccountRepo{
		schedulable: map[int64][]svc_contracts.Account{groupID: {remaining}},
		catalog:     map[int64][]svc_contracts.Account{groupID: {remaining}},
		all:         map[int64][]svc_contracts.Account{groupID: {remaining, disabled}},
	}}

	body, err := svc.BuildCodexModelsManifestForGroup(
		context.Background(), &svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformOpenAI}, "", []string{"my-coder"},
	)
	require.NoError(t, err)
	models := decodeCodexManifestModels(t, body)
	require.Len(t, models, 1)
	require.Equal(t, []any{"text", "image"}, models[0]["input_modalities"])
	require.EqualValues(t, 1_000_000, models[0]["context_window"])
}

func TestBuildCodexModelsManifestForGroupFallsBackToSchedulableWhenAvailabilityLookupFails(t *testing.T) {
	t.Parallel()

	const groupID int64 = 743
	repo := &countingCodexModelsAccountRepo{
		accounts: []svc_contracts.Account{newCodexCatalogMappedAccount(
			41,
			"gpt-5.6-sol",
			"GPT-5.6 Sol",
			[]string{"low", "medium", "high", "xhigh"},
			[]string{"text", "image"},
			1_000_000,
			true,
			nil,
		)},
		availabilityErr: errors.New("group listing unavailable"),
	}
	svc := &svc_gateway.GatewayService{InternalAccountRepo: repo}

	body, err := svc.BuildCodexModelsManifestForGroup(
		context.Background(), &svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformOpenAI}, "", []string{"my-coder"},
	)
	require.NoError(t, err)
	require.Equal(t, int32(1), repo.calls.Load())
	models := decodeCodexManifestModels(t, body)
	require.Len(t, models, 1)
	require.Equal(t, []any{"text", "image"}, models[0]["input_modalities"])
	require.EqualValues(t, 1_000_000, models[0]["context_window"])
}

// Scenario: a Composite alias claimed across platforms remains ambiguous and fails closed.
func TestBuildCodexModelsManifestForGroupKeepsCrossPlatformAliasAmbiguityClosed(t *testing.T) {
	t.Parallel()

	const groupID int64 = 740
	reasoning := true
	newAccount := func(id int64, platform, target string) svc_contracts.Account {
		account := svc_contracts.Account{
			ID: id, Platform: platform, Type: svc_contracts.AccountTypeAPIKey,
			Credentials: map[string]any{"model_mapping": map[string]any{"shared-alias": target}},
		}
		account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{Models: map[string]svc_contracts.UpstreamModelMetadata{
			target: {
				ID: target, DisplayName: target, Reasoning: &reasoning,
				SupportedReasoningLevels: []string{"low", "high"},
				InputModalities:          []string{"text", "image"},
				ContextWindow:            128_000,
			},
		}})
		return account
	}
	svc := &svc_gateway.GatewayService{InternalAccountRepo: codexModelsVisibilityAccountRepo{byGroup: map[int64][]svc_contracts.Account{
		groupID: {
			newAccount(33, svc_contracts.PlatformOpenAI, "gpt-5.6-sol"),
			newAccount(34, svc_contracts.PlatformGrok, "grok-4.6"),
		},
	}}}

	body, err := svc.BuildCodexModelsManifestForGroup(
		context.Background(), &svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformComposite}, "", []string{"shared-alias"},
	)
	require.NoError(t, err)
	models := decodeCodexManifestModels(t, body)
	require.Len(t, models, 1)
	require.Equal(t, "shared-alias", models[0]["display_name"])
	require.Empty(t, effortsFromManifestModel(t, models[0]))
	require.Equal(t, []any{"text"}, models[0]["input_modalities"])
}

func TestBuildCodexModelsManifestForGroupDoesNotAdvertiseNoneWhenAccountReasoningConflicts(t *testing.T) {
	t.Parallel()

	const groupID int64 = 738
	reasoning := true
	noReasoning := false
	newAccount := func(id int64, metadata svc_contracts.UpstreamModelMetadata) svc_contracts.Account {
		account := svc_contracts.Account{
			ID: id, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey,
			Credentials: map[string]any{
				"base_url":      "https://provider.example/v1",
				"model_mapping": map[string]any{"shared-model": "shared-model"},
			},
		}
		account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{Models: map[string]svc_contracts.UpstreamModelMetadata{
			"shared-model": metadata,
		}})
		return account
	}
	svc := &svc_gateway.GatewayService{InternalAccountRepo: codexModelsVisibilityAccountRepo{byGroup: map[int64][]svc_contracts.Account{
		groupID: {
			newAccount(29, svc_contracts.UpstreamModelMetadata{
				ID: "shared-model", Reasoning: &reasoning,
				SupportedReasoningLevels: []string{"low", "high"},
				InputModalities:          []string{"text"}, ContextWindow: 128_000,
			}),
			newAccount(30, svc_contracts.UpstreamModelMetadata{
				ID: "shared-model", Reasoning: &noReasoning,
				InputModalities: []string{"text"}, ContextWindow: 128_000,
			}),
		},
	}}}

	body, err := svc.BuildCodexModelsManifestForGroup(
		context.Background(), &svc_contracts.Group{ID: groupID, Platform: svc_contracts.PlatformComposite}, "", []string{"shared-model"},
	)
	require.NoError(t, err)
	models := decodeCodexManifestModels(t, body)
	require.Len(t, models, 1)
	_, hasDefault := models[0]["default_reasoning_level"]
	require.False(t, hasDefault)
	require.Empty(t, models[0]["supported_reasoning_levels"])
}

func TestAstraCodexToolCapabilitiesFollowAPIKeyAlias(t *testing.T) {
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{
		"base_url": "https://relay.example/v1", "model_mapping": map[string]any{"my-astra": "gpt-6-astra"},
	}}
	account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{Models: map[string]svc_contracts.UpstreamModelMetadata{
		"gpt-6-astra": {CodexToolCapabilities: map[string]json.RawMessage{
			"supports_search_tool": json.RawMessage("true"), "apply_patch_tool_type": json.RawMessage(`"freeform"`),
			"use_responses_lite": json.RawMessage("false"),
		}},
	}})
	for _, source := range []string{`{"data":[{"id":"my-astra"}]}`, `{"models":[{"slug":"my-astra"}]}`} {
		converted := svc_gateway.ConvertOpenAIModelListToCodexManifestForAccount([]byte(source), account)
		body, err := svc_gateway.CompleteAPIKeyCodexModelsManifestMetadata(converted, true, account)
		require.NoError(t, err)
		models := decodeCodexManifestModels(t, body)
		require.Len(t, models, 1)
		model := models[0]
		require.Equal(t, "my-astra", model["slug"])
		require.Equal(t, "my-astra", model["display_name"])
		require.Equal(t, true, model["supports_search_tool"])
		require.Equal(t, "freeform", model["apply_patch_tool_type"])
		require.Equal(t, false, model["use_responses_lite"])
	}
}

func TestAstraCodexToolCapabilitiesKeepAPIKeyResponsesLiteGuard(t *testing.T) {
	account := svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{
		"base_url": "https://relay.example/v1", "model_mapping": map[string]any{"my-astra": "gpt-6-astra"},
	}}
	account.SetUpstreamModelMetadataSnapshot(svc_accounttest.UpstreamModelMetadataSnapshot{Models: map[string]svc_contracts.UpstreamModelMetadata{
		"gpt-6-astra": {CodexToolCapabilities: map[string]json.RawMessage{"use_responses_lite": json.RawMessage("true")}},
	}})
	body, err := svc_gateway.BuildCodexModelsManifestForAccounts(svc_contracts.PlatformOpenAI, []string{"my-astra"}, []svc_contracts.Account{account}, nil, nil, true)
	require.NoError(t, err)
	require.Equal(t, false, decodeCodexManifestModels(t, body)[0]["use_responses_lite"])
	body, err = svc_gateway.AdjustAPIKeyCodexModelsManifest([]byte(`{"models":[{"slug":"my-astra","use_responses_lite":true}]}`), &account)
	require.NoError(t, err)
	require.Equal(t, false, decodeCodexManifestModels(t, body)[0]["use_responses_lite"])
}

// Scenario: an OpenAI group keeps a failover account whose mapping points the
// shared public alias at a different upstream model. Without an explicit routing
// rule the alias target is ambiguous and capabilities must fail closed; with one,
// the operator has declared who serves the alias, so the reasoning slider and
// image input must survive.
func TestCodexAliasFailoverMappingHonorsModelRouting(t *testing.T) {
	newAccount := func(id int64, target string, priority int) svc_contracts.Account {
		return svc_contracts.Account{
			ID:       id,
			Platform: svc_contracts.PlatformOpenAI,
			Type:     svc_contracts.AccountTypeAPIKey,
			Priority: priority,
			Credentials: map[string]any{
				"base_url":      "https://relay.example/v1",
				"model_mapping": map[string]any{"gpt-6-astra": target},
			},
		}
	}
	// Account 16-alike serves the alias natively; account 1-alike is the failover
	// and can only reach a different upstream model.
	primary := newAccount(16, "gpt-6-astra", 0)
	failover := newAccount(1, "gpt-5.6-sol", 10)
	accounts := []svc_contracts.Account{primary, failover}

	// supported_reasoning_levels entries are {effort, description} objects; the
	// slider only cares about the effort names.
	manifestFieldsOf := func(t *testing.T, group *svc_contracts.Group) ([]string, any, any) {
		t.Helper()
		body, err := svc_gateway.BuildCodexModelsManifestForAccounts(
			svc_contracts.PlatformOpenAI, []string{"gpt-6-astra"}, accounts, group, nil, true,
		)
		require.NoError(t, err)
		models := decodeCodexManifestModels(t, body)
		require.Len(t, models, 1)
		model := models[0]
		require.Equal(t, "gpt-6-astra", model["slug"])
		var efforts []string
		levels, _ := model["supported_reasoning_levels"].([]any)
		for _, level := range levels {
			entry, ok := level.(map[string]any)
			require.True(t, ok, "reasoning level entry must be an object")
			effort, ok := entry["effort"].(string)
			require.True(t, ok, "reasoning level entry must carry an effort name")
			efforts = append(efforts, effort)
		}
		return efforts, model["default_reasoning_level"], model["input_modalities"]
	}

	t.Run("no routing rule still fails closed", func(t *testing.T) {
		levels, def, modalities := manifestFieldsOf(t, nil)
		require.Empty(t, levels, "ambiguous alias target must not advertise reasoning levels")
		require.Nil(t, def)
		require.Equal(t, []any{"text", "image"}, modalities,
			"image input is resolved per-account independently of routing rules")
	})

	t.Run("routing rule resolves the alias", func(t *testing.T) {
		group := &svc_contracts.Group{
			ID:                  2,
			Platform:            svc_contracts.PlatformOpenAI,
			ModelRoutingEnabled: true,
			ModelRouting:        map[string][]int64{"gpt-6-astra": {16, 1}},
		}
		levels, def, modalities := manifestFieldsOf(t, group)
		require.Equal(t,
			[]string{"low", "medium", "high", "xhigh", "max", "ultra"},
			levels,
			"routed alias must keep a movable reasoning slider",
		)
		require.Equal(t, "medium", def)
		require.Contains(t, modalities, "image")
	})

	t.Run("routing disabled falls back to failing closed", func(t *testing.T) {
		group := &svc_contracts.Group{
			ID:                  2,
			Platform:            svc_contracts.PlatformOpenAI,
			ModelRoutingEnabled: false,
			ModelRouting:        map[string][]int64{"gpt-6-astra": {16, 1}},
		}
		levels, _, _ := manifestFieldsOf(t, group)
		require.Empty(t, levels, "a disabled routing rule must not resolve the alias")
	})

	t.Run("routing rule for another alias does not leak", func(t *testing.T) {
		group := &svc_contracts.Group{
			ID:                  2,
			Platform:            svc_contracts.PlatformOpenAI,
			ModelRoutingEnabled: true,
			ModelRouting:        map[string][]int64{"gpt-5.6-sol": {1}},
		}
		levels, _, _ := manifestFieldsOf(t, group)
		require.Empty(t, levels, "unrelated routing rules must not resolve this alias")
	})
}
