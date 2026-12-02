package reporting_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestBuildSelectedSet(t *testing.T) {
	tests := []struct {
		name     string
		ids      []string
		wantNil  bool
		wantSize int
	}{
		{
			name:    "nil input returns nil (backward compatible: create all)",
			ids:     nil,
			wantNil: true,
		},
		{
			name:     "empty slice returns empty map (create none)",
			ids:      []string{},
			wantNil:  false,
			wantSize: 0,
		},
		{
			name:     "single ID",
			ids:      []string{"abc-123"},
			wantNil:  false,
			wantSize: 1,
		},
		{
			name:     "multiple IDs",
			ids:      []string{"a", "b", "c"},
			wantNil:  false,
			wantSize: 3,
		},
		{
			name:     "duplicate IDs are deduplicated",
			ids:      []string{"a", "a", "b"},
			wantNil:  false,
			wantSize: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := svc_reporting.BuildSelectedSet(tt.ids)
			if tt.wantNil {
				if got != nil {
					t.Errorf("buildSelectedSet(%v) = %v, want nil", tt.ids, got)
				}
				return
			}
			if got == nil {
				t.Fatalf("buildSelectedSet(%v) = nil, want non-nil map", tt.ids)
			}
			if len(got) != tt.wantSize {
				t.Errorf("buildSelectedSet(%v) has %d entries, want %d", tt.ids, len(got), tt.wantSize)
			}
			// Verify all unique IDs are present
			for _, id := range tt.ids {
				if _, ok := got[id]; !ok {
					t.Errorf("buildSelectedSet(%v) missing key %q", tt.ids, id)
				}
			}
		})
	}
}

func TestShouldCreateAccount(t *testing.T) {
	tests := []struct {
		name        string
		crsID       string
		selectedSet map[string]struct{}
		want        bool
	}{
		{
			name:        "nil set allows all (backward compatible)",
			crsID:       "any-id",
			selectedSet: nil,
			want:        true,
		},
		{
			name:        "empty set blocks all",
			crsID:       "any-id",
			selectedSet: map[string]struct{}{},
			want:        false,
		},
		{
			name:        "ID in set is allowed",
			crsID:       "abc-123",
			selectedSet: map[string]struct{}{"abc-123": {}, "def-456": {}},
			want:        true,
		},
		{
			name:        "ID not in set is blocked",
			crsID:       "xyz-789",
			selectedSet: map[string]struct{}{"abc-123": {}, "def-456": {}},
			want:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := svc_reporting.ShouldCreateAccount(tt.crsID, tt.selectedSet)
			if got != tt.want {
				t.Errorf("shouldCreateAccount(%q, %v) = %v, want %v",
					tt.crsID, tt.selectedSet, got, tt.want)
			}
		})
	}
}

