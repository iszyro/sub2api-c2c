package settings_test

import (
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func mustT(t time.Time) *time.Time { return &t }

func TestOllamaCloudUsageExhaustionResetAt(t *testing.T) {
	now := time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)
	minFetchedAt := now.Add(-time.Hour)

	at := func(h, m int) *time.Time {
		return mustT(now.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute))
	}
	window := func(percent float64, reset *time.Time) *svc_settings.OllamaCloudUsageWindow {
		return &svc_settings.OllamaCloudUsageWindow{UsedPercent: percent, ResetAt: reset}
	}
	okSnapshot := func(data *svc_settings.OllamaCloudUsageData) *svc_settings.OllamaCloudUsageSnapshot {
		return &svc_settings.OllamaCloudUsageSnapshot{
			Status:    svc_settings.OllamaCloudUsageStatusOK,
			Data:      data,
			FetchedAt: mustT(now.Add(-time.Minute)),
		}
	}

	tests := []struct {
		name     string
		snapshot *svc_settings.OllamaCloudUsageSnapshot
		now      time.Time
		minFresh time.Time
		want     time.Time
		wantOK   bool
	}{
		{
			name:   "nil snapshot",
			wantOK: false,
		},
		{
			name: "failed status unusable",
			snapshot: &svc_settings.OllamaCloudUsageSnapshot{
				Status: svc_settings.OllamaCloudUsageStatusFailed,
				Data:   &svc_settings.OllamaCloudUsageData{FiveHour: window(100, at(2, 0))},
			},
			wantOK: false,
		},
		{
			name: "nil data unusable",
			snapshot: &svc_settings.OllamaCloudUsageSnapshot{
				Status:    svc_settings.OllamaCloudUsageStatusOK,
				FetchedAt: mustT(now.Add(-time.Minute)),
			},
			wantOK: false,
		},
		{
			name: "stale snapshot rejected",
			snapshot: func() *svc_settings.OllamaCloudUsageSnapshot {
				s := okSnapshot(&svc_settings.OllamaCloudUsageData{FiveHour: window(100, at(2, 0))})
				s.FetchedAt = mustT(now.Add(-3 * time.Hour))
				return s
			}(),
			minFresh: minFetchedAt,
			wantOK:   false,
		},
		{
			name: "no window exhausted yields no recovery",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				FiveHour: window(50, at(2, 0)),
				SevenDay: window(30, at(48, 0)),
			}),
			minFresh: minFetchedAt,
			wantOK:   false,
		},
		{
			name: "five hour exhausted below boundary not counted",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				FiveHour: window(99.999, at(2, 0)),
			}),
			minFresh: minFetchedAt,
			wantOK:   false,
		},
		{
			name: "five hour exactly 100 future reset",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				FiveHour: window(100, at(2, 0)),
			}),
			minFresh: minFetchedAt,
			want:     now.Add(2 * time.Hour),
			wantOK:   true,
		},
		{
			name: "five hour exhausted past reset yields no recovery",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				FiveHour: window(100, at(-1, 0)),
			}),
			minFresh: minFetchedAt,
			wantOK:   false,
		},
		{
			name: "five hour exhausted missing reset yields no recovery",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				FiveHour: window(100, nil),
			}),
			minFresh: minFetchedAt,
			wantOK:   false,
		},
		{
			name: "seven day exhausted alone",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				SevenDay: window(120, at(30, 0)),
			}),
			minFresh: minFetchedAt,
			want:     now.Add(30 * time.Hour),
			wantOK:   true,
		},
		{
			name: "seven day exhausted missing reset blocks complete recovery",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				FiveHour: window(100, at(2, 0)),
				SevenDay: window(100, nil),
			}),
			minFresh: minFetchedAt,
			wantOK:   false,
		},
		{
			name: "seven day exhausted past reset blocks complete recovery",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				FiveHour: window(100, at(2, 0)),
				SevenDay: window(100, at(-1, 0)),
			}),
			minFresh: minFetchedAt,
			wantOK:   false,
		},
		{
			name: "both exhausted returns later reset",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				FiveHour: window(100, at(2, 0)),
				SevenDay: window(100, at(48, 0)),
			}),
			minFresh: minFetchedAt,
			want:     now.Add(48 * time.Hour),
			wantOK:   true,
		},
		{
			name: "both exhausted returns later even when seven day is sooner",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				FiveHour: window(100, at(48, 0)),
				SevenDay: window(100, at(2, 0)),
			}),
			minFresh: minFetchedAt,
			want:     now.Add(48 * time.Hour),
			wantOK:   true,
		},
		{
			name: "non exhausted window reset must not affect",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				FiveHour: window(100, at(2, 0)),
				SevenDay: window(40, at(1, 0)), // past + not exhausted -> ignored
			}),
			minFresh: minFetchedAt,
			want:     now.Add(2 * time.Hour),
			wantOK:   true,
		},
		{
			name: "non exhausted window with missing reset must not affect",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				FiveHour: window(100, at(2, 0)),
				SevenDay: window(40, nil),
			}),
			minFresh: minFetchedAt,
			want:     now.Add(2 * time.Hour),
			wantOK:   true,
		},
		{
			name: "absent seven day does not block",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				FiveHour: window(100, at(2, 0)),
			}),
			minFresh: minFetchedAt,
			want:     now.Add(2 * time.Hour),
			wantOK:   true,
		},
		{
			name: "future reset at now boundary treated as not future",
			snapshot: okSnapshot(&svc_settings.OllamaCloudUsageData{
				FiveHour: window(100, at(0, 0)),
			}),
			minFresh: minFetchedAt,
			wantOK:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testNow := tt.now
			if testNow.IsZero() {
				testNow = now
			}
			got, ok := svc_settings.OllamaCloudUsageExhaustionResetAt(tt.snapshot, testNow, tt.minFresh)
			require.Equal(t, tt.wantOK, ok)
			if tt.wantOK {
				require.True(t, got.Equal(tt.want), "reset = %v, want %v", got, tt.want)
			} else {
				require.True(t, got.IsZero())
			}
		})
	}
}

