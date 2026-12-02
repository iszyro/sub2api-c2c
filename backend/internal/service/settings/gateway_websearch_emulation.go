package settings

import (
	context "context"

	strings "strings"

	websearch "github.com/Wei-Shaw/sub2api/internal/pkg/websearch"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gjson "github.com/tidwall/gjson"
)

// SetWebSearchManager wires the websearch.Manager into the gateway (goroutine-safe).
func SetWebSearchManager(m *websearch.Manager) {
	svc_contracts.WebSearchManagerPtr.Store(m)
}

// shouldEmulateWebSearchFor is shared by the Anthropic gateway and the OpenAI
// gateway's /v1/messages path.
func ShouldEmulateWebSearchFor(
	ctx context.Context, settingService *SettingService, channelService *svc_contracts.ChannelService,
	account *svc_contracts.Account, groupID *int64, body []byte,
) bool {
	if svc_contracts.GetWebSearchManager() == nil || account == nil || settingService == nil {
		return false
	}
	// OpenAI OAuth/setup-token accounts retain native search regardless of
	// channel configuration. Only API key accounts opt into emulation.
	if account.Platform == svc_contracts.PlatformOpenAI && account.Type != svc_contracts.AccountTypeAPIKey {
		return false
	}
	if !IsOnlyWebSearchToolInBody(body) {
		return false
	}
	if !settingService.IsWebSearchEmulationEnabled(ctx) {
		return false
	}

	mode := account.GetWebSearchEmulationMode()
	switch mode {
	case WebSearchModeEnabled:
		return true
	case WebSearchModeDisabled:
		return false
	default: // "default" → follow channel config
		if groupID == nil || channelService == nil {
			return false
		}
		ch, err := channelService.GetChannelForGroup(ctx, *groupID)
		if err != nil || ch == nil {
			return false
		}
		return ch.IsWebSearchEmulationEnabled(account.Platform)
	}
}

// isOnlyWebSearchToolInBody checks if the body contains exactly one web_search tool.
func IsOnlyWebSearchToolInBody(body []byte) bool {
	tools := gjson.GetBytes(body, "tools")
	if !tools.IsArray() {
		return false
	}
	arr := tools.Array()
	if len(arr) != 1 {
		return false
	}
	return isWebSearchToolJSON(arr[0])
}

func isWebSearchToolJSON(tool gjson.Result) bool {
	toolType := tool.Get("type").String()
	if strings.HasPrefix(toolType, toolTypeWebSearchPrefix) || toolType == toolTypeGoogleSearch {
		return true
	}
	switch tool.Get("name").String() {
	case svc_contracts.ToolNameWebSearch, toolNameGoogleSearch, toolNameWebSearch2025:
		return true
	}
	return false
}
