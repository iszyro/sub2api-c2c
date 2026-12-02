package settings

import (
	strings "strings"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func authSourceSignupSettings(defaults *AuthSourceDefaultSettings, signupSource string) (svc_contracts.ProviderDefaultGrantSettings, bool) {
	if defaults == nil {
		return svc_contracts.ProviderDefaultGrantSettings{}, false
	}

	switch strings.ToLower(strings.TrimSpace(signupSource)) {
	case "email":
		return defaults.Email, true
	case "linuxdo":
		return defaults.LinuxDo, true
	case "oidc":
		return defaults.OIDC, true
	case "wechat":
		return defaults.WeChat, true
	case "github":
		return defaults.GitHub, true
	case "google":
		return defaults.Google, true
	case "dingtalk":
		return defaults.DingTalk, true
	default:
		return svc_contracts.ProviderDefaultGrantSettings{}, false
	}
}
