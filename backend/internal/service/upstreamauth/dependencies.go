package upstreamauth

import (
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service/account"
)

type Account = account.Account
type Proxy = account.Proxy
type ProxyRepository = account.ProxyRepository
type ProxyAccountSummary = account.ProxyAccountSummary
type ProxyWithAccountCount = account.ProxyWithAccountCount

var ErrProxyNotFound = account.ErrProxyNotFound

const (
	PlatformAnthropic                 = domain.PlatformAnthropic
	PlatformAntigravity               = domain.PlatformAntigravity
	PlatformGemini                    = domain.PlatformGemini
	PlatformGrok                      = domain.PlatformGrok
	PlatformOpenAI                    = domain.PlatformOpenAI
	AccountTypeOAuth                  = domain.AccountTypeOAuth
	AntigravityPrivacyFailed          = account.AntigravityPrivacyFailed
	AntigravityPrivacySet             = account.AntigravityPrivacySet
	OpenAIAuthModePersonalAccessToken = account.OpenAIAuthModePersonalAccessToken
	PrivacyModeCFBlocked              = account.PrivacyModeCFBlocked
	PrivacyModeFailed                 = account.PrivacyModeFailed
	PrivacyModeTrainingOff            = account.PrivacyModeTrainingOff
	OpenAIAuthModeCredentialKey       = account.OpenAIAuthModeCredentialKey
	OpenAIAuthModeLegacyCredentialKey = account.OpenAIAuthModeLegacyCredentialKey
	OpenAISettingsURL                 = account.OpenAISettingsURL
)

func IsOpenAIPersonalAccessTokenAuthMode(v string) bool {
	return account.IsOpenAIPersonalAccessTokenAuthMode(v)
}
