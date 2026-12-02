package account

import (
	"fmt"

	"slices"
	"strings"
)

const (
	OpenCodeGoUsagePath = "/usage"
	// DefaultOpenCodeGoTestModel is the admin connection-test fallback when
	// the UI does not pick a model. glm-5.3 is a Chat Completions catalog ID.
	DefaultOpenCodeGoTestModel = "glm-5.3"

	ProtocolRulesCredentialKey   = "protocol_rules"
	MaxProtocolRules             = 64
	MaxProtocolRulePatternLength = 128
)

func NormalizeOpenCodeGoModelID(model string) string {
	model = strings.ToLower(strings.TrimSpace(model))
	for _, prefix := range []string{"opencode-go/", "opencode_go/", "opencode/"} {
		model = strings.TrimPrefix(model, prefix)
	}
	return model
}

// ProtocolRule is one model-pattern → native protocol mapping.
// Pattern is an exact ID or a suffix glob (foo* / *). First match wins.
type ProtocolRule struct {
	Pattern  string `json:"pattern"`
	Protocol string `json:"protocol"`
	// Protocols 是命中模型支持的全部原生协议，首项即 Protocol（首选）；为空表示只支持
	// Protocol。入站协议在其中时同协议直通，否则走首选协议（见 resolveModelRoutedProtocolFor）。
	Protocols []string `json:"protocols,omitempty"`
}

// normalizeProtocolSet 返回以 preferred 开头、去重且只含原生协议的协议集合。
func NormalizeProtocolSet(preferred string, protocols []string) []string {
	set := []string{preferred}
	for _, protocol := range protocols {
		if !IsNativeUpstreamProtocol(protocol) || slices.Contains(set, protocol) {
			continue
		}
		set = append(set, protocol)
	}
	return set
}

// DefaultOpenCodeGoProtocolRules is the built-in adaptive routing table for Go.
func DefaultOpenCodeGoProtocolRules() []ProtocolRule {
	return []ProtocolRule{
		{Pattern: "grok-*", Protocol: APIProtocolResponses},
		{Pattern: "gpt-*", Protocol: APIProtocolResponses},
		{Pattern: "muse-spark-*", Protocol: APIProtocolResponses},
		{Pattern: "minimax-*", Protocol: APIProtocolAnthropic},
		{Pattern: "qwen*", Protocol: APIProtocolAnthropic},
	}
}

// DefaultOpenCodeZenProtocolRules 对齐 https://opencode.ai/docs/zen/ 端点表：
// GPT/Grok/Muse Spark → Responses，Claude/Qwen(除 qwen3.8-max) → Anthropic，
// qwen3.8-max 及其余模型 → Chat Completions。
func DefaultOpenCodeZenProtocolRules() []ProtocolRule {
	return []ProtocolRule{
		{Pattern: "grok-*", Protocol: APIProtocolResponses},
		{Pattern: "gpt-*", Protocol: APIProtocolResponses},
		{Pattern: "muse-spark-*", Protocol: APIProtocolResponses},
		{Pattern: "claude-*", Protocol: APIProtocolAnthropic},
		{Pattern: "qwen3.8-max", Protocol: APIProtocolChatCompletions},
		{Pattern: "qwen*", Protocol: APIProtocolAnthropic},
	}
}

func IsNativeUpstreamProtocol(protocol string) bool {
	switch protocol {
	case APIProtocolChatCompletions, APIProtocolAnthropic, APIProtocolResponses:
		return true
	default:
		return false
	}
}

func ProtocolRulePatternMatches(pattern, model string) bool {
	pattern = strings.ToLower(strings.TrimSpace(pattern))
	model = NormalizeOpenCodeGoModelID(model)
	if pattern == "" || model == "" {
		return false
	}
	if pattern == "*" {
		return true
	}
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(model, strings.TrimSuffix(pattern, "*"))
	}
	return model == pattern
}

// matchProtocolRules 返回首条命中规则的首选协议；未命中时为 Chat Completions。
func MatchProtocolRules(model string, rules []ProtocolRule) string {
	if set, ok := MatchProtocolRuleSet(model, rules); ok {
		return set[0]
	}
	return APIProtocolChatCompletions
}

// matchProtocolRuleSet 返回首条命中规则支持的协议集合（首项为首选）；未命中时 ok=false。
func MatchProtocolRuleSet(model string, rules []ProtocolRule) ([]string, bool) {
	for _, rule := range rules {
		if !IsNativeUpstreamProtocol(rule.Protocol) {
			continue
		}
		if ProtocolRulePatternMatches(rule.Pattern, model) {
			return NormalizeProtocolSet(rule.Protocol, rule.Protocols), true
		}
	}
	return nil, false
}

