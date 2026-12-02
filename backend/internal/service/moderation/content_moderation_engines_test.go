package moderation_test

import (
	context "context"
	json "encoding/json"
	typesafe "github.com/Wei-Shaw/sub2api/internal/pkg/typesafe"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_moderation "github.com/Wei-Shaw/sub2api/internal/service/moderation"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	atomic "sync/atomic"
	testing "testing"
	time "time"
)

func TestContentModerationEngineProfilesPreserveLegacy(t *testing.T) {
	repo := &contentModerationTestSettingRepo{values: map[string]string{svc_contracts.SettingKeyContentModerationConfig: `{"enabled":true,"mode":"pre_block","api_key":"old-openai-key","base_url":"https://openai.example","model":"omni","thresholds":{"sexual":0.65},"auto_ban_enabled":true}`}}
	s := &svc_moderation.ContentModerationService{SettingRepo: repo}
	view, err := s.GetConfig(context.Background())
	require.NoError(t, err)
	require.Equal(t, "openai", view.Engine)
	require.Equal(t, 1, view.APIKeyCount)
	require.Equal(t, svc_moderation.ContentModerationDefaultThresholds(), view.EngineConfigs["typesafe"].Thresholds)
	engine := "typesafe"
	base := "https://typesafe.example"
	model := "jev-test"
	keys := []string{"new-typesafe-key"}
	thresholds := map[string]float64{"sexual": 0.92}
	view, err = s.UpdateConfig(context.Background(), svc_moderation.UpdateContentModerationConfigInput{Engine: &engine, BaseURL: &base, Model: &model, APIKeys: &keys, Thresholds: &thresholds})
	require.NoError(t, err)
	require.Equal(t, base, view.BaseURL)
	require.Equal(t, 0.92, view.Thresholds["sexual"])
	require.True(t, view.AutoBanEnabled)
	require.Equal(t, "pre_block", view.Mode)
	var stored svc_moderation.ContentModerationConfig
	require.NoError(t, json.Unmarshal([]byte(repo.values[svc_contracts.SettingKeyContentModerationConfig]), &stored))
	require.Equal(t, "https://openai.example", stored.BaseURL)
	require.Equal(t, []string{"old-openai-key"}, stored.APIKeys)
	require.Equal(t, keys, stored.TypeSafe.APIKeys)
	serialized, err := json.Marshal(view)
	require.NoError(t, err)
	require.NotContains(t, string(serialized), "new-typesafe-key")
	require.NotContains(t, string(serialized), "old-openai-key")
	engine = "openai"
	view, err = s.UpdateConfig(context.Background(), svc_moderation.UpdateContentModerationConfigInput{Engine: &engine})
	require.NoError(t, err)
	require.Equal(t, "omni", view.Model)
	require.Equal(t, 0.65, view.Thresholds["sexual"])
	require.Equal(t, "jev-test", view.EngineConfigs["typesafe"].Model)
	require.Equal(t, 0.92, view.EngineConfigs["typesafe"].Thresholds["sexual"])
	engine = "typesafe"
	view, err = s.UpdateConfig(context.Background(), svc_moderation.UpdateContentModerationConfigInput{Engine: &engine, EngineConfigs: map[string]svc_moderation.UpdateContentModerationEngineInput{"typesafe": {ClearAPIKey: true}}})
	require.NoError(t, err)
	require.Zero(t, view.APIKeyCount)
	require.Equal(t, 1, view.EngineConfigs["openai"].APIKeyCount)
}

func TestContentModerationEngineThresholdDefaultsAreIndependent(t *testing.T) {
	openai := svc_moderation.ModerationEngineDefaults(svc_moderation.ContentModerationEngineOpenAI)
	typeSafe := svc_moderation.ModerationEngineDefaults(svc_moderation.ContentModerationEngineTypeSafe)
	require.Equal(t, openai.Thresholds, typeSafe.Thresholds)
	typeSafe.Thresholds["sexual"] = 0.8
	require.Equal(t, 0.65, openai.Thresholds["sexual"])
	require.Equal(t, openai.Thresholds, svc_moderation.ModerationEngineDefaults(svc_moderation.ContentModerationEngineTypeSafe).Thresholds)
}

