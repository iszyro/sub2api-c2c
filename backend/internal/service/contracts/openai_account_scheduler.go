package contracts

import (
	math "math"

	strconv "strconv"
	strings "strings"

	atomic "sync/atomic"
	time "time"

	singleflight "golang.org/x/sync/singleflight"
)

const (
	OpenAIAccountScheduleLayerPreviousResponse = "previous_response_id"
	OpenAIAccountScheduleLayerGuardianParent   = "guardian_parent"
	OpenAIAccountScheduleLayerSessionSticky    = "session_hash"
	OpenAIAccountScheduleLayerLoadBalance      = "load_balance"
	OpenAIAdvancedSchedulerSettingKey          = "openai_advanced_scheduler_enabled"
)

const (
	OpenAIAdvancedSchedulerSettingCacheTTL  = 5 * time.Second
	OpenAIAdvancedSchedulerSettingDBTimeout = 2 * time.Second
	// ponytail: cap probes added when cost ordering expands configured Top-K;
	// use bulk acquisition if a measured workload needs a higher ceiling.
	OpenAIAccountSelectionProbeLimit = 64
)

const (
	OpenAIQuotaHeadroomNeutralFactor           = 0.5
	OpenAIQuotaHeadroomSecondaryLowRemain      = 0.10
	OpenAIQuotaHeadroomSnapshotStaleAfter      = 8 * time.Hour
	OpenAIUpstreamCostNeutralFactor            = 0.5
	DefaultOpenAIOAuthSchedulingRateMultiplier = 1.0
)

type CachedOpenAIAdvancedSchedulerSetting struct {
	LowUpstreamRatePriorityEnabled bool               `json:"-" yaml:"-" xml:"-"`
	OauthSchedulingRateMultiplier  *float64           `json:"-" yaml:"-" xml:"-"`
	InternalEnabled                bool               `json:"-" yaml:"-" xml:"-"`
	InternalStickyWeightedEnabled  bool               `json:"-" yaml:"-" xml:"-"`
	SubscriptionPriorityEnabled    bool               `json:"-" yaml:"-" xml:"-"`
	LbTopKOverride                 int                `json:"-" yaml:"-" xml:"-"`
	WeightOverrides                map[string]float64 `json:"-" yaml:"-" xml:"-"`
	InternalExpiresAt              int64              `json:"-" yaml:"-" xml:"-"`
}

var OpenAIAdvancedSchedulerSettingCache atomic.Value

var OpenAIAdvancedSchedulerSettingSF singleflight.Group

type OpenAIAdvancedSchedulerWeightOverrideSpec struct {
	InternalKey string `json:"-" yaml:"-" xml:"-"`
	name        string
}

func OpenAIAdvancedSchedulerWeightOverrideSpecs() []OpenAIAdvancedSchedulerWeightOverrideSpec {
	return []OpenAIAdvancedSchedulerWeightOverrideSpec{
		{InternalKey: SettingKeyOpenAIAdvancedSchedulerWeightPriority, name: "priority"},
		{InternalKey: SettingKeyOpenAIAdvancedSchedulerWeightLoad, name: "load"},
		{InternalKey: SettingKeyOpenAIAdvancedSchedulerWeightQueue, name: "queue"},
		{InternalKey: SettingKeyOpenAIAdvancedSchedulerWeightErrorRate, name: "error_rate"},
		{InternalKey: SettingKeyOpenAIAdvancedSchedulerWeightTTFT, name: "ttft"},
		{InternalKey: SettingKeyOpenAIAdvancedSchedulerWeightReset, name: "reset"},
		{InternalKey: SettingKeyOpenAIAdvancedSchedulerWeightQuotaHeadroom, name: "quota_headroom"},
		{InternalKey: SettingKeyOpenAIAdvancedSchedulerWeightUpstreamCost, name: "upstream_cost"},
		{InternalKey: SettingKeyOpenAIAdvancedSchedulerWeightPreviousResponse, name: "previous_response"},
		{InternalKey: SettingKeyOpenAIAdvancedSchedulerWeightSessionSticky, name: "session_sticky"},
	}
}

func ParsePositiveIntOverride(raw string) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0
	}
	return value
}

func ParseOpenAIAdvancedSchedulerWeightOverrides(values map[string]string) map[string]float64 {
	overrides := map[string]float64{}
	for _, spec := range OpenAIAdvancedSchedulerWeightOverrideSpecs() {
		raw := strings.TrimSpace(values[spec.InternalKey])
		if raw == "" {
			continue
		}
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil || value < 0 || math.IsNaN(value) || math.IsInf(value, 0) {
			continue
		}
		overrides[spec.name] = value
	}
	return overrides
}

func Clamp01(value float64) float64 {
	switch {
	case value < 0:
		return 0
	case value > 1:
		return 1
	default:
		return value
	}
}
