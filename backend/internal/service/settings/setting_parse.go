package settings

import (
	context "context"
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	antigravity "github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	openai "github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	xai "github.com/Wei-Shaw/sub2api/internal/pkg/xai"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	slog "log/slog"
	math "math"
	sort "sort"
	strconv "strconv"
	strings "strings"
)

// InitializeDefaultSettings 初始化默认设置
func (s *SettingService) InitializeDefaultSettings(ctx context.Context) error {
	// 检查是否已有设置
	_, err := s.SettingRepo.GetValue(ctx, svc_contracts.SettingKeyRegistrationEnabled)
	if err == nil {
		// 已有设置，不需要初始化
		return nil
	}
	if !errors.Is(err, svc_contracts.ErrSettingNotFound) {
		return fmt.Errorf("check existing settings: %w", err)
	}

	oidcUsePKCEDefault := true
	oidcValidateIDTokenDefault := true
	if s != nil && s.Cfg != nil {
		if s.Cfg.OIDC.UsePKCEExplicit {
			oidcUsePKCEDefault = s.Cfg.OIDC.UsePKCE
		}
		if s.Cfg.OIDC.ValidateIDTokenExplicit {
			oidcValidateIDTokenDefault = s.Cfg.OIDC.ValidateIDToken
		}
	}
	loginAgreementDocumentsJSON, err := marshalLoginAgreementDocuments(defaultLoginAgreementDocuments())
	if err != nil {
		return err
	}
	forwardedClientIPHeaders := []string{}
	if s != nil && s.Cfg != nil {
		forwardedClientIPHeaders = s.Cfg.ForwardedClientIPSettings().Headers
	}
	forwardedClientIPHeadersJSON, err := json.Marshal(forwardedClientIPHeaders)
	if err != nil {
		return fmt.Errorf("marshal default forwarded client IP headers: %w", err)
	}

	// 初始化默认设置
	defaults := map[string]string{
		svc_contracts.SettingKeyRegistrationEnabled:                       "true",
		svc_contracts.SettingKeyEmailVerifyEnabled:                        "false",
		svc_contracts.SettingKeyRegistrationEmailSuffixWhitelist:          "[]",
		svc_contracts.SettingKeyRegistrationEmailDomainQuotaEnabled:       "false",
		svc_contracts.SettingKeyPromoCodeEnabled:                          "true", // 默认启用优惠码功能
		svc_contracts.SettingKeyLoginAgreementEnabled:                     "false",
		svc_contracts.SettingKeyLoginAgreementMode:                        svc_contracts.DefaultLoginAgreementMode,
		svc_contracts.SettingKeyLoginAgreementUpdatedAt:                   svc_contracts.DefaultLoginAgreementDate,
		svc_contracts.SettingKeyLoginAgreementDocuments:                   loginAgreementDocumentsJSON,
		svc_contracts.SettingKeyAPIKeyACLTrustForwardedIP:                 "true",
		svc_contracts.SettingKeyForwardedClientIPHeaders:                  string(forwardedClientIPHeadersJSON),
		svc_contracts.SettingKeyForwardedClientIPModeV2:                   "true",
		svc_contracts.SettingKeySiteName:                                  "Sub2API",
		svc_contracts.SettingKeySiteLogo:                                  "",
		svc_contracts.SettingKeyPurchaseSubscriptionEnabled:               "false",
		svc_contracts.SettingKeyPurchaseSubscriptionURL:                   "",
		svc_contracts.SettingKeyTableDefaultPageSize:                      "20",
		svc_contracts.SettingKeyTablePageSizeOptions:                      "[10,20,50,100]",
		svc_contracts.SettingKeyCustomMenuItems:                           "[]",
		svc_contracts.SettingKeyCustomEndpoints:                           "[]",
		svc_contracts.SettingKeyWeChatConnectEnabled:                      "false",
		svc_contracts.SettingKeyWeChatConnectAppID:                        "",
		svc_contracts.SettingKeyWeChatConnectAppSecret:                    "",
		svc_contracts.SettingKeyWeChatConnectOpenAppID:                    "",
		svc_contracts.SettingKeyWeChatConnectOpenAppSecret:                "",
		svc_contracts.SettingKeyWeChatConnectMPAppID:                      "",
		svc_contracts.SettingKeyWeChatConnectMPAppSecret:                  "",
		svc_contracts.SettingKeyWeChatConnectMobileAppID:                  "",
		svc_contracts.SettingKeyWeChatConnectMobileAppSecret:              "",
		svc_contracts.SettingKeyWeChatConnectOpenEnabled:                  "false",
		svc_contracts.SettingKeyWeChatConnectMPEnabled:                    "false",
		svc_contracts.SettingKeyWeChatConnectMobileEnabled:                "false",
		svc_contracts.SettingKeyWeChatConnectMode:                         "open",
		svc_contracts.SettingKeyWeChatConnectScopes:                       "snsapi_login",
		svc_contracts.SettingKeyWeChatConnectRedirectURL:                  "",
		svc_contracts.SettingKeyWeChatConnectFrontendRedirectURL:          svc_contracts.DefaultWeChatConnectFrontend,
		svc_contracts.SettingKeyGitHubOAuthEnabled:                        "false",
		svc_contracts.SettingKeyGitHubOAuthClientID:                       "",
		svc_contracts.SettingKeyGitHubOAuthClientSecret:                   "",
		svc_contracts.SettingKeyGitHubOAuthRedirectURL:                    "",
		svc_contracts.SettingKeyGitHubOAuthFrontendRedirectURL:            svc_contracts.DefaultGitHubOAuthFrontend,
		svc_contracts.SettingKeyGoogleOAuthEnabled:                        "false",
		svc_contracts.SettingKeyGoogleOAuthClientID:                       "",
		svc_contracts.SettingKeyGoogleOAuthClientSecret:                   "",
		svc_contracts.SettingKeyGoogleOAuthRedirectURL:                    "",
		svc_contracts.SettingKeyGoogleOAuthFrontendRedirectURL:            svc_contracts.DefaultGoogleOAuthFrontend,
		svc_contracts.SettingKeyOIDCConnectEnabled:                        "false",
		svc_contracts.SettingKeyOIDCConnectProviderName:                   "OIDC",
		svc_contracts.SettingKeyOIDCConnectClientID:                       "",
		svc_contracts.SettingKeyOIDCConnectClientSecret:                   "",
		svc_contracts.SettingKeyOIDCConnectIssuerURL:                      "",
		svc_contracts.SettingKeyOIDCConnectDiscoveryURL:                   "",
		svc_contracts.SettingKeyOIDCConnectAuthorizeURL:                   "",
		svc_contracts.SettingKeyOIDCConnectTokenURL:                       "",
		svc_contracts.SettingKeyOIDCConnectUserInfoURL:                    "",
		svc_contracts.SettingKeyOIDCConnectJWKSURL:                        "",
		svc_contracts.SettingKeyOIDCConnectScopes:                         "openid email profile",
		svc_contracts.SettingKeyOIDCConnectRedirectURL:                    "",
		svc_contracts.SettingKeyOIDCConnectFrontendRedirectURL:            "/auth/oidc/callback",
		svc_contracts.SettingKeyOIDCConnectTokenAuthMethod:                "client_secret_post",
		svc_contracts.SettingKeyOIDCConnectUsePKCE:                        strconv.FormatBool(oidcUsePKCEDefault),
		svc_contracts.SettingKeyOIDCConnectValidateIDToken:                strconv.FormatBool(oidcValidateIDTokenDefault),
		svc_contracts.SettingKeyOIDCConnectAllowedSigningAlgs:             "RS256,ES256,PS256",
		svc_contracts.SettingKeyOIDCConnectClockSkewSeconds:               "120",
		svc_contracts.SettingKeyOIDCConnectRequireEmailVerified:           "false",
		svc_contracts.SettingKeyOIDCConnectUserInfoEmailPath:              "",
		svc_contracts.SettingKeyOIDCConnectUserInfoIDPath:                 "",
		svc_contracts.SettingKeyOIDCConnectUserInfoUsernamePath:           "",
		svc_contracts.SettingKeyDefaultConcurrency:                        strconv.Itoa(s.Cfg.Default.UserConcurrency),
		svc_contracts.SettingKeyDefaultBalance:                            strconv.FormatFloat(s.Cfg.Default.UserBalance, 'f', 8, 64),
		svc_contracts.SettingKeyAffiliateRebateRate:                       strconv.FormatFloat(svc_contracts.AffiliateRebateRateDefault, 'f', 8, 64),
		svc_contracts.SettingKeyAffiliateRebateFreezeHours:                strconv.Itoa(svc_contracts.AffiliateRebateFreezeHoursDefault),
		svc_contracts.SettingKeyAffiliateRebateDurationDays:               strconv.Itoa(svc_contracts.AffiliateRebateDurationDaysDefault),
		svc_contracts.SettingKeyAffiliateRebatePerInviteeCap:              strconv.FormatFloat(svc_contracts.AffiliateRebatePerInviteeCapDefault, 'f', 2, 64),
		svc_contracts.SettingKeyDefaultUserRPMLimit:                       "0",
		svc_contracts.SettingKeyDefaultSubscriptions:                      "[]",
		svc_contracts.SettingKeyAuthSourceDefaultEmailBalance:             "0",
		svc_contracts.SettingKeyAuthSourceDefaultEmailConcurrency:         "5",
		svc_contracts.SettingKeyAuthSourceDefaultEmailSubscriptions:       "[]",
		svc_contracts.SettingKeyAuthSourceDefaultEmailGrantOnSignup:       "false",
		svc_contracts.SettingKeyAuthSourceDefaultEmailGrantOnFirstBind:    "false",
		svc_contracts.SettingKeyAuthSourceDefaultLinuxDoBalance:           "0",
		svc_contracts.SettingKeyAuthSourceDefaultLinuxDoConcurrency:       "5",
		svc_contracts.SettingKeyAuthSourceDefaultLinuxDoSubscriptions:     "[]",
		svc_contracts.SettingKeyAuthSourceDefaultLinuxDoGrantOnSignup:     "false",
		svc_contracts.SettingKeyAuthSourceDefaultLinuxDoGrantOnFirstBind:  "false",
		svc_contracts.SettingKeyAuthSourceDefaultOIDCBalance:              "0",
		svc_contracts.SettingKeyAuthSourceDefaultOIDCConcurrency:          "5",
		svc_contracts.SettingKeyAuthSourceDefaultOIDCSubscriptions:        "[]",
		svc_contracts.SettingKeyAuthSourceDefaultOIDCGrantOnSignup:        "false",
		svc_contracts.SettingKeyAuthSourceDefaultOIDCGrantOnFirstBind:     "false",
		svc_contracts.SettingKeyAuthSourceDefaultWeChatBalance:            "0",
		svc_contracts.SettingKeyAuthSourceDefaultWeChatConcurrency:        "5",
		svc_contracts.SettingKeyAuthSourceDefaultWeChatSubscriptions:      "[]",
		svc_contracts.SettingKeyAuthSourceDefaultWeChatGrantOnSignup:      "false",
		svc_contracts.SettingKeyAuthSourceDefaultWeChatGrantOnFirstBind:   "false",
		svc_contracts.SettingKeyAuthSourceDefaultGitHubBalance:            "0",
		svc_contracts.SettingKeyAuthSourceDefaultGitHubConcurrency:        "5",
		svc_contracts.SettingKeyAuthSourceDefaultGitHubSubscriptions:      "[]",
		svc_contracts.SettingKeyAuthSourceDefaultGitHubGrantOnSignup:      "false",
		svc_contracts.SettingKeyAuthSourceDefaultGitHubGrantOnFirstBind:   "false",
		svc_contracts.SettingKeyAuthSourceDefaultGoogleBalance:            "0",
		svc_contracts.SettingKeyAuthSourceDefaultGoogleConcurrency:        "5",
		svc_contracts.SettingKeyAuthSourceDefaultGoogleSubscriptions:      "[]",
		svc_contracts.SettingKeyAuthSourceDefaultGoogleGrantOnSignup:      "false",
		svc_contracts.SettingKeyAuthSourceDefaultGoogleGrantOnFirstBind:   "false",
		svc_contracts.SettingKeyAuthSourceDefaultDingTalkBalance:          "0",
		svc_contracts.SettingKeyAuthSourceDefaultDingTalkConcurrency:      "5",
		svc_contracts.SettingKeyAuthSourceDefaultDingTalkSubscriptions:    "[]",
		svc_contracts.SettingKeyAuthSourceDefaultDingTalkGrantOnSignup:    "false",
		svc_contracts.SettingKeyAuthSourceDefaultDingTalkGrantOnFirstBind: "false",
		svc_contracts.SettingKeyForceEmailOnThirdPartySignup:              "false",
		SettingKeySMTPPort:   "587",
		SettingKeySMTPUseTLS: "false",
		// Model fallback defaults
		svc_contracts.SettingKeyEnableModelFallback:      "false",
		svc_contracts.SettingKeyFallbackModelAnthropic:   "claude-3-5-sonnet-20241022",
		svc_contracts.SettingKeyFallbackModelOpenAI:      "gpt-4o",
		svc_contracts.SettingKeyFallbackModelGemini:      "gemini-2.5-pro",
		svc_contracts.SettingKeyFallbackModelAntigravity: "gemini-2.5-pro",
		// Identity patch defaults
		svc_contracts.SettingKeyEnableIdentityPatch: "true",
		svc_contracts.SettingKeyIdentityPatchPrompt: "",

		// Ops monitoring defaults (vNext)
		svc_contracts.SettingKeyOpsMonitoringEnabled:         "true",
		svc_contracts.SettingKeyOpsRealtimeMonitoringEnabled: "true",
		svc_contracts.SettingKeyOpsQueryModeDefault:          "auto",
		svc_contracts.SettingKeyOpsMetricsIntervalSeconds:    "60",

		// Channel monitor defaults (enabled, 60s)
		svc_contracts.SettingKeyChannelMonitorEnabled:                "true",
		svc_contracts.SettingKeyChannelMonitorMode:                   ChannelMonitorModeV1,
		svc_contracts.SettingKeyChannelMonitorDefaultIntervalSeconds: "60",
		svc_contracts.SettingKeyChannelMonitorHideThroughput:         "true",
		svc_contracts.SettingKeyChannelMonitorShowQuota:              "false",
		svc_contracts.SettingKeyChannelMonitorHideUserRanking:        "false",

		// Grok compatibility defaults: cross-client mapping stays enabled unless
		// operators explicitly disable it.
		svc_contracts.SettingKeyGrokDefaultTextModel:           "grok-4.6",
		svc_contracts.SettingKeyGrokCrossClientModelMapEnabled: "true",
		svc_contracts.SettingKeyGrokDefaultBaseURLMode:         GrokDefaultBaseURLModeCLI,

		// Available channels feature (default disabled; opt-in)
		svc_contracts.SettingKeyAvailableChannelsEnabled: "false",

		// Subscription feature (default enabled; opt-out)
		svc_contracts.SettingKeySubscriptionEnabled: "true",

		// Model plaza feature (default disabled; opt-in, public unless require_auth)
		svc_contracts.SettingKeyModelPlazaEnabled:       "false",
		svc_contracts.SettingKeyModelPlazaRequireAuth:   "false",
		svc_contracts.SettingKeyModelPlazaDescription:   "",
		svc_contracts.SettingKeyPluginManagementEnabled: "false",

		// Affiliate (邀请返利) feature (default disabled; opt-in)
		svc_contracts.SettingKeyAffiliateEnabled:              "false",
		svc_contracts.SettingKeyAffiliateAdminRechargeEnabled: strconv.FormatBool(svc_contracts.AdminRechargeRebateEnabledDefault),

		// 风控中心功能（默认关闭，显式启用）
		svc_contracts.SettingKeyRiskControlEnabled: "false",

		// cyber 会话屏蔽（默认关闭，TTL 默认 3600s）
		svc_contracts.SettingKeyCyberSessionBlockEnabled:    "false",
		svc_contracts.SettingKeyCyberPolicyUserAllowlist:    "",
		svc_contracts.SettingKeyCyberSessionBlockTTLSeconds: "3600",

		// Claude Code version check (default: empty = disabled)
		svc_contracts.SettingKeyMinClaudeCodeVersion: "",
		svc_contracts.SettingKeyMaxClaudeCodeVersion: "",

		// codex_cli_only 加固（默认：版本不检查、名单空、默认种子指纹信号）
		svc_contracts.SettingKeyMinCodexVersion:                      "",
		svc_contracts.SettingKeyMaxCodexVersion:                      "",
		svc_contracts.SettingKeyCodexCLIOnlyBlacklist:                "",
		svc_contracts.SettingKeyCodexCLIOnlyWhitelist:                "",
		svc_contracts.SettingKeyCodexCLIOnlyAllowAppServerClients:    "false",
		svc_contracts.SettingKeyCodexCLIOnlyEngineFingerprintSignals: openai.DefaultEngineFingerprintSignalsJSON(),

		// 分组隔离（默认不允许未分组 Key 调度）
		svc_contracts.SettingKeyAllowUngroupedKeyScheduling:                        "false",
		svc_contracts.SettingKeyOpenAILowUpstreamRatePriorityEnabled:               "false",
		svc_contracts.SettingKeyOpenAIOAuthSchedulingRateMultiplier:                "1",
		svc_contracts.SettingKeyEnableAnthropicCacheTTL1hInjection:                 "false",
		svc_contracts.SettingKeyRewriteMessageCacheControl:                         strconv.FormatBool(s.defaultRewriteMessageCacheControl()),
		svc_contracts.SettingKeyEnableClientDatelineNormalization:                  "true",
		svc_contracts.SettingKeyAntigravityUserAgentVersion:                        "",
		svc_contracts.SettingKeyOpenAICodexUserAgent:                               "",
		svc_contracts.SettingKeyOpenAICodexClientVersion:                           "",
		svc_contracts.SettingKeyOpenAICodexClientVersionSynced:                     "",
		svc_contracts.SettingKeyOpenAICodexVersionAutoSyncEnabled:                  "true",
		svc_contracts.SettingKeyClaudeCodeClientVersion:                            "",
		svc_contracts.SettingKeyClaudeCodeClientVersionSynced:                      "",
		svc_contracts.SettingKeyClaudeCodeVersionAutoSyncEnabled:                   "true",
		SettingPaymentVisibleMethodAlipaySource:                                    "",
		SettingPaymentVisibleMethodWxpaySource:                                     "",
		SettingPaymentVisibleMethodAlipayEnabled:                                   "false",
		SettingPaymentVisibleMethodWxpayEnabled:                                    "false",
		svc_contracts.OpenAIAdvancedSchedulerSettingKey:                            "false",
		svc_contracts.SettingKeyOpenAIAdvancedSchedulerStickyWeightedEnabled:       "false",
		svc_contracts.SettingKeyOpenAIAdvancedSchedulerSubscriptionPriorityEnabled: "false",
		svc_contracts.SettingKeyOpenAIAdvancedSchedulerLBTopK:                      "",
		svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightPriority:              "",
		svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightLoad:                  "",
		svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightQueue:                 "",
		svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightErrorRate:             "",
		svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightTTFT:                  "",
		svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightReset:                 "",
		svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightQuotaHeadroom:         "",
		svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightUpstreamCost:          "",
		svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightPreviousResponse:      "",
		svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightSessionSticky:         "",

		SettingKeyAllowUserViewErrorRequests: "false",
	}

	return s.SettingRepo.SetMultiple(ctx, defaults)
}

