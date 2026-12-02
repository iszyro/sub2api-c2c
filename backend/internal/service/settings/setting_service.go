package settings

import (
	context "context"
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	xai "github.com/Wei-Shaw/sub2api/internal/pkg/xai"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	singleflight "golang.org/x/sync/singleflight"
	strings "strings"
	sync "sync"
	atomic "sync/atomic"
)

const (
	GrokDefaultBaseURLModeAPI     = "api"
	GrokDefaultBaseURLModeUSEast1 = "us-east-1"
	GrokDefaultBaseURLModeUSWest2 = "us-west-2"
	GrokDefaultBaseURLModeEUWest1 = "eu-west-1"
	GrokDefaultBaseURLModeCLI     = "cli"
)

func normalizeGrokDefaultBaseURLMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case GrokDefaultBaseURLModeAPI:
		return GrokDefaultBaseURLModeAPI
	case GrokDefaultBaseURLModeUSEast1:
		return GrokDefaultBaseURLModeUSEast1
	case GrokDefaultBaseURLModeUSWest2:
		return GrokDefaultBaseURLModeUSWest2
	case GrokDefaultBaseURLModeEUWest1:
		return GrokDefaultBaseURLModeEUWest1
	case GrokDefaultBaseURLModeCLI:
		return GrokDefaultBaseURLModeCLI
	default:
		return GrokDefaultBaseURLModeCLI
	}
}

func GrokBaseURLForMode(mode string) string {
	switch normalizeGrokDefaultBaseURLMode(mode) {
	case GrokDefaultBaseURLModeAPI:
		return xai.DefaultBaseURL
	case GrokDefaultBaseURLModeUSEast1:
		return xai.DefaultUSEast1BaseURL
	case GrokDefaultBaseURLModeUSWest2:
		return xai.DefaultUSWest2BaseURL
	case GrokDefaultBaseURLModeEUWest1:
		return xai.DefaultEUWest1BaseURL
	default:
		return xai.DefaultCLIBaseURL
	}
}

func (s *SettingService) GetGrokDefaultBaseURLMode(ctx context.Context) string {
	if s == nil || s.SettingRepo == nil {
		return GrokDefaultBaseURLModeCLI
	}
	dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), gatewayForwardingDBTimeout)
	defer cancel()
	raw, err := s.SettingRepo.GetValue(dbCtx, svc_contracts.SettingKeyGrokDefaultBaseURLMode)
	if err != nil {
		return GrokDefaultBaseURLModeCLI
	}
	return normalizeGrokDefaultBaseURLMode(raw)
}

func (s *SettingService) GetGrokDefaultBaseURL(ctx context.Context) string {
	return GrokBaseURLForMode(s.GetGrokDefaultBaseURLMode(ctx))
}

func (s *SettingService) ResolveGrokBaseURL(ctx context.Context, account *svc_contracts.Account) string {
	def := xai.DefaultCLIBaseURL
	if s != nil {
		def = s.GetGrokDefaultBaseURL(ctx)
	}
	if account == nil {
		return def
	}
	return account.GetGrokBaseURLOr(def)
}

var (
	ErrRegistrationDisabled   = infraerrors.Forbidden("REGISTRATION_DISABLED", "registration is currently disabled")
	ErrDefaultSubGroupInvalid = infraerrors.BadRequest(
		"DEFAULT_SUBSCRIPTION_GROUP_INVALID",
		"default subscription group must exist and be subscription type",
	)
	ErrDefaultSubGroupDuplicate = infraerrors.BadRequest(
		"DEFAULT_SUBSCRIPTION_GROUP_DUPLICATE",
		"default subscription group cannot be duplicated",
	)
)

// DefaultSubscriptionGroupReader validates group references used by default subscriptions.
type DefaultSubscriptionGroupReader interface {
	GetByID(ctx context.Context, id int64) (*svc_contracts.Group, error)
}

// WebSearchManagerBuilder creates a websearch.Manager from config (injected by infra layer).
// proxyURLs maps proxy ID to resolved URL for provider-level proxy support.
type WebSearchManagerBuilder func(cfg *svc_contracts.WebSearchEmulationConfig, proxyURLs map[int64]string)

