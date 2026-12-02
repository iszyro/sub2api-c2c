package gateway_test

import (
	context "context"
	json "encoding/json"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_accountusage "github.com/Wei-Shaw/sub2api/internal/service/accountusage"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	io "io"
	http "net/http"
	strings "strings"
	testing "testing"
)

func TestGPT55RetirementModelSupport(t *testing.T) {
	for _, typ := range []string{svc_contracts.AccountTypeOAuth, svc_contracts.AccountTypeSetupToken, svc_contracts.AccountTypeAPIKey} {
		for _, passthrough := range []bool{false, true} {
			t.Run(typ+"/passthrough="+map[bool]string{true: "true", false: "false"}[passthrough], func(t *testing.T) {
				account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: typ, Extra: map[string]any{"openai_passthrough": passthrough}}
				for _, model := range []string{"gpt-5.5", "openai/gpt-5.5-high", "gpt-5.5-2026-04-23", "GPT_5.5", "gpt-5.5-openai-compact"} {
					require.Equal(t, typ == svc_contracts.AccountTypeAPIKey, account.IsModelSupported(model), model)
				}
				require.True(t, account.IsModelSupported("gpt-6.1-sol"))
			})
		}
	}
	for _, mapping := range []map[string]any{
		{"legacy": "gpt-5.5"}, {"legacy*": "gpt-5.5"},
	} {
		account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"model_mapping": mapping}}
		require.False(t, account.IsModelSupported("legacy"))
	}
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"model_mapping": map[string]any{"gpt-5.5": "gpt-6.1-sol"}}}
	require.True(t, account.IsModelSupported("gpt-5.5"), "explicit administrator replacement remains authoritative")
	account.Type = svc_contracts.AccountTypeAPIKey
	require.True(t, account.IsModelSupported("gpt-5.5"))
	parent := int64(3)
	shadow := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, ParentAccountID: &parent}
	require.False(t, shadow.IsModelSupported("gpt-5.5"))
	require.False(t, svc_contracts.IsRetiredOpenAISubscriptionModel(&svc_contracts.Account{Platform: svc_contracts.PlatformAnthropic, Type: svc_contracts.AccountTypeOAuth}, "gpt-5.5"))
	require.False(t, svc_contracts.IsRetiredOpenAISubscriptionModel(account, "gpt-5.50"))
}

func TestGPT55RetirementCatalogs(t *testing.T) {
	oauth := svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	api := svc_contracts.Account{ID: 2, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	group := &svc_contracts.Group{ID: 1, Platform: svc_contracts.PlatformOpenAI}
	for _, tc := range []struct {
		name      string
		accounts  []svc_contracts.Account
		wantGPT55 bool
	}{
		{"oauth", []svc_contracts.Account{oauth}, false}, {"api", []svc_contracts.Account{api}, true}, {"mixed", []svc_contracts.Account{oauth, api}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := codexModelsVisibilityAccountRepo{byGroup: map[int64][]svc_contracts.Account{1: tc.accounts}}
			gateway := &svc_gateway.GatewayService{InternalAccountRepo: repo}
			models := gateway.GetAvailableModels(context.Background(), &group.ID, svc_contracts.PlatformOpenAI)
			if models != nil {
				require.Equal(t, tc.wantGPT55, containsModelID(models, "gpt-5.5"))
			}
			body, err := svc_gateway.BuildCodexModelsManifestForAccounts(svc_contracts.PlatformOpenAI, []string{"gpt-5.5", "gpt-6.1-sol"}, tc.accounts, group, nil, true)
			require.NoError(t, err)
			require.Equal(t, tc.wantGPT55, containsManifestModel(body, "gpt-5.5"))
			// A stale/pinned upstream body must be filtered before evaluating its old ETag.
			original := []byte(`{"models":[{"slug":"gpt-5.5","unknown":1},{"slug":"gpt-6.1-sol","unknown":2}],"unknown_top":3}`)
			etag := svc_gateway.CodexModelsManifestETag(original)
			manifest := &svc_contracts.OpenAIModelsResponse{Body: original, ETag: etag}
			service := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: repo}
			require.NoError(t, service.MergeGroupConfiguredCodexModels(context.Background(), group, manifest, etag))
			if !tc.wantGPT55 {
				require.False(t, manifest.NotModified)
				require.NotEqual(t, etag, manifest.ETag)
				require.False(t, containsManifestModel(manifest.Body, "gpt-5.5"))
				require.Equal(t, int64(3), gjson.GetBytes(manifest.Body, "unknown_top").Int())
				require.Equal(t, int64(2), gjson.GetBytes(manifest.Body, "models.0.unknown").Int())
			}
		})
	}
	// All configured entries retired: plain discovery must remain an authoritative empty list.
	oauth.Credentials = map[string]any{"model_mapping": map[string]any{"gpt-5.5": "gpt-5.5"}}
	repo := codexModelsVisibilityAccountRepo{byGroup: map[int64][]svc_contracts.Account{1: {oauth}}}
	models := (&svc_gateway.GatewayService{InternalAccountRepo: repo}).GetAvailableModels(context.Background(), &group.ID, svc_contracts.PlatformOpenAI)
	require.NotNil(t, models)
	require.Empty(t, models)
}