func parseForwardedClientIPHeadersSetting(value string) ([]string, error) {
	var headers []string
	if err := json.Unmarshal([]byte(value), &headers); err != nil {
		return nil, fmt.Errorf("parse forwarded_client_ip_headers: %w", err)
	}
	if headers == nil {
		return nil, fmt.Errorf("parse forwarded_client_ip_headers: value must be a JSON array")
	}
	normalized, err := config.NormalizeForwardedClientIPHeaders(headers)
	if err != nil {
		return nil, fmt.Errorf("parse forwarded_client_ip_headers: %w", err)
	}
	return normalized, nil
}

// parseSettings 解析设置到结构体
func (s *SettingService) ParseSettings(settings map[string]string) *SystemSettings {
	emailVerifyEnabled := settings[svc_contracts.SettingKeyEmailVerifyEnabled] == "true"
	loginAgreementDocuments := parseLoginAgreementDocuments(settings[svc_contracts.SettingKeyLoginAgreementDocuments])
	loginAgreementUpdatedAt := strings.TrimSpace(settings[svc_contracts.SettingKeyLoginAgreementUpdatedAt])
	if loginAgreementUpdatedAt == "" {
		loginAgreementUpdatedAt = svc_contracts.DefaultLoginAgreementDate
	}
	apiKeyACLTrustForwardedIP := false
	forwardedClientIPHeaders := []string{}
	if s != nil && s.Cfg != nil {
		runtimeSettings := s.Cfg.ForwardedClientIPSettings()
		apiKeyACLTrustForwardedIP = runtimeSettings.TrustForwardedIP
		forwardedClientIPHeaders = runtimeSettings.Headers
	}
	if value, ok := settings[svc_contracts.SettingKeyAPIKeyACLTrustForwardedIP]; ok {
		apiKeyACLTrustForwardedIP = value == "true"
	}
	if value, ok := settings[svc_contracts.SettingKeyForwardedClientIPHeaders]; ok {
		parsed, err := parseForwardedClientIPHeadersSetting(value)
		if err != nil {
			slog.Error("invalid persisted forwarded client IP headers; forwarded trust disabled", "error", err)
			apiKeyACLTrustForwardedIP = false
			forwardedClientIPHeaders = []string{}
		} else {
			forwardedClientIPHeaders = parsed
		}
	}
	result := &SystemSettings{
		RegistrationEnabled:                    settings[svc_contracts.SettingKeyRegistrationEnabled] == "true",
		EmailVerifyEnabled:                     emailVerifyEnabled,
		RegistrationEmailSuffixWhitelist:       ParseRegistrationEmailSuffixWhitelist(settings[svc_contracts.SettingKeyRegistrationEmailSuffixWhitelist]),
		RegistrationEmailDomainQuotaEnabled:    settings[svc_contracts.SettingKeyRegistrationEmailDomainQuotaEnabled] == "true",
		PromoCodeEnabled:                       settings[svc_contracts.SettingKeyPromoCodeEnabled] != "false", // 默认启用
		PasswordResetEnabled:                   emailVerifyEnabled && settings[svc_contracts.SettingKeyPasswordResetEnabled] == "true",
		FrontendURL:                            settings[SettingKeyFrontendURL],
		InvitationCodeEnabled:                  settings[svc_contracts.SettingKeyInvitationCodeEnabled] == "true",
		TotpEnabled:                            settings[svc_contracts.SettingKeyTotpEnabled] == "true",
		PasskeyEnabled:                         s.passkeySettingEnabled(settings),
		SessionBindingEnabled:                  settings[svc_contracts.SettingKeySessionBindingEnabled] == "true", // 默认关闭
		StepUpEnabled:                          settings[svc_contracts.SettingKeyStepUpEnabled] == "true",         // 默认关闭
		AuditLogRetentionDays:                  ParseAuditLogRetentionDays(settings[svc_contracts.SettingKeyAuditLogRetentionDays]),
		LoginAgreementEnabled:                  settings[svc_contracts.SettingKeyLoginAgreementEnabled] == "true",
		LoginAgreementMode:                     normalizeLoginAgreementMode(settings[svc_contracts.SettingKeyLoginAgreementMode]),
		LoginAgreementUpdatedAt:                loginAgreementUpdatedAt,
		LoginAgreementDocuments:                loginAgreementDocuments,
		SMTPHost:                               settings[SettingKeySMTPHost],
		SMTPUsername:                           settings[SettingKeySMTPUsername],
		SMTPFrom:                               settings[SettingKeySMTPFrom],
		SMTPFromName:                           settings[SettingKeySMTPFromName],
		SMTPUseTLS:                             settings[SettingKeySMTPUseTLS] == "true",
		SMTPPasswordConfigured:                 settings[SettingKeySMTPPassword] != "",
		TurnstileEnabled:                       settings[svc_contracts.SettingKeyTurnstileEnabled] == "true",
		TurnstileSiteKey:                       settings[svc_contracts.SettingKeyTurnstileSiteKey],
		TurnstileSecretKeyConfigured:           settings[svc_contracts.SettingKeyTurnstileSecretKey] != "",
		TencentCaptchaEnabled:                  settings[svc_contracts.SettingKeyTencentCaptchaEnabled] == "true",
		TencentCaptchaAppID:                    settings[svc_contracts.SettingKeyTencentCaptchaAppID],
		TencentCaptchaAppSecretKeyConfigured:   settings[svc_contracts.SettingKeyTencentCaptchaAppSecretKey] != "",
		TencentCaptchaCloudSecretIDConfigured:  settings[svc_contracts.SettingKeyTencentCaptchaCloudSecretID] != "",
		TencentCaptchaCloudSecretKeyConfigured: settings[svc_contracts.SettingKeyTencentCaptchaCloudSecretKey] != "",
		TencentCaptchaRegion:                   svc_contracts.NormalizeTencentCaptchaRegion(settings[svc_contracts.SettingKeyTencentCaptchaRegion]),
		AliyunCaptchaEnabled:                   settings[svc_contracts.SettingKeyAliyunCaptchaEnabled] == "true",
		AliyunCaptchaAccessKeyID:               settings[svc_contracts.SettingKeyAliyunCaptchaAccessKeyID],
		AliyunCaptchaAccessKeySecretConfigured: settings[svc_contracts.SettingKeyAliyunCaptchaAccessKeySecret] != "",
		AliyunCaptchaSceneID:                   settings[svc_contracts.SettingKeyAliyunCaptchaSceneID],
		AliyunCaptchaPrefix:                    settings[svc_contracts.SettingKeyAliyunCaptchaPrefix],
		AliyunCaptchaRegion:                    normalizeAliyunCaptchaRegion(settings[svc_contracts.SettingKeyAliyunCaptchaRegion]),
		APIKeyACLTrustForwardedIP:              apiKeyACLTrustForwardedIP,
		ForwardedClientIPHeaders:               forwardedClientIPHeaders,
		SiteName:                               s.getStringOrDefault(settings, svc_contracts.SettingKeySiteName, "Sub2API"),
		SiteLogo:                               settings[svc_contracts.SettingKeySiteLogo],
		SiteSubtitle:                           s.getStringOrDefault(settings, svc_contracts.SettingKeySiteSubtitle, "Subscription to API Conversion Platform"),
		APIBaseURL:                             settings[SettingKeyAPIBaseURL],
		ContactInfo:                            settings[svc_contracts.SettingKeyContactInfo],
		DocURL:                                 settings[svc_contracts.SettingKeyDocURL],
		HomeContent:                            settings[svc_contracts.SettingKeyHomeContent],
		CompactHomeEnabled:                     settings[svc_contracts.SettingKeyCompactHomeEnabled] == "true",
		HideCcsImportButton:                    settings[svc_contracts.SettingKeyHideCcsImportButton] == "true",
		PurchaseSubscriptionEnabled:            settings[svc_contracts.SettingKeyPurchaseSubscriptionEnabled] == "true",
		PurchaseSubscriptionURL:                strings.TrimSpace(settings[svc_contracts.SettingKeyPurchaseSubscriptionURL]),
		CustomMenuItems:                        settings[svc_contracts.SettingKeyCustomMenuItems],
		CustomEndpoints:                        settings[svc_contracts.SettingKeyCustomEndpoints],
		BackendModeEnabled:                     settings[svc_contracts.SettingKeyBackendModeEnabled] == "true",
	}
	result.TableDefaultPageSize, result.TablePageSizeOptions = parseTablePreferences(
		settings[svc_contracts.SettingKeyTableDefaultPageSize],
		settings[svc_contracts.SettingKeyTablePageSizeOptions],
	)

	// 解析整数类型
	if port, err := strconv.Atoi(settings[SettingKeySMTPPort]); err == nil {
		result.SMTPPort = port
	} else {
		result.SMTPPort = 587
	}

	if concurrency, err := strconv.Atoi(settings[svc_contracts.SettingKeyDefaultConcurrency]); err == nil {
		result.DefaultConcurrency = concurrency
	} else {
		result.DefaultConcurrency = s.Cfg.Default.UserConcurrency
	}

	if rpm, err := strconv.Atoi(settings[svc_contracts.SettingKeyDefaultUserRPMLimit]); err == nil && rpm >= 0 {
		result.DefaultUserRPMLimit = rpm
	}

	// 解析浮点数类型
	if balance, err := strconv.ParseFloat(settings[svc_contracts.SettingKeyDefaultBalance], 64); err == nil {
		result.DefaultBalance = balance
	} else {
		result.DefaultBalance = s.Cfg.Default.UserBalance
	}
	if rebateRate, err := strconv.ParseFloat(settings[svc_contracts.SettingKeyAffiliateRebateRate], 64); err == nil {
		result.AffiliateRebateRate = svc_contracts.ClampAffiliateRebateRate(rebateRate)
	} else {
		result.AffiliateRebateRate = svc_contracts.AffiliateRebateRateDefault
	}
	if freezeHours, err := strconv.Atoi(settings[svc_contracts.SettingKeyAffiliateRebateFreezeHours]); err == nil && freezeHours >= 0 {
		if freezeHours > svc_contracts.AffiliateRebateFreezeHoursMax {
			freezeHours = svc_contracts.AffiliateRebateFreezeHoursMax
		}
		result.AffiliateRebateFreezeHours = freezeHours
	}
	if durationDays, err := strconv.Atoi(settings[svc_contracts.SettingKeyAffiliateRebateDurationDays]); err == nil && durationDays >= 0 {
		if durationDays > svc_contracts.AffiliateRebateDurationDaysMax {
			durationDays = svc_contracts.AffiliateRebateDurationDaysMax
		}
		result.AffiliateRebateDurationDays = durationDays
	}
	if perInviteeCap, err := strconv.ParseFloat(settings[svc_contracts.SettingKeyAffiliateRebatePerInviteeCap], 64); err == nil && perInviteeCap >= 0 {
		result.AffiliateRebatePerInviteeCap = perInviteeCap
	}
	result.AdminRechargeRebateEnabled = settings[svc_contracts.SettingKeyAffiliateAdminRechargeEnabled] == "true"
	result.DefaultSubscriptions = ParseDefaultSubscriptions(settings[svc_contracts.SettingKeyDefaultSubscriptions])

	// 敏感信息直接返回，方便测试连接时使用
	result.SMTPPassword = settings[SettingKeySMTPPassword]
	result.TurnstileSecretKey = settings[svc_contracts.SettingKeyTurnstileSecretKey]
	result.TencentCaptchaAppSecretKey = settings[svc_contracts.SettingKeyTencentCaptchaAppSecretKey]
	result.TencentCaptchaCloudSecretID = settings[svc_contracts.SettingKeyTencentCaptchaCloudSecretID]
	result.TencentCaptchaCloudSecretKey = settings[svc_contracts.SettingKeyTencentCaptchaCloudSecretKey]
	result.AliyunCaptchaAccessKeySecret = settings[svc_contracts.SettingKeyAliyunCaptchaAccessKeySecret]

	// LinuxDo Connect 设置：
	// - 兼容 config.yaml/env（避免老部署因为未迁移到数据库设置而被意外关闭）
	// - 支持在后台“系统设置”中覆盖并持久化（存储于 DB）
	linuxDoBase := config.LinuxDoConnectConfig{}
	if s.Cfg != nil {
		linuxDoBase = s.Cfg.LinuxDo
	}

	if raw, ok := settings[svc_contracts.SettingKeyLinuxDoConnectEnabled]; ok {
		result.LinuxDoConnectEnabled = raw == "true"
	} else {
		result.LinuxDoConnectEnabled = linuxDoBase.Enabled
	}

	if v, ok := settings[svc_contracts.SettingKeyLinuxDoConnectClientID]; ok && strings.TrimSpace(v) != "" {
		result.LinuxDoConnectClientID = strings.TrimSpace(v)
	} else {
		result.LinuxDoConnectClientID = linuxDoBase.ClientID
	}

	if v, ok := settings[svc_contracts.SettingKeyLinuxDoConnectRedirectURL]; ok && strings.TrimSpace(v) != "" {
		result.LinuxDoConnectRedirectURL = strings.TrimSpace(v)
	} else {
		result.LinuxDoConnectRedirectURL = linuxDoBase.RedirectURL
	}

	result.LinuxDoConnectClientSecret = strings.TrimSpace(settings[svc_contracts.SettingKeyLinuxDoConnectClientSecret])
	if result.LinuxDoConnectClientSecret == "" {
		result.LinuxDoConnectClientSecret = strings.TrimSpace(linuxDoBase.ClientSecret)
	}
	result.LinuxDoConnectClientSecretConfigured = result.LinuxDoConnectClientSecret != ""

	// DingTalk Connect 设置：
	// - 兼容 config.yaml/env
	// - 支持后台系统设置覆盖并持久化（存储于 DB）
	dingTalkBase := config.DingTalkConnectConfig{}
	if s.Cfg != nil {
		dingTalkBase = s.Cfg.DingTalk
	}

	if raw, ok := settings[svc_contracts.SettingKeyDingTalkConnectEnabled]; ok {
		result.DingTalkConnectEnabled = raw == "true"
	} else {
		result.DingTalkConnectEnabled = dingTalkBase.Enabled
	}

	if v, ok := settings[svc_contracts.SettingKeyDingTalkConnectClientID]; ok && strings.TrimSpace(v) != "" {
		result.DingTalkConnectClientID = strings.TrimSpace(v)
	} else {
		result.DingTalkConnectClientID = dingTalkBase.ClientID
	}

	if v, ok := settings[svc_contracts.SettingKeyDingTalkConnectRedirectURL]; ok && strings.TrimSpace(v) != "" {
		result.DingTalkConnectRedirectURL = strings.TrimSpace(v)
	} else {
		result.DingTalkConnectRedirectURL = dingTalkBase.RedirectURL
	}

	result.DingTalkConnectClientSecret = strings.TrimSpace(settings[svc_contracts.SettingKeyDingTalkConnectClientSecret])
	if result.DingTalkConnectClientSecret == "" {
		result.DingTalkConnectClientSecret = strings.TrimSpace(dingTalkBase.ClientSecret)
	}
	result.DingTalkConnectClientSecretConfigured = result.DingTalkConnectClientSecret != ""

	if v, ok := settings[svc_contracts.SettingKeyDingTalkConnectCorpRestrictionPolicy]; ok && strings.TrimSpace(v) != "" {
		result.DingTalkConnectCorpRestrictionPolicy = strings.TrimSpace(v)
	} else {
		result.DingTalkConnectCorpRestrictionPolicy = dingTalkBase.CorpRestrictionPolicy
	}
	result.DingTalkConnectCorpRestrictionPolicy = coerceDeprecatedDingTalkCorpPolicy(result.DingTalkConnectCorpRestrictionPolicy)

	if v, ok := settings[svc_contracts.SettingKeyDingTalkConnectInternalCorpID]; ok && strings.TrimSpace(v) != "" {
		result.DingTalkConnectInternalCorpID = strings.TrimSpace(v)
	} else {
		result.DingTalkConnectInternalCorpID = dingTalkBase.InternalCorpID
	}

	if v, ok := settings[svc_contracts.SettingKeyDingTalkConnectBypassRegistration]; ok && strings.TrimSpace(v) != "" {
		result.DingTalkConnectBypassRegistration = strings.EqualFold(strings.TrimSpace(v), "true")
	} else {
		result.DingTalkConnectBypassRegistration = dingTalkBase.BypassRegistration
	}
	// bypass_registration 仅在 internal_only 模式下有意义；其它策略下强制 false，
	// 以保证加载出的 effective config 永远是一致状态。
	if result.DingTalkConnectCorpRestrictionPolicy != "internal_only" {
		result.DingTalkConnectBypassRegistration = false
	}

	if v, ok := settings[svc_contracts.SettingKeyDingTalkConnectSyncCorpEmail]; ok && strings.TrimSpace(v) != "" {
		result.DingTalkConnectSyncCorpEmail = strings.EqualFold(strings.TrimSpace(v), "true")
	} else {
		result.DingTalkConnectSyncCorpEmail = dingTalkBase.SyncCorpEmail
	}
	if v, ok := settings[svc_contracts.SettingKeyDingTalkConnectSyncDisplayName]; ok && strings.TrimSpace(v) != "" {
		result.DingTalkConnectSyncDisplayName = strings.EqualFold(strings.TrimSpace(v), "true")
	} else {
		result.DingTalkConnectSyncDisplayName = dingTalkBase.SyncDisplayName
	}
	if v, ok := settings[svc_contracts.SettingKeyDingTalkConnectSyncDept]; ok && strings.TrimSpace(v) != "" {
		result.DingTalkConnectSyncDept = strings.EqualFold(strings.TrimSpace(v), "true")
	} else {
		result.DingTalkConnectSyncDept = dingTalkBase.SyncDept
	}
	// 身份同步三开关仅在 internal_only 模式下有意义；其它策略强制 false。
	if result.DingTalkConnectCorpRestrictionPolicy != "internal_only" {
		result.DingTalkConnectSyncCorpEmail = false
		result.DingTalkConnectSyncDisplayName = false
		result.DingTalkConnectSyncDept = false
	}

	// 身份同步目标 attr key（DB 空 → fallback 默认值）
	result.DingTalkConnectSyncCorpEmailAttrKey = strings.TrimSpace(settings[svc_contracts.SettingKeyDingTalkConnectSyncCorpEmailAttrKey])
	if result.DingTalkConnectSyncCorpEmailAttrKey == "" {
		if v := strings.TrimSpace(dingTalkBase.SyncCorpEmailAttrKey); v != "" {
			result.DingTalkConnectSyncCorpEmailAttrKey = v
		} else {
			result.DingTalkConnectSyncCorpEmailAttrKey = "dingtalk_email"
		}
	}
	result.DingTalkConnectSyncDisplayNameAttrKey = strings.TrimSpace(settings[svc_contracts.SettingKeyDingTalkConnectSyncDisplayNameAttrKey])
	if result.DingTalkConnectSyncDisplayNameAttrKey == "" {
		if v := strings.TrimSpace(dingTalkBase.SyncDisplayNameAttrKey); v != "" {
			result.DingTalkConnectSyncDisplayNameAttrKey = v
		} else {
			result.DingTalkConnectSyncDisplayNameAttrKey = "dingtalk_name"
		}
	}
	result.DingTalkConnectSyncDeptAttrKey = strings.TrimSpace(settings[svc_contracts.SettingKeyDingTalkConnectSyncDeptAttrKey])
	if result.DingTalkConnectSyncDeptAttrKey == "" {
		if v := strings.TrimSpace(dingTalkBase.SyncDeptAttrKey); v != "" {
			result.DingTalkConnectSyncDeptAttrKey = v
		} else {
			result.DingTalkConnectSyncDeptAttrKey = "dingtalk_department"
		}
	}

	// 身份同步目标 attr 显示名称（DB 空 → fallback 默认中文）
	result.DingTalkConnectSyncCorpEmailAttrName = strings.TrimSpace(settings[svc_contracts.SettingKeyDingTalkConnectSyncCorpEmailAttrName])
	if result.DingTalkConnectSyncCorpEmailAttrName == "" {
		if v := strings.TrimSpace(dingTalkBase.SyncCorpEmailAttrName); v != "" {
			result.DingTalkConnectSyncCorpEmailAttrName = v
		} else {
			result.DingTalkConnectSyncCorpEmailAttrName = "钉钉企业邮箱"
		}
	}
	result.DingTalkConnectSyncDisplayNameAttrName = strings.TrimSpace(settings[svc_contracts.SettingKeyDingTalkConnectSyncDisplayNameAttrName])
	if result.DingTalkConnectSyncDisplayNameAttrName == "" {
		if v := strings.TrimSpace(dingTalkBase.SyncDisplayNameAttrName); v != "" {
			result.DingTalkConnectSyncDisplayNameAttrName = v
		} else {
			result.DingTalkConnectSyncDisplayNameAttrName = "钉钉姓名"
		}
	}
	result.DingTalkConnectSyncDeptAttrName = strings.TrimSpace(settings[svc_contracts.SettingKeyDingTalkConnectSyncDeptAttrName])
	if result.DingTalkConnectSyncDeptAttrName == "" {
		if v := strings.TrimSpace(dingTalkBase.SyncDeptAttrName); v != "" {
			result.DingTalkConnectSyncDeptAttrName = v
		} else {
			result.DingTalkConnectSyncDeptAttrName = "钉钉部门"
		}
	}

	// Generic OIDC 设置：
	// - 兼容 config.yaml/env
	// - 支持后台系统设置覆盖并持久化（存储于 DB）
	oidcBase := config.OIDCConnectConfig{}
	if s.Cfg != nil {
		oidcBase = s.Cfg.OIDC
	}

	if raw, ok := settings[svc_contracts.SettingKeyOIDCConnectEnabled]; ok {
		result.OIDCConnectEnabled = raw == "true"
	} else {
		result.OIDCConnectEnabled = oidcBase.Enabled
	}

	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectProviderName]; ok && strings.TrimSpace(v) != "" {
		result.OIDCConnectProviderName = strings.TrimSpace(v)
	} else {
		result.OIDCConnectProviderName = strings.TrimSpace(oidcBase.ProviderName)
	}
	if result.OIDCConnectProviderName == "" {
		result.OIDCConnectProviderName = "OIDC"
	}

	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectClientID]; ok && strings.TrimSpace(v) != "" {
		result.OIDCConnectClientID = strings.TrimSpace(v)
	} else {
		result.OIDCConnectClientID = strings.TrimSpace(oidcBase.ClientID)
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectIssuerURL]; ok && strings.TrimSpace(v) != "" {
		result.OIDCConnectIssuerURL = strings.TrimSpace(v)
	} else {
		result.OIDCConnectIssuerURL = strings.TrimSpace(oidcBase.IssuerURL)
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectDiscoveryURL]; ok && strings.TrimSpace(v) != "" {
		result.OIDCConnectDiscoveryURL = strings.TrimSpace(v)
	} else {
		result.OIDCConnectDiscoveryURL = strings.TrimSpace(oidcBase.DiscoveryURL)
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectAuthorizeURL]; ok && strings.TrimSpace(v) != "" {
		result.OIDCConnectAuthorizeURL = strings.TrimSpace(v)
	} else {
		result.OIDCConnectAuthorizeURL = strings.TrimSpace(oidcBase.AuthorizeURL)
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectTokenURL]; ok && strings.TrimSpace(v) != "" {
		result.OIDCConnectTokenURL = strings.TrimSpace(v)
	} else {
		result.OIDCConnectTokenURL = strings.TrimSpace(oidcBase.TokenURL)
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectUserInfoURL]; ok && strings.TrimSpace(v) != "" {
		result.OIDCConnectUserInfoURL = strings.TrimSpace(v)
	} else {
		result.OIDCConnectUserInfoURL = strings.TrimSpace(oidcBase.UserInfoURL)
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectJWKSURL]; ok && strings.TrimSpace(v) != "" {
		result.OIDCConnectJWKSURL = strings.TrimSpace(v)
	} else {
		result.OIDCConnectJWKSURL = strings.TrimSpace(oidcBase.JWKSURL)
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectScopes]; ok && strings.TrimSpace(v) != "" {
		result.OIDCConnectScopes = strings.TrimSpace(v)
	} else {
		result.OIDCConnectScopes = strings.TrimSpace(oidcBase.Scopes)
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectRedirectURL]; ok && strings.TrimSpace(v) != "" {
		result.OIDCConnectRedirectURL = strings.TrimSpace(v)
	} else {
		result.OIDCConnectRedirectURL = strings.TrimSpace(oidcBase.RedirectURL)
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectFrontendRedirectURL]; ok && strings.TrimSpace(v) != "" {
		result.OIDCConnectFrontendRedirectURL = strings.TrimSpace(v)
	} else {
		result.OIDCConnectFrontendRedirectURL = strings.TrimSpace(oidcBase.FrontendRedirectURL)
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectTokenAuthMethod]; ok && strings.TrimSpace(v) != "" {
		result.OIDCConnectTokenAuthMethod = strings.ToLower(strings.TrimSpace(v))
	} else {
		result.OIDCConnectTokenAuthMethod = strings.ToLower(strings.TrimSpace(oidcBase.TokenAuthMethod))
	}
	if raw, ok := settings[svc_contracts.SettingKeyOIDCConnectUsePKCE]; ok {
		result.OIDCConnectUsePKCE = raw == "true"
	} else {
		result.OIDCConnectUsePKCE = oidcUsePKCECompatibilityDefault(oidcBase)
	}
	if raw, ok := settings[svc_contracts.SettingKeyOIDCConnectValidateIDToken]; ok {
		result.OIDCConnectValidateIDToken = raw == "true"
	} else {
		result.OIDCConnectValidateIDToken = oidcValidateIDTokenCompatibilityDefault(oidcBase)
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectAllowedSigningAlgs]; ok && strings.TrimSpace(v) != "" {
		result.OIDCConnectAllowedSigningAlgs = strings.TrimSpace(v)
	} else {
		result.OIDCConnectAllowedSigningAlgs = strings.TrimSpace(oidcBase.AllowedSigningAlgs)
	}
	clockSkewSet := false
	if raw, ok := settings[svc_contracts.SettingKeyOIDCConnectClockSkewSeconds]; ok && strings.TrimSpace(raw) != "" {
		if parsed, err := strconv.Atoi(strings.TrimSpace(raw)); err == nil {
			result.OIDCConnectClockSkewSeconds = parsed
			clockSkewSet = true
		}
	}
	if !clockSkewSet {
		result.OIDCConnectClockSkewSeconds = oidcBase.ClockSkewSeconds
	}
	if !clockSkewSet && result.OIDCConnectClockSkewSeconds == 0 {
		result.OIDCConnectClockSkewSeconds = 120
	}
	if raw, ok := settings[svc_contracts.SettingKeyOIDCConnectRequireEmailVerified]; ok {
		result.OIDCConnectRequireEmailVerified = raw == "true"
	} else {
		result.OIDCConnectRequireEmailVerified = oidcBase.RequireEmailVerified
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectUserInfoEmailPath]; ok {
		result.OIDCConnectUserInfoEmailPath = strings.TrimSpace(v)
	} else {
		result.OIDCConnectUserInfoEmailPath = strings.TrimSpace(oidcBase.UserInfoEmailPath)
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectUserInfoIDPath]; ok {
		result.OIDCConnectUserInfoIDPath = strings.TrimSpace(v)
	} else {
		result.OIDCConnectUserInfoIDPath = strings.TrimSpace(oidcBase.UserInfoIDPath)
	}
	if v, ok := settings[svc_contracts.SettingKeyOIDCConnectUserInfoUsernamePath]; ok {
		result.OIDCConnectUserInfoUsernamePath = strings.TrimSpace(v)
	} else {
		result.OIDCConnectUserInfoUsernamePath = strings.TrimSpace(oidcBase.UserInfoUsernamePath)
	}
	result.OIDCConnectClientSecret = strings.TrimSpace(settings[svc_contracts.SettingKeyOIDCConnectClientSecret])
	if result.OIDCConnectClientSecret == "" {
		result.OIDCConnectClientSecret = strings.TrimSpace(oidcBase.ClientSecret)
	}
	result.OIDCConnectClientSecretConfigured = result.OIDCConnectClientSecret != ""

	gitHubEffective := s.effectiveEmailOAuthConfig(settings, "github")
	result.GitHubOAuthEnabled = gitHubEffective.Enabled
	result.GitHubOAuthClientID = strings.TrimSpace(gitHubEffective.ClientID)
	result.GitHubOAuthClientSecret = strings.TrimSpace(gitHubEffective.ClientSecret)
	result.GitHubOAuthClientSecretConfigured = result.GitHubOAuthClientSecret != ""
	result.GitHubOAuthRedirectURL = strings.TrimSpace(gitHubEffective.RedirectURL)
	result.GitHubOAuthFrontendRedirectURL = strings.TrimSpace(gitHubEffective.FrontendRedirectURL)

	googleEffective := s.effectiveEmailOAuthConfig(settings, "google")
	result.GoogleOAuthEnabled = googleEffective.Enabled
	result.GoogleOAuthClientID = strings.TrimSpace(googleEffective.ClientID)
	result.GoogleOAuthClientSecret = strings.TrimSpace(googleEffective.ClientSecret)
	result.GoogleOAuthClientSecretConfigured = result.GoogleOAuthClientSecret != ""
	result.GoogleOAuthRedirectURL = strings.TrimSpace(googleEffective.RedirectURL)
	result.GoogleOAuthFrontendRedirectURL = strings.TrimSpace(googleEffective.FrontendRedirectURL)

	// WeChat Connect 设置：
	// - 优先读取 DB 系统设置
	// - 缺失时回退到 config/env，保持升级兼容
	weChatEffective := s.effectiveWeChatConnectOAuthConfig(settings)
	result.WeChatConnectEnabled = weChatEffective.Enabled
	result.WeChatConnectAppID = weChatEffective.LegacyAppID
	result.WeChatConnectAppSecret = weChatEffective.LegacyAppSecret
	result.WeChatConnectAppSecretConfigured = weChatEffective.LegacyAppSecret != ""
	result.WeChatConnectOpenAppID = weChatEffective.OpenAppID
	result.WeChatConnectOpenAppSecret = weChatEffective.OpenAppSecret
	result.WeChatConnectOpenAppSecretConfigured = weChatEffective.OpenAppSecret != ""
	result.WeChatConnectMPAppID = weChatEffective.MPAppID
	result.WeChatConnectMPAppSecret = weChatEffective.MPAppSecret
	result.WeChatConnectMPAppSecretConfigured = weChatEffective.MPAppSecret != ""
	result.WeChatConnectMobileAppID = weChatEffective.MobileAppID
	result.WeChatConnectMobileAppSecret = weChatEffective.MobileAppSecret
	result.WeChatConnectMobileAppSecretConfigured = weChatEffective.MobileAppSecret != ""
	result.WeChatConnectOpenEnabled = weChatEffective.OpenEnabled
	result.WeChatConnectMPEnabled = weChatEffective.MPEnabled
	result.WeChatConnectMobileEnabled = weChatEffective.MobileEnabled
	result.WeChatConnectMode = weChatEffective.Mode
	result.WeChatConnectScopes = weChatEffective.Scopes
	result.WeChatConnectRedirectURL = weChatEffective.RedirectURL
	result.WeChatConnectFrontendRedirectURL = weChatEffective.FrontendRedirectURL

	// Model fallback settings
	result.EnableModelFallback = settings[svc_contracts.SettingKeyEnableModelFallback] == "true"
	result.FallbackModelAnthropic = s.getStringOrDefault(settings, svc_contracts.SettingKeyFallbackModelAnthropic, "claude-3-5-sonnet-20241022")
	result.FallbackModelOpenAI = s.getStringOrDefault(settings, svc_contracts.SettingKeyFallbackModelOpenAI, "gpt-4o")
	result.FallbackModelGemini = s.getStringOrDefault(settings, svc_contracts.SettingKeyFallbackModelGemini, "gemini-2.5-pro")
	result.FallbackModelAntigravity = s.getStringOrDefault(settings, svc_contracts.SettingKeyFallbackModelAntigravity, "gemini-2.5-pro")

	// Identity patch settings (default: enabled, to preserve existing behavior)
	if v, ok := settings[svc_contracts.SettingKeyEnableIdentityPatch]; ok && v != "" {
		result.EnableIdentityPatch = v == "true"
	} else {
		result.EnableIdentityPatch = true
	}
	result.IdentityPatchPrompt = settings[svc_contracts.SettingKeyIdentityPatchPrompt]

	// Ops monitoring settings (default: enabled, fail-open)
	result.OpsMonitoringEnabled = !svc_contracts.IsFalseSettingValue(settings[svc_contracts.SettingKeyOpsMonitoringEnabled])
	result.OpsRealtimeMonitoringEnabled = !svc_contracts.IsFalseSettingValue(settings[svc_contracts.SettingKeyOpsRealtimeMonitoringEnabled])
	result.OpsQueryModeDefault = string(ParseOpsQueryMode(settings[svc_contracts.SettingKeyOpsQueryModeDefault]))
	result.OpsMetricsIntervalSeconds = 60
	if raw := strings.TrimSpace(settings[svc_contracts.SettingKeyOpsMetricsIntervalSeconds]); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			if v < 60 {
				v = 60
			}
			if v > 3600 {
				v = 3600
			}
			result.OpsMetricsIntervalSeconds = v
		}
	}

	// Channel monitor feature (default: enabled, 60s)
	result.ChannelMonitorEnabled = !svc_contracts.IsFalseSettingValue(settings[svc_contracts.SettingKeyChannelMonitorEnabled])
	result.ChannelMonitorMode = normalizeChannelMonitorMode(settings[svc_contracts.SettingKeyChannelMonitorMode])
	result.ChannelMonitorDefaultIntervalSeconds = parseChannelMonitorInterval(
		settings[svc_contracts.SettingKeyChannelMonitorDefaultIntervalSeconds],
	)
	// 默认隐藏吞吐（迁移 206 的隐私默认）：未配置时必须与 setting_public.go 的
	// 公开读取路径给出同一个值，否则管理端看到“未隐藏”而用户端实际已隐藏。
	result.ChannelMonitorHideThroughput = !svc_contracts.IsFalseSettingValue(settings[svc_contracts.SettingKeyChannelMonitorHideThroughput])
	// 配额展示默认关闭且 fail-closed：仅字面 "true" 视为开启
	// （与 setting_public.go 公开读取路径保持一致）。
	result.ChannelMonitorShowQuota = settings[svc_contracts.SettingKeyChannelMonitorShowQuota] == "true"
	result.ChannelMonitorHideUserRanking = isTrueSettingValue(settings[svc_contracts.SettingKeyChannelMonitorHideUserRanking])

	// Grok default mapping policy
	result.GrokDefaultTextModel = strings.TrimSpace(settings[svc_contracts.SettingKeyGrokDefaultTextModel])
	if result.GrokDefaultTextModel == "" {
		result.GrokDefaultTextModel = "grok-4.6"
	}
	// Default true (missing/empty → enabled) so Claude/Codex→Grok mapping keeps working.
	// Operators can set false to disable silent cross-client rewrite.
	result.GrokCrossClientModelMapEnabled = !svc_contracts.IsFalseSettingValue(settings[svc_contracts.SettingKeyGrokCrossClientModelMapEnabled])
	result.GrokDefaultBaseURLMode = normalizeGrokDefaultBaseURLMode(settings[svc_contracts.SettingKeyGrokDefaultBaseURLMode])

	// Available channels feature (default: disabled; strict true)
	result.AvailableChannelsEnabled = settings[svc_contracts.SettingKeyAvailableChannelsEnabled] == "true"

	// Subscription feature (default: enabled; only an explicit false disables)
	result.SubscriptionEnabled = !svc_contracts.IsFalseSettingValue(settings[svc_contracts.SettingKeySubscriptionEnabled])

	// Model plaza feature (default: disabled; strict true)
	result.ModelPlazaEnabled = settings[svc_contracts.SettingKeyModelPlazaEnabled] == "true"
	result.ModelPlazaRequireAuth = settings[svc_contracts.SettingKeyModelPlazaRequireAuth] == "true"
	result.ModelPlazaDescription = settings[svc_contracts.SettingKeyModelPlazaDescription]
	result.PluginManagementEnabled = settings[svc_contracts.SettingKeyPluginManagementEnabled] == "true"

	// Affiliate (邀请返利) feature (default: disabled; strict true)
	result.AffiliateEnabled = settings[svc_contracts.SettingKeyAffiliateEnabled] == "true"

	// 风控中心功能（默认关闭，严格 true 才启用）
	result.RiskControlEnabled = settings[svc_contracts.SettingKeyRiskControlEnabled] == "true"

	// cyber 会话屏蔽（默认关闭，TTL 默认 3600s）
	result.CyberSessionBlockEnabled = settings[svc_contracts.SettingKeyCyberSessionBlockEnabled] == "true"
	result.CyberPolicyUserAllowlist = settings[svc_contracts.SettingKeyCyberPolicyUserAllowlist]
	if v, err := strconv.Atoi(strings.TrimSpace(settings[svc_contracts.SettingKeyCyberSessionBlockTTLSeconds])); err == nil && v > 0 {
		result.CyberSessionBlockTTLSeconds = v
	} else {
		result.CyberSessionBlockTTLSeconds = 3600
	}

	// Claude Code version check
	result.MinClaudeCodeVersion = settings[svc_contracts.SettingKeyMinClaudeCodeVersion]
	result.MaxClaudeCodeVersion = settings[svc_contracts.SettingKeyMaxClaudeCodeVersion]

	// 分组隔离
	result.AllowUngroupedKeyScheduling = settings[svc_contracts.SettingKeyAllowUngroupedKeyScheduling] == "true"

	// Gateway forwarding behavior (defaults: fingerprint=true, metadata_passthrough=false,
	// cch_signing=false, claude_oauth_system_prompt_injection=true)
	result.OpenAITTFTMode = svc_contracts.NormalizeOpenAITTFTMode(settings[svc_contracts.SettingKeyOpenAITTFTMode])
	if v, ok := settings[svc_contracts.SettingKeyEnableFingerprintUnification]; ok && v != "" {
		result.EnableFingerprintUnification = v == "true"
	} else {
		result.EnableFingerprintUnification = true // default: enabled (current behavior)
	}
	result.EnableMetadataPassthrough = settings[svc_contracts.SettingKeyEnableMetadataPassthrough] == "true"
	result.EnableCCHSigning = settings[svc_contracts.SettingKeyEnableCCHSigning] == "true"
	if v, ok := settings[svc_contracts.SettingKeyEnableClaudeOAuthSystemPromptInjection]; ok && v != "" {
		result.EnableClaudeOAuthSystemPromptInjection = v == "true"
	} else {
		result.EnableClaudeOAuthSystemPromptInjection = true
	}
	result.ClaudeOAuthSystemPrompt = settings[svc_contracts.SettingKeyClaudeOAuthSystemPrompt]
	result.ClaudeOAuthSystemPromptBlocks = settings[svc_contracts.SettingKeyClaudeOAuthSystemPromptBlocks]
	result.EnableAnthropicCacheTTL1hInjection = settings[svc_contracts.SettingKeyEnableAnthropicCacheTTL1hInjection] == "true"
	if v, ok := settings[svc_contracts.SettingKeyRewriteMessageCacheControl]; ok && v != "" {
		result.RewriteMessageCacheControl = v == "true"
	} else {
		result.RewriteMessageCacheControl = s.defaultRewriteMessageCacheControl()
	}
	if v, ok := settings[svc_contracts.SettingKeyEnableClientDatelineNormalization]; ok && v != "" {
		result.EnableClientDatelineNormalization = v == "true"
	} else {
		result.EnableClientDatelineNormalization = true
	}
	result.AntigravityUserAgentVersion = antigravity.NormalizeUserAgentVersion(settings[svc_contracts.SettingKeyAntigravityUserAgentVersion])
	result.OpenAICodexUserAgent = strings.TrimSpace(settings[svc_contracts.SettingKeyOpenAICodexUserAgent])
	result.OpenAICodexClientVersion = svc_contracts.NormalizeCodexClientVersion(settings[svc_contracts.SettingKeyOpenAICodexClientVersion])
	result.OpenAICodexClientVersionSynced = svc_contracts.NormalizeCodexClientVersion(settings[svc_contracts.SettingKeyOpenAICodexClientVersionSynced])
	// 自动同步默认开启：缺失/空值一律视为开启，与 enable_client_dateline_normalization 同一惯例。
	if v, ok := settings[svc_contracts.SettingKeyOpenAICodexVersionAutoSyncEnabled]; ok && v != "" {
		result.OpenAICodexVersionAutoSyncEnabled = v == "true"
	} else {
		result.OpenAICodexVersionAutoSyncEnabled = true
	}
	result.ClaudeCodeClientVersion = NormalizeClaudeCodeClientVersion(settings[svc_contracts.SettingKeyClaudeCodeClientVersion])
	result.ClaudeCodeClientVersionSynced = NormalizeClaudeCodeClientVersion(settings[svc_contracts.SettingKeyClaudeCodeClientVersionSynced])
	// 自动同步默认开启：缺失/空值一律视为开启，与 openai_codex_version_auto_sync_enabled 同一惯例。
	if v, ok := settings[svc_contracts.SettingKeyClaudeCodeVersionAutoSyncEnabled]; ok && v != "" {
		result.ClaudeCodeVersionAutoSyncEnabled = v == "true"
	} else {
		result.ClaudeCodeVersionAutoSyncEnabled = true
	}
	// codex_cli_only 加固
	result.MinCodexVersion = settings[svc_contracts.SettingKeyMinCodexVersion]
	result.MaxCodexVersion = settings[svc_contracts.SettingKeyMaxCodexVersion]
	result.CodexCLIOnlyBlacklist = settings[svc_contracts.SettingKeyCodexCLIOnlyBlacklist]
	result.CodexCLIOnlyWhitelist = settings[svc_contracts.SettingKeyCodexCLIOnlyWhitelist]
	result.CodexCLIOnlyAllowAppServerClients = settings[svc_contracts.SettingKeyCodexCLIOnlyAllowAppServerClients] == "true"
	if raw := strings.TrimSpace(settings[svc_contracts.SettingKeyCodexCLIOnlyEngineFingerprintSignals]); raw != "" {
		result.CodexCLIOnlyEngineFingerprintSignals = raw
	} else {
		result.CodexCLIOnlyEngineFingerprintSignals = openai.DefaultEngineFingerprintSignalsJSON() // 缺失/空 → 展示默认种子
	}

	// Web search emulation: quick enabled check from the JSON config
	if raw := settings[svc_contracts.SettingKeyWebSearchEmulationConfig]; raw != "" {
		var wsCfg svc_contracts.WebSearchEmulationConfig
		if err := json.Unmarshal([]byte(raw), &wsCfg); err == nil {
			result.WebSearchEmulationEnabled = wsCfg.Enabled && len(wsCfg.Providers) > 0
		}
	}
	result.PaymentVisibleMethodAlipaySource = NormalizeVisibleMethodSource("alipay", settings[SettingPaymentVisibleMethodAlipaySource])
	result.PaymentVisibleMethodWxpaySource = NormalizeVisibleMethodSource("wxpay", settings[SettingPaymentVisibleMethodWxpaySource])
	result.PaymentVisibleMethodAlipayEnabled = settings[SettingPaymentVisibleMethodAlipayEnabled] == "true"
	result.PaymentVisibleMethodWxpayEnabled = settings[SettingPaymentVisibleMethodWxpayEnabled] == "true"
	result.OpenAILowUpstreamRatePriorityEnabled = settings[svc_contracts.SettingKeyOpenAILowUpstreamRatePriorityEnabled] == "true"
	result.OpenAIOAuthSchedulingRateMultiplier = svc_contracts.ParseOpenAIOAuthSchedulingRateMultiplier(settings)
	result.OpenAIAdvancedSchedulerEnabled = settings[svc_contracts.OpenAIAdvancedSchedulerSettingKey] == "true"
	result.OpenAIAdvancedSchedulerStickyWeightedEnabled = settings[svc_contracts.SettingKeyOpenAIAdvancedSchedulerStickyWeightedEnabled] == "true"
	result.OpenAIAdvancedSchedulerSubscriptionPriorityEnabled = settings[svc_contracts.SettingKeyOpenAIAdvancedSchedulerSubscriptionPriorityEnabled] == "true"
	result.OpenAIAdvancedSchedulerLBTopK = strings.TrimSpace(settings[svc_contracts.SettingKeyOpenAIAdvancedSchedulerLBTopK])
	result.OpenAIAdvancedSchedulerWeightPriority = strings.TrimSpace(settings[svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightPriority])
	result.OpenAIAdvancedSchedulerWeightLoad = strings.TrimSpace(settings[svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightLoad])
	result.OpenAIAdvancedSchedulerWeightQueue = strings.TrimSpace(settings[svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightQueue])
	result.OpenAIAdvancedSchedulerWeightErrorRate = strings.TrimSpace(settings[svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightErrorRate])
	result.OpenAIAdvancedSchedulerWeightTTFT = strings.TrimSpace(settings[svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightTTFT])
	result.OpenAIAdvancedSchedulerWeightReset = strings.TrimSpace(settings[svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightReset])
	result.OpenAIAdvancedSchedulerWeightQuotaHeadroom = strings.TrimSpace(settings[svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightQuotaHeadroom])
	result.OpenAIAdvancedSchedulerWeightUpstreamCost = strings.TrimSpace(settings[svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightUpstreamCost])
	result.OpenAIAdvancedSchedulerWeightPreviousResponse = strings.TrimSpace(settings[svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightPreviousResponse])
	result.OpenAIAdvancedSchedulerWeightSessionSticky = strings.TrimSpace(settings[svc_contracts.SettingKeyOpenAIAdvancedSchedulerWeightSessionSticky])
	result.OpenAIAdvancedSchedulerEffectiveLBTopK = s.openAIAdvancedSchedulerEffectiveLBTopK()
	effectiveWeights := s.openAIAdvancedSchedulerEffectiveWeights()
	result.OpenAIAdvancedSchedulerEffectiveWeightPriority = formatOpenAIAdvancedSchedulerFloat(effectiveWeights.Priority)
	result.OpenAIAdvancedSchedulerEffectiveWeightLoad = formatOpenAIAdvancedSchedulerFloat(effectiveWeights.Load)
	result.OpenAIAdvancedSchedulerEffectiveWeightQueue = formatOpenAIAdvancedSchedulerFloat(effectiveWeights.Queue)
	result.OpenAIAdvancedSchedulerEffectiveWeightErrorRate = formatOpenAIAdvancedSchedulerFloat(effectiveWeights.ErrorRate)
	result.OpenAIAdvancedSchedulerEffectiveWeightTTFT = formatOpenAIAdvancedSchedulerFloat(effectiveWeights.TTFT)
	result.OpenAIAdvancedSchedulerEffectiveWeightReset = formatOpenAIAdvancedSchedulerFloat(effectiveWeights.Reset)
	result.OpenAIAdvancedSchedulerEffectiveWeightQuotaHeadroom = formatOpenAIAdvancedSchedulerFloat(effectiveWeights.QuotaHeadroom)
	result.OpenAIAdvancedSchedulerEffectiveWeightUpstreamCost = formatOpenAIAdvancedSchedulerFloat(effectiveWeights.UpstreamCost)
	result.OpenAIAdvancedSchedulerEffectiveWeightPreviousResponse = formatOpenAIAdvancedSchedulerFloat(effectiveWeights.PreviousResponse)
	result.OpenAIAdvancedSchedulerEffectiveWeightSessionSticky = formatOpenAIAdvancedSchedulerFloat(effectiveWeights.SessionSticky)

	// 余额、订阅到期与账号限额通知
	result.BalanceLowNotifyEnabled = settings[svc_contracts.SettingKeyBalanceLowNotifyEnabled] == "true"
	if v, err := strconv.ParseFloat(settings[svc_contracts.SettingKeyBalanceLowNotifyThreshold], 64); err == nil && v >= 0 {
		result.BalanceLowNotifyThreshold = v
	}
	result.BalanceLowNotifyRechargeURL = settings[svc_contracts.SettingKeyBalanceLowNotifyRechargeURL]
	result.SubscriptionExpiryNotifyEnabled = !svc_contracts.IsFalseSettingValue(settings[svc_contracts.SettingKeySubscriptionExpiryNotifyEnabled])

	// 账号限额通知
	result.AccountQuotaNotifyEnabled = settings[svc_contracts.SettingKeyAccountQuotaNotifyEnabled] == "true"
	if raw := strings.TrimSpace(settings[svc_contracts.SettingKeyAccountQuotaNotifyEmails]); raw != "" {
		result.AccountQuotaNotifyEmails = svc_contracts.ParseNotifyEmails(raw)
	}
	if result.AccountQuotaNotifyEmails == nil {
		result.AccountQuotaNotifyEmails = []svc_contracts.NotifyEmailEntry{}
	}

	// 系统层默认 platform quota（修复 Bug B：parseSettings 不填充导致回显恒为 nil）
	if raw := settings[SettingKeyDefaultPlatformQuotas]; raw != "" {
		parsed := map[string]*svc_contracts.DefaultPlatformQuotaSetting{}
		if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
			slog.Warn("[Setting] parseSettings: unmarshal default_platform_quotas failed", "error", err)
		} else {
			result.DefaultPlatformQuotas = parsed
		}
	}
	result.AccountSchedulingThresholds = DefaultAccountSchedulingThresholds()
	if raw := strings.TrimSpace(settings[SettingKeyAccountSchedulingThresholds]); raw != "" {
		if thresholds, err := parseAccountSchedulingThresholdsSetting(raw); err != nil {
			slog.Warn("[Setting] parseSettings: unmarshal account_scheduling_thresholds failed", "error", err)
		} else {
			result.AccountSchedulingThresholds = thresholds
		}
	}

	result.AllowUserViewErrorRequests = settings[SettingKeyAllowUserViewErrorRequests] == "true" // default false

	// Publish Grok default model_mapping options for accounts with empty mapping.
	xai.SetRuntimeModelMappingOptions(xai.ModelMappingOptions{
		DefaultText:          result.GrokDefaultTextModel,
		EnableCrossClientMap: result.GrokCrossClientModelMapEnabled,
	})

	return result
}

func isTrueSettingValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "1", "on", "enabled":
		return true
	default:
		return false
	}
}

func (s *SettingService) openAIAdvancedSchedulerEffectiveLBTopK() string {
	if s != nil && s.Cfg != nil && s.Cfg.Gateway.OpenAIWS.LBTopK > 0 {
		return strconv.Itoa(s.Cfg.Gateway.OpenAIWS.LBTopK)
	}
	return "7"
}

func (s *SettingService) openAIAdvancedSchedulerEffectiveWeights() config.GatewayOpenAIWSSchedulerScoreWeights {
	defaults := config.GatewayOpenAIWSSchedulerScoreWeights{
		Priority:         1.0,
		Load:             1.0,
		Queue:            0.7,
		ErrorRate:        0.8,
		TTFT:             0.5,
		Reset:            0.0,
		QuotaHeadroom:    0.0,
		UpstreamCost:     0.0,
		PreviousResponse: 5.0,
		SessionSticky:    3.0,
	}
	if s == nil || s.Cfg == nil {
		return defaults
	}

	weights := s.Cfg.Gateway.OpenAIWS.SchedulerScoreWeights
	if !weights.IsValid() {
		return defaults
	}
	return weights
}

func formatOpenAIAdvancedSchedulerFloat(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func (s *SettingService) normalizeOpenAIAdvancedSchedulerOverrides(settings *SystemSettings) error {
	if rate := settings.OpenAIOAuthSchedulingRateMultiplier; rate != nil && (*rate < 0 || math.IsNaN(*rate) || math.IsInf(*rate, 0)) {
		return infraerrors.BadRequest("INVALID_OPENAI_OAUTH_SCHEDULING_RATE_MULTIPLIER", "OpenAI OAuth scheduling rate multiplier must be a finite non-negative number")
	}

	lbTopK, err := normalizeOptionalPositiveIntString(settings.OpenAIAdvancedSchedulerLBTopK)
	if err != nil {
		return infraerrors.BadRequest("INVALID_OPENAI_ADVANCED_SCHEDULER_LB_TOP_K", "openai advanced scheduler TopK must be a positive integer or empty")
	}
	settings.OpenAIAdvancedSchedulerLBTopK = lbTopK

	weights := []*string{
		&settings.OpenAIAdvancedSchedulerWeightPriority,
		&settings.OpenAIAdvancedSchedulerWeightLoad,
		&settings.OpenAIAdvancedSchedulerWeightQueue,
		&settings.OpenAIAdvancedSchedulerWeightErrorRate,
		&settings.OpenAIAdvancedSchedulerWeightTTFT,
		&settings.OpenAIAdvancedSchedulerWeightReset,
		&settings.OpenAIAdvancedSchedulerWeightQuotaHeadroom,
		&settings.OpenAIAdvancedSchedulerWeightUpstreamCost,
		&settings.OpenAIAdvancedSchedulerWeightPreviousResponse,
		&settings.OpenAIAdvancedSchedulerWeightSessionSticky,
	}
	for _, target := range weights {
		normalized, err := normalizeOptionalNonNegativeFloatString(*target)
		if err != nil {
			return infraerrors.BadRequest("INVALID_OPENAI_ADVANCED_SCHEDULER_WEIGHT", "openai advanced scheduler weights must be non-negative numbers or empty")
		}
		*target = normalized
	}

	// 与 config.Validate 的 "scheduler_score_weights must not all be zero" 保持一致：
	// 覆盖值（空则回退到生效的配置值）叠加后的基础权重和不允许为 0，
	// 否则调度会静默退化为 TopK 内均匀随机。
	effective := s.openAIAdvancedSchedulerEffectiveWeights()
	resolved := config.GatewayOpenAIWSSchedulerScoreWeights{
		Priority:         resolveOpenAIAdvancedSchedulerWeight(settings.OpenAIAdvancedSchedulerWeightPriority, effective.Priority),
		Load:             resolveOpenAIAdvancedSchedulerWeight(settings.OpenAIAdvancedSchedulerWeightLoad, effective.Load),
		Queue:            resolveOpenAIAdvancedSchedulerWeight(settings.OpenAIAdvancedSchedulerWeightQueue, effective.Queue),
		ErrorRate:        resolveOpenAIAdvancedSchedulerWeight(settings.OpenAIAdvancedSchedulerWeightErrorRate, effective.ErrorRate),
		TTFT:             resolveOpenAIAdvancedSchedulerWeight(settings.OpenAIAdvancedSchedulerWeightTTFT, effective.TTFT),
		Reset:            resolveOpenAIAdvancedSchedulerWeight(settings.OpenAIAdvancedSchedulerWeightReset, effective.Reset),
		QuotaHeadroom:    resolveOpenAIAdvancedSchedulerWeight(settings.OpenAIAdvancedSchedulerWeightQuotaHeadroom, effective.QuotaHeadroom),
		UpstreamCost:     resolveOpenAIAdvancedSchedulerWeight(settings.OpenAIAdvancedSchedulerWeightUpstreamCost, effective.UpstreamCost),
		PreviousResponse: resolveOpenAIAdvancedSchedulerWeight(settings.OpenAIAdvancedSchedulerWeightPreviousResponse, effective.PreviousResponse),
		SessionSticky:    resolveOpenAIAdvancedSchedulerWeight(settings.OpenAIAdvancedSchedulerWeightSessionSticky, effective.SessionSticky),
	}
	if !resolved.IsValid() {
		return infraerrors.BadRequest("INVALID_OPENAI_ADVANCED_SCHEDULER_WEIGHT", "openai advanced scheduler weights must have finite non-zero base and total sums")
	}
	return nil
}

// resolveOpenAIAdvancedSchedulerWeight 返回覆盖值（已归一化的非空字符串），空则回退默认值。
func resolveOpenAIAdvancedSchedulerWeight(normalized string, fallback float64) float64 {
	if normalized == "" {
		return fallback
	}
	value, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return fallback
	}
	return value
}