// SettingService 系统设置服务
type SettingService struct {
	ScopedAdminKeyRepo          ScopedAdminKeyRepository        `json:"-" yaml:"-" xml:"-"`
	SettingRepo                 svc_contracts.SettingRepository `json:"-" yaml:"-" xml:"-"`
	defaultSubGroupReader       DefaultSubscriptionGroupReader
	proxyRepo                   svc_contracts.ProxyRepository // for resolving websearch provider proxy URLs
	Cfg                         *config.Config                `json:"-" yaml:"-" xml:"-"`
	onUpdate                    func()                        // Callback when settings are updated (for cache invalidation)
	version                     string                        // Application version
	webSearchManagerBuilder     WebSearchManagerBuilder
	antigravityUAVersionCache   atomic.Value // *cachedAntigravityUserAgentVersion
	antigravityUAVersionSF      singleflight.Group
	openAICodexUACache          atomic.Value // *cachedOpenAICodexUserAgent
	openAICodexUASF             singleflight.Group
	openAICodexVersionCache     atomic.Value // *cachedOpenAICodexClientVersion
	openAICodexVersionSF        singleflight.Group
	claudeCodeVersionCache      atomic.Value // *cachedClaudeCodeClientVersion
	claudeCodeVersionSF         singleflight.Group
	codexRestrictionPolicyCache atomic.Value // *cachedCodexRestrictionPolicy
	codexRestrictionPolicySF    singleflight.Group

	cyberSessionBlockRuntimeMu    sync.Mutex
	CyberSessionBlockRuntimeCache atomic.Value `json:"-" yaml:"-" xml:"-"` // *cachedCyberSessionBlockRuntime
	cyberSessionBlockRuntimeSF    singleflight.Group

	// panelRateLimitCache 面板 API 限流配置进程内缓存（*cachedPanelRateLimitSettings）。
	// 面板每个认证请求都会读取，禁止在热路径上直接访问 DB。
	panelRateLimitCache atomic.Value
	panelRateLimitSF    singleflight.Group

	// registrationEmailBlacklistCache 精确邮箱黑名单进程内缓存（*registrationEmailBlacklistIndex，60s TTL）。
	// 公开的注册与发码接口每次请求都会读取，禁止在热路径上直接访问 DB。
	// registrationEmailBlacklistMu 串行化刷新时的「读 DB + 写缓存」与保存后的写缓存，
	// 避免进行中的刷新用旧名单覆盖刚保存的名单。
	registrationEmailBlacklistMu    sync.Mutex
	RegistrationEmailBlacklistCache atomic.Value `json:"-" yaml:"-" xml:"-"`
	registrationEmailBlacklistSF    singleflight.Group

	// openAIQuotaAutoPauseSettingsCache holds the most recently observed quota auto-pause
	// settings. GetOpenAIQuotaAutoPauseSettings reads this atomic.Value on the request hot
	// path without ever blocking on the DB; when the cached entry expires, a background
	// goroutine refreshes it via openAIQuotaAutoPauseSettingsSF (stale-while-revalidate).
	// This per-service field also gives tests natural isolation — each SettingService
	// instance owns its own cache, no shared package-level state.
	openAIQuotaAutoPauseSettingsCache atomic.Value // *cachedOpenAIQuotaAutoPauseSettings
	openAIQuotaAutoPauseSettingsSF    singleflight.Group
	openAIAPIKeyHealthBreakerCache    atomic.Value // *cachedOpenAIAPIKeyHealthBreakerSettings

	channelMonitorRuntimeListenersMu sync.Mutex
	channelMonitorRuntimeListeners   []func()
}

type AuthSourceDefaultSettings struct {
	Email                        svc_contracts.ProviderDefaultGrantSettings
	LinuxDo                      svc_contracts.ProviderDefaultGrantSettings
	OIDC                         svc_contracts.ProviderDefaultGrantSettings
	WeChat                       svc_contracts.ProviderDefaultGrantSettings
	GitHub                       svc_contracts.ProviderDefaultGrantSettings
	Google                       svc_contracts.ProviderDefaultGrantSettings
	DingTalk                     svc_contracts.ProviderDefaultGrantSettings
	ForceEmailOnThirdPartySignup bool
}

