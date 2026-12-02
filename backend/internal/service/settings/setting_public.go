package settings

import (
	context "context"
	sha256 "crypto/sha256"
	hex "encoding/hex"
	json "encoding/json"
	fmt "fmt"
	timezone "github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	monitorcore "github.com/Wei-Shaw/sub2api/internal/service/monitor"
	slog "log/slog"
	url "net/url"
	strconv "strconv"
	strings "strings"
)

func normalizeLoginAgreementMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "checkbox":
		return "checkbox"
	default:
		return svc_contracts.DefaultLoginAgreementMode
	}
}

func defaultLoginAgreementDocuments() []LoginAgreementDocument {
	return []LoginAgreementDocument{
		{
			ID:        "terms",
			Title:     "服务条款",
			ContentMD: "",
		},
		{
			ID:        "usage-policy",
			Title:     "使用政策",
			ContentMD: "",
		},
		{
			ID:        "supported-regions",
			Title:     "支持的国家和地区",
			ContentMD: "",
		},
		{
			ID:        "service-specific-terms",
			Title:     "服务特定条款",
			ContentMD: "",
		},
	}
}

func normalizeLoginAgreementDocumentID(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	lastSeparator := false
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			_, _ = b.WriteRune(r)
			lastSeparator = false
			continue
		}
		if r == '-' || r == '_' || r == ' ' || r == '.' || r == '/' {
			if !lastSeparator && b.Len() > 0 {
				if r == '_' {
					_, _ = b.WriteRune('_')
				} else {
					_, _ = b.WriteRune('-')
				}
				lastSeparator = true
			}
		}
	}
	return strings.Trim(b.String(), "-_")
}

func normalizeLoginAgreementDocuments(docs []LoginAgreementDocument) []LoginAgreementDocument {
	normalized := make([]LoginAgreementDocument, 0, len(docs))
	seen := make(map[string]int, len(docs))
	for i, doc := range docs {
		title := strings.TrimSpace(doc.Title)
		content := strings.TrimSpace(doc.ContentMD)
		if title == "" && content == "" {
			continue
		}
		id := normalizeLoginAgreementDocumentID(doc.ID)
		if id == "" {
			sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%s:%s", i, title, content)))
			id = hex.EncodeToString(sum[:])[:12]
		}
		baseID := id
		for suffix := 2; seen[id] > 0; suffix++ {
			id = fmt.Sprintf("%s-%d", baseID, suffix)
		}
		seen[id]++
		normalized = append(normalized, LoginAgreementDocument{
			ID:        id,
			Title:     title,
			ContentMD: content,
		})
	}
	return normalized
}

func parseLoginAgreementDocuments(raw string) []LoginAgreementDocument {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultLoginAgreementDocuments()
	}
	var docs []LoginAgreementDocument
	if err := json.Unmarshal([]byte(raw), &docs); err != nil {
		return defaultLoginAgreementDocuments()
	}
	docs = normalizeLoginAgreementDocuments(docs)
	if len(docs) == 0 {
		return defaultLoginAgreementDocuments()
	}
	return docs
}

func marshalLoginAgreementDocuments(docs []LoginAgreementDocument) (string, error) {
	normalized := normalizeLoginAgreementDocuments(docs)
	if len(normalized) == 0 {
		normalized = defaultLoginAgreementDocuments()
	}
	b, err := json.Marshal(normalized)
	if err != nil {
		return "", fmt.Errorf("marshal login agreement documents: %w", err)
	}
	return string(b), nil
}

func buildLoginAgreementRevision(updatedAt string, docs []LoginAgreementDocument) string {
	normalized := normalizeLoginAgreementDocuments(docs)
	payload, err := json.Marshal(struct {
		UpdatedAt string                   `json:"updated_at"`
		Documents []LoginAgreementDocument `json:"documents"`
	}{
		UpdatedAt: strings.TrimSpace(updatedAt),
		Documents: normalized,
	})
	if err != nil {
		payload = []byte(strings.TrimSpace(updatedAt))
	}
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])[:16]
}

// GetFrontendURL 获取前端基础URL（数据库优先，fallback 到配置文件）
func (s *SettingService) GetFrontendURL(ctx context.Context) string {
	val, err := s.SettingRepo.GetValue(ctx, SettingKeyFrontendURL)
	if err == nil && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return s.Cfg.Server.FrontendURL
}