func normalizeOptionalPositiveIntString(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return "", fmt.Errorf("invalid positive integer")
	}
	return strconv.Itoa(value), nil
}

func normalizeOptionalNonNegativeFloatString(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || value < 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return "", fmt.Errorf("invalid non-negative float")
	}
	return strconv.FormatFloat(value, 'f', -1, 64), nil
}

func ParseDefaultSubscriptions(raw string) []svc_contracts.DefaultSubscriptionSetting {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	var items []svc_contracts.DefaultSubscriptionSetting
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil
	}

	normalized := make([]svc_contracts.DefaultSubscriptionSetting, 0, len(items))
	for _, item := range items {
		if item.GroupID <= 0 || item.ValidityDays <= 0 {
			continue
		}
		if item.ValidityDays > svc_contracts.MaxValidityDays {
			item.ValidityDays = svc_contracts.MaxValidityDays
		}
		normalized = append(normalized, item)
	}

	return normalized
}

func parseProviderDefaultGrantSettings(settings map[string]string, keys AuthSourceDefaultKeySet) svc_contracts.ProviderDefaultGrantSettings {
	result := svc_contracts.ProviderDefaultGrantSettings{
		Balance:          svc_contracts.DefaultAuthSourceBalance,
		Concurrency:      svc_contracts.DefaultAuthSourceConcurrency,
		Subscriptions:    []svc_contracts.DefaultSubscriptionSetting{},
		GrantOnSignup:    false,
		GrantOnFirstBind: false,
	}

	if v, err := strconv.ParseFloat(strings.TrimSpace(settings[keys.balance]), 64); err == nil {
		result.Balance = v
	}
	if v, err := strconv.Atoi(strings.TrimSpace(settings[keys.concurrency])); err == nil {
		result.Concurrency = v
	}
	if items := ParseDefaultSubscriptions(settings[keys.subscriptions]); items != nil {
		result.Subscriptions = items
	}
	if raw, ok := settings[keys.grantOnSignup]; ok {
		result.GrantOnSignup = raw == "true"
	}
	if raw, ok := settings[keys.grantOnFirstBind]; ok {
		result.GrantOnFirstBind = raw == "true"
	}

	if raw := settings[keys.platformQuotas]; raw != "" {
		parsed := map[string]*svc_contracts.DefaultPlatformQuotaSetting{}
		if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
			slog.Warn("[Setting] parseProviderDefaultGrantSettings: unmarshal auth source platform quotas failed", "source", keys.source, "error", err)
		} else {
			result.PlatformQuotas = parsed
		}
	}

	return result
}

