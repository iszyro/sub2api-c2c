package moderation_test

import (
	context "context"
	json "encoding/json"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_moderation "github.com/Wei-Shaw/sub2api/internal/service/moderation"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	strings "strings"
	atomic "sync/atomic"
	testing "testing"
	time "time"
)

func reminderTestBody(t *testing.T, protocol string, texts []string) []byte {
	t.Helper()
	blocks := make([]map[string]string, 0, len(texts))
	for _, text := range texts {
		blocks = append(blocks, map[string]string{"type": "text", "text": text})
	}
	message := map[string]any{"role": "user", "content": blocks}
	var body any
	switch protocol {
	case svc_moderation.ContentModerationProtocolGemini:
		body = map[string]any{"contents": []any{map[string]any{"role": "user", "parts": blocks}}}
	case svc_moderation.ContentModerationProtocolOpenAIResponses, "unknown":
		body = map[string]any{"input": []any{message}}
	case svc_moderation.ContentModerationProtocolOpenAIImages:
		body = map[string]any{"prompt": strings.Join(texts, "\n")}
	default:
		body = map[string]any{"messages": []any{message}}
	}
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	return raw
}

func TestContentModerationCheck_ReminderKeywordModes(t *testing.T) {
	for _, protocol := range []string{svc_moderation.ContentModerationProtocolAnthropicMessages, svc_moderation.ContentModerationProtocolOpenAIChat, svc_moderation.ContentModerationProtocolOpenAIResponses, svc_moderation.ContentModerationProtocolGemini, svc_moderation.ContentModerationProtocolOpenAIImages, "unknown"} {
		for name, texts := range map[string][]string{
			"plain":    {"今晚打老虎"},
			"prefix":   {"<system-reminder>context</system-reminder> 今晚打老虎"},
			"suffix":   {"今晚打老虎 <system-reminder>context</system-reminder>"},
			"separate": {"<system-reminder>context</system-reminder>", "今晚打老虎"},
			"inside":   {"<system-reminder>今晚打老虎</system-reminder>"},
		} {
			for _, mode := range []string{svc_moderation.ContentModerationKeywordModeKeywordOnly, svc_moderation.ContentModerationKeywordModeAPIOnly, svc_moderation.ContentModerationKeywordModeKeywordAndAPI} {
				t.Run(protocol+"/"+name+"/"+mode, func(t *testing.T) {
					body := reminderTestBody(t, protocol, texts)
					semantic := svc_moderation.ExtractContentModerationInput(protocol, body)
					wantSemantic := ""
					if name == "plain" || (name == "separate" && protocol != svc_moderation.ContentModerationProtocolOpenAIImages) {
						wantSemantic = "今晚打老虎"
					}
					require.Equal(t, wantSemantic, semantic.Text)
					require.Contains(t, svc_moderation.ExtractContentModerationKeywordText(protocol, body), "今晚打老虎")
					var calls atomic.Int32
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						calls.Add(1)
						var payload struct {
							Input string `json:"input"`
						}
						if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
							t.Error(err)
						}
						if payload.Input != semantic.Text {
							t.Errorf("semantic input changed: %q != %q", payload.Input, semantic.Text)
						}
						_ = json.NewEncoder(w).Encode(svc_moderation.ModerationAPIResponse{Results: []svc_moderation.ModerationAPIResult{{}}})
					}))
					defer server.Close()
					cfg := svc_moderation.DefaultContentModerationConfig()
					cfg.Enabled = true
					cfg.Mode = svc_moderation.ContentModerationModePreBlock
					cfg.KeywordBlockingMode = mode
					cfg.BlockedKeywords = []string{"今晚打老虎"}
					cfg.BaseURL = server.URL
					cfg.APIKeys = []string{"test"}
					cfg.RecordNonHits = false
					cfg.PreHashCheckEnabled = true
					raw, err := json.Marshal(cfg)
					require.NoError(t, err)
					repo := &contentModerationTestRepo{}
					cache := &contentModerationTestHashCache{}
					if mode != svc_moderation.ContentModerationKeywordModeAPIOnly {
						cache.hashes = map[string]struct{}{semantic.Hash(): {}}
					}
					svc := svc_moderation.NewContentModerationService(&contentModerationTestSettingRepo{values: map[string]string{svc_contracts.SettingKeyRiskControlEnabled: "true", svc_contracts.SettingKeyContentModerationConfig: string(raw)}}, repo, cache, nil, nil, nil, nil, nil)
					decision, err := svc.Check(context.Background(), svc_moderation.ContentModerationCheckInput{Protocol: protocol, Body: body})
					require.NoError(t, err)
					if mode == svc_moderation.ContentModerationKeywordModeAPIOnly {
						require.True(t, decision.Allowed)
						want := int32(0)
						if !semantic.IsEmpty() {
							want = 1
						}
						require.Equal(t, want, calls.Load())
						require.Empty(t, repo.snapshotLogs())
					} else {
						require.Equal(t, svc_moderation.ContentModerationActionKeywordBlock, decision.Action)
						require.True(t, decision.Blocked)
						require.Zero(t, calls.Load())
						require.Empty(t, cache.snapshotChecked())
						logs := requireContentModerationLogCount(t, repo, 1)
						require.Equal(t, "今晚打老虎", logs[0].MatchedKeyword)
						require.Contains(t, logs[0].InputExcerpt, "今晚打老虎")
						require.Equal(t, int64(1), svc.AsyncEnqueued.Load())
					}
				})
			}
		}
	}
}

