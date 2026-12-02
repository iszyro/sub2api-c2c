package administration

import (
	fmt "fmt"
	strings "strings"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

var openAIReasoningEffortValues = []string{"minimal", "low", "medium", "high", "xhigh", "max"}

var anthropicReasoningEffortValues = []string{"low", "medium", "high", "xhigh", "max"}

func normalizeReasoningEffortMappingTarget(raw string) string {
	if svc_contracts.IsReasoningEffortMappingDeny(raw) {
		return svc_contracts.ReasoningEffortMappingDeny
	}
	return svc_contracts.NormalizeMaxReasoningEffort(raw)
}

func reasoningEffortValuesForPlatform(platform string) []string {
	switch platform {
	case svc_contracts.PlatformOpenAI, svc_contracts.PlatformComposite:
		return openAIReasoningEffortValues
	case svc_contracts.PlatformAnthropic:
		return anthropicReasoningEffortValues
	default:
		return nil
	}
}

func NormalizeMaxReasoningEffortForPlatform(platform, raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}

	allowedValues := reasoningEffortValuesForPlatform(platform)
	if len(allowedValues) == 0 {
		return "", fmt.Errorf(
			"reasoning effort policy is only supported for platforms %q, %q, and %q",
			svc_contracts.PlatformAnthropic,
			svc_contracts.PlatformOpenAI,
			svc_contracts.PlatformComposite,
		)
	}

	value := svc_contracts.NormalizeMaxReasoningEffort(raw)
	for _, allowed := range allowedValues {
		if value == allowed {
			return value, nil
		}
	}
	return "", fmt.Errorf(
		"reasoning effort %q is not supported for platform %q; allowed values: %s",
		raw,
		platform,
		strings.Join(allowedValues, ", "),
	)
}

func NormalizeMaxReasoningEffortOverLimitForPlatform(platform, raw string) (string, error) {
	value := svc_contracts.NormalizeMaxReasoningEffortOverLimit(raw)
	if value == "" {
		return "", fmt.Errorf(
			"reasoning effort over-limit action %q is not supported; allowed values: %s, %s",
			raw,
			svc_contracts.ReasoningEffortOverLimitDowngrade,
			svc_contracts.ReasoningEffortOverLimitDeny,
		)
	}
	if value == svc_contracts.ReasoningEffortOverLimitDowngrade {
		return value, nil
	}
	if len(reasoningEffortValuesForPlatform(platform)) == 0 {
		return "", fmt.Errorf(
			"reasoning effort policy is only supported for platforms %q, %q, and %q",
			svc_contracts.PlatformAnthropic,
			svc_contracts.PlatformOpenAI,
			svc_contracts.PlatformComposite,
		)
	}
	return value, nil
}

func reasoningEffortMappingDuplicateKey(from, matchType, model string) string {
	return from + "\x00" + matchType + "\x00" + strings.ToLower(strings.TrimSpace(model))
}

// NormalizeReasoningEffortMappings validates group mapping rules against the
// fixed effort values supported by the selected platform. Optional model scopes are
// canonicalized to exact/prefix/suffix match; empty type and model keep the
// global all-models rule.
func NormalizeReasoningEffortMappings(platform string, raw []svc_contracts.ReasoningEffortMapping) ([]svc_contracts.ReasoningEffortMapping, error) {
	if len(raw) > svc_contracts.MaxReasoningEffortMappings {
		return nil, fmt.Errorf("reasoning effort mappings cannot exceed %d entries", svc_contracts.MaxReasoningEffortMappings)
	}

	normalized := make([]svc_contracts.ReasoningEffortMapping, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for i, mapping := range raw {
		from := svc_contracts.NormalizeReasoningEffortMappingSource(mapping.From)
		to := normalizeReasoningEffortMappingTarget(mapping.To)
		if from == "" || to == "" {
			return nil, fmt.Errorf("reasoning effort mapping %d contains an empty or unknown value", i+1)
		}
		if len(from) > svc_contracts.MaxReasoningEffortValueLen || len(to) > svc_contracts.MaxReasoningEffortValueLen {
			return nil, fmt.Errorf("reasoning effort mapping %d values cannot exceed %d characters", i+1, svc_contracts.MaxReasoningEffortValueLen)
		}
		if from != "none" {
			if _, err := NormalizeMaxReasoningEffortForPlatform(platform, from); err != nil {
				return nil, fmt.Errorf("reasoning effort mapping %d source: %w", i+1, err)
			}
		} else if len(reasoningEffortValuesForPlatform(platform)) == 0 {
			return nil, fmt.Errorf(
				"reasoning effort mapping %d source: reasoning effort policy is only supported for platforms %q and %q",
				i+1, svc_contracts.PlatformOpenAI, svc_contracts.PlatformComposite,
			)
		}
		if to != svc_contracts.ReasoningEffortMappingDeny {
			if _, err := NormalizeMaxReasoningEffortForPlatform(platform, to); err != nil {
				return nil, fmt.Errorf("reasoning effort mapping %d target: %w", i+1, err)
			}
		} else if len(reasoningEffortValuesForPlatform(platform)) == 0 {
			return nil, fmt.Errorf(
				"reasoning effort mapping %d target: reasoning effort policy is only supported for platforms %q, %q, and %q",
				i+1,
				svc_contracts.PlatformAnthropic,
				svc_contracts.PlatformOpenAI,
				svc_contracts.PlatformComposite,
			)
		}
		model := strings.TrimSpace(mapping.Model)
		if len(model) > svc_contracts.MaxReasoningEffortModelLen {
			return nil, fmt.Errorf("reasoning effort mapping %d model cannot exceed %d characters", i+1, svc_contracts.MaxReasoningEffortModelLen)
		}
		matchType, err := svc_contracts.NormalizeReasoningEffortMatchType(mapping.MatchType, model)
		if err != nil {
			return nil, fmt.Errorf("reasoning effort mapping %d: %w", i+1, err)
		}
		key := reasoningEffortMappingDuplicateKey(from, matchType, model)
		if _, exists := seen[key]; exists {
			if model == "" {
				return nil, fmt.Errorf("duplicate reasoning effort mapping source %q", from)
			}
			return nil, fmt.Errorf("duplicate reasoning effort mapping source %q for %s model %q", from, matchType, strings.ToLower(model))
		}
		seen[key] = struct{}{}
		normalized = append(normalized, svc_contracts.ReasoningEffortMapping{
			From:      from,
			To:        to,
			MatchType: matchType,
			Model:     model,
		})
	}
	return normalized, nil
}

func sanitizeGroupReasoningEffortPolicy(group *svc_contracts.Group) {
	if group == nil {
		return
	}
	maxEffort, maxErr := NormalizeMaxReasoningEffortForPlatform(group.Platform, group.MaxReasoningEffort)
	mappings, mappingsErr := NormalizeReasoningEffortMappings(group.Platform, group.ReasoningEffortMappings)
	overLimit := svc_contracts.NormalizeMaxReasoningEffortOverLimit(group.MaxReasoningEffortOverLimit)
	if maxErr != nil {
		maxEffort = ""
	}
	if mappingsErr != nil {
		mappings = []svc_contracts.ReasoningEffortMapping{}
	}
	if overLimit == "" || (group.Platform != svc_contracts.PlatformAnthropic && group.Platform != svc_contracts.PlatformOpenAI && group.Platform != svc_contracts.PlatformComposite) {
		overLimit = svc_contracts.ReasoningEffortOverLimitDowngrade
	}
	group.MaxReasoningEffort = maxEffort
	group.MaxReasoningEffortOverLimit = overLimit
	group.ReasoningEffortMappings = mappings
}