func TestReconcileCRSUpstreamBillingProbeExtra(t *testing.T) {
	remote := map[string]any{
		"crs_account_id": "remote-1",
		svc_contracts.UpstreamBillingProbeEnabledExtraKey:    true,
		svc_contracts.UpstreamBillingRateSyncEnabledExtraKey: true,
		svc_contracts.UpstreamBillingProbeExtraKey:           map[string]any{"status": "remote"},
	}

	t.Run("create drops remote managed fields", func(t *testing.T) {
		extra := svc_reporting.MergeMap(nil, remote)
		svc_reporting.ReconcileCRSUpstreamBillingProbeExtra(nil, svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeAPIKey, map[string]any{"api_key": "new"}, extra)
		require.NotContains(t, extra, svc_contracts.UpstreamBillingProbeEnabledExtraKey)
		require.NotContains(t, extra, svc_contracts.UpstreamBillingRateSyncEnabledExtraKey)
		require.NotContains(t, extra, svc_contracts.UpstreamBillingProbeExtraKey)
	})

	existing := &svc_contracts.Account{
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "local", "base_url": "http://127.0.0.1:8080"},
		Extra: map[string]any{
			svc_contracts.UpstreamBillingProbeEnabledExtraKey:    false,
			svc_contracts.UpstreamBillingRateSyncEnabledExtraKey: false,
			svc_contracts.UpstreamBillingProbeExtraKey:           map[string]any{"status": "local"},
		},
	}

	t.Run("same identity keeps local state", func(t *testing.T) {
		extra := svc_reporting.MergeMap(existing.Extra, remote)
		svc_reporting.ReconcileCRSUpstreamBillingProbeExtra(existing, existing.Platform, existing.Type, svc_reporting.MergeMap(existing.Credentials, nil), extra)
		require.Equal(t, false, extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey])
		require.Equal(t, false, extra[svc_contracts.UpstreamBillingRateSyncEnabledExtraKey])
		require.Equal(t, map[string]any{"status": "local"}, extra[svc_contracts.UpstreamBillingProbeExtraKey])
	})

	t.Run("same identity preserves enabled rate sync", func(t *testing.T) {
		enabled := *existing
		enabled.Extra = svc_reporting.MergeMap(existing.Extra, map[string]any{
			svc_contracts.UpstreamBillingProbeEnabledExtraKey:    true,
			svc_contracts.UpstreamBillingRateSyncEnabledExtraKey: true,
		})
		extra := svc_reporting.MergeMap(enabled.Extra, remote)
		svc_reporting.ReconcileCRSUpstreamBillingProbeExtra(&enabled, enabled.Platform, enabled.Type, svc_reporting.MergeMap(enabled.Credentials, nil), extra)
		require.Equal(t, true, extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey])
		require.Equal(t, true, extra[svc_contracts.UpstreamBillingRateSyncEnabledExtraKey])
	})

	t.Run("identity change keeps enabled and clears snapshot", func(t *testing.T) {
		extra := svc_reporting.MergeMap(existing.Extra, remote)
		svc_reporting.ReconcileCRSUpstreamBillingProbeExtra(existing, svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeAPIKey, map[string]any{"api_key": "changed"}, extra)
		require.Equal(t, false, extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey])
		require.Equal(t, false, extra[svc_contracts.UpstreamBillingRateSyncEnabledExtraKey])
		require.NotContains(t, extra, svc_contracts.UpstreamBillingProbeExtraKey)
	})

	// API-key 平台间切换：探测资格保留（放宽后不再限 OpenAI），开关沿用本地值，
	// 但平台属于探测身份，快照必须作废。
	for _, target := range []struct {
		name     string
		platform string
	}{
		{name: "anthropic api key", platform: svc_contracts.PlatformAnthropic},
		{name: "gemini api key", platform: svc_contracts.PlatformGemini},
	} {
		t.Run(target.name+" keeps enabled and clears snapshot", func(t *testing.T) {
			extra := svc_reporting.MergeMap(existing.Extra, remote)
			svc_reporting.ReconcileCRSUpstreamBillingProbeExtra(existing, target.platform, svc_contracts.AccountTypeAPIKey, existing.Credentials, extra)
			require.Equal(t, false, extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey])
			require.Equal(t, false, extra[svc_contracts.UpstreamBillingRateSyncEnabledExtraKey])
			require.NotContains(t, extra, svc_contracts.UpstreamBillingProbeExtraKey)
		})
	}

	for _, target := range []struct {
		name     string
		platform string
		typeName string
	}{
		{name: "anthropic oauth", platform: svc_contracts.PlatformAnthropic, typeName: svc_contracts.AccountTypeOAuth},
		{name: "openai oauth", platform: svc_contracts.PlatformOpenAI, typeName: svc_contracts.AccountTypeOAuth},
		{name: "gemini oauth", platform: svc_contracts.PlatformGemini, typeName: svc_contracts.AccountTypeOAuth},
	} {
		t.Run(target.name+" removes inapplicable state", func(t *testing.T) {
			extra := svc_reporting.MergeMap(existing.Extra, remote)
			svc_reporting.ReconcileCRSUpstreamBillingProbeExtra(existing, target.platform, target.typeName, existing.Credentials, extra)
			require.NotContains(t, extra, svc_contracts.UpstreamBillingProbeEnabledExtraKey)
			require.NotContains(t, extra, svc_contracts.UpstreamBillingRateSyncEnabledExtraKey)
			require.NotContains(t, extra, svc_contracts.UpstreamBillingProbeExtraKey)
		})
	}
}
