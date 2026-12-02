package contracts

import (
	math "math"

	config "github.com/Wei-Shaw/sub2api/internal/config"
	time "time"
)

const (
	DefaultInflightReservationTTL      = 15 * time.Minute
	defaultInflightDefaultMaxTokens    = 8192
	InflightReservationReleaseTimeout  = 2 * time.Second
	InflightReservationReserveTimeout  = 2 * time.Second
	InflightReservationRenewTimeout    = 2 * time.Second
	inflightInputBytesPerTokenEstimate = 4
	InflightUnpricedLogInterval        = time.Minute
)

func TokenCounts(cfg config.InflightReservationConfig, bodyBytes, maxTokens int) (int, int) {
	inputTokens := 0
	if bodyBytes > 0 {
		inputTokens = bodyBytes / inflightInputBytesPerTokenEstimate
	}
	if cfg.MaxInputTokens > 0 && inputTokens > cfg.MaxInputTokens {
		inputTokens = cfg.MaxInputTokens
	}
	outputTokens := maxTokens
	if outputTokens <= 0 {
		outputTokens = cfg.DefaultMaxTokens
		if outputTokens <= 0 {
			outputTokens = defaultInflightDefaultMaxTokens
		}
	}
	if cfg.MaxOutputTokens > 0 && outputTokens > cfg.MaxOutputTokens {
		outputTokens = cfg.MaxOutputTokens
	}
	return inputTokens, outputTokens
}

func ValidCost(v float64) bool { return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0) }
