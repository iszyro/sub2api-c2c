package account

import (
	"encoding/json"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/pkg/xai"
	"math"
	"net/http"
	"net/url"
	"slices"

	"strconv"
	"strings"
	"time"
)

const FeatureKeyCodexImageGenerationBridge = "codex_image_generation_bridge"

const (
	FeatureKeyCodexImageGenerationExplicitToolPolicy = "codex_image_generation_explicit_tool_policy"

	CodexImageGenerationExplicitToolPolicyAllow = "allow"
	CodexImageGenerationExplicitToolPolicyStrip = "strip"
)

func BoolOverridePtr(v bool) *bool {
	return &v
}

func BoolOverrideFromMap(values map[string]any, keys ...string) *bool {
	if values == nil {
		return nil
	}
	for _, key := range keys {
		if v, ok := values[key].(bool); ok {
			return BoolOverridePtr(v)
		}
	}
	return nil
}

func StringOverrideFromMap(values map[string]any, keys ...string) (string, bool) {
	if values == nil {
		return "", false
	}
	for _, key := range keys {
		if v, ok := values[key].(string); ok {
			return v, true
		}
	}
	return "", false
}

func NormalizeCodexImageGenerationExplicitToolPolicy(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case CodexImageGenerationExplicitToolPolicyStrip, "remove", "drop":
		return CodexImageGenerationExplicitToolPolicyStrip
	default:
		return CodexImageGenerationExplicitToolPolicyAllow
	}
}

func PlatformBoolOverride(values map[string]any, key string, platform string) *bool {
	if values == nil {
		return nil
	}
	if v, ok := values[key].(bool); ok {
		return BoolOverridePtr(v)
	}
	raw, ok := values[key].(map[string]any)
	if !ok {
		return nil
	}
	platform = strings.TrimSpace(platform)
	if platform == "" {
		return nil
	}
	if v, ok := raw[platform].(bool); ok {
		return BoolOverridePtr(v)
	}
	return nil
}

// CodexImageGenerationBridgeOverride returns the channel-level override for Codex
// image_generation bridge injection. Nil means follow the global/account policy.
func (c *Channel) CodexImageGenerationBridgeOverride(platform string) *bool {
	if c == nil {
		return nil
	}
	return PlatformBoolOverride(c.FeaturesConfig, FeatureKeyCodexImageGenerationBridge, platform)
}

// CodexImageGenerationBridgeOverride returns the account-level override for Codex
// image_generation bridge injection. Nil means follow the channel/global policy.
func (a *Account) CodexImageGenerationBridgeOverride() *bool {
	if a == nil || a.Platform != PlatformOpenAI || a.Extra == nil {
		return nil
	}
	if override := BoolOverrideFromMap(a.Extra, FeatureKeyCodexImageGenerationBridge, "codex_image_generation_bridge_enabled"); override != nil {
		return override
	}
	openaiConfig, _ := a.Extra[PlatformOpenAI].(map[string]any)
	return BoolOverrideFromMap(openaiConfig, FeatureKeyCodexImageGenerationBridge, "codex_image_generation_bridge_enabled")
}

// CodexImageGenerationExplicitToolPolicy returns the account-level policy for
// client-provided Codex /responses image_generation tools. Unknown or unset
// values default to allow to preserve existing behavior.

// GeminiCachedContentNamePrefix 是缓存资源名前缀，网关与上游 AI Studio 一致。

// GeminiCachedContentNotFoundMessage 与上游对不存在、已过期或无权访问的缓存返回的文案一致。

// GeminiCachedContentNotFoundResponse 是网关对引用不存在缓存统一返回的 403 响应体（与 AI Studio 上游一致）。

// geminiCachedContentMutationUpstreamTimeout 是修改 / 删除上游缓存的单次调用超时。

// geminiCachedContentMutationLease 是修改意图的租约时长，须覆盖持有者在租约内的全部操作
// （一次上游修改与一次落库，或恢复流程的一次上游回滚与一次落库），租约过期后持有者不会再改动上游。

// geminiCachedContentMutationRecoveryInterval / geminiCachedContentMutationRecoveryBatch 约束后台回滚恢复的节奏；
// geminiCachedContentMutationRecoveryTimeout 是恢复单条记录的落库超时，与一次上游回滚合计不超过租约。

