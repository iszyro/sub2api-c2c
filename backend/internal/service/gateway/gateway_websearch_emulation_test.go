//go:build unit

package gateway_test

import (
	context "context"
	json "encoding/json"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	websearch "github.com/Wei-Shaw/sub2api/internal/pkg/websearch"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestIsOnlyWebSearchToolInBody_WebSearchType(t *testing.T) {
	require.True(t, svc_settings.IsOnlyWebSearchToolInBody([]byte(`{"tools":[{"type":"web_search"}]}`)))
}

func TestIsOnlyWebSearchToolInBody_WebSearch2025Type(t *testing.T) {
	require.True(t, svc_settings.IsOnlyWebSearchToolInBody([]byte(`{"tools":[{"type":"web_search_20250305"}]}`)))
}

func TestIsOnlyWebSearchToolInBody_GoogleSearchType(t *testing.T) {
	require.True(t, svc_settings.IsOnlyWebSearchToolInBody([]byte(`{"tools":[{"type":"google_search"}]}`)))
}

func TestIsOnlyWebSearchToolInBody_NameWebSearch(t *testing.T) {
	require.True(t, svc_settings.IsOnlyWebSearchToolInBody([]byte(`{"tools":[{"name":"web_search"}]}`)))
}

func TestIsOnlyWebSearchToolInBody_NameWebSearch2025(t *testing.T) {
	require.True(t, svc_settings.IsOnlyWebSearchToolInBody([]byte(`{"tools":[{"name":"web_search_20250305"}]}`)))
}

func TestIsOnlyWebSearchToolInBody_NameGoogleSearch(t *testing.T) {
	require.True(t, svc_settings.IsOnlyWebSearchToolInBody([]byte(`{"tools":[{"name":"google_search"}]}`)))
}

func TestIsOnlyWebSearchToolInBody_MultipleTools(t *testing.T) {
	require.False(t, svc_settings.IsOnlyWebSearchToolInBody(
		[]byte(`{"tools":[{"type":"web_search"},{"type":"text_editor"}]}`)))
}

func TestIsOnlyWebSearchToolInBody_NoTools(t *testing.T) {
	require.False(t, svc_settings.IsOnlyWebSearchToolInBody([]byte(`{"model":"claude-3"}`)))
}

func TestIsOnlyWebSearchToolInBody_EmptyToolsArray(t *testing.T) {
	require.False(t, svc_settings.IsOnlyWebSearchToolInBody([]byte(`{"tools":[]}`)))
}

func TestIsOnlyWebSearchToolInBody_NonWebSearchTool(t *testing.T) {
	require.False(t, svc_settings.IsOnlyWebSearchToolInBody([]byte(`{"tools":[{"type":"text_editor"}]}`)))
}

func TestIsOnlyWebSearchToolInBody_ToolsNotArray(t *testing.T) {
	require.False(t, svc_settings.IsOnlyWebSearchToolInBody([]byte(`{"tools":"web_search"}`)))
}

func TestExtractSearchQueryFromBody_StringContent(t *testing.T) {
	body := `{"messages":[{"role":"user","content":"what is golang"}]}`
	require.Equal(t, "what is golang", svc_gateway.ExtractSearchQueryFromBody([]byte(body)))
}

func TestExtractSearchQueryFromBody_ArrayContent(t *testing.T) {
	body := `{"messages":[{"role":"user","content":[{"type":"text","text":"search this"}]}]}`
	require.Equal(t, "search this", svc_gateway.ExtractSearchQueryFromBody([]byte(body)))
}

func TestExtractSearchQueryFromBody_MultipleMessages(t *testing.T) {
	body := `{"messages":[{"role":"user","content":"first"},{"role":"assistant","content":"ok"},{"role":"user","content":"second"}]}`
	require.Equal(t, "second", svc_gateway.ExtractSearchQueryFromBody([]byte(body)))
}

func TestExtractSearchQueryFromBody_LastMessageNotUser(t *testing.T) {
	body := `{"messages":[{"role":"user","content":"q"},{"role":"assistant","content":"a"}]}`
	require.Equal(t, "", svc_gateway.ExtractSearchQueryFromBody([]byte(body)))
}

func TestExtractSearchQueryFromBody_EmptyMessages(t *testing.T) {
	require.Equal(t, "", svc_gateway.ExtractSearchQueryFromBody([]byte(`{"messages":[]}`)))
}

func TestExtractSearchQueryFromBody_NoMessages(t *testing.T) {
	require.Equal(t, "", svc_gateway.ExtractSearchQueryFromBody([]byte(`{"model":"claude-3"}`)))
}

func TestExtractSearchQueryFromBody_ArrayContentSkipsEmptyText(t *testing.T) {
	body := `{"messages":[{"role":"user","content":[{"type":"image"},{"type":"text","text":""},{"type":"text","text":"real query"}]}]}`
	require.Equal(t, "real query", svc_gateway.ExtractSearchQueryFromBody([]byte(body)))
}

func TestExtractSearchQueryFromBody_ArrayContentNoTextBlock(t *testing.T) {
	body := `{"messages":[{"role":"user","content":[{"type":"image","source":{}}]}]}`
	require.Equal(t, "", svc_gateway.ExtractSearchQueryFromBody([]byte(body)))
}

func TestBuildSearchResultBlocks_WithResults(t *testing.T) {
	results := []websearch.SearchResult{
		{URL: "https://a.com", Title: "A", Snippet: "snippet a", PageAge: "2 days"},
		{URL: "https://b.com", Title: "B", Snippet: "snippet b"},
	}
	blocks := svc_gateway.BuildSearchResultBlocks(results)
	require.Len(t, blocks, 2)
	require.Equal(t, "web_search_result", blocks[0]["type"])
	require.Equal(t, "https://a.com", blocks[0]["url"])
	require.Equal(t, "snippet a", blocks[0]["page_content"])
	require.Equal(t, "2 days", blocks[0]["page_age"])
	// Second result has no PageAge
	require.Equal(t, "https://b.com", blocks[1]["url"])
	_, hasPageAge := blocks[1]["page_age"]
	require.False(t, hasPageAge)
}

func TestBuildSearchResultBlocks_Empty(t *testing.T) {
	blocks := svc_gateway.BuildSearchResultBlocks(nil)
	require.Empty(t, blocks)
}

func TestBuildSearchResultBlocks_SnippetEmpty(t *testing.T) {
	blocks := svc_gateway.BuildSearchResultBlocks([]websearch.SearchResult{{URL: "https://x.com", Title: "X", Snippet: ""}})
	_, hasContent := blocks[0]["page_content"]
	require.False(t, hasContent)
}

func TestBuildTextSummary_WithResults(t *testing.T) {
	results := []websearch.SearchResult{
		{URL: "https://a.com", Title: "A", Snippet: "desc a"},
	}
	summary := svc_gateway.BuildTextSummary("test query", results)
	require.Contains(t, summary, "test query")
	require.Contains(t, summary, "1. **A**")
	require.Contains(t, summary, "https://a.com")
}

func TestBuildTextSummary_NoResults(t *testing.T) {
	summary := svc_gateway.BuildTextSummary("test", nil)
	require.Contains(t, summary, "No search results found for: test")
}

// webSearchToolBody is a valid request body with exactly one web_search tool.
var webSearchToolBody = []byte(`{"tools":[{"type":"web_search"}],"messages":[{"role":"user","content":"test"}]}`)

// nonWebSearchToolBody is a request body without web_search tool.
var nonWebSearchToolBody = []byte(`{"tools":[{"type":"text_editor"}],"messages":[{"role":"user","content":"test"}]}`)

// newAnthropicAPIKeyAccount creates a test Account with the given web search emulation mode.
func newAnthropicAPIKeyAccount(mode string) *svc_contracts.Account {
	return &svc_contracts.Account{
		ID:       1,
		Platform: svc_contracts.PlatformAnthropic,
		Type:     svc_contracts.AccountTypeAPIKey,
		Extra:    map[string]any{svc_orchestration.FeatureKeyWebSearchEmulation: mode},
	}
}

// setGlobalWebSearchConfig stores a config in the global cache used by SettingService.IsWebSearchEmulationEnabled.
func setGlobalWebSearchConfig(cfg *svc_contracts.WebSearchEmulationConfig) {
	svc_settings.WebSearchEmulationCache.Store(&svc_settings.CachedWebSearchEmulationConfig{
		InternalConfig:    cfg,
		InternalExpiresAt: time.Now().Add(10 * time.Minute).UnixNano(),
	})
}

// clearGlobalWebSearchConfig resets the global cache to force re-read.
func clearGlobalWebSearchConfig() {
	svc_settings.WebSearchEmulationCache.Store((*svc_settings.CachedWebSearchEmulationConfig)(nil))
}

// newSettingServiceForWebSearchTest creates a SettingService with a mock repo pre-loaded with config.
func newSettingServiceForWebSearchTest(enabled bool) *svc_settings.SettingService {
	repo := newMockSettingRepo()
	cfg := &svc_contracts.WebSearchEmulationConfig{
		Enabled:   enabled,
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: "sk-test"}},
	}
	data, _ := json.Marshal(cfg)
	repo.data[svc_contracts.SettingKeyWebSearchEmulationConfig] = string(data)
	return svc_settings.NewSettingService(repo, &config.Config{})
}