// GetPublicSettings 获取公开设置（无需登录）
func (s *SettingService) GetPublicSettings(ctx context.Context) (*PublicSettings, error) {
	keys := []string{
		svc_contracts.SettingKeyRegistrationEnabled,
		svc_contracts.SettingKeyEmailVerifyEnabled,
		svc_contracts.SettingKeyForceEmailOnThirdPartySignup,
		svc_contracts.SettingKeyRegistrationEmailSuffixWhitelist,
		svc_contracts.SettingKeyRegistrationEmailDomainQuotaEnabled,
		svc_contracts.SettingKeyPromoCodeEnabled,
		svc_contracts.SettingKeyPasswordResetEnabled,
		svc_contracts.SettingKeyInvitationCodeEnabled,
		svc_contracts.SettingKeyTotpEnabled,
		svc_contracts.SettingKeyPasskeyEnabled,
		svc_contracts.SettingKeyLoginAgreementEnabled,
		svc_contracts.SettingKeyLoginAgreementMode,
		svc_contracts.SettingKeyLoginAgreementUpdatedAt,
		svc_contracts.SettingKeyLoginAgreementDocuments,
		svc_contracts.SettingKeyTurnstileEnabled,
		svc_contracts.SettingKeyTurnstileSiteKey,
		svc_contracts.SettingKeyTencentCaptchaEnabled,
		svc_contracts.SettingKeyTencentCaptchaAppID,
		svc_contracts.SettingKeyTencentCaptchaRegion,
		svc_contracts.SettingKeyAliyunCaptchaEnabled,
		svc_contracts.SettingKeyAliyunCaptchaSceneID,
		svc_contracts.SettingKeyAliyunCaptchaPrefix,
		svc_contracts.SettingKeyAliyunCaptchaRegion,
		svc_contracts.SettingKeyAPIKeyACLTrustForwardedIP,
		svc_contracts.SettingKeySiteName,
		svc_contracts.SettingKeySiteLogo,
		svc_contracts.SettingKeySiteSubtitle,
		SettingKeyAPIBaseURL,
		svc_contracts.SettingKeyContactInfo,
		svc_contracts.SettingKeyDocURL,
		svc_contracts.SettingKeyHomeContent,
		svc_contracts.SettingKeyCompactHomeEnabled,
		svc_contracts.SettingKeyHideCcsImportButton,
		svc_contracts.SettingKeyPurchaseSubscriptionEnabled,
		svc_contracts.SettingKeyPurchaseSubscriptionURL,
		svc_contracts.SettingKeyTableDefaultPageSize,
		svc_contracts.SettingKeyTablePageSizeOptions,
		svc_contracts.SettingKeyCustomMenuItems,
		svc_contracts.SettingKeyCustomEndpoints,
		svc_contracts.SettingKeyLinuxDoConnectEnabled,
		svc_contracts.SettingKeyDingTalkConnectEnabled,
		svc_contracts.SettingKeyWeChatConnectEnabled,
		svc_contracts.SettingKeyWeChatConnectAppID,
		svc_contracts.SettingKeyWeChatConnectAppSecret,
		svc_contracts.SettingKeyWeChatConnectOpenAppID,
		svc_contracts.SettingKeyWeChatConnectOpenAppSecret,
		svc_contracts.SettingKeyWeChatConnectMPAppID,
		svc_contracts.SettingKeyWeChatConnectMPAppSecret,
		svc_contracts.SettingKeyWeChatConnectMobileAppID,
		svc_contracts.SettingKeyWeChatConnectMobileAppSecret,
		svc_contracts.SettingKeyWeChatConnectOpenEnabled,
		svc_contracts.SettingKeyWeChatConnectMPEnabled,
		svc_contracts.SettingKeyWeChatConnectMobileEnabled,
		svc_contracts.SettingKeyWeChatConnectMode,
		svc_contracts.SettingKeyWeChatConnectScopes,
		svc_contracts.SettingKeyWeChatConnectRedirectURL,
		svc_contracts.SettingKeyWeChatConnectFrontendRedirectURL,
		svc_contracts.SettingKeyBackendModeEnabled,
		SettingPaymentEnabled,
		SettingBalancePayDisabled,
		svc_contracts.SettingKeyOIDCConnectEnabled,
		svc_contracts.SettingKeyOIDCConnectProviderName,
		svc_contracts.SettingKeyGitHubOAuthEnabled,
		svc_contracts.SettingKeyGitHubOAuthClientID,
		svc_contracts.SettingKeyGitHubOAuthClientSecret,
		svc_contracts.SettingKeyGoogleOAuthEnabled,
		svc_contracts.SettingKeyGoogleOAuthClientID,
		svc_contracts.SettingKeyGoogleOAuthClientSecret,
		svc_contracts.SettingKeyBalanceLowNotifyEnabled,
		svc_contracts.SettingKeyBalanceLowNotifyThreshold,
		svc_contracts.SettingKeyBalanceLowNotifyRechargeURL,
		svc_contracts.SettingKeyAccountQuotaNotifyEnabled,
		svc_contracts.SettingKeyChannelMonitorEnabled,
		svc_contracts.SettingKeyChannelMonitorMode,
		svc_contracts.SettingKeyChannelMonitorDefaultIntervalSeconds,
		svc_contracts.SettingKeyChannelMonitorHideThroughput,
		svc_contracts.SettingKeyChannelMonitorShowQuota,
		svc_contracts.SettingKeyChannelMonitorHideUserRanking,
		svc_contracts.SettingKeyAvailableChannelsEnabled,
		svc_contracts.SettingKeySubscriptionEnabled,
		svc_contracts.SettingKeyModelPlazaEnabled,
		svc_contracts.SettingKeyModelPlazaRequireAuth,
		svc_contracts.SettingKeyPluginManagementEnabled,
		svc_contracts.SettingKeyAffiliateEnabled,
		svc_contracts.SettingKeyRiskControlEnabled,
		SettingKeyAllowUserViewErrorRequests,
	}

	settings, err := s.SettingRepo.GetMultiple(ctx, keys)
	if err != nil {
		return nil, fmt.Errorf("get public settings: %w", err)
	}

	linuxDoEnabled := false
	if raw, ok := settings[svc_contracts.SettingKeyLinuxDoConnectEnabled]; ok {
		linuxDoEnabled = raw == "true"
	} else {
		linuxDoEnabled = s.Cfg != nil && s.Cfg.LinuxDo.Enabled
	}
	dingTalkEnabled := false
	if raw, ok := settings[svc_contracts.SettingKeyDingTalkConnectEnabled]; ok {
		dingTalkEnabled = raw == "true"
	} else {
		dingTalkEnabled = s.Cfg != nil && s.Cfg.DingTalk.Enabled
	}
	oidcEnabled := false
	if raw, ok := settings[svc_contracts.SettingKeyOIDCConnectEnabled]; ok {
		oidcEnabled = raw == "true"
	} else {
		oidcEnabled = s.Cfg != nil && s.Cfg.OIDC.Enabled
	}
	oidcProviderName := strings.TrimSpace(settings[svc_contracts.SettingKeyOIDCConnectProviderName])
	if oidcProviderName == "" && s.Cfg != nil {
		oidcProviderName = strings.TrimSpace(s.Cfg.OIDC.ProviderName)
	}
	if oidcProviderName == "" {
		oidcProviderName = "OIDC"
	}
	gitHubEnabled := s.emailOAuthPublicEnabled(settings, "github")
	googleEnabled := s.emailOAuthPublicEnabled(settings, "google")
	weChatEnabled, weChatOpenEnabled, weChatMPEnabled, weChatMobileEnabled := s.weChatOAuthCapabilitiesFromSettings(settings)

	// Password reset requires email verification to be enabled
	emailVerifyEnabled := settings[svc_contracts.SettingKeyEmailVerifyEnabled] == "true"
	passwordResetEnabled := emailVerifyEnabled && settings[svc_contracts.SettingKeyPasswordResetEnabled] == "true"
	registrationEmailSuffixWhitelist := ParseRegistrationEmailSuffixWhitelist(
		settings[svc_contracts.SettingKeyRegistrationEmailSuffixWhitelist],
	)
	tableDefaultPageSize, tablePageSizeOptions := parseTablePreferences(
		settings[svc_contracts.SettingKeyTableDefaultPageSize],
		settings[svc_contracts.SettingKeyTablePageSizeOptions],
	)
	loginAgreementDocuments := parseLoginAgreementDocuments(settings[svc_contracts.SettingKeyLoginAgreementDocuments])
	loginAgreementUpdatedAt := strings.TrimSpace(settings[svc_contracts.SettingKeyLoginAgreementUpdatedAt])
	if loginAgreementUpdatedAt == "" {
		loginAgreementUpdatedAt = svc_contracts.DefaultLoginAgreementDate
	}

	var balanceLowNotifyThreshold float64
	if v, err := strconv.ParseFloat(settings[svc_contracts.SettingKeyBalanceLowNotifyThreshold], 64); err == nil && v >= 0 {
		balanceLowNotifyThreshold = v
	}

	return &PublicSettings{
		RegistrationEnabled:                 settings[svc_contracts.SettingKeyRegistrationEnabled] == "true",
		EmailVerifyEnabled:                  emailVerifyEnabled,
		ForceEmailOnThirdPartySignup:        settings[svc_contracts.SettingKeyForceEmailOnThirdPartySignup] == "true",
		RegistrationEmailSuffixWhitelist:    registrationEmailSuffixWhitelist,
		RegistrationEmailDomainQuotaEnabled: settings[svc_contracts.SettingKeyRegistrationEmailDomainQuotaEnabled] == "true",
		PromoCodeEnabled:                    settings[svc_contracts.SettingKeyPromoCodeEnabled] != "false", // 默认启用
		PasswordResetEnabled:                passwordResetEnabled,
		InvitationCodeEnabled:               settings[svc_contracts.SettingKeyInvitationCodeEnabled] == "true",
		TotpEnabled:                         settings[svc_contracts.SettingKeyTotpEnabled] == "true",
		PasskeyEnabled:                      s.passkeyConfigured() && s.passkeySettingEnabled(settings),
		LoginAgreementEnabled:               settings[svc_contracts.SettingKeyLoginAgreementEnabled] == "true" && len(loginAgreementDocuments) > 0,
		LoginAgreementMode:                  normalizeLoginAgreementMode(settings[svc_contracts.SettingKeyLoginAgreementMode]),
		LoginAgreementUpdatedAt:             loginAgreementUpdatedAt,
		LoginAgreementRevision:              buildLoginAgreementRevision(loginAgreementUpdatedAt, loginAgreementDocuments),
		LoginAgreementDocuments:             loginAgreementDocuments,
		TurnstileEnabled:                    settings[svc_contracts.SettingKeyTurnstileEnabled] == "true",
		TurnstileSiteKey:                    settings[svc_contracts.SettingKeyTurnstileSiteKey],
		TencentCaptchaEnabled:               settings[svc_contracts.SettingKeyTencentCaptchaEnabled] == "true",
		TencentCaptchaAppID:                 settings[svc_contracts.SettingKeyTencentCaptchaAppID],
		TencentCaptchaRegion:                svc_contracts.NormalizeTencentCaptchaRegion(settings[svc_contracts.SettingKeyTencentCaptchaRegion]),
		AliyunCaptchaEnabled:                settings[svc_contracts.SettingKeyAliyunCaptchaEnabled] == "true",
		AliyunCaptchaSceneID:                settings[svc_contracts.SettingKeyAliyunCaptchaSceneID],
		AliyunCaptchaPrefix:                 settings[svc_contracts.SettingKeyAliyunCaptchaPrefix],
		AliyunCaptchaRegion:                 normalizeAliyunCaptchaRegion(settings[svc_contracts.SettingKeyAliyunCaptchaRegion]),
		SiteName:                            s.getStringOrDefault(settings, svc_contracts.SettingKeySiteName, "Sub2API"),
		SiteLogo:                            settings[svc_contracts.SettingKeySiteLogo],
		SiteSubtitle:                        s.getStringOrDefault(settings, svc_contracts.SettingKeySiteSubtitle, "Subscription to API Conversion Platform"),
		APIBaseURL:                          settings[SettingKeyAPIBaseURL],
		ContactInfo:                         settings[svc_contracts.SettingKeyContactInfo],
		DocURL:                              settings[svc_contracts.SettingKeyDocURL],
		HomeContent:                         settings[svc_contracts.SettingKeyHomeContent],
		CompactHomeEnabled:                  settings[svc_contracts.SettingKeyCompactHomeEnabled] == "true",
		HideCcsImportButton:                 settings[svc_contracts.SettingKeyHideCcsImportButton] == "true",
		PurchaseSubscriptionEnabled:         settings[svc_contracts.SettingKeyPurchaseSubscriptionEnabled] == "true",
		PurchaseSubscriptionURL:             strings.TrimSpace(settings[svc_contracts.SettingKeyPurchaseSubscriptionURL]),
		TableDefaultPageSize:                tableDefaultPageSize,
		TablePageSizeOptions:                tablePageSizeOptions,
		CustomMenuItems:                     settings[svc_contracts.SettingKeyCustomMenuItems],
		CustomEndpoints:                     settings[svc_contracts.SettingKeyCustomEndpoints],
		LinuxDoOAuthEnabled:                 linuxDoEnabled,
		DingTalkOAuthEnabled:                dingTalkEnabled,
		WeChatOAuthEnabled:                  weChatEnabled,
		WeChatOAuthOpenEnabled:              weChatOpenEnabled,
		WeChatOAuthMPEnabled:                weChatMPEnabled,
		WeChatOAuthMobileEnabled:            weChatMobileEnabled,
		BackendModeEnabled:                  settings[svc_contracts.SettingKeyBackendModeEnabled] == "true",
		MCPEnabled:                          s.Cfg != nil && s.Cfg.MCP.Enabled(),
		PaymentEnabled:                      settings[SettingPaymentEnabled] == "true",
		PaymentBalanceDisabled:              settings[SettingBalancePayDisabled] == "true",
		OIDCOAuthEnabled:                    oidcEnabled,
		OIDCOAuthProviderName:               oidcProviderName,
		GitHubOAuthEnabled:                  gitHubEnabled,
		GoogleOAuthEnabled:                  googleEnabled,
		BalanceLowNotifyEnabled:             settings[svc_contracts.SettingKeyBalanceLowNotifyEnabled] == "true",
		AccountQuotaNotifyEnabled:           settings[svc_contracts.SettingKeyAccountQuotaNotifyEnabled] == "true",
		BalanceLowNotifyThreshold:           balanceLowNotifyThreshold,
		BalanceLowNotifyRechargeURL:         settings[svc_contracts.SettingKeyBalanceLowNotifyRechargeURL],

		ChannelMonitorEnabled:                !svc_contracts.IsFalseSettingValue(settings[svc_contracts.SettingKeyChannelMonitorEnabled]),
		ChannelMonitorMode:                   normalizeChannelMonitorMode(settings[svc_contracts.SettingKeyChannelMonitorMode]),
		ChannelMonitorDefaultIntervalSeconds: parseChannelMonitorInterval(settings[svc_contracts.SettingKeyChannelMonitorDefaultIntervalSeconds]),
		ChannelMonitorHideThroughput:         !svc_contracts.IsFalseSettingValue(settings[svc_contracts.SettingKeyChannelMonitorHideThroughput]),
		ChannelMonitorShowQuota:              settings[svc_contracts.SettingKeyChannelMonitorShowQuota] == "true",
		ChannelMonitorHideUserRanking:        isTrueSettingValue(settings[svc_contracts.SettingKeyChannelMonitorHideUserRanking]),

		AvailableChannelsEnabled: settings[svc_contracts.SettingKeyAvailableChannelsEnabled] == "true",

		SubscriptionEnabled: !svc_contracts.IsFalseSettingValue(settings[svc_contracts.SettingKeySubscriptionEnabled]),

		ModelPlazaEnabled:       settings[svc_contracts.SettingKeyModelPlazaEnabled] == "true",
		ModelPlazaRequireAuth:   settings[svc_contracts.SettingKeyModelPlazaRequireAuth] == "true",
		PluginManagementEnabled: settings[svc_contracts.SettingKeyPluginManagementEnabled] == "true",

		AffiliateEnabled: settings[svc_contracts.SettingKeyAffiliateEnabled] == "true",

		RiskControlEnabled: settings[svc_contracts.SettingKeyRiskControlEnabled] == "true",

		AllowUserViewErrorRequests: settings[SettingKeyAllowUserViewErrorRequests] == "true",
	}, nil
}