func writeProviderDefaultGrantUpdates(updates map[string]string, keys AuthSourceDefaultKeySet, settings svc_contracts.ProviderDefaultGrantSettings) {
	updates[keys.balance] = strconv.FormatFloat(settings.Balance, 'f', 8, 64)
	updates[keys.concurrency] = strconv.Itoa(settings.Concurrency)

	subscriptions := settings.Subscriptions
	if subscriptions == nil {
		subscriptions = []svc_contracts.DefaultSubscriptionSetting{}
	}
	raw, err := json.Marshal(subscriptions)
	if err != nil {
		raw = []byte("[]")
	}
	updates[keys.subscriptions] = string(raw)
	updates[keys.grantOnSignup] = strconv.FormatBool(settings.GrantOnSignup)
	updates[keys.grantOnFirstBind] = strconv.FormatBool(settings.GrantOnFirstBind)

	// auth source platform quota：整体替换语义。
	// nil = 请求未携带该字段，跳过写入以保留既有配置（与系统层 buildSystemSettingsUpdates 的
	// DefaultPlatformQuotas nil 守卫一致）；非 nil（含空 map）才整体替换。二者语义不可混同。
	if keys.platformQuotas != "" && settings.PlatformQuotas != nil {
		blob, err := json.Marshal(settings.PlatformQuotas)
		if err != nil {
			blob = []byte("{}")
		}
		updates[keys.platformQuotas] = string(blob)
	}
}

