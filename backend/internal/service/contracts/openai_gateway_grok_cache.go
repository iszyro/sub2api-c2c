package contracts

import (
	http "net/http"

	strings "strings"
)

const (
	GrokConversationIDHeader         = "X-Grok-Conv-Id"
	ClaudeCodeSessionHeader          = "X-Claude-Code-Session-Id"
	GrokClientToolCacheOptInHeader   = "X-Sub2API-Grok-Client-Tool-Cache"
	GrokFreeCacheNativeToolsJSON     = `[{"type":"web_search"},{"type":"x_search"}]`
	GrokFreeCacheDisabledToolChoice  = "none"
	GrokClientToolCacheOptInExtraKey = "grok_client_tool_cache_enabled"
)

// applyGrokCacheHeaders applies the documented Chat Completions conversation
// routing header. The request is built from a fresh header map, so client
// supplied x-grok headers cannot override this server-derived value.
func ApplyGrokCacheHeaders(headers http.Header, identity string) {
	if headers == nil {
		return
	}
	identity = strings.TrimSpace(identity)
	if identity == "" {
		headers.Del(GrokConversationIDHeader)
		return
	}
	headers.Set(GrokConversationIDHeader, identity)
}