func TestContentModerationCheck_ReminderPolicyPreserved(t *testing.T) {
	for _, name := range []string{"keyword_miss", "combined_miss", "observe", "off", "disabled", "group_scope", "model_scope", "no_api_key", "zero_sample"} {
		t.Run(name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				var payload struct {
					Input string `json:"input"`
				}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Error(err)
				}
				if payload.Input != "safe text" {
					t.Errorf("unexpected semantic input: %q", payload.Input)
				}
				_ = json.NewEncoder(w).Encode(svc_moderation.ModerationAPIResponse{Results: []svc_moderation.ModerationAPIResult{{}}})
			}))
			defer server.Close()
			cfg := svc_moderation.DefaultContentModerationConfig()
			cfg.Enabled = true
			cfg.Mode = svc_moderation.ContentModerationModePreBlock
			cfg.BlockedKeywords = []string{"今晚打老虎"}
			cfg.KeywordBlockingMode = svc_moderation.ContentModerationKeywordModeKeywordAndAPI
			cfg.BaseURL = server.URL
			cfg.APIKeys = []string{"test"}
			cfg.RecordNonHits = false
			cfg.PreHashCheckEnabled = false
			switch name {
			case "keyword_miss":
				cfg.KeywordBlockingMode = svc_moderation.ContentModerationKeywordModeKeywordOnly
				cfg.BlockedKeywords = []string{"absent"}
			case "combined_miss":
				cfg.BlockedKeywords = []string{"absent"}
			case "observe":
				cfg.Mode = svc_moderation.ContentModerationModeObserve
			case "off":
				cfg.Mode = svc_moderation.ContentModerationModeOff
			case "disabled":
				cfg.Enabled = false
			case "group_scope":
				cfg.AllGroups = false
				cfg.GroupIDs = []int64{42}
			case "model_scope":
				cfg.ModelFilter = svc_moderation.ContentModerationModelFilter{Type: svc_moderation.ContentModerationModelFilterInclude, Models: []string{"other-model"}}
			case "no_api_key":
				cfg.APIKeys = nil
			case "zero_sample":
				cfg.SampleRate = 0
			}
			raw, err := json.Marshal(cfg)
			require.NoError(t, err)
			repo := &contentModerationTestRepo{}
			svc := svc_moderation.NewContentModerationService(&contentModerationTestSettingRepo{values: map[string]string{svc_contracts.SettingKeyRiskControlEnabled: "true", svc_contracts.SettingKeyContentModerationConfig: string(raw)}}, repo, nil, nil, nil, nil, nil, nil)
			body := reminderTestBody(t, svc_moderation.ContentModerationProtocolAnthropicMessages, []string{"<system-reminder>今晚打老虎</system-reminder>", "safe text"})
			decision, err := svc.Check(context.Background(), svc_moderation.ContentModerationCheckInput{Protocol: svc_moderation.ContentModerationProtocolAnthropicMessages, Body: body})
			require.NoError(t, err)
			if name == "no_api_key" || name == "zero_sample" {
				require.True(t, decision.Blocked)
				requireContentModerationLogCount(t, repo, 1)
			} else {
				require.True(t, decision.Allowed)
			}
			switch name {
			case "observe":
				require.Eventually(t, func() bool { return calls.Load() == 1 }, time.Second, time.Millisecond*10)
			case "combined_miss":
				require.Equal(t, int32(1), calls.Load())
			default:
				require.Zero(t, calls.Load())
			}
		})
	}
}