type AuthSourceDefaultKeySet struct {
	// source 是 auth source 标识（如 "email"、"github"），仅用于 parse 时
	// slog.Warn 诊断输出，不再参与 key 拼接（platformQuotas 字段已存完整 key）。
	source           string
	balance          string
	concurrency      string
	subscriptions    string
	grantOnSignup    string
	grantOnFirstBind string
	platformQuotas   string // SettingKeyAuthSourcePlatformQuotas(source)
}

var (
	emailAuthSourceDefaultKeys = AuthSourceDefaultKeySet{
		source:           "email",
		balance:          svc_contracts.SettingKeyAuthSourceDefaultEmailBalance,
		concurrency:      svc_contracts.SettingKeyAuthSourceDefaultEmailConcurrency,
		subscriptions:    svc_contracts.SettingKeyAuthSourceDefaultEmailSubscriptions,
		grantOnSignup:    svc_contracts.SettingKeyAuthSourceDefaultEmailGrantOnSignup,
		grantOnFirstBind: svc_contracts.SettingKeyAuthSourceDefaultEmailGrantOnFirstBind,
		platformQuotas:   SettingKeyAuthSourcePlatformQuotas("email"),
	}
	linuxDoAuthSourceDefaultKeys = AuthSourceDefaultKeySet{
		source:           "linuxdo",
		balance:          svc_contracts.SettingKeyAuthSourceDefaultLinuxDoBalance,
		concurrency:      svc_contracts.SettingKeyAuthSourceDefaultLinuxDoConcurrency,
		subscriptions:    svc_contracts.SettingKeyAuthSourceDefaultLinuxDoSubscriptions,
		grantOnSignup:    svc_contracts.SettingKeyAuthSourceDefaultLinuxDoGrantOnSignup,
		grantOnFirstBind: svc_contracts.SettingKeyAuthSourceDefaultLinuxDoGrantOnFirstBind,
		platformQuotas:   SettingKeyAuthSourcePlatformQuotas("linuxdo"),
	}
	oidcAuthSourceDefaultKeys = AuthSourceDefaultKeySet{
		source:           "oidc",
		balance:          svc_contracts.SettingKeyAuthSourceDefaultOIDCBalance,
		concurrency:      svc_contracts.SettingKeyAuthSourceDefaultOIDCConcurrency,
		subscriptions:    svc_contracts.SettingKeyAuthSourceDefaultOIDCSubscriptions,
		grantOnSignup:    svc_contracts.SettingKeyAuthSourceDefaultOIDCGrantOnSignup,
		grantOnFirstBind: svc_contracts.SettingKeyAuthSourceDefaultOIDCGrantOnFirstBind,
		platformQuotas:   SettingKeyAuthSourcePlatformQuotas("oidc"),
	}
	weChatAuthSourceDefaultKeys = AuthSourceDefaultKeySet{
		source:           "wechat",
		balance:          svc_contracts.SettingKeyAuthSourceDefaultWeChatBalance,
		concurrency:      svc_contracts.SettingKeyAuthSourceDefaultWeChatConcurrency,
		subscriptions:    svc_contracts.SettingKeyAuthSourceDefaultWeChatSubscriptions,
		grantOnSignup:    svc_contracts.SettingKeyAuthSourceDefaultWeChatGrantOnSignup,
		grantOnFirstBind: svc_contracts.SettingKeyAuthSourceDefaultWeChatGrantOnFirstBind,
		platformQuotas:   SettingKeyAuthSourcePlatformQuotas("wechat"),
	}
	gitHubAuthSourceDefaultKeys = AuthSourceDefaultKeySet{
		source:           "github",
		balance:          svc_contracts.SettingKeyAuthSourceDefaultGitHubBalance,
		concurrency:      svc_contracts.SettingKeyAuthSourceDefaultGitHubConcurrency,
		subscriptions:    svc_contracts.SettingKeyAuthSourceDefaultGitHubSubscriptions,
		grantOnSignup:    svc_contracts.SettingKeyAuthSourceDefaultGitHubGrantOnSignup,
		grantOnFirstBind: svc_contracts.SettingKeyAuthSourceDefaultGitHubGrantOnFirstBind,
		platformQuotas:   SettingKeyAuthSourcePlatformQuotas("github"),
	}
	googleAuthSourceDefaultKeys = AuthSourceDefaultKeySet{
		source:           "google",
		balance:          svc_contracts.SettingKeyAuthSourceDefaultGoogleBalance,
		concurrency:      svc_contracts.SettingKeyAuthSourceDefaultGoogleConcurrency,
		subscriptions:    svc_contracts.SettingKeyAuthSourceDefaultGoogleSubscriptions,
		grantOnSignup:    svc_contracts.SettingKeyAuthSourceDefaultGoogleGrantOnSignup,
		grantOnFirstBind: svc_contracts.SettingKeyAuthSourceDefaultGoogleGrantOnFirstBind,
		platformQuotas:   SettingKeyAuthSourcePlatformQuotas("google"),
	}
	dingTalkAuthSourceDefaultKeys = AuthSourceDefaultKeySet{
		source:           "dingtalk",
		balance:          svc_contracts.SettingKeyAuthSourceDefaultDingTalkBalance,
		concurrency:      svc_contracts.SettingKeyAuthSourceDefaultDingTalkConcurrency,
		subscriptions:    svc_contracts.SettingKeyAuthSourceDefaultDingTalkSubscriptions,
		grantOnSignup:    svc_contracts.SettingKeyAuthSourceDefaultDingTalkGrantOnSignup,
		grantOnFirstBind: svc_contracts.SettingKeyAuthSourceDefaultDingTalkGrantOnFirstBind,
		platformQuotas:   SettingKeyAuthSourcePlatformQuotas("dingtalk"),
	}
)