// geminiCachedContentMutationAbandonGrace 是判定"上游缓存必已自行过期"时额外容忍的网关与上游时钟偏差。

// GeminiCachedContentListDefaultPageSize / GeminiCachedContentListMaxPageSize 约束 list 分页。

// GeminiExplicitCacheUpstreamCredentialKey / GeminiExplicitCacheUpstreamMaxTTLCredentialKey 是 API Key 账号凭据里
// 声明上游实现显式缓存接口及其有效期上限的键；调度快照投影须保留它们，候选过滤才能直接判定账号是否支持显式缓存。

func (a *Account) CodexImageGenerationExplicitToolPolicy() string {
	if

	// GeminiExplicitCacheUpstreamEnabled 判断 API Key 账号是否声明其上游实现了显式缓存接口，
	// 并保证缓存只在创建它的上游账号上使用（本系统同版本网关）。

	a == nil || a.Platform != PlatformOpenAI || a.Extra == nil {
		return CodexImageGenerationExplicitToolPolicyAllow
	}
	if policy, ok := StringOverrideFromMap(a.Extra, FeatureKeyCodexImageGenerationExplicitToolPolicy); ok {
		return NormalizeCodexImageGenerationExplicitToolPolicy(policy)
	}
	openaiConfig, _ := a.Extra[PlatformOpenAI].(map[string]any)
	if policy, ok := StringOverrideFromMap(openaiConfig, FeatureKeyCodexImageGenerationExplicitToolPolicy);

	// GeminiExplicitCacheUpstreamMaxTTL 返回上游网关允许的缓存最长有效期；0 表示未配置。

	// Official xAI Imagine image-edit limit.

	// AccountExtraOpenAIImageSizeTiers 是账号允许承接的生图尺寸档位列表，档位口径与
	// ClassifyImageBillingTier 一致（1K/2K/4K）。缺省、空列表或三档齐全表示不限。

	// openAIImageSizeTestSizes 是测试连接按账号最低允许档位发送的尺寸，各档取该档内的常用尺寸。

	// OpenAIImageSizeTiers 按 1K、2K、4K 顺序返回账号限定的尺寸档位；不限时返回 nil。

	// SupportsOpenAIImageSizeTier 报告账号是否允许承接该尺寸档位。

	// OpenAIImageTestSize 返回测试连接应发送的尺寸：不限档位时为空（沿用上游默认），
	// 否则取账号最低允许档位的代表尺寸。

	// Compatible provider models require the API-key Images passthrough path.

	// ChatGPT internal API for OAuth accounts

	// OpenAI Platform API for API Key accounts (fallback)

	// 粘性会话TTL
	// 与真实 Codex CLI 的 User-Agent 结构对齐：
	// {originator}/{version} ({OS} {OS_version}; {arch}) {terminal}
	// 缺少 OS/架构/终端后缀的形态易被上游指纹识别为非官方客户端。
	// 该后缀是 UA 形态的唯一定义处，buildCodexCLIUserAgent 按运行时版本号复用它。

	// codexCLIUserAgent 是编译期兜底 UA；运行时优先使用由后台版本号拼出的规范 UA。
	// 版本段必须来自 codexCLIVersion：UA 与 version 头是同一个版本声明的两个出口，
	// 各自硬编码会漂移成互相矛盾的身份。

	// codex_cli_only 拒绝时单个请求头日志长度上限（字符）

	// OpenAI WS Mode 失败后的重连次数上限（不含首次尝试）。
	// 与 Codex 客户端保持一致：失败后最多重连 5 次。

	// 上游错误体只需要提取错误 JSON/日志摘要，默认 512KiB 避免错误风暴叠加大请求体。

	// OpenAI WS Mode 重连退避默认值（可由配置覆盖）。

	// codexCLIVersion 是网关对上游声明的 Codex 客户端版本，同时供 codexCLIUserAgent
	// 与 version 头使用。上游 /backend-api/codex 会按客户端身份进行风控分层，
	// 陈旧版本可能被优先丢弃（HTTP 200 + 流内 server_is_overloaded）；非官方客户端配不出
	// 官方身份时整体回退到本常量，因此它必须跟随官方 CLI 的当前发布版本，
	// 落后多个版本会让这些请求稳定落在被优先丢弃的一侧。

	// Codex 限额快照仅用于后台展示/诊断，不需要每个成功请求都立即落库。

	// 配额自动暂停时，超过该时长仍未刷新的 used% 快照视为陈旧，不再据此暂停账号。
	// 被暂停的账号收不到流量，其快照永远不会从上游响应头刷新；该兜底让账号在快照
	// 陈旧时放行一次请求，从而通过正常响应头自愈，而无需等待整个窗口（5h/7d）重置。

	// mapAntigravityModel 获取映射后的模型名
	// 完全依赖映射配置：账户映射（通配符）→ 默认映射兜底（DefaultAntigravityModelMapping）
	// 注意：返回空字符串表示模型不被支持，调度时会过滤掉该账号

	// 获取映射表（未配置时自动使用 DefaultAntigravityModelMapping）

	// 无映射配置（非 Antigravity 平台）

	// 通过映射表查询（支持精确匹配 + 通配符）

	// 判断是否映射成功（mapped != requestedModel 说明找到了映射规则）

	// 如果 mapped == requestedModel，检查是否在映射表中配置（精确或通配符）
	// 这区分两种情况：
	// 1. 映射表中有 "model-a": "model-a"（显式透传）→ 返回 model-a
	// 2. 通配符匹配 "claude-*": "claude-sonnet-4-5" 恰好目标等于请求名 → 返回 model-a
	// 3. 映射表中没有 model-a 的配置 → 返回空（不支持）

	// 未在映射表中配置的模型，返回空字符串（不支持）

	// applyThinkingModelSuffix 根据 thinking 配置调整模型名
	// 当映射结果是 claude-sonnet-4-5 且请求开启了 thinking 时，改为 claude-sonnet-4-5-thinking

	ok {
		return NormalizeCodexImageGenerationExplicitToolPolicy(policy)
	}
	return CodexImageGenerationExplicitToolPolicyAllow
}

