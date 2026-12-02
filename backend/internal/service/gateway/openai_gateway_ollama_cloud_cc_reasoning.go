package gateway

import (
	openai_compat "github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gjson "github.com/tidwall/gjson"
	sjson "github.com/tidwall/sjson"
	strconv "strconv"
	strings "strings"
)

func IsOllamaCloudRawChatCompletionsAccount(account *svc_contracts.Account) bool {
	if account == nil || account.Platform != svc_contracts.PlatformOpenAI || account.Type != svc_contracts.AccountTypeAPIKey {
		return false
	}
	mode, _ := account.Extra[openai_compat.ExtraKeyResponsesMode].(string)
	if openai_compat.NormalizeResponsesSupportMode(mode) != openai_compat.ResponsesSupportModeForceChatCompletions {
		return false
	}
	if accountHasOllamaCloudUsageExtra(account) {
		return true
	}
	if account.Credentials == nil {
		return false
	}
	baseURL, _ := account.Credentials["base_url"].(string)
	return svc_contracts.IsOllamaCloudBaseURL(baseURL)
}

func accountHasOllamaCloudUsageExtra(account *svc_contracts.Account) bool {
	if account == nil || account.Extra == nil {
		return false
	}
	for _, key := range []string{
		svc_contracts.OllamaCloudUsageSessionExtraKey,
		svc_contracts.OllamaCloudUsageAutoRefreshExtraKey,
		svc_contracts.OllamaCloudUsageSnapshotExtraKey,
	} {
		if _, ok := account.Extra[key]; ok {
			return true
		}
	}
	return false
}

// applyOllamaCloudRawChatCompletionsRequest 只做 Ollama Cloud reasoning 归一化；
// max_tokens clamp 已解耦到独立钩子 clampOllamaCloudUpstreamMaxTokens，由出站方依次调用。
func ApplyOllamaCloudRawChatCompletionsRequest(account *svc_contracts.Account, body []byte) []byte {
	if !IsOllamaCloudRawChatCompletionsAccount(account) || len(body) == 0 {
		return body
	}
	return NormalizeOllamaCloudChatCompletionsRequest(body)
}

func ApplyOllamaCloudRawChatCompletionsResponse(account *svc_contracts.Account, body []byte) []byte {
	if !IsOllamaCloudRawChatCompletionsAccount(account) || len(body) == 0 {
		return body
	}
	return NormalizeOllamaCloudChatCompletionsResponseJSON(body)
}

func ApplyOllamaCloudRawChatCompletionsSSELine(account *svc_contracts.Account, line string) string {
	if !IsOllamaCloudRawChatCompletionsAccount(account) || line == "" {
		return line
	}
	return NormalizeOllamaCloudChatCompletionsSSELine(line)
}

func NormalizeOllamaCloudChatCompletionsRequest(body []byte) []byte {
	if !gjson.ValidBytes(body) {
		return body
	}
	messages := gjson.GetBytes(body, "messages")
	if !messages.IsArray() {
		return body
	}
	updated := body
	changed := false
	for i, msg := range messages.Array() {
		if msg.Get("role").String() != "assistant" {
			continue
		}
		reasoningContent, ok := jsonNonEmptyString(msg.Get("reasoning_content"))
		if !ok {
			continue
		}
		if _, has := jsonNonEmptyString(msg.Get("reasoning")); has {
			continue
		}
		if _, has := jsonNonEmptyString(msg.Get("thinking")); has {
			continue
		}
		next, err := sjson.SetBytes(updated, "messages."+strconv.Itoa(i)+".reasoning", reasoningContent)
		if err != nil {
			return body
		}
		updated = next
		changed = true
	}
	if !changed {
		return body
	}
	return updated
}

func NormalizeOllamaCloudChatCompletionsResponseJSON(body []byte) []byte {
	if !gjson.ValidBytes(body) {
		return body
	}
	choices := gjson.GetBytes(body, "choices")
	if !choices.IsArray() {
		return body
	}
	updated := body
	changed := false
	for i, choice := range choices.Array() {
		for _, container := range []string{"message", "delta"} {
			obj := choice.Get(container)
			if !obj.Exists() || !obj.IsObject() {
				continue
			}
			if obj.Get("reasoning_content").Exists() {
				continue
			}
			src, ok := jsonNonEmptyString(obj.Get("reasoning"))
			if !ok {
				src, ok = jsonNonEmptyString(obj.Get("thinking"))
			}
			if !ok {
				continue
			}
			next, err := sjson.SetBytes(updated, "choices."+strconv.Itoa(i)+"."+container+".reasoning_content", src)
			if err != nil {
				return body
			}
			updated = next
			changed = true
		}
	}
	if !changed {
		return body
	}
	return updated
}

func NormalizeOllamaCloudChatCompletionsSSELine(line string) string {
	payload, ok := svc_contracts.ExtractOpenAISSEDataLine(line)
	if !ok {
		return line
	}
	trimmed := strings.TrimSpace(payload)
	if trimmed == "" || trimmed == "[DONE]" {
		return line
	}
	rewritten := NormalizeOllamaCloudChatCompletionsResponseJSON([]byte(payload))
	if string(rewritten) == payload {
		return line
	}
	prefixLen := len(line) - len(payload)
	if prefixLen < 0 {
		return line
	}
	return line[:prefixLen] + string(rewritten)
}

func jsonNonEmptyString(v gjson.Result) (string, bool) {
	if v.Type != gjson.String || v.Str == "" {
		return "", false
	}
	return v.Str, true
}