// channelMonitorIntervalMin / channelMonitorIntervalMax bound the default interval
// (mirrors the monitor-level constraint but lives here so setting_service stays decoupled).
const (
	channelMonitorIntervalMin      = 15
	channelMonitorIntervalMax      = 3600
	channelMonitorIntervalFallback = 60
	defaultChannelMonitorMode      = ChannelMonitorModeV1
)

// normalizeChannelMonitorMode accepts only v1/v2; empty/invalid → v1 (safe default).
func normalizeChannelMonitorMode(raw string) string {
	return monitorcore.NormalizeChannelMonitorMode(raw)
}

// parseChannelMonitorInterval parses the stored string and clamps to [15, 3600].
// Empty / invalid input falls back to channelMonitorIntervalFallback.
func parseChannelMonitorInterval(raw string) int {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return channelMonitorIntervalFallback
	}
	return clampChannelMonitorInterval(v)
}

// clampChannelMonitorInterval clamps v to the allowed range. 0 means "not provided".
func clampChannelMonitorInterval(v int) int {
	if v <= 0 {
		return 0
	}
	if v < channelMonitorIntervalMin {
		return channelMonitorIntervalMin
	}
	if v > channelMonitorIntervalMax {
		return channelMonitorIntervalMax
	}
	return v
}