// NewSettingService 创建系统设置服务实例
func NewSettingService(settingRepo svc_contracts.SettingRepository, cfg *config.Config) *SettingService {
	return &SettingService{
		SettingRepo: settingRepo,
		Cfg:         cfg,
	}
}

// SetDefaultSubscriptionGroupReader injects an optional group reader for default subscription validation.
func (s *SettingService) SetDefaultSubscriptionGroupReader(reader DefaultSubscriptionGroupReader) {
	s.defaultSubGroupReader = reader
}

// SetProxyRepository injects a proxy repo for resolving websearch provider proxy URLs.
func (s *SettingService) SetProxyRepository(repo svc_contracts.ProxyRepository) {
	s.proxyRepo = repo
}

func (s *SettingService) LoadForwardedClientIPSettings(ctx context.Context) error {
	if s == nil || s.Cfg == nil || s.SettingRepo == nil {
		return nil
	}

	values, err := s.SettingRepo.GetMultiple(ctx, []string{
		svc_contracts.SettingKeyAPIKeyACLTrustForwardedIP,
		svc_contracts.SettingKeyForwardedClientIPHeaders,
		svc_contracts.SettingKeyForwardedClientIPModeV2,
	})
	if err != nil {
		s.Cfg.SetForwardedClientIPSettings(false, nil)
		return fmt.Errorf("get forwarded client ip settings: %w", err)
	}

	enabled := s.Cfg.Security.TrustForwardedIPForAPIKeyACL
	headers := s.Cfg.ForwardedClientIPSettings().Headers
	storedValue, hasStoredValue := values[svc_contracts.SettingKeyAPIKeyACLTrustForwardedIP]
	if hasStoredValue {
		enabled = storedValue == "true"
	}

	var headersErr error
	if storedHeaders, ok := values[svc_contracts.SettingKeyForwardedClientIPHeaders]; ok {
		headers, headersErr = parseForwardedClientIPHeadersSetting(storedHeaders)
		if headersErr != nil {
			enabled = false
			headers = []string{}
			headersErr = fmt.Errorf("load forwarded client ip headers: %w", headersErr)
		}
	}

	updates := make(map[string]string)
	if _, hasStoredHeaders := values[svc_contracts.SettingKeyForwardedClientIPHeaders]; !hasStoredHeaders {
		headersJSON, marshalErr := json.Marshal(headers)
		if marshalErr != nil {
			headers = []string{}
			headersErr = errors.Join(headersErr, fmt.Errorf("marshal forwarded client ip headers: %w", marshalErr))
			headersJSON = []byte("[]")
		}
		updates[svc_contracts.SettingKeyForwardedClientIPHeaders] = string(headersJSON)
	}
	if values[svc_contracts.SettingKeyForwardedClientIPModeV2] != "true" {
		updates[svc_contracts.SettingKeyForwardedClientIPModeV2] = "true"
		// Before this migration, new installations persisted false by default.
		// Restore compatibility only when no trusted-proxy policy was configured.
		if headersErr == nil && hasStoredValue && !enabled && !s.Cfg.Server.TrustedProxiesConfigured {
			enabled = true
			updates[svc_contracts.SettingKeyAPIKeyACLTrustForwardedIP] = "true"
		}
	}
	if len(updates) > 0 {
		if err := s.SettingRepo.SetMultiple(ctx, updates); err != nil {
			s.Cfg.SetForwardedClientIPSettings(enabled, headers)
			return errors.Join(headersErr, fmt.Errorf("migrate forwarded client ip setting: %w", err))
		}
	}

	s.Cfg.SetForwardedClientIPSettings(enabled, headers)
	return headersErr
}