// newChannelServiceWithCache creates a ChannelService with a pre-built cache containing the channel.
func newChannelServiceWithCache(groupID int64, ch *svc_gateway.Channel) *svc_contracts.ChannelService {
	svc := &svc_contracts.ChannelService{}
	cache := &channelCache{
		channelByGroupID: map[int64]*svc_gateway.Channel{groupID: ch},
		byID:             map[int64]*svc_gateway.Channel{ch.ID: ch},
		groupPlatform:    map[int64]string{},
		loadedAt:         time.Now(),
	}
	svc = seedChannelService(svc, cache)
	return svc
}

func TestShouldEmulateWebSearch_NilManager(t *testing.T) {
	svc_settings.SetWebSearchManager(nil)
	defer svc_settings.SetWebSearchManager(nil)

	settingSvc := newSettingServiceForWebSearchTest(true)
	setGlobalWebSearchConfig(&svc_contracts.WebSearchEmulationConfig{
		Enabled:   true,
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: "k"}},
	})
	defer clearGlobalWebSearchConfig()

	svc := &svc_gateway.GatewayService{InternalSettingService: settingSvc}
	account := newAnthropicAPIKeyAccount(svc_settings.WebSearchModeEnabled)
	require.False(t, svc.ShouldEmulateWebSearch(context.Background(), account, nil, webSearchToolBody))
}

