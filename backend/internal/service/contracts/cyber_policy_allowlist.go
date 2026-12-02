package contracts

import (
	fmt "fmt"
	strconv "strconv"
	strings "strings"
	unicode "unicode"
)

// ParseCyberPolicyUserAllowlist accepts positive platform user IDs separated by
// commas or whitespace. Reject the whole list on invalid input; never accept a
// partially parsed privilege configuration.
func ParseCyberPolicyUserAllowlist(raw string) (map[int64]struct{}, error) {
	if len(raw) > 16384 {
		return nil, fmt.Errorf("cyber_policy_user_allowlist must not exceed 16384 bytes")
	}
	ids := make(map[int64]struct{})
	for _, field := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || unicode.IsSpace(r) }) {
		id, err := strconv.ParseInt(field, 10, 64)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("cyber_policy_user_allowlist must contain positive user IDs separated by commas or whitespace")
		}
		ids[id] = struct{}{}
	}
	return ids, nil
}