func TestContentModerationTypeSafeAllCategoriesAndImages(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		require.Equal(t, "/v1/systemone", r.URL.Path)
		var request typesafe.Request
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		require.Equal(t, "需要审核的文字", request.State)
		require.Len(t, request.Questions, 13)
		answers := map[string]any{}
		for _, category := range svc_moderation.ContentModerationCategories() {
			q, ok := request.Questions[category]
			require.True(t, ok)
			require.NotEmpty(t, q.Instructions)
			require.Equal(t, "noul", q.Type)
			answers[category] = map[string]any{"type": "noul", "noul": 0.1}
		}
		answers["sexual"] = map[string]any{"type": "noul", "noul": 0.9}
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"model": "jev-fixed", "answers": answers}))
	}))
	defer server.Close()
	cfg := svc_moderation.DefaultContentModerationConfig()
	cfg.Engine = "typesafe"
	cfg.BaseURL = server.URL
	cfg.Model = "jev-latest"
	cfg.APIKeys = []string{"test-key"}
	s := &svc_moderation.ContentModerationService{HttpClient: server.Client()}
	content := svc_moderation.ContentModerationInput{Text: "需要审核的文字", Images: []string{"https://private.invalid/image.png"}}
	result, err := s.CallModeration(context.Background(), cfg, content.ModerationInput())
	require.NoError(t, err)
	require.Equal(t, int32(1), calls.Load())
	require.Len(t, result.CategoryScores, 13)
	require.Equal(t, &svc_moderation.ContentModerationEngineMeta{Engine: "typesafe", Model: "jev-fixed", RulesVersion: svc_moderation.TypeSafeModerationRulesVersion, SkippedImages: 1}, result.EngineMeta)
	trial := svc_moderation.BuildContentModerationTestAuditResult(result, cfg.Thresholds)
	require.Equal(t, result.EngineMeta, trial.EngineMeta)
	_, err = s.CallModeration(context.Background(), cfg, svc_moderation.ContentModerationInput{Images: content.Images}.ModerationInput())
	require.ErrorContains(t, err, "no text to audit")
	require.Equal(t, int32(1), calls.Load())
}

func TestContentModerationTypeSafeFailureOpenAndKeyIsolation(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(429) }))
	defer server.Close()
	repo := &contentModerationTestRepo{}
	s := &svc_moderation.ContentModerationService{HttpClient: server.Client(), InternalRepo: repo}
	cfg := svc_moderation.DefaultContentModerationConfig()
	cfg.Engine = "typesafe"
	cfg.BaseURL = server.URL
	cfg.APIKeys = []string{"shared-key"}
	cfg.RecordNonHits = true
	decision := s.CheckSync(context.Background(), svc_moderation.ContentModerationCheckInput{UserID: 123, Model: "business-model", Provider: "business-provider"}, cfg, svc_moderation.ContentModerationInput{Text: "normal text"}, "hash", nil, true)
	require.True(t, decision.Allowed)
	require.False(t, decision.Flagged)
	require.Equal(t, int32(1), calls.Load())
	require.Equal(t, "error", repo.logs[0].Action)
	require.False(t, repo.logs[0].Flagged)
	require.Equal(t, "business-model", repo.logs[0].Model)
	require.Equal(t, "business-provider", repo.logs[0].Provider)
	require.Equal(t, "typesafe", repo.logs[0].EngineMeta.Engine)
	require.Empty(t, repo.logs[0].EngineMeta.Model)
	require.True(t, s.IsAPIKeyFrozen("shared-key", time.Now(), "typesafe"))
	require.False(t, s.IsAPIKeyFrozen("shared-key", time.Now(), "openai"))
	require.Equal(t, "frozen", s.ApiKeyStatuses(cfg.APIKeys, "typesafe")[0].Status)
	require.Equal(t, "unknown", s.ApiKeyStatuses(cfg.APIKeys, "openai")[0].Status)
	require.Zero(t, s.InternalPreBlockAPIKeyAvailableCount(cfg.APIKeys, "typesafe"))
}

