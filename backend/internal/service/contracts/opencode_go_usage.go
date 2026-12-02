package contracts

import (
	url "net/url"

	strings "strings"

	time "time"
)

const (
	OpenCodeGoUsageAutoRefreshExtraKey = "opencode_go_usage_auto_refresh"
	OpenCodeGoUsageSnapshotExtraKey    = "opencode_go_usage_snapshot"

	// OpenCodeGoUsageMinFetchInterval is the hard floor between two successful
	// fetches of the same group, mirroring the floor nextOpenCodeGoUsageDelay
	// applies to next_refresh_at. Activity may bring a refresh forward to this
	// bound but never past it. Exported so the repository can apply the same
	// floor inside the SQL due filter.
	OpenCodeGoUsageMinFetchInterval = OpencodeGoUsageMinIntervalMinutes * time.Minute

	OpencodeGoUsageAPIURL                 = "https://opencode.ai/zen/go/v1/usage"
	OpencodeGoUsageDefaultIntervalMinutes = 15
	OpencodeGoUsageMinIntervalMinutes     = 5
	OpencodeGoUsageMaxIntervalMinutes     = 24 * 60
	OpencodeGoUsageDefaultDebounceMinutes = 1
	OpencodeGoUsageMinDebounceMinutes     = 1
	OpencodeGoUsageMaxDebounceMinutes     = 60
	OpencodeGoUsageCycleInterval          = time.Minute
	OpencodeGoUsageManualRefreshInterval  = 30 * time.Second
	OpencodeGoUsageRequestTimeout         = 15 * time.Second
	OpencodeGoUsageMaxBodyBytes           = 512 * 1024
	OpencodeGoUsageMaxPerCycle            = 20
	OpencodeGoUsageConcurrency            = 4
	OpencodeGoUsageMaxDelay               = 24 * time.Hour
	OpencodeGoUsageLeaderLockKey          = "opencode:go:usage:leader"
	OpencodeGoUsageLeaderLockTTL          = 2 * time.Minute
)

// isOpenCodeGoUsageMountPlatform 收敛允许以 base_url 挂载 OpenCode Go 用量身份的
// 平台白名单，与 ollama 的 isOllamaCloudUsagePlatform 对齐。repository 侧 SQL
// 白名单（opencodeGoUsageMountPlatformsSQL）是本列表的镜像，两侧必须同步修改。
// opencode_go 平台本身不在名单内：平台账号走 IsOpenCodeGoPlan 判定，不依赖
// base_url。
func isOpenCodeGoUsageMountPlatform(platform string) bool {
	switch platform {
	case PlatformOpenAI, PlatformAnthropic, PlatformKimi, PlatformZhipu, PlatformDeepseek, PlatformMiniMax:
		return true
	default:
		return false
	}
}

// IsOpenCodeGoUsageAccount 判定账号是否参与 OpenCode Go 用量窗口，资格来源分派：
//   - platform == opencode_go：平台字段是权威来源，以 IsOpenCodeGoPlan 为准（必须是
//     Go 订阅；Zen 按量付费无订阅配额窗口，上游 CN 配额链路同样排除）。此分支不要求
//     base_url 匹配——opencode_go 账号的 base_url 可能是 CC/Responses 基址
//     （/zen/go/v1）或 Anthropic 基址（/zen/go），甚至为空。这是有意取舍：平台 +
//     模式已是权威来源，且账号指向自建代理/中转时 key 仍是官方 OpenCode key，从
//     官方端点取用量恰恰是正确数据源，强制要求官方 host 会破坏这类合法用法；
//     前提假设是该账号的 api_key 为官方 OpenCode Go 订阅 key。
//   - 其它平台：仅限挂载白名单（isOpenCodeGoUsageMountPlatform）内的 API Key 账号，
//     以 base_url 严格指向官方 OpenCode Go 基址判定（见 isOpenCodeGoBaseURL）。
//
// 两种情况都要求 account.Type == AccountTypeAPIKey。
func IsOpenCodeGoUsageAccount(account *Account) bool {
	if account == nil || account.Type != AccountTypeAPIKey {
		return false
	}
	if account.IsOpenCodeGo() {
		return account.IsOpenCodeGoPlan()
	}
	if !isOpenCodeGoUsageMountPlatform(account.Platform) {
		return false
	}
	baseURL, _ := account.Credentials["base_url"].(string)
	return isOpenCodeGoBaseURL(baseURL)
}

func isOpenCodeGoBaseURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, "?#") {
		return false
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Opaque != "" || !strings.EqualFold(parsed.Scheme, "https") || parsed.User != nil || parsed.ForceQuery || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.RawFragment != "" {
		return false
	}
	hostname := strings.ToLower(parsed.Hostname())
	if hostname != "opencode.ai" {
		return false
	}
	authority := strings.ToLower(parsed.Host)
	if authority != hostname && authority != hostname+":443" {
		return false
	}
	if parsed.RawPath != "" {
		return false
	}
	// 官方两个基址变体：CC/Responses 的 /zen/go/v1 与 Anthropic 的 /zen/go。
	// TrimSuffix 归一尾斜杠后，Zen 基址（/zen、/zen/v1）自然被拒绝。
	path := strings.TrimSuffix(parsed.Path, "/")
	return strings.EqualFold(path, "/zen/go/v1") || strings.EqualFold(path, "/zen/go")
}

// openCodeGoUsageIdentity 返回 OpenCode Go 用量组的身份。host 固定为 opencode.ai、
// 以 api_key 聚合是平台无关的有意设计：同一个 OpenCode Go 订阅 key 无论以
// opencode_go 平台账号存在，还是挂在 openai/anthropic 等挂载平台下，都属于
// 同一组、共享一次外呼与同一份快照。
func OpenCodeGoUsageIdentity(account *Account) map[string]any {
	if !IsOpenCodeGoUsageAccount(account) {
		return nil
	}
	apiKey, ok := account.Credentials["api_key"].(string)
	if !ok || apiKey == "" {
		return nil
	}
	return map[string]any{"host": "opencode.ai", "api_key": apiKey}
}
