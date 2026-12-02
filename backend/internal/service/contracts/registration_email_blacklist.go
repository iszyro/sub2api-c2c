package contracts

import (
	unicode "unicode"
)

// MaxRegistrationEmailBlacklistSize 是精确黑名单的条数上限。
const MaxRegistrationEmailBlacklistSize = 20000

const (
	registrationEmailBlacklistLocalMaxLen = 64
	registrationEmailBlacklistMaxLen      = 254
	RegistrationEmailBlacklistErrorSample = 10
)

// NormalizeRegistrationEmailBlacklistEntry 把一条录入归一为小写、去首尾空白、去域名根点的
// 邮箱地址；格式不合法时返回 false。
func NormalizeRegistrationEmailBlacklistEntry(raw string) (string, bool) {
	local, domain, ok := SplitEmailForPolicy(raw)
	if !ok {
		return "", false
	}
	if len(local) > registrationEmailBlacklistLocalMaxLen || !IsValidRegistrationEmailDomain(domain) {
		return "", false
	}
	for _, r := range local {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return "", false
		}
	}
	email := local + "@" + domain
	if len(email) > registrationEmailBlacklistMaxLen {
		return "", false
	}
	return email, true
}

// RegistrationEmailBlacklistIdentities 返回名单项对应的收件箱身份集合。
func RegistrationEmailBlacklistIdentities(emails []string) map[string]struct{} {
	identities := make(map[string]struct{}, len(emails))
	for _, email := range emails {
		if identity := NormalizeEmailForAliasDedup(email); identity != "" {
			identities[identity] = struct{}{}
		}
	}
	return identities
}