func TestShouldEmulateWebSearch_NotOnlyWebSearchTool(t *testing.T) {
	mgr := websearch.NewManager([]websearch.ProviderConfig{{Type: "brave", APIKey: "k"}}, nil)
	svc_settings.SetWebSearchManager(mgr)
	defer svc_settings.SetWebSearchManager(nil)

	settingSvc := newSettingServiceForWebSearchTest(true)
	setGlobalWebSearchConfig(&svc_contracts.WebSearchEmulationConfig{
		Enabled:   true,
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: "k"}},
	})
	defer clearGlobalWebSearchConfig()

	svc := &svc_gateway.GatewayService{InternalSettingService: settingSvc}
	account := newAnthropicAPIKeyAccount(svc_settings.WebSearchModeEnabled)
	require.False(t, svc.ShouldEmulateWebSearch(context.Background(), account, nil, nonWebSearchToolBody))
}

func TestShouldEmulateWebSearch_GlobalDisabled(t *testing.T) {
	mgr := websearch.NewManager([]websearch.ProviderConfig{{Type: "brave", APIKey: "k"}}, nil)
	svc_settings.SetWebSearchManager(mgr)
	defer svc_settings.SetWebSearchManager(nil)

	// Global config disabled
	setGlobalWebSearchConfig(&svc_contracts.WebSearchEmulationConfig{
		Enabled:   false,
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: "k"}},
	})
	defer clearGlobalWebSearchConfig()

	settingSvc := newSettingServiceForWebSearchTest(false)
	svc := &svc_gateway.GatewayService{InternalSettingService: settingSvc}
	account := newAnthropicAPIKeyAccount(svc_settings.WebSearchModeEnabled)
	require.False(t, svc.ShouldEmulateWebSearch(context.Background(), account, nil, webSearchToolBody))
}