// GetChannelMonitorRuntime reads the channel monitor feature flags directly from
// the settings store. Fail-open: on error returns Enabled=true, Mode=v1, default interval.
func (s *SettingService) GetChannelMonitorRuntime(ctx context.Context) ChannelMonitorRuntime {
	if s == nil || s.SettingRepo == nil {
		return ChannelMonitorRuntime{
			Enabled:                true,
			Mode:                   defaultChannelMonitorMode,
			DefaultIntervalSeconds: channelMonitorIntervalFallback,
			HideThroughput:         true,
		}
	}
	vals, err := s.SettingRepo.GetMultiple(ctx, []string{
		svc_contracts.SettingKeyChannelMonitorEnabled,
		svc_contracts.SettingKeyChannelMonitorMode,
		svc_contracts.SettingKeyChannelMonitorDefaultIntervalSeconds,
		svc_contracts.SettingKeyChannelMonitorHideThroughput,
		svc_contracts.SettingKeyChannelMonitorShowQuota,
		svc_contracts.SettingKeyChannelMonitorHideUserRanking,
	})
	if err != nil {
		return ChannelMonitorRuntime{
			Enabled:                true,
			Mode:                   defaultChannelMonitorMode,
			DefaultIntervalSeconds: channelMonitorIntervalFallback,
			HideThroughput:         true,
		}
	}
	return ChannelMonitorRuntime{
		Enabled:                !svc_contracts.IsFalseSettingValue(vals[svc_contracts.SettingKeyChannelMonitorEnabled]),
		Mode:                   normalizeChannelMonitorMode(vals[svc_contracts.SettingKeyChannelMonitorMode]),
		DefaultIntervalSeconds: parseChannelMonitorInterval(vals[svc_contracts.SettingKeyChannelMonitorDefaultIntervalSeconds]),
		HideThroughput:         !svc_contracts.IsFalseSettingValue(vals[svc_contracts.SettingKeyChannelMonitorHideThroughput]),
		ShowQuota:              vals[svc_contracts.SettingKeyChannelMonitorShowQuota] == "true",
		HideUserRanking:        isTrueSettingValue(vals[svc_contracts.SettingKeyChannelMonitorHideUserRanking]),
	}
}