// TestOllamaCloudUsageExhaustionResetAtMissingFetchedAt checks the fetched-at
// gate separately because the okSnapshot helper always sets FetchedAt.
func TestOllamaCloudUsageExhaustionResetAtMissingFetchedAt(t *testing.T) {
	now := time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)
	snapshot := &svc_settings.OllamaCloudUsageSnapshot{
		Status: svc_settings.OllamaCloudUsageStatusOK,
		Data: &svc_settings.OllamaCloudUsageData{
			FiveHour: &svc_settings.OllamaCloudUsageWindow{UsedPercent: 100, ResetAt: mustT(now.Add(2 * time.Hour))},
		},
	}
	got, ok := svc_settings.OllamaCloudUsageExhaustionResetAt(snapshot, now, now.Add(-time.Hour))
	require.False(t, ok)
	require.True(t, got.IsZero())
}

// TestOllamaCloudUsageExhaustionResetAtFetchedBoundary pins the inclusive
// minFetchedAt boundary: a snapshot fetched exactly at the bound is usable.
func TestOllamaCloudUsageExhaustionResetAtFetchedBoundary(t *testing.T) {
	now := time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)
	bound := now.Add(-time.Hour)
	snapshot := &svc_settings.OllamaCloudUsageSnapshot{
		Status:    svc_settings.OllamaCloudUsageStatusOK,
		FetchedAt: &bound, // exactly at the validity bound -> accepted
		Data: &svc_settings.OllamaCloudUsageData{
			FiveHour: &svc_settings.OllamaCloudUsageWindow{UsedPercent: 100, ResetAt: mustT(now.Add(2 * time.Hour))},
		},
	}
	got, ok := svc_settings.OllamaCloudUsageExhaustionResetAt(snapshot, now, bound)
	require.True(t, ok)
	require.True(t, got.Equal(now.Add(2*time.Hour)))
}