func mergeProviderDefaultGrantSettings(globalDefaults svc_contracts.ProviderDefaultGrantSettings, providerDefaults svc_contracts.ProviderDefaultGrantSettings) svc_contracts.ProviderDefaultGrantSettings {
	result := svc_contracts.ProviderDefaultGrantSettings{
		Balance:          globalDefaults.Balance,
		Concurrency:      globalDefaults.Concurrency,
		Subscriptions:    append([]svc_contracts.DefaultSubscriptionSetting(nil), globalDefaults.Subscriptions...),
		GrantOnSignup:    providerDefaults.GrantOnSignup,
		GrantOnFirstBind: providerDefaults.GrantOnFirstBind,
	}

	// 注意：不能把 parse 默认值 (defaultAuthSourceBalance / defaultAuthSourceConcurrency)
	// 当作"未配置"哨兵——admin 完全有权显式设成相同的值，那时仍应覆盖 globalDefaults。
	// 旧实现的 `!= defaultAuthSourceConcurrency` 会把 admin 设的 5 与 fallback 5 混淆，
	// 导致渠道发放退回到全局默认（如 1），表现为"管理员设 5、新用户实际拿 1"。
	if providerDefaults.Balance >= 0 {
		result.Balance = providerDefaults.Balance
	}
	if providerDefaults.Concurrency > 0 {
		result.Concurrency = providerDefaults.Concurrency
	}
	if len(providerDefaults.Subscriptions) > 0 {
		result.Subscriptions = append([]svc_contracts.DefaultSubscriptionSetting(nil), providerDefaults.Subscriptions...)
	}

	return result
}

