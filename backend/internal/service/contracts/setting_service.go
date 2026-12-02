package contracts

// DefaultPlatformQuotaSetting 单 platform 三档限额（nil = 沿用上层；0 = 显式禁用；>0 = 上限）
type DefaultPlatformQuotaSetting struct {
	DailyLimitUSD   *float64 `json:"daily"`
	WeeklyLimitUSD  *float64 `json:"weekly"`
	MonthlyLimitUSD *float64 `json:"monthly"`
}

// HasAnyLimit 报告是否至少配置了一档限额（0 也算配置）。nil receiver 视为未配置。
func (q *DefaultPlatformQuotaSetting) HasAnyLimit() bool {
	return q != nil && (q.DailyLimitUSD != nil || q.WeeklyLimitUSD != nil || q.MonthlyLimitUSD != nil)
}

type ProviderDefaultGrantSettings struct {
	Balance          float64
	Concurrency      int
	Subscriptions    []DefaultSubscriptionSetting
	GrantOnSignup    bool
	GrantOnFirstBind bool
	PlatformQuotas   map[string]*DefaultPlatformQuotaSetting // key = platform name
}

const (
	DefaultAuthSourceBalance     = 0
	DefaultAuthSourceConcurrency = 5
	defaultWeChatConnectMode     = "open"
	defaultWeChatConnectScopes   = "snsapi_login"
	DefaultWeChatConnectFrontend = "/auth/wechat/callback"
	DefaultGitHubOAuthAuthorize  = "https://github.com/login/oauth/authorize"
	DefaultGitHubOAuthToken      = "https://github.com/login/oauth/access_token"
	DefaultGitHubOAuthUserInfo   = "https://api.github.com/user"
	DefaultGitHubOAuthEmails     = "https://api.github.com/user/emails"
	DefaultGitHubOAuthScopes     = "read:user user:email"
	DefaultGitHubOAuthFrontend   = "/auth/oauth/callback"
	DefaultGoogleOAuthAuthorize  = "https://accounts.google.com/o/oauth2/v2/auth"
	DefaultGoogleOAuthToken      = "https://oauth2.googleapis.com/token"
	DefaultGoogleOAuthUserInfo   = "https://openidconnect.googleapis.com/v1/userinfo"
	DefaultGoogleOAuthScopes     = "openid email profile"
	DefaultGoogleOAuthFrontend   = "/auth/oauth/callback"
	DefaultLoginAgreementMode    = "modal"
	DefaultLoginAgreementDate    = "2026-03-31"
)
