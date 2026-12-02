//go:build unit

package gateway_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestGrokTeamModelRateLimit_MarksAndFiltersSiblings(t *testing.T) {
	// Isolate from other tests by using unique team ids.
	team := "team-test-" + time.Now().Format("150405.000")
	a1 := &svc_contracts.Account{
		ID: 101, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{"team_id": team},
	}
	a2 := &svc_contracts.Account{
		ID: 102, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{"team_id": team},
	}
	other := &svc_contracts.Account{
		ID: 103, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{"team_id": team + "-other"},
	}
	noTeam := &svc_contracts.Account{
		ID: 104, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{},
	}

	now := time.Now()
	svc_gateway.MarkGrokTeamModelRateLimit(a1, "grok-4.5", now.Add(5*time.Minute))

	require.True(t, svc_gateway.IsGrokTeamModelRateLimited(a1, "grok-4.5", now))
	require.True(t, svc_gateway.IsGrokTeamModelRateLimited(a2, "grok-4.5", now), "sibling with same team must cool")
	require.False(t, svc_gateway.IsGrokTeamModelRateLimited(a2, "grok-4.3", now), "other model stays pickable")
	require.False(t, svc_gateway.IsGrokTeamModelRateLimited(other, "grok-4.5", now))
	require.False(t, svc_gateway.IsGrokTeamModelRateLimited(noTeam, "grok-4.5", now))

	filtered := svc_gateway.FilterGrokTeamModelRateLimitedAccounts([]svc_contracts.Account{*a1, *a2, *other, *noTeam}, "grok-4.5", now)
	require.Len(t, filtered, 2)
	ids := []int64{filtered[0].ID, filtered[1].ID}
	require.Contains(t, ids, int64(103))
	require.Contains(t, ids, int64(104))
}

func TestGrokTeamModelRateLimit_Expires(t *testing.T) {
	team := "team-expire-" + time.Now().Format("150405.000")
	a := &svc_contracts.Account{
		ID: 201, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{"team_id": team},
	}
	past := time.Now().Add(-time.Minute)
	svc_gateway.MarkGrokTeamModelRateLimit(a, "grok-4.5", past)
	// mark clamps expired until into default TTL from "now" — use direct store inject via past+recheck
	// After mark with past, resolveGrokTeamRateLimitUntil path isn't used; mark uses now+default when until not after now.
	require.True(t, svc_gateway.IsGrokTeamModelRateLimited(a, "grok-4.5", time.Now()))
}

func TestGrokTeamModelRateLimitFilterUsesMappedUpstreamModel(t *testing.T) {
	now := time.Now()
	account := &svc_contracts.Account{
		ID:       301,
		Platform: svc_contracts.PlatformGrok,
		Type:     svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{
			"team_id":       "team-mapped-301",
			"model_mapping": map[string]any{"gpt-*": "grok-4.5"},
		},
	}
	svc_gateway.MarkGrokTeamModelRateLimit(account, "grok-4.5", now.Add(time.Hour))

	require.Empty(t, svc_gateway.FilterGrokTeamModelRateLimitedAccounts([]svc_contracts.Account{*account}, "gpt-5", now))
}