func containsModelID(models []string, id string) bool {
	for _, model := range models {
		if model == id {
			return true
		}
	}
	return false
}

func containsManifestModel(body []byte, id string) bool {
	for _, m := range gjson.GetBytes(body, "models").Array() {
		if m.Get("slug").String() == id {
			return true
		}
	}
	return false
}

func TestGPT55RetirementAccountProjection(t *testing.T) {
	body := []byte(`{"object":"list","data":[{"id":"gpt-5.5"},{"id":"gpt-6.1-sol","unknown":true}],"unknown_top":true}`)
	for _, typ := range []string{svc_contracts.AccountTypeOAuth, svc_contracts.AccountTypeAPIKey} {
		account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: typ}
		got, err := svc_contracts.ProjectAccountModelsBody(body, account, nil, false)
		require.NoError(t, err)
		require.Equal(t, typ == svc_contracts.AccountTypeAPIKey, strings.Contains(string(got), "gpt-5.5"))
		require.True(t, gjson.GetBytes(got, "unknown_top").Bool())
		require.True(t, json.Valid(got))
	}
}

func TestGPT55RetirementProjectionUsesPublicNames(t *testing.T) {
	for _, codex := range []bool{false, true} {
		field, idField := "data", "id"
		if codex {
			field, idField = "models", "slug"
		}
		for _, tc := range []struct {
			name        string
			mapping     map[string]any
			passthrough bool
			api         bool
			want        map[string]string
		}{
			{"one-hop", map[string]any{"legacy": "gpt-5.5", "gpt-5.5": "gpt-6.1-sol"}, false, false, map[string]string{"gpt-5.5": "live"}},
			{"crossed", map[string]any{"gpt-6.1-sol": "gpt-5.5", "gpt-5.5": "gpt-6.1-sol"}, false, false, map[string]string{"gpt-5.5": "live"}},
			{"wildcard", map[string]any{"legacy*": "gpt-5.5", "gpt-5.5": "gpt-6.1-sol"}, false, false, map[string]string{"gpt-5.5": "live"}},
			{"passthrough", map[string]any{"gpt-6.1-sol": "gpt-5.5", "gpt-5.5": "gpt-6.1-sol"}, true, false, map[string]string{"gpt-6.1-sol": "live"}},
			{"api", map[string]any{"legacy": "gpt-5.5", "gpt-5.5": "gpt-6.1-sol"}, false, true, map[string]string{"legacy": "retired", "gpt-5.5": "live"}},
		} {
			t.Run(field+"/"+tc.name, func(t *testing.T) {
				account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth,
					Credentials: map[string]any{"model_mapping": tc.mapping}, Extra: map[string]any{"openai_passthrough": tc.passthrough}}
				if tc.api {
					account.Type = svc_contracts.AccountTypeAPIKey
				}
				group := &svc_contracts.Group{Platform: svc_contracts.PlatformOpenAI, ModelAllowlist: svc_contracts.GroupModelAllowlist{Enabled: true, Models: []string{"legacy", "gpt-5.5", "gpt-6.1-sol"}}}
				body, err := json.Marshal(map[string]any{field: []map[string]any{
					{idField: "gpt-5.5", "source": "retired"}, {idField: "gpt-6.1-sol", "source": "live"},
				}, "unknown_top": true})
				require.NoError(t, err)
				original := string(body)
				got, err := svc_contracts.ProjectAccountModelsBody(body, account, group, codex)
				require.NoError(t, err)
				require.Equal(t, original, string(body), "shared upstream cache must remain unchanged")
				require.True(t, gjson.GetBytes(got, "unknown_top").Bool())
				entries := gjson.GetBytes(got, field).Array()
				require.Len(t, entries, len(tc.want), string(got))
				for _, entry := range entries {
					id := entry.Get(idField).String()
					require.Contains(t, tc.want, id)
					require.Equal(t, tc.want[id], entry.Get("source").String(), "metadata must come from the one-hop upstream target")
					require.True(t, account.IsModelSupported(id), "catalog and routing must agree for %s", id)
				}
				if codex {
					response := &svc_contracts.OpenAIModelsResponse{Body: body, ETag: svc_gateway.CodexModelsManifestETag(body)}
					require.NoError(t, svc_gateway.ApplyPinnedCodexModelsMapping(response, account, group))
					require.JSONEq(t, string(got), string(response.Body))
					require.Equal(t, svc_gateway.CodexModelsManifestBodyETag(response.Body), response.ETag)
					group.ID = 1
					group.CodexModelsManifestConfig.Enabled = true
					service := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: codexModelsVisibilityAccountRepo{byGroup: map[int64][]svc_contracts.Account{1: {*account}}}}
					require.NoError(t, service.MergeGroupConfiguredCodexModels(context.Background(), group, response, svc_gateway.CodexModelsManifestETag(body)))
					require.False(t, response.NotModified, "an upstream ETag must not hide the projected catalog")
					require.Equal(t, svc_gateway.CodexModelsManifestBodyETag(response.Body), response.ETag)
					require.NoError(t, service.MergeGroupConfiguredCodexModels(context.Background(), group, response, response.ETag))
					require.True(t, response.NotModified, "the final public ETag must support conditional requests")
				}
			})
		}
	}
}