const (
	GeminiCachedContentNamePrefix = "cachedContents/"

	GeminiCachedContentNotFoundMessage = "CachedContent not found (or permission denied)"

	GeminiCachedContentNotFoundResponse = `{"error":{"code":403,"message":"CachedContent not found (or permission denied)","status":"PERMISSION_DENIED"}}`

	GeminiCachedContentDefaultTTL          = time.Hour
	GeminiCachedContentDefaultMaxTTL       = 24 * time.Hour
	GeminiCachedContentDisplayNameMaxRunes = 128
	GeminiCachedContentUpstreamTagPrefix   = "s2a-"
	GeminiCachedContentResponseMaxBytes    = 4 << 20
	GeminiCachedContentUpstreamTimeout     = 5 * time.Minute
	GeminiCachedContentOfficialHost        = "generativelanguage.googleapis.com"

	GeminiCachedContentMutationUpstreamTimeout = 30 * time.Second

	GeminiCachedContentMutationLease = 2 * time.Minute

	GeminiCachedContentMutationRecoveryInterval = time.Minute
	GeminiCachedContentMutationRecoveryBatch    = 50
	GeminiCachedContentMutationRecoveryTimeout  = time.Minute

	GeminiCachedContentMutationAbandonGrace = time.Hour

	GeminiCachedContentListDefaultPageSize = 50
	GeminiCachedContentListMaxPageSize     = 1000
)

const (
	GeminiExplicitCacheUpstreamCredentialKey       = "explicit_cache_upstream"
	GeminiExplicitCacheUpstreamMaxTTLCredentialKey = "explicit_cache_upstream_max_ttl_seconds"
)

func (a *Account) GeminiExplicitCacheUpstreamEnabled() bool {
	if a == nil || a.Type != AccountTypeAPIKey || a.Credentials == nil {
		return false
	}
	enabled, _ := a.Credentials[GeminiExplicitCacheUpstreamCredentialKey].(bool)
	return enabled
}

