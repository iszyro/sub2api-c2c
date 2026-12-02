package contracts

import (
	fmt "fmt"

	url "net/url"

	strings "strings"

	time "time"

	openai "github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	xai "github.com/Wei-Shaw/sub2api/internal/pkg/xai"
)

// chatgptCodexModelsURL is the ChatGPT Codex models manifest endpoint.
// Package-level variable so tests can point it at a stub server.
var ChatgptCodexModelsURL = "https://chatgpt.com/backend-api/codex/models"

const (
	OpenAIModelsCacheBodyLimit = 1 << 20
	// openAIModelsCacheMaxEntries 上限按「账号数 × 客户端版本数 × 代理形态」
	// 估算：缓存同时覆盖 OAuth 与 API Key 账号，且缓存键含 Authorization 与
	// Version 头，不同客户端版本各自占一条；64 条在大规模部署下会被淘汰导致
	// 额外上游请求。单条清单通常几十 KB，512 条最坏内存占用在几十 MB 量级。
	OpenAIModelsCacheMaxEntries = 512
	// 三段时效：≤TTL 为新鲜（直接返回缓存，零上游请求）；TTL 到 StaleTTL 之间
	// 乐观返回旧值并后台单飞刷新（携带上游 ETag，304 续期）；超过 StaleTTL 丢弃
	// 缓存同步等待刷新。TTL 取 1 分钟：manifest 变化低频，1 分钟内同账号重复
	// 请求完全吸收；StaleTTL 取 5 分钟，控制旧内容最长可见时间在分钟级。
	OpenAIModelsCacheTTL              = 60 * time.Second
	OpenAIModelsCacheStaleTTL         = 5 * time.Minute
	CodexModelsManifestRequestTimeout = 15 * time.Second
	CodexAutoModelPrefix              = "codex-auto-"
)

// FilterCodexModelIDsForGroup removes dedicated media-generation models,
// wildcard mapping keys, and Codex automatic modes from a client catalog.
// Automatic modes are retained only when the group's enabled model allowlist
// explicitly selects the exact slug; account model mappings describe routing
// and are not feature opt-ins. Wildcard keys such as "foo-*" are routing
// patterns, not concrete Codex models. When the allowlist is enabled the
// catalog is additionally restricted by FilterForListing (wildcard entries
// expand against the catalog).
func FilterCodexModelIDsForGroup(modelIDs []string, group *Group) []string {
	explicitlyEnabled := make(map[string]struct{})
	if group != nil && group.ModelAllowlistEnabled() {
		for _, modelID := range group.ModelAllowlist.Models {
			modelID = strings.TrimSpace(modelID)
			if strings.HasPrefix(modelID, CodexAutoModelPrefix) {
				explicitlyEnabled[modelID] = struct{}{}
			}
		}
	}

	filtered := make([]string, 0, len(modelIDs))
	for _, modelID := range modelIDs {
		modelID = strings.TrimSpace(modelID)
		if modelID == "" {
			continue
		}
		if IsCodexDedicatedMediaModel(modelID) {
			continue
		}
		if strings.Contains(modelID, "*") {
			continue
		}
		if strings.HasPrefix(modelID, CodexAutoModelPrefix) {
			if _, ok := explicitlyEnabled[modelID]; !ok {
				continue
			}
		}
		filtered = append(filtered, modelID)
	}
	if group != nil && group.ModelAllowlistEnabled() {
		filtered = group.ModelAllowlist.FilterForListing(filtered)
	}
	return filtered
}

func IsCodexDedicatedMediaModel(modelID string) bool {
	canonical := CodexProviderQualifiedModelID(modelID)
	return IsGPTImageGenerationModel(canonical) ||
		IsImageGenerationModel(canonical) ||
		xai.IsGrokImagineModel(modelID)
}

func CodexProviderQualifiedModelID(modelID string) string {
	modelID = strings.TrimSpace(modelID)
	if slash := strings.LastIndexByte(modelID, '/'); slash >= 0 {
		modelID = strings.TrimSpace(modelID[slash+1:])
	}
	return strings.TrimPrefix(modelID, "models/")
}

// OpenAIModelsResponse carries either an OpenAI model list or a Codex manifest
// together with upstream and client caching metadata.
type OpenAIModelsResponse struct {
	Body                         []byte
	ETag                         string
	UpstreamETag                 string `json:"-" yaml:"-" xml:"-"`
	UpstreamSourceBody           []byte `json:"-" yaml:"-" xml:"-"`
	ConvertedFromOpenAIModelList bool   `json:"-" yaml:"-" xml:"-"`
	NotModified                  bool
}

type ConfiguredCodexServiceTier struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func OpenaiCodexDisplayName(modelID string) string {
	normalized := CanonicalizeOpenAIModelAliasSpelling(modelID)
	if normalized == "" {
		return modelID
	}
	for _, model := range openai.DefaultModels {
		if strings.EqualFold(model.ID, normalized) && strings.TrimSpace(model.DisplayName) != "" {
			return model.DisplayName
		}
	}
	return modelID
}

func BuildCodexModelsManifestURL(endpoint string, appendModelsPath bool, clientVersion string) (*url.URL, error) {
	requestURL, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}
	if requestURL.Fragment != "" {
		return nil, fmt.Errorf("URL fragments are not supported")
	}

	query := requestURL.Query()
	requestURL.RawQuery = ""
	requestURL.ForceQuery = false
	if appendModelsPath {
		requestURL, err = url.Parse(BuildOpenAIModelsURL(requestURL.String()))
		if err != nil {
			return nil, err
		}
	}
	query.Set("client_version", clientVersion)
	requestURL.RawQuery = query.Encode()
	return requestURL, nil
}