func TestShouldEmulateWebSearch_AccountDisabled(t *testing.T) {
	mgr := websearch.NewManager([]websearch.ProviderConfig{{Type: "brave", APIKey: "k"}}, nil)
	svc_settings.SetWebSearchManager(mgr)
	defer svc_settings.SetWebSearchManager(nil)

	setGlobalWebSearchConfig(&svc_contracts.WebSearchEmulationConfig{
		Enabled:   true,
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: "k"}},
	})
	defer clearGlobalWebSearchConfig()

	settingSvc := newSettingServiceForWebSearchTest(true)
	svc := &svc_gateway.GatewayService{InternalSettingService: settingSvc}
	account := newAnthropicAPIKeyAccount(svc_settings.WebSearchModeDisabled)
	require.False(t, svc.ShouldEmulateWebSearch(context.Background(), account, nil, webSearchToolBody))
}

func TestShouldEmulateWebSearch_AccountEnabled(t *testing.T) {
	mgr := websearch.NewManager([]websearch.ProviderConfig{{Type: "brave", APIKey: "k"}}, nil)
	svc_settings.SetWebSearchManager(mgr)
	defer svc_settings.SetWebSearchManager(nil)

	setGlobalWebSearchConfig(&svc_contracts.WebSearchEmulationConfig{
		Enabled:   true,
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: "k"}},
	})
	defer clearGlobalWebSearchConfig()

	settingSvc := newSettingServiceForWebSearchTest(true)
	svc := &svc_gateway.GatewayService{InternalSettingService: settingSvc}
	account := newAnthropicAPIKeyAccount(svc_settings.WebSearchModeEnabled)
	require.True(t, svc.ShouldEmulateWebSearch(context.Background(), account, nil, webSearchToolBody))
}

func TestShouldEmulateWebSearch_DefaultMode_ChannelEnabled(t *testing.T) {
	mgr := websearch.NewManager([]websearch.ProviderConfig{{Type: "brave", APIKey: "k"}}, nil)
	svc_settings.SetWebSearchManager(mgr)
	defer svc_settings.SetWebSearchManager(nil)

	setGlobalWebSearchConfig(&svc_contracts.WebSearchEmulationConfig{
		Enabled:   true,
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: "k"}},
	})
	defer clearGlobalWebSearchConfig()

	settingSvc := newSettingServiceForWebSearchTest(true)
	ch := &svc_gateway.Channel{
		ID:     10,
		Status: svc_contracts.StatusActive,
		FeaturesConfig: map[string]any{
			svc_orchestration.FeatureKeyWebSearchEmulation: map[string]any{svc_contracts.PlatformAnthropic: true},
		},
	}
	channelSvc := newChannelServiceWithCache(42, ch)
	svc := &svc_gateway.GatewayService{InternalSettingService: settingSvc, InternalChannelService: channelSvc}

	account := newAnthropicAPIKeyAccount(svc_orchestration.WebSearchModeDefault)
	groupID := int64(42)
	require.True(t, svc.ShouldEmulateWebSearch(context.Background(), account, &groupID, webSearchToolBody))
}

