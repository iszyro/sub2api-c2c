package moderation_test

import (
	context "context"
	json "encoding/json"
	errors "errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_moderation "github.com/Wei-Shaw/sub2api/internal/service/moderation"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
	time "time"
)

type failingAllowlistRepo struct {
	fakeSettingRepo
	failKey string
}

func (r *failingAllowlistRepo) GetValue(ctx context.Context, key string) (string, error) {
	if key == r.failKey || r.failKey == "all" {
		return "", errors.New("database unavailable")
	}
	return r.fakeSettingRepo.GetValue(ctx, key)
}

func TestRiskControlAllowlistRetainsLastGoodValueAndRetries(t *testing.T) {
	for _, failKey := range []string{svc_contracts.SettingKeyCyberPolicyUserAllowlist, "all"} {
		t.Run(failKey, func(t *testing.T) {
			repo := &failingAllowlistRepo{fakeSettingRepo: fakeSettingRepo{vals: map[string]string{svc_contracts.SettingKeyCyberPolicyUserAllowlist: "12"}}}
			svc := &svc_settings.SettingService{SettingRepo: repo}
			ctx := context.Background()
			require.True(t, svc.IsCyberPolicyUserAllowlisted(ctx, 12))
			expire := func() {
				cached, ok := svc.CyberSessionBlockRuntimeCache.Load().(*svc_settings.CachedCyberSessionBlockRuntime)
				require.True(t, ok)
				old := *cached
				old.InternalExpiresAt = 0
				svc.CyberSessionBlockRuntimeCache.Store(&old)
			}
			expire()
			repo.failKey = failKey
			require.True(t, svc.IsCyberPolicyUserAllowlisted(ctx, 12))
			cached, ok := svc.CyberSessionBlockRuntimeCache.Load().(*svc_settings.CachedCyberSessionBlockRuntime)
			require.True(t, ok)
			require.LessOrEqual(t, time.Until(time.Unix(0, cached.InternalExpiresAt)), svc_settings.CyberSessionBlockRuntimeErrorTTL)
			repo.failKey = ""
			repo.vals[svc_contracts.SettingKeyCyberPolicyUserAllowlist] = ""
			expire()
			require.False(t, svc.IsCyberPolicyUserAllowlisted(ctx, 12), "successful removal must replace stale membership")
		})
	}
}

func TestRiskControlAllowlistAuditsWithoutLocalPenalties(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(svc_moderation.ModerationAPIResponse{Results: []svc_moderation.ModerationAPIResult{{CategoryScores: map[string]float64{"sexual": 0.99}}}})
	}))
	defer server.Close()
	for _, path := range []string{"keyword", "hash", "pre_block", "observe"} {
		t.Run(path, func(t *testing.T) {
			cfg := svc_moderation.DefaultContentModerationConfig()
			cfg.Enabled, cfg.AutoBanEnabled, cfg.EmailOnHit = true, true, true
			cfg.BanThreshold = 1
			cfg.Mode = svc_moderation.ContentModerationModePreBlock
			cfg.BaseURL, cfg.APIKeys = server.URL, []string{"sk-test"}
			if path == "observe" {
				cfg.Mode = svc_moderation.ContentModerationModeObserve
			}
			if path == "keyword" {
				cfg.BlockedKeywords = []string{"blocked prompt"}
			}
			hashes := &contentModerationTestHashCache{hashes: map[string]struct{}{}}
			if path == "hash" {
				cfg.PreHashCheckEnabled = true
				hashes.hashes[(svc_moderation.ContentModerationInput{Text: "blocked prompt"}).Hash()] = struct{}{}
			}
			raw, err := json.Marshal(cfg)
			require.NoError(t, err)
			repo := &banCountArgsTestRepo{}
			svc := &svc_moderation.ContentModerationService{
				SettingRepo: &contentModerationTestSettingRepo{values: map[string]string{
					svc_contracts.SettingKeyRiskControlEnabled: "true", svc_contracts.SettingKeyContentModerationConfig: string(raw), svc_contracts.SettingKeyCyberPolicyUserAllowlist: "12",
				}},
				InternalRepo: repo, HashCache: hashes, InternalEmailService: &svc_contracts.EmailService{},
				HttpClient: server.Client(), AsyncQueue: make(chan svc_moderation.ContentModerationTask, 4), KeyHealth: make(map[string]*svc_moderation.ContentModerationKeyHealth),
			}
			decision, err := svc.Check(context.Background(), svc_moderation.ContentModerationCheckInput{
				UserID: 12, UserEmail: "trusted@example.com", Protocol: svc_moderation.ContentModerationProtocolOpenAIChat,
				Body: []byte(`{"messages":[{"role":"user","content":"blocked prompt"}]}`),
			})
			require.NoError(t, err)
			require.True(t, decision.Allowed)
			require.False(t, decision.Blocked)
			var task svc_moderation.ContentModerationTask
			select {
			case task = <-svc.AsyncQueue:
			case <-time.After(time.Second):
				t.Fatal("expected an audit task")
			}
			if task.Log != nil {
				svc.PersistContentModerationLog(context.Background(), task.InternalConfig, task.Log, task.InternalInputHash, task.RecordHash, task.ApplySideEffects)
			} else {
				delay := 1
				svc.CheckSync(context.Background(), task.InternalInput, svc.RuntimeSnapshot.Load().InternalConfig, task.InternalContent, task.InternalInputHash, &delay, false)
			}
			logs := repo.snapshotLogs()
			require.Len(t, logs, 1)
			require.True(t, logs[0].Flagged)
			require.Equal(t, svc_moderation.ContentModerationModeRiskControlLogOnly, logs[0].Mode)
			require.False(t, logs[0].AutoBanned)
			require.False(t, logs[0].EmailSent)
			require.Zero(t, logs[0].ViolationCount)
			require.Empty(t, repo.snapshotCountCalls())
			require.Zero(t, svc.InternalPreBlockBlocked.Load())
			if path != "hash" {
				require.Empty(t, hashes.hashes)
			}
		})
	}
}

type failingModerationAllowlistRepo struct {
	contentModerationTestSettingRepo
	fail bool
}

func (r *failingModerationAllowlistRepo) GetMultiple(ctx context.Context, keys []string) (map[string]string, error) {
	if r.fail {
		return nil, errors.New("database unavailable")
	}
	return r.contentModerationTestSettingRepo.GetMultiple(ctx, keys)
}

func TestRiskControlAllowlistSnapshotRetainsMembershipOnFailure(t *testing.T) {
	repo := &failingModerationAllowlistRepo{contentModerationTestSettingRepo: contentModerationTestSettingRepo{values: map[string]string{
		svc_contracts.SettingKeyRiskControlEnabled: "true", svc_contracts.SettingKeyCyberPolicyUserAllowlist: "12",
	}}}
	svc := &svc_moderation.ContentModerationService{SettingRepo: repo}
	ctx := context.Background()
	_, err := svc.RefreshRuntimeSnapshot(ctx)
	require.NoError(t, err)
	repo.fail = true
	_, err = svc.RefreshRuntimeSnapshot(ctx)
	require.Error(t, err)
	require.Contains(t, svc.RuntimeSnapshot.Load().AllowlistedUsers, int64(12))
	repo.fail = false
	repo.values[svc_contracts.SettingKeyCyberPolicyUserAllowlist] = "34"
	_, err = svc.RefreshRuntimeSnapshot(ctx)
	require.NoError(t, err)
	require.NotContains(t, svc.RuntimeSnapshot.Load().AllowlistedUsers, int64(12))
	require.Contains(t, svc.RuntimeSnapshot.Load().AllowlistedUsers, int64(34))
}