func (a *Account) GeminiExplicitCacheUpstreamMaxTTL() time.Duration {
	if !a.GeminiExplicitCacheUpstreamEnabled() {
		return 0
	}
	var seconds float64
	switch v := a.Credentials[GeminiExplicitCacheUpstreamMaxTTLCredentialKey].(type) {
	case float64:
		seconds = v
	case int:
		seconds = float64(v)
	case int64:
		seconds = float64(v)
	case json.Number:
		seconds, _ = v.Float64()
	case string:
		seconds, _ = strconv.ParseFloat(strings.TrimSpace(v), 64)
	}
	if seconds <= 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return 0
	}
	return time.Duration(seconds) * time.Second
}

func IsOfficialGeminiAPIBaseURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	path := strings.TrimRight(u.Path, "/")
	return strings.EqualFold(u.Scheme, "https") &&
		strings.EqualFold(u.Hostname(), GeminiCachedContentOfficialHost) &&
		u.Port() == "" && path == "" && u.RawQuery == ""
}

type GrokMediaEndpoint string

const (
	GrokMediaEndpointImagesGenerations GrokMediaEndpoint = "images_generations"
	GrokMediaEndpointImagesEdits       GrokMediaEndpoint = "images_edits"
	GrokMediaEndpointVideosGenerations GrokMediaEndpoint = "videos_generations"
	GrokMediaEndpointVideosEdits       GrokMediaEndpoint = "videos_edits"
	GrokMediaEndpointVideosExtensions  GrokMediaEndpoint = "videos_extensions"
	GrokMediaEndpointVideoStatus       GrokMediaEndpoint = "video_status"
	GrokMediaEndpointVideoContent      GrokMediaEndpoint = "video_content"

	GrokMediaMaxEditSourceImages = 3
)

func (e GrokMediaEndpoint) RequiresRequestBody() bool {
	return !e.IsVideoLookupRequest()
}

func (e GrokMediaEndpoint) IsVideoLookupRequest() bool {
	return e == GrokMediaEndpointVideoStatus || e == GrokMediaEndpointVideoContent || e == SeedanceEndpointStatus || e == SeedanceEndpointDelete
}

func (e GrokMediaEndpoint) IsGenerationRequest() bool {
	if e == SeedanceEndpointCreate {
		return true
	}
	switch e {
	case GrokMediaEndpointImagesGenerations, GrokMediaEndpointImagesEdits, GrokMediaEndpointVideosGenerations, GrokMediaEndpointVideosEdits, GrokMediaEndpointVideosExtensions:
		return true
	default:
		return false
	}
}

func (e GrokMediaEndpoint) HttpMethod() string {
	if e.IsVideoLookupRequest() {
		return http.MethodGet
	}
	return http.MethodPost
}

func IsGrokCLIProxyTarget(rawURL string) bool {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	return err == nil && strings.EqualFold(parsed.Hostname(), "cli-chat-proxy.grok.com")
}

const AccountExtraOpenAIImageSizeTiers = "openai_image_size_tiers"

var openAIImageSizeTierOrder = []string{ImageBillingSize1K, ImageBillingSize2K, ImageBillingSize4K}

var openAIImageSizeTestSizes = map[string]string{
	ImageBillingSize1K: "1024x1024",
	ImageBillingSize2K: "1536x1024",
	ImageBillingSize4K: "3840x2160",
}

func (a *Account) OpenAIImageSizeTiers() []string {
	if a == nil || a.Extra == nil {
		return nil
	}
	var values []string
	switch raw := a.Extra[AccountExtraOpenAIImageSizeTiers].(type) {
	case []any:
		for _, item := range raw {
			if value, ok := item.(string); ok {
				values = append(values, value)
			}
		}
	case []string:
		values = raw
	}
	tiers := make([]string, 0, len(openAIImageSizeTierOrder))
	for _, tier := range openAIImageSizeTierOrder {
		for _, value := range values {
			if strings.EqualFold(strings.TrimSpace(value), tier) {
				tiers = append(tiers, tier)
				break
			}
		}
	}
	if len(tiers) == 0 || len(tiers) == len(openAIImageSizeTierOrder) {
		return nil
	}
	return tiers
}

func (a *Account) SupportsOpenAIImageSizeTier(tier string) bool {
	tiers := a.OpenAIImageSizeTiers()
	return tiers == nil || slices.Contains(tiers, tier)
}