func (a *Account) ConfiguredProtocolRules() ([]ProtocolRule, bool) {
	if a == nil || a.Credentials == nil {
		return nil, false
	}
	raw, ok := a.Credentials[ProtocolRulesCredentialKey]
	if !ok || raw == nil {
		return nil, false
	}
	rules, err := ParseProtocolRules(raw)
	if err != nil {
		return nil, false
	}
	return rules, true
}

func ParseProtocolRules(raw any) ([]ProtocolRule, error) {
	items, err := ProtocolRuleItems(raw)
	if err != nil {
		return nil, err
	}
	if len(items) > MaxProtocolRules {
		return nil, fmt.Errorf("protocol_rules supports at most %d entries", MaxProtocolRules)
	}
	rules := make([]ProtocolRule, 0, len(items))
	for i, item := range items {
		entry, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("protocol_rules[%d] must be an object", i)
		}
		pattern, _ := entry["pattern"].(string)
		protocol, _ := entry["protocol"].(string)
		pattern, err := NormalizeProtocolRulePattern(pattern)
		if err != nil {
			return nil, fmt.Errorf("protocol_rules[%d]: %w", i, err)
		}
		protocols, err := ProtocolRuleProtocols(entry["protocols"])
		if err != nil {
			return nil, fmt.Errorf("protocol_rules[%d]: %w", i, err)
		}
		protocol = strings.TrimSpace(protocol)
		if protocol == "" && len(protocols) > 0 {
			protocol = protocols[0]
		}
		if !IsNativeUpstreamProtocol(protocol) {
			return nil, fmt.Errorf("protocol_rules[%d]: protocol must be chat_completions, anthropic, or responses", i)
		}
		rule := ProtocolRule{Pattern: pattern, Protocol: protocol}
		if set := NormalizeProtocolSet(protocol, protocols); len(set) > 1 {
			rule.Protocols = set
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

// protocolRuleProtocols 解析规则的 protocols 列表（可缺省）；其中每一项都须为原生协议。
func ProtocolRuleProtocols(raw any) ([]string, error) {
	if raw == nil {
		return nil, nil
	}
	var items []any
	switch values := raw.(type) {
	case []any:
		items = values
	case []string:
		for _, value := range values {
			items = append(items, value)
		}
	default:
		return nil, fmt.Errorf("protocols must be an array")
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		protocol, _ := item.(string)
		protocol = strings.TrimSpace(protocol)
		if !IsNativeUpstreamProtocol(protocol) {
			return nil, fmt.Errorf("protocols must only contain chat_completions, anthropic, or responses")
		}
		out = append(out, protocol)
	}
	return out, nil
}

func ProtocolRuleItems(raw any) ([]any, error) {
	switch items := raw.(type) {
	case []any:
		return items, nil
	case []map[string]any:
		out := make([]any, 0, len(items))
		for _, item := range items {
			out = append(out, item)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("protocol_rules must be an array")
	}
}

func NormalizeProtocolRulePattern(pattern string) (string, error) {
	pattern = strings.ToLower(strings.TrimSpace(pattern))
	if pattern == "" {
		return "", fmt.Errorf("pattern is required")
	}
	if len(pattern) > MaxProtocolRulePatternLength {
		return "", fmt.Errorf("pattern is too long")
	}
	if strings.ContainsAny(pattern, " \t") {
		return "", fmt.Errorf("pattern must not contain whitespace")
	}
	star := strings.Count(pattern, "*")
	if star > 1 || (star == 1 && !strings.HasSuffix(pattern, "*")) {
		return "", fmt.Errorf("pattern may use a single trailing * wildcard")
	}
	return pattern, nil
}

func (a *Account) IsOpenCodeGo() bool {
	return a != nil && a.Platform == PlatformOpenCodeGo
}

// GetOpenCodeAccountMode 返回 OpenCode 账号类型。未设置时按 Go 处理，兼容已有账号。
func (a *Account) GetOpenCodeAccountMode() string {
	if a == nil || !a.IsOpenCodeGo() {
		return ""
	}
	if strings.TrimSpace(a.GetCredential("account_mode")) == AccountModeZen {
		return AccountModeZen
	}
	return AccountModeGo
}

func (a *Account) IsOpenCodeZen() bool {
	return a.GetOpenCodeAccountMode() == AccountModeZen
}

func (a *Account) IsOpenCodeGoPlan() bool {
	return a.GetOpenCodeAccountMode() == AccountModeGo
}

func (a *Account) IsMultiProtocolAPIKey() bool {
	return a != nil && IsMultiProtocolAPIKeyProvider(a.Platform)
}