func TestGPT55RetirementCompactFallbackKeepsSelectedModel(t *testing.T) {
	for _, passthrough := range []bool{false, true} {
		account := &svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Concurrency: 1,
			Credentials: map[string]any{"access_token": "test-token"}, Extra: map[string]any{"openai_passthrough": passthrough}}
		upstream := &httpUpstreamRecorder{resp: &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"id":"compact","output":[],"usage":{"input_tokens":1,"output_tokens":1}}`))}}
		svc := &svc_gateway.OpenAIGatewayService{Cfg: &config.Config{Gateway: config.GatewayConfig{OpenAICompactModel: "gpt-5.5"}}, HttpUpstream: upstream}
		require.Empty(t, svc.ResolveOpenAICompactFallbackModel(account, "gpt-6.1-sol"))
		c := newOpenAICompactFallbackTestContext(t, "/v1/responses/compact")
		_, err := svc.Forward(context.Background(), c, account, []byte(`{"model":"gpt-6.1-sol","input":[],"instructions":"compact","stream":false}`))
		require.NoError(t, err)
		require.Equal(t, "gpt-6.1-sol", gjson.GetBytes(upstream.lastBody, "model").String())
		account.Type = svc_contracts.AccountTypeAPIKey
		require.Equal(t, "gpt-5.5", svc.ResolveOpenAICompactFallbackModel(account, "gpt-6.1-sol"))
	}
}

func TestGPT55RetirementSchedulerAndDiagnosis(t *testing.T) {
	ctx := context.Background()
	groupID := int64(1)
	oauth := svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive, Schedulable: true}
	api := svc_contracts.Account{ID: 2, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Status: svc_contracts.StatusActive, Schedulable: true}
	for _, typ := range []string{svc_contracts.AccountTypeOAuth, svc_contracts.AccountTypeSetupToken, svc_contracts.AccountTypeAPIKey} {
		account := oauth
		account.Type = typ
		scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{}
		ok, _ := scheduler.IsAccountRequestCompatibleReason(ctx, &account, svc_gateway.OpenAIAccountScheduleRequest{RequestedModel: "gpt-5.5"})
		require.Equal(t, typ == svc_contracts.AccountTypeAPIKey, ok)
		reason := svc_accountusage.OpenAICompatibleAccountEligibilityFailureReasonBeforeProfit(ctx, &account, svc_contracts.PlatformOpenAI, "gpt-5.5", false, "")
		require.Equal(t, typ == svc_contracts.AccountTypeAPIKey, reason == "")
	}
	oauth.Credentials = map[string]any{"compact_model_mapping": map[string]any{"gpt-6.1-sol": "gpt-5.5"}}
	scheduler := &svc_gateway.DefaultOpenAIAccountScheduler{}
	ok, reason := scheduler.IsAccountRequestCompatibleReason(ctx, &oauth, svc_gateway.OpenAIAccountScheduleRequest{RequestedModel: "gpt-6.1-sol", RequireCompact: true})
	require.False(t, ok)
	require.Equal(t, "model_not_supported", reason)
	svc := &svc_gateway.OpenAIGatewayService{Cfg: &config.Config{Gateway: config.GatewayConfig{OpenAICompactModel: "gpt-6.1-sol"}}}
	require.Empty(t, svc.ResolveOpenAICompactFallbackModel(&oauth, "gpt-6.1-sol"), "native compact retries must not use a retired explicit target")
	oauth.Credentials = map[string]any{"compact_model_mapping": map[string]any{"gpt-5.5": "gpt-6.1-sol"}}
	ok, _ = scheduler.IsAccountRequestCompatibleReason(ctx, &oauth, svc_gateway.OpenAIAccountScheduleRequest{RequestedModel: "gpt-5.5", RequireCompact: true})
	require.True(t, ok, "an explicit compact replacement remains usable")
	for _, accounts := range [][]svc_contracts.Account{{oauth}, {oauth, api}} {
		svc := &svc_gateway.OpenAIGatewayService{InternalAccountRepo: codexModelsVisibilityAccountRepo{byGroup: map[int64][]svc_contracts.Account{groupID: accounts}}}
		diagnosis := svc.DiagnoseModelAvailabilityForPlatform(ctx, &groupID, "gpt-5.5", svc_contracts.PlatformOpenAI)
		require.True(t, diagnosis.HasAccountsInPool)
		require.True(t, diagnosis.HasRetiredSubscriptionModel)
		require.Equal(t, len(accounts) == 2, diagnosis.HasModelSupport)
	}
}

func TestGPT55RetirementEmptyListingSource(t *testing.T) {
	// A configured alias targeting retired GPT-5.5 must not reappear in a generated catalog.
	account := svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"model_mapping": map[string]any{"legacy": "gpt-5.5"}}}
	require.Empty(t, svc_gateway.OpenAIConfiguredCodexModelIDsForGroup([]svc_contracts.Account{account}, nil))
	body, err := svc_gateway.BuildCodexModelsManifestForAccounts(svc_contracts.PlatformComposite, []string{"gpt-5.5", "gpt-6.1-sol"}, []svc_contracts.Account{account}, nil, nil, true)
	require.NoError(t, err)
	require.False(t, containsManifestModel(body, "gpt-5.5"))
}