func (a *Account) OpenAIImageTestSize() string {
	tiers := a.OpenAIImageSizeTiers()
	if len(tiers) == 0 {
		return ""
	}
	return openAIImageSizeTestSizes[tiers[0]]
}

type OpenAIImagesCapability string

const (
	OpenAIImagesCapabilityBasic  OpenAIImagesCapability = "images-basic"
	OpenAIImagesCapabilityNative OpenAIImagesCapability = "images-native"

	OpenAIImagesCapabilityAPIKey OpenAIImagesCapability = "images-apikey"
)
const (
	SeedanceEndpointCreate           GrokMediaEndpoint        = "seedance_create"
	SeedanceEndpointStatus           GrokMediaEndpoint        = "seedance_status"
	SeedanceEndpointDelete           GrokMediaEndpoint        = "seedance_delete"
	OpenAIEndpointCapabilitySeedance OpenAIEndpointCapability = "seedance"
)

func (e GrokMediaEndpoint) IsSeedance() bool {
	return e == SeedanceEndpointCreate || e == SeedanceEndpointStatus || e == SeedanceEndpointDelete
}

const (
	GrokComposerImageBridgeVisionModel     = "grok-build-0.1"
	GrokComposerImageBridgeMaxOutputTokens = 512
	GrokCLIVersion                         = xai.CLIClientVersion
	GrokDefaultResponsesModel              = "grok-4.5"
	GrokRateLimitFallbackCooldown          = 2 * time.Minute
	GrokRateLimitRepeatCooldown            = 10 * time.Minute
	GrokRateLimitSustainedCooldown         = 30 * time.Minute
	GrokRateLimitMaxAdaptiveCooldown       = time.Hour
	GrokRateLimitBackoffQuietPeriod        = time.Hour
)
const (
	ChatgptCodexURL = "https://chatgpt.com/backend-api/codex/responses"

	OpenaiPlatformAPIURL            = "https://api.openai.com/v1/responses"
	OpenaiPlatformAPIInputTokensURL = "https://api.openai.com/v1/responses/input_tokens"
	OpenaiStickySessionTTL          = time.Hour

	CodexCLIUserAgentSuffix = " (Ubuntu 22.4.0; x86_64) xterm-256color"

	CodexCLIUserAgent = openai.CodexDefaultOriginator + "/" + CodexCLIVersion + CodexCLIUserAgentSuffix

	CodexCLIOnlyHeaderValueMaxBytes = 256

	OpenAIWSReconnectRetryLimit = 5

	OpenAIUpstreamErrorBodyReadLimit int64 = 512 << 10

	OpenAIWSRetryBackoffInitialDefault = 120 * time.Millisecond
	OpenAIWSRetryBackoffMaxDefault     = 2 * time.Second
	OpenAIWSRetryJitterRatioDefault    = 0.2
	OpenAICompactSessionSeedKey        = "openai_compact_session_seed"
	OpenAIUpstreamEndpointContextKey   = "openai_actual_upstream_endpoint"

	CodexCLIVersion = "0.146.0"

	OpenAICodexSnapshotPersistMinInterval = 30 * time.Second

	OpenAICodexAutoPauseStaleAfter = 2 * time.Hour
)

func MapAntigravityModel(account *Account, requestedModel string) string {
	if account == nil {
		return ""
	}
	requestedModel = strings.TrimPrefix(requestedModel, "models/")

	mapping := account.GetModelMapping()
	if len(mapping) == 0 {
		return ""
	}

	mapped := account.GetMappedModel(requestedModel)

	if mapped != requestedModel {
		return mapped
	}

	if account.IsModelSupported(requestedModel) {
		return requestedModel
	}

	return ""
}

func ApplyThinkingModelSuffix(mappedModel string, thinkingEnabled bool) string {
	if !thinkingEnabled {
		return mappedModel
	}
	if mappedModel == "claude-sonnet-4-5" {
		return "claude-sonnet-4-5-thinking"
	}
	return mappedModel
}
func IsOfficialCommandCodeHost(targetURL string) bool {
	parsed, err := url.Parse(targetURL)
	if err != nil {
		return false
	}
	return strings.EqualFold(parsed.Scheme, "https") && strings.EqualFold(parsed.Hostname(), "api.commandcode.ai")
}