// GetAllSettings 获取所有系统设置
func (s *SettingService) GetAllSettings(ctx context.Context) (*SystemSettings, error) {
	settings, err := s.SettingRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all settings: %w", err)
	}

	return s.ParseSettings(settings), nil
}

// SetOnUpdateCallback sets a callback function to be called when settings are updated
// This is used for cache invalidation (e.g., HTML cache in frontend server)
func (s *SettingService) SetOnUpdateCallback(callback func()) {
	s.onUpdate = callback
}

// SubscribeChannelMonitorRuntime registers a listener that is invoked after
// settings are successfully persisted (and process caches refreshed).
// Used by ChannelMonitorRunner / ChannelMonitorV2Aggregator for immediate
// mode flips without waiting for poll intervals.
func (s *SettingService) SubscribeChannelMonitorRuntime(listener func()) (unsubscribe func()) {
	if s == nil || listener == nil {
		return func() {}
	}
	s.channelMonitorRuntimeListenersMu.Lock()
	s.channelMonitorRuntimeListeners = append(s.channelMonitorRuntimeListeners, listener)
	idx := len(s.channelMonitorRuntimeListeners) - 1
	s.channelMonitorRuntimeListenersMu.Unlock()
	return func() {
		s.channelMonitorRuntimeListenersMu.Lock()
		defer s.channelMonitorRuntimeListenersMu.Unlock()
		if idx < 0 || idx >= len(s.channelMonitorRuntimeListeners) {
			return
		}
		s.channelMonitorRuntimeListeners[idx] = nil
	}
}

func (s *SettingService) notifyChannelMonitorRuntimeListeners() {
	if s == nil {
		return
	}
	s.channelMonitorRuntimeListenersMu.Lock()
	listeners := make([]func(), 0, len(s.channelMonitorRuntimeListeners))
	for _, l := range s.channelMonitorRuntimeListeners {
		if l != nil {
			listeners = append(listeners, l)
		}
	}
	s.channelMonitorRuntimeListenersMu.Unlock()
	for _, l := range listeners {
		func(fn func()) {
			defer func() {
				if recovered := recover(); recovered != nil {
					_ = recovered // keep settings path healthy
				}
			}()
			fn()
		}(l)
	}
}

// SetVersion sets the application version for injection into public settings
func (s *SettingService) SetVersion(version string) {
	s.version = version
}

// getStringOrDefault 获取字符串值或默认值
func (s *SettingService) getStringOrDefault(settings map[string]string, key, defaultValue string) string {
	if value, ok := settings[key]; ok && value != "" {
		return value
	}
	return defaultValue
}