// AvailableChannelsRuntime is the lightweight view of the available-channels feature
// switch consumed by the user-facing handler.
type AvailableChannelsRuntime struct {
	Enabled bool
}

// GetAvailableChannelsRuntime reads the available-channels feature switch directly
// from the settings store. Fail-closed: on error returns Enabled=false, matching
// the opt-in default (unknown ↔ disabled).
func (s *SettingService) GetAvailableChannelsRuntime(ctx context.Context) AvailableChannelsRuntime {
	vals, err := s.SettingRepo.GetMultiple(ctx, []string{svc_contracts.SettingKeyAvailableChannelsEnabled})
	if err != nil {
		return AvailableChannelsRuntime{Enabled: false}
	}
	return AvailableChannelsRuntime{
		Enabled: vals[svc_contracts.SettingKeyAvailableChannelsEnabled] == "true",
	}
}

// ModelPlazaRuntime is the lightweight view of the model-plaza feature consumed
// by the public plaza handler.
type ModelPlazaRuntime struct {
	Enabled     bool
	RequireAuth bool
	Description string
}

// GetModelPlazaRuntime reads the model-plaza feature switches directly from the
// settings store. Fail-closed: on error returns Enabled=false, matching the
// opt-in default (unknown ↔ disabled).
func (s *SettingService) GetModelPlazaRuntime(ctx context.Context) ModelPlazaRuntime {
	vals, err := s.SettingRepo.GetMultiple(ctx, []string{
		svc_contracts.SettingKeyModelPlazaEnabled,
		svc_contracts.SettingKeyModelPlazaRequireAuth,
		svc_contracts.SettingKeyModelPlazaDescription,
	})
	if err != nil {
		return ModelPlazaRuntime{Enabled: false}
	}
	return ModelPlazaRuntime{
		Enabled:     vals[svc_contracts.SettingKeyModelPlazaEnabled] == "true",
		RequireAuth: vals[svc_contracts.SettingKeyModelPlazaRequireAuth] == "true",
		Description: vals[svc_contracts.SettingKeyModelPlazaDescription],
	}
}

// IsUserErrorViewAllowed reads the user-facing error-requests visibility switch
// directly from the settings store. Fail-closed: on error returns false (opt-in default).
func (s *SettingService) IsUserErrorViewAllowed(ctx context.Context) bool {
	vals, err := s.SettingRepo.GetMultiple(ctx, []string{SettingKeyAllowUserViewErrorRequests})
	if err != nil {
		slog.Warn("failed to get allow_user_view_error_requests setting, defaulting to false", "error", err)
		return false
	}
	return vals[SettingKeyAllowUserViewErrorRequests] == "true"
}