func TestShouldEmulateWebSearch_DefaultMode_ChannelDisabled(t *testing.T) {
	mgr := websearch.NewManager([]websearch.ProviderConfig{{Type: "brave", APIKey: "k"}}, nil)
	svc_settings.SetWebSearchManager(mgr)
	defer svc_settings.SetWebSearchManager(nil)

	setGlobalWebSearchConfig(&svc_contracts.WebSearchEmulationConfig{
		Enabled:   true,
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: "k"}},
	})
	defer clearGlobalWebSearchConfig()

	settingSvc := newSettingServiceForWebSearchTest(true)
	ch := &svc_gateway.Channel{
		ID:     10,
		Status: svc_contracts.StatusActive,
		FeaturesConfig: map[string]any{
			svc_orchestration.FeatureKeyWebSearchEmulation: map[string]any{svc_contracts.PlatformAnthropic: false},
		},
	}
	channelSvc := newChannelServiceWithCache(42, ch)
	svc := &svc_gateway.GatewayService{InternalSettingService: settingSvc, InternalChannelService: channelSvc}

	account := newAnthropicAPIKeyAccount(svc_orchestration.WebSearchModeDefault)
	groupID := int64(42)
	require.False(t, svc.ShouldEmulateWebSearch(context.Background(), account, &groupID, webSearchToolBody))
}

func TestShouldEmulateWebSearch_DefaultMode_NilGroupID(t *testing.T) {
	mgr := websearch.NewManager([]websearch.ProviderConfig{{Type: "brave", APIKey: "k"}}, nil)
	svc_settings.SetWebSearchManager(mgr)
	defer svc_settings.SetWebSearchManager(nil)

	setGlobalWebSearchConfig(&svc_contracts.WebSearchEmulationConfig{
		Enabled:   true,
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: "k"}},
	})
	defer clearGlobalWebSearchConfig()

	settingSvc := newSettingServiceForWebSearchTest(true)
	svc := &svc_gateway.GatewayService{InternalSettingService: settingSvc}
	account := newAnthropicAPIKeyAccount(svc_orchestration.WebSearchModeDefault)
	// nil groupID + default mode → falls through to channel check → returns false
	require.False(t, svc.ShouldEmulateWebSearch(context.Background(), account, nil, webSearchToolBody))
}

func TestShouldEmulateWebSearch_DefaultMode_NilChannelService(t *testing.T) {
	mgr := websearch.NewManager([]websearch.ProviderConfig{{Type: "brave", APIKey: "k"}}, nil)
	svc_settings.SetWebSearchManager(mgr)
	defer svc_settings.SetWebSearchManager(nil)

	setGlobalWebSearchConfig(&svc_contracts.WebSearchEmulationConfig{
		Enabled:   true,
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: "k"}},
	})
	defer clearGlobalWebSearchConfig()

	settingSvc := newSettingServiceForWebSearchTest(true)
	svc := &svc_gateway.GatewayService{InternalSettingService: settingSvc, InternalChannelService: nil}
	account := newAnthropicAPIKeyAccount(svc_orchestration.WebSearchModeDefault)
	groupID := int64(42)
	// nil channelService + default mode → returns false
	require.False(t, svc.ShouldEmulateWebSearch(context.Background(), account, &groupID, webSearchToolBody))
}