func parseTablePreferences(defaultPageSizeRaw, optionsRaw string) (int, []int) {
	defaultPageSize := 20
	if v, err := strconv.Atoi(strings.TrimSpace(defaultPageSizeRaw)); err == nil {
		defaultPageSize = v
	}

	var options []int
	if strings.TrimSpace(optionsRaw) != "" {
		_ = json.Unmarshal([]byte(optionsRaw), &options)
	}

	return normalizeTablePreferences(defaultPageSize, options)
}

func normalizeTablePreferences(defaultPageSize int, options []int) (int, []int) {
	const minPageSize = 5
	const maxPageSize = 1000
	const fallbackPageSize = 20

	seen := make(map[int]struct{}, len(options))
	normalizedOptions := make([]int, 0, len(options))
	for _, option := range options {
		if option < minPageSize || option > maxPageSize {
			continue
		}
		if _, ok := seen[option]; ok {
			continue
		}
		seen[option] = struct{}{}
		normalizedOptions = append(normalizedOptions, option)
	}
	sort.Ints(normalizedOptions)

	if defaultPageSize < minPageSize || defaultPageSize > maxPageSize {
		defaultPageSize = fallbackPageSize
	}

	if len(normalizedOptions) == 0 {
		normalizedOptions = []int{10, 20, 50}
	}

	return defaultPageSize, normalizedOptions
}