// PublicSettingsInjectionPayload is the JSON shape embedded into HTML as
// `window.__APP_CONFIG__` so the frontend can hydrate feature flags & site
// config before the first XHR finishes.
//
// INVARIANT: every `json` tag here MUST also exist on handler/dto.PublicSettings.
// If you forget a feature-flag field here, the frontend's
// `cachedPublicSettings.xxx_enabled` will be `undefined` on refresh until the
// async `/api/v1/settings/public` call returns — which causes opt-in menus
// (strict `=== true`) to flicker off/on. See
// frontend/src/utils/featureFlags.ts for the matching registry.
//
// A unit test diffs this struct's JSON keys against dto.PublicSettings to catch
// drift automatically (see setting_service_injection_test.go).
type PublicSettingsInjectionPayload struct {
	RegistrationEnabled                 bool                     `json:"registration_enabled"`
	EmailVerifyEnabled                  bool                     `json:"email_verify_enabled"`
	RegistrationEmailSuffixWhitelist    []string                 `json:"registration_email_suffix_whitelist"`
	RegistrationEmailDomainQuotaEnabled bool                     `json:"registration_email_domain_quota_enabled"`
	PromoCodeEnabled                    bool                     `json:"promo_code_enabled"`
	PasswordResetEnabled                bool                     `json:"password_reset_enabled"`
	InvitationCodeEnabled               bool                     `json:"invitation_code_enabled"`
	TotpEnabled                         bool                     `json:"totp_enabled"`
	PasskeyEnabled                      bool                     `json:"passkey_enabled"`
	LoginAgreementEnabled               bool                     `json:"login_agreement_enabled"`
	LoginAgreementMode                  string                   `json:"login_agreement_mode"`
	LoginAgreementUpdatedAt             string                   `json:"login_agreement_updated_at"`
	LoginAgreementRevision              string                   `json:"login_agreement_revision"`
	LoginAgreementDocuments             []LoginAgreementDocument `json:"login_agreement_documents"`
	TurnstileEnabled                    bool                     `json:"turnstile_enabled"`
	TurnstileSiteKey                    string                   `json:"turnstile_site_key"`
	TencentCaptchaEnabled               bool                     `json:"tencent_captcha_enabled"`
	TencentCaptchaAppID                 string                   `json:"tencent_captcha_app_id"`
	TencentCaptchaRegion                string                   `json:"tencent_captcha_region"`
	AliyunCaptchaEnabled                bool                     `json:"aliyun_captcha_enabled"`
	AliyunCaptchaSceneID                string                   `json:"aliyun_captcha_scene_id"`
	AliyunCaptchaPrefix                 string                   `json:"aliyun_captcha_prefix"`
	AliyunCaptchaRegion                 string                   `json:"aliyun_captcha_region"`
	SiteName                            string                   `json:"site_name"`
	SiteLogo                            string                   `json:"site_logo"`
	SiteSubtitle                        string                   `json:"site_subtitle"`
	APIBaseURL                          string                   `json:"api_base_url"`
	ContactInfo                         string                   `json:"contact_info"`
	DocURL                              string                   `json:"doc_url"`
	HomeContent                         string                   `json:"home_content"`
	CompactHomeEnabled                  bool                     `json:"compact_home_enabled"`
	HideCcsImportButton                 bool                     `json:"hide_ccs_import_button"`
	PurchaseSubscriptionEnabled         bool                     `json:"purchase_subscription_enabled"`
	PurchaseSubscriptionURL             string                   `json:"purchase_subscription_url"`
	TableDefaultPageSize                int                      `json:"table_default_page_size"`
	TablePageSizeOptions                []int                    `json:"table_page_size_options"`
	CustomMenuItems                     json.RawMessage          `json:"custom_menu_items"`
	CustomEndpoints                     json.RawMessage          `json:"custom_endpoints"`
	LinuxDoOAuthEnabled                 bool                     `json:"linuxdo_oauth_enabled"`
	DingTalkOAuthEnabled                bool                     `json:"dingtalk_oauth_enabled"`
	WeChatOAuthEnabled                  bool                     `json:"wechat_oauth_enabled"`
	WeChatOAuthOpenEnabled              bool                     `json:"wechat_oauth_open_enabled"`
	WeChatOAuthMPEnabled                bool                     `json:"wechat_oauth_mp_enabled"`
	WeChatOAuthMobileEnabled            bool                     `json:"wechat_oauth_mobile_enabled"`
	OIDCOAuthEnabled                    bool                     `json:"oidc_oauth_enabled"`
	OIDCOAuthProviderName               string                   `json:"oidc_oauth_provider_name"`
	GitHubOAuthEnabled                  bool                     `json:"github_oauth_enabled"`
	GoogleOAuthEnabled                  bool                     `json:"google_oauth_enabled"`
	BackendModeEnabled                  bool                     `json:"backend_mode_enabled"`
	MCPEnabled                          bool                     `json:"mcp_enabled"`
	PaymentEnabled                      bool                     `json:"payment_enabled"`
	PaymentBalanceDisabled              bool                     `json:"payment_balance_disabled"`
	Version                             string                   `json:"version"`
	// 服务器全局时区（IANA 名称与当前 UTC 偏移），高峰时段等服务端本地时间窗口的展示标注用
	ServerTimezone              string  `json:"server_timezone"`
	ServerUTCOffset             string  `json:"server_utc_offset"`
	BalanceLowNotifyEnabled     bool    `json:"balance_low_notify_enabled"`
	AccountQuotaNotifyEnabled   bool    `json:"account_quota_notify_enabled"`
	BalanceLowNotifyThreshold   float64 `json:"balance_low_notify_threshold"`
	BalanceLowNotifyRechargeURL string  `json:"balance_low_notify_recharge_url"`

	// Feature flags — MUST match the opt-in/opt-out registry in
	// frontend/src/utils/featureFlags.ts. Missing a field here is the bug
	// that hid the "可用渠道" menu on page refresh.
	ChannelMonitorEnabled                bool   `json:"channel_monitor_enabled"`
	ChannelMonitorMode                   string `json:"channel_monitor_mode"`
	ChannelMonitorDefaultIntervalSeconds int    `json:"channel_monitor_default_interval_seconds"`
	// ChannelMonitorHideThroughput is public so the user UI can hide RPM/TPM
	// without waiting for API redaction alone (defense in depth).
	ChannelMonitorHideThroughput bool `json:"channel_monitor_hide_throughput"`
	// ChannelMonitorShowQuota gates the user-facing quota/balance display on
	// monitors; fail-closed (absent/false = hidden). Admin UI always shows it.
	// ChannelMonitorHideUserRanking hides the user ranking tab and /users payload
	// from non-admin channel-monitor v2 viewers; default false (visible).
	ChannelMonitorHideUserRanking bool `json:"channel_monitor_hide_user_ranking"`
	ChannelMonitorShowQuota       bool `json:"channel_monitor_show_quota"`
	AvailableChannelsEnabled      bool `json:"available_channels_enabled"`
	SubscriptionEnabled           bool `json:"subscription_enabled"`
	ModelPlazaEnabled             bool `json:"model_plaza_enabled"`
	ModelPlazaRequireAuth         bool `json:"model_plaza_require_auth"`
	PluginManagementEnabled       bool `json:"plugin_management_enabled"`
	AffiliateEnabled              bool `json:"affiliate_enabled"`
	RiskControlEnabled            bool `json:"risk_control_enabled"`
	AllowUserViewErrorRequests    bool `json:"allow_user_view_error_requests"`
}