func TestShouldEmulateWebSearchFor_OpenAIAPIKeyAccountEnabled(t *testing.T) {
	mgr := websearch.NewManager([]websearch.ProviderConfig{{Type: "brave", APIKey: "k"}}, nil)
	svc_settings.SetWebSearchManager(mgr)
	defer svc_settings.SetWebSearchManager(nil)

	setGlobalWebSearchConfig(&svc_contracts.WebSearchEmulationConfig{
		Enabled:   true,
		Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: "k"}},
	})
	defer clearGlobalWebSearchConfig()

	settingSvc := newSettingServiceForWebSearchTest(true)
	account := &svc_contracts.Account{
		ID:       1,
		Platform: svc_contracts.PlatformOpenAI,
		Type:     svc_contracts.AccountTypeAPIKey,
		Extra:    map[string]any{svc_orchestration.FeatureKeyWebSearchEmulation: svc_settings.WebSearchModeEnabled},
	}
	groupID := int64(0)
	require.True(t, svc_settings.ShouldEmulateWebSearchFor(context.Background(), settingSvc, nil, account, &groupID, webSearchToolBody))
	require.False(t, svc_settings.ShouldEmulateWebSearchFor(context.Background(), settingSvc, nil, account, &groupID, nonWebSearchToolBody))
}

// Exercise the shared interception gate, including channel inheritance.
func TestShouldEmulateWebSearchFor_AccountChannelModes(t *testing.T) {
	previousManager := svc_contracts.GetWebSearchManager()
	previousConfig := svc_settings.WebSearchEmulationCache.Load()
	svc_settings.SetWebSearchManager(websearch.NewManager([]websearch.ProviderConfig{{Type: "brave", APIKey: "k"}}, nil))
	t.Cleanup(func() {
		svc_settings.SetWebSearchManager(previousManager)
		if previousConfig == nil {
			clearGlobalWebSearchConfig()
		} else {
			svc_settings.WebSearchEmulationCache.Store(previousConfig)
		}
	})

	settingSvc := newSettingServiceForWebSearchTest(true)
	groupID := int64(42)
	for _, platform := range []string{svc_contracts.PlatformOpenAI, svc_contracts.PlatformAnthropic} {
		for _, accountType := range []string{svc_contracts.AccountTypeAPIKey, svc_contracts.AccountTypeOAuth, svc_contracts.AccountTypeSetupToken} {
			for _, mode := range []string{svc_orchestration.WebSearchModeDefault, svc_settings.WebSearchModeEnabled, svc_settings.WebSearchModeDisabled} {
				for _, channelEnabled := range []bool{false, true} {
					channelMode := "channel_off"
					if channelEnabled {
						channelMode = "channel_on"
					}
					t.Run(platform+"/"+accountType+"/"+mode+"/"+channelMode, func(t *testing.T) {
						account := &svc_contracts.Account{
							Platform: platform, Type: accountType,
							Extra: map[string]any{svc_orchestration.FeatureKeyWebSearchEmulation: mode},
						}
						channelSvc := newChannelServiceWithCache(groupID, &svc_gateway.Channel{
							ID: 10, Status: svc_contracts.StatusActive,
							FeaturesConfig: map[string]any{
								svc_orchestration.FeatureKeyWebSearchEmulation: map[string]any{platform: channelEnabled},
							},
						})
						want := channelEnabled
						if accountType == svc_contracts.AccountTypeAPIKey {
							switch mode {
							case svc_settings.WebSearchModeEnabled:
								want = true
							case svc_settings.WebSearchModeDisabled:
								want = false
							}
						} else if platform == svc_contracts.PlatformOpenAI {
							want = false
						}
						for _, globalEnabled := range []bool{false, true} {
							setGlobalWebSearchConfig(&svc_contracts.WebSearchEmulationConfig{
								Enabled:   globalEnabled,
								Providers: []svc_contracts.WebSearchProviderConfig{{Type: "brave", APIKey: "k"}},
							})
							require.Equal(t, globalEnabled && want, svc_settings.ShouldEmulateWebSearchFor(
								context.Background(), settingSvc, channelSvc, account, &groupID, webSearchToolBody),
								"globalEnabled=%v", globalEnabled)
						}
					})
				}
			}
		}
	}
}