func TestContentModerationTypeSafeTestDoesNotSwitchActiveEngine(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer typesafe-key", r.Header.Get("Authorization"))
		require.Equal(t, "/v1/systemone", r.URL.Path)
		answers := map[string]any{}
		for _, k := range svc_moderation.ContentModerationCategories() {
			answers[k] = map[string]any{"type": "noul", "noul": 0.4}
		}
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"model": "jev-test", "answers": answers}))
	}))
	defer server.Close()
	repo := &contentModerationTestSettingRepo{values: map[string]string{}}
	cfg := svc_moderation.DefaultContentModerationConfig()
	cfg.APIKeys = []string{"openai-key"}
	cfg.TypeSafe = svc_moderation.ModerationEngineDefaults("typesafe")
	cfg.TypeSafe.APIKeys = []string{"typesafe-key"}
	cfg.TypeSafe.BaseURL = server.URL
	raw, err := json.Marshal(cfg)
	require.NoError(t, err)
	repo.values[svc_contracts.SettingKeyContentModerationConfig] = string(raw)
	s := &svc_moderation.ContentModerationService{SettingRepo: repo, HttpClient: server.Client()}
	thresholds := map[string]float64{"sexual": 0.3}
	result, err := s.TestAPIKeys(context.Background(), svc_moderation.TestContentModerationAPIKeysInput{Engine: "typesafe", Prompt: "test", Thresholds: &thresholds})
	require.NoError(t, err)
	require.True(t, result.AuditResult.Flagged)
	require.Equal(t, "jev-test", result.AuditResult.EngineMeta.Model)
	require.Equal(t, string(raw), repo.values[svc_contracts.SettingKeyContentModerationConfig])
}

func TestContentModerationEngineRuntimeSwitchKeepsInFlightSnapshot(t *testing.T) {
	cfg := svc_moderation.DefaultContentModerationConfig()
	cfg.APIKeys = []string{"openai-key"}
	cfg.TypeSafe = svc_moderation.ModerationEngineDefaults("typesafe")
	cfg.TypeSafe.APIKeys = []string{"typesafe-key"}
	cfg.TypeSafe.Thresholds["sexual"] = 0.91
	raw, err := json.Marshal(cfg)
	require.NoError(t, err)
	repo := &contentModerationRuntimeSettingRepo{values: map[string]string{
		svc_contracts.SettingKeyRiskControlEnabled:      "true",
		svc_contracts.SettingKeyContentModerationConfig: string(raw),
	}}
	s := runtimeCacheTestService(repo, time.Hour)
	old, err := s.LoadRuntimeSnapshot(context.Background())
	require.NoError(t, err)
	engine := "typesafe"
	_, err = s.UpdateConfig(context.Background(), svc_moderation.UpdateContentModerationConfigInput{Engine: &engine})
	require.NoError(t, err)
	current, err := s.LoadRuntimeSnapshot(context.Background())
	require.NoError(t, err)
	require.Equal(t, "typesafe", current.InternalConfig.Engine)
	require.Equal(t, []string{"typesafe-key"}, current.InternalConfig.ApiKeys())
	require.Equal(t, 0.91, current.InternalConfig.Thresholds["sexual"])
	require.Equal(t, "openai", old.InternalConfig.Engine)
	require.Equal(t, []string{"openai-key"}, old.InternalConfig.ApiKeys())
	status, err := s.GetStatus(context.Background())
	require.NoError(t, err)
	require.Equal(t, "typesafe", status.Engine)
	require.Equal(t, svc_moderation.ScopedModerationKeyHash("typesafe-key", "typesafe"), status.APIKeyStatuses[0].KeyHash)
}