// GetPublicSettingsForInjection returns public settings in a format suitable for HTML injection.
// This implements the web.PublicSettingsProvider interface.
func (s *SettingService) GetPublicSettingsForInjection(ctx context.Context) (any, error) {
	settings, err := s.GetPublicSettings(ctx)
	if err != nil {
		return nil, err
	}

	return &PublicSettingsInjectionPayload{
		RegistrationEnabled:                 settings.RegistrationEnabled,
		EmailVerifyEnabled:                  settings.EmailVerifyEnabled,
		RegistrationEmailSuffixWhitelist:    settings.RegistrationEmailSuffixWhitelist,
		RegistrationEmailDomainQuotaEnabled: settings.RegistrationEmailDomainQuotaEnabled,
		PromoCodeEnabled:                    settings.PromoCodeEnabled,
		PasswordResetEnabled:                settings.PasswordResetEnabled,
		InvitationCodeEnabled:               settings.InvitationCodeEnabled,
		TotpEnabled:                         settings.TotpEnabled,
		PasskeyEnabled:                      settings.PasskeyEnabled,
		LoginAgreementEnabled:               settings.LoginAgreementEnabled,
		LoginAgreementMode:                  settings.LoginAgreementMode,
		LoginAgreementUpdatedAt:             settings.LoginAgreementUpdatedAt,
		LoginAgreementRevision:              settings.LoginAgreementRevision,
		LoginAgreementDocuments:             settings.LoginAgreementDocuments,
		TurnstileEnabled:                    settings.TurnstileEnabled,
		TurnstileSiteKey:                    settings.TurnstileSiteKey,
		TencentCaptchaEnabled:               settings.TencentCaptchaEnabled,
		TencentCaptchaAppID:                 settings.TencentCaptchaAppID,
		TencentCaptchaRegion:                settings.TencentCaptchaRegion,
		AliyunCaptchaEnabled:                settings.AliyunCaptchaEnabled,
		AliyunCaptchaSceneID:                settings.AliyunCaptchaSceneID,
		AliyunCaptchaPrefix:                 settings.AliyunCaptchaPrefix,
		AliyunCaptchaRegion:                 settings.AliyunCaptchaRegion,
		SiteName:                            settings.SiteName,
		SiteLogo:                            settings.SiteLogo,
		SiteSubtitle:                        settings.SiteSubtitle,
		APIBaseURL:                          settings.APIBaseURL,
		ContactInfo:                         settings.ContactInfo,
		DocURL:                              settings.DocURL,
		HomeContent:                         settings.HomeContent,
		CompactHomeEnabled:                  settings.CompactHomeEnabled,
		HideCcsImportButton:                 settings.HideCcsImportButton,
		PurchaseSubscriptionEnabled:         settings.PurchaseSubscriptionEnabled,
		PurchaseSubscriptionURL:             settings.PurchaseSubscriptionURL,
		TableDefaultPageSize:                settings.TableDefaultPageSize,
		TablePageSizeOptions:                settings.TablePageSizeOptions,
		CustomMenuItems:                     filterUserVisibleMenuItems(settings.CustomMenuItems),
		CustomEndpoints:                     safeRawJSONArray(settings.CustomEndpoints),
		LinuxDoOAuthEnabled:                 settings.LinuxDoOAuthEnabled,
		DingTalkOAuthEnabled:                settings.DingTalkOAuthEnabled,
		WeChatOAuthEnabled:                  settings.WeChatOAuthEnabled,
		WeChatOAuthOpenEnabled:              settings.WeChatOAuthOpenEnabled,
		WeChatOAuthMPEnabled:                settings.WeChatOAuthMPEnabled,
		WeChatOAuthMobileEnabled:            settings.WeChatOAuthMobileEnabled,
		OIDCOAuthEnabled:                    settings.OIDCOAuthEnabled,
		OIDCOAuthProviderName:               settings.OIDCOAuthProviderName,
		GitHubOAuthEnabled:                  settings.GitHubOAuthEnabled,
		GoogleOAuthEnabled:                  settings.GoogleOAuthEnabled,
		BackendModeEnabled:                  settings.BackendModeEnabled,
		MCPEnabled:                          settings.MCPEnabled,
		PaymentEnabled:                      settings.PaymentEnabled,
		PaymentBalanceDisabled:              settings.PaymentBalanceDisabled,
		Version:                             s.version,
		ServerTimezone:                      timezone.Name(),
		ServerUTCOffset:                     timezone.UTCOffset(),
		BalanceLowNotifyEnabled:             settings.BalanceLowNotifyEnabled,
		AccountQuotaNotifyEnabled:           settings.AccountQuotaNotifyEnabled,
		BalanceLowNotifyThreshold:           settings.BalanceLowNotifyThreshold,
		BalanceLowNotifyRechargeURL:         settings.BalanceLowNotifyRechargeURL,

		ChannelMonitorEnabled:                settings.ChannelMonitorEnabled,
		ChannelMonitorMode:                   settings.ChannelMonitorMode,
		ChannelMonitorDefaultIntervalSeconds: settings.ChannelMonitorDefaultIntervalSeconds,
		ChannelMonitorHideThroughput:         settings.ChannelMonitorHideThroughput,
		ChannelMonitorShowQuota:              settings.ChannelMonitorShowQuota,
		ChannelMonitorHideUserRanking:        settings.ChannelMonitorHideUserRanking,
		AvailableChannelsEnabled:             settings.AvailableChannelsEnabled,
		SubscriptionEnabled:                  settings.SubscriptionEnabled,
		ModelPlazaEnabled:                    settings.ModelPlazaEnabled,
		ModelPlazaRequireAuth:                settings.ModelPlazaRequireAuth,
		PluginManagementEnabled:              settings.PluginManagementEnabled,
		AffiliateEnabled:                     settings.AffiliateEnabled,
		RiskControlEnabled:                   settings.RiskControlEnabled,
		AllowUserViewErrorRequests:           settings.AllowUserViewErrorRequests,
	}, nil
}

