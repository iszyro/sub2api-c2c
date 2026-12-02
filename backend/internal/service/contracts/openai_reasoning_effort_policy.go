package contracts

import (
	fmt "fmt"
	domain "github.com/Wei-Shaw/sub2api/internal/domain"
	billing "github.com/Wei-Shaw/sub2api/internal/service/billing"
	strings "strings"
)

const (
	MaxReasoningEffortMappings = 64
	MaxReasoningEffortValueLen = 64
	MaxReasoningEffortModelLen = 200

	// ReasoningEffortOverLimitDowngrade rewrites values above the ceiling.
	ReasoningEffortOverLimitDowngrade = "downgrade"
	// ReasoningEffortOverLimitDeny rejects the request when the ceiling is exceeded.
	ReasoningEffortOverLimitDeny = "deny"
	// ReasoningEffortMappingDeny is a mapping target that rejects the request
	// when the matching source reasoning effort is present.
	ReasoningEffortMappingDeny = "deny"
)

func NormalizeReasoningEffortMappingSource(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), "none") {
		return "none"
	}
	return NormalizeMaxReasoningEffort(raw)
}

func IsReasoningEffortMappingDeny(raw string) bool {
	return strings.EqualFold(strings.TrimSpace(raw), ReasoningEffortMappingDeny)
}

// NormalizeMaxReasoningEffort validates and canonicalizes a group policy value.
// Empty means that the group does not impose a ceiling.
func NormalizeMaxReasoningEffort(raw string) string { return billing.NormalizeMaxReasoningEffort(raw) }

// NormalizeMaxReasoningEffortOverLimit canonicalizes the over-limit action.
// Empty means the historical default: automatically downgrade to the ceiling.
func NormalizeMaxReasoningEffortOverLimit(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", ReasoningEffortOverLimitDowngrade:
		return ReasoningEffortOverLimitDowngrade
	case ReasoningEffortOverLimitDeny:
		return ReasoningEffortOverLimitDeny
	default:
		return ""
	}
}

func NormalizeReasoningEffortMatchType(matchType, model string) (string, error) {
	model = strings.TrimSpace(model)
	matchType = strings.ToLower(strings.TrimSpace(matchType))
	if model == "" {
		return "", nil
	}
	switch matchType {
	case "", domain.ReasoningEffortMatchExact:
		return domain.ReasoningEffortMatchExact, nil
	case domain.ReasoningEffortMatchPrefix:
		return domain.ReasoningEffortMatchPrefix, nil
	case domain.ReasoningEffortMatchSuffix:
		return domain.ReasoningEffortMatchSuffix, nil
	default:
		return "", fmt.Errorf("invalid match_type %q", matchType)
	}
}
