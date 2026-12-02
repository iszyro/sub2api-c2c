package settings

import (
	context "context"

	json "encoding/json"
	errors "errors"
	fmt "fmt"

	strings "strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// GetUpstreamBillingProbeSettings returns defaults when the setting is absent.
func (s *SettingService) GetUpstreamBillingProbeSettings(ctx context.Context) (*svc_contracts.UpstreamBillingProbeSettings, error) {
	defaults := svc_contracts.DefaultUpstreamBillingProbeSettings()
	if s == nil || s.SettingRepo == nil {
		return defaults, nil
	}
	value, err := s.SettingRepo.GetValue(ctx, svc_contracts.SettingKeyUpstreamBillingProbeSettings)
	if err != nil {
		if errors.Is(err, svc_contracts.ErrSettingNotFound) {
			return defaults, nil
		}
		return nil, fmt.Errorf("get upstream billing probe settings: %w", err)
	}
	if strings.TrimSpace(value) == "" {
		return defaults, nil
	}
	settings := *defaults
	if err := json.Unmarshal([]byte(value), &settings); err != nil {
		return nil, fmt.Errorf("parse upstream billing probe settings: %w", err)
	}
	if settings.IntervalMinutes == 0 {
		settings.IntervalMinutes = defaults.IntervalMinutes
	}
	normalizeUpstreamBillingProbeSettings(&settings)
	return &settings, nil
}

// SetUpstreamBillingProbeSettings validates and persists the runner settings.
func (s *SettingService) SetUpstreamBillingProbeSettings(ctx context.Context, settings *svc_contracts.UpstreamBillingProbeSettings) error {
	if s == nil || s.SettingRepo == nil {
		return fmt.Errorf("setting repository is unavailable")
	}
	if settings == nil {
		return infraerrors.BadRequest("INVALID_UPSTREAM_BILLING_PROBE_SETTINGS", "settings cannot be nil")
	}
	if settings.IntervalMinutes < svc_contracts.UpstreamBillingProbeMinIntervalMinutes || settings.IntervalMinutes > svc_contracts.UpstreamBillingProbeMaxIntervalMinutes {
		return infraerrors.BadRequest(
			"INVALID_UPSTREAM_BILLING_PROBE_INTERVAL",
			fmt.Sprintf("interval_minutes must be between %d and %d", svc_contracts.UpstreamBillingProbeMinIntervalMinutes, svc_contracts.UpstreamBillingProbeMaxIntervalMinutes),
		)
	}
	normalizeUpstreamBillingProbeSettings(settings)
	data, err := json.Marshal(settings)
	if err != nil {
		return fmt.Errorf("marshal upstream billing probe settings: %w", err)
	}
	return s.SettingRepo.Set(ctx, svc_contracts.SettingKeyUpstreamBillingProbeSettings, string(data))
}

func normalizeUpstreamBillingProbeSettings(settings *svc_contracts.UpstreamBillingProbeSettings) {
	if settings.IntervalMinutes < svc_contracts.UpstreamBillingProbeMinIntervalMinutes {
		settings.IntervalMinutes = svc_contracts.UpstreamBillingProbeMinIntervalMinutes
	}
	if settings.IntervalMinutes > svc_contracts.UpstreamBillingProbeMaxIntervalMinutes {
		settings.IntervalMinutes = svc_contracts.UpstreamBillingProbeMaxIntervalMinutes
	}
}