// filterUserVisibleMenuItems filters out admin-only menu items from a raw JSON
// array string, returning only items with visibility != "admin".
func filterUserVisibleMenuItems(raw string) json.RawMessage {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "[]" {
		return json.RawMessage("[]")
	}
	var items []struct {
		Visibility string `json:"visibility"`
	}
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return json.RawMessage("[]")
	}

	// Parse full items to preserve all fields
	var fullItems []json.RawMessage
	if err := json.Unmarshal([]byte(raw), &fullItems); err != nil {
		return json.RawMessage("[]")
	}

	var filtered []json.RawMessage
	for i, item := range items {
		if item.Visibility != "admin" {
			filtered = append(filtered, fullItems[i])
		}
	}
	if len(filtered) == 0 {
		return json.RawMessage("[]")
	}
	result, err := json.Marshal(filtered)
	if err != nil {
		return json.RawMessage("[]")
	}
	return result
}

// safeRawJSONArray returns raw as json.RawMessage if it's valid JSON, otherwise "[]".
func safeRawJSONArray(raw string) json.RawMessage {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return json.RawMessage("[]")
	}
	if json.Valid([]byte(raw)) {
		return json.RawMessage(raw)
	}
	return json.RawMessage("[]")
}

// GetFrameSrcOrigins returns deduplicated http(s) origins from home_content URL,
// purchase_subscription_url, and all custom_menu_items URLs. Used by the router layer for CSP frame-src injection.
func (s *SettingService) GetFrameSrcOrigins(ctx context.Context) ([]string, error) {
	settings, err := s.GetPublicSettings(ctx)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{})
	var origins []string

	addOrigin := func(rawURL string) {
		if origin := extractOriginFromURL(rawURL); origin != "" {
			if _, ok := seen[origin]; !ok {
				seen[origin] = struct{}{}
				origins = append(origins, origin)
			}
		}
	}

	// home content URL (when home_content is set to a URL for iframe embedding)
	addOrigin(settings.HomeContent)

	// purchase subscription URL
	if settings.PurchaseSubscriptionEnabled {
		addOrigin(settings.PurchaseSubscriptionURL)
	}

	// all custom menu items (including admin-only, since CSP must allow all iframes)
	for _, item := range parseCustomMenuItemURLs(settings.CustomMenuItems) {
		addOrigin(item)
	}

	return origins, nil
}

// extractOriginFromURL returns the scheme+host origin from rawURL.
// Only http and https schemes are accepted.
func extractOriginFromURL(rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return ""
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return ""
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

// parseCustomMenuItemURLs extracts URLs from a raw JSON array of custom menu items.
func parseCustomMenuItemURLs(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "[]" {
		return nil
	}
	var items []struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil
	}
	urls := make([]string, 0, len(items))
	for _, item := range items {
		if item.URL != "" {
			urls = append(urls, item.URL)
		}
	}
	return urls
}
