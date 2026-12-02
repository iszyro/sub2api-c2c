//go:build unit

package orchestration_test

import (
	appTimezone "github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func useGroupUsageTestTimezone(t *testing.T, name string) {
	t.Helper()

	previousName := appTimezone.Name()
	require.NoError(t, appTimezone.Init(name))
	t.Cleanup(func() { require.NoError(t, appTimezone.Init(previousName)) })
}

func TestGroupUsageDateUsesConfiguredTimezoneBoundary(t *testing.T) {
	useGroupUsageTestTimezone(t, "America/New_York")

	beforeMidnight := time.Date(2026, 3, 9, 3, 59, 59, 0, time.UTC)
	atMidnight := time.Date(2026, 3, 9, 4, 0, 0, 0, time.UTC)

	require.Equal(t, "2026-03-08", svc_orchestration.GroupUsageDate(beforeMidnight))
	require.Equal(t, "2026-03-09", svc_orchestration.GroupUsageDate(atMidnight))
	require.Equal(t, atMidnight, svc_reporting.GroupUsageTodayStart(atMidnight))
}

func TestGroupUsageParseDateUsesConfiguredTimezone(t *testing.T) {
	useGroupUsageTestTimezone(t, "America/New_York")

	parsed, err := svc_orchestration.ParseGroupUsageDate("2026-03-08")
	require.NoError(t, err)
	require.Equal(t, time.Date(2026, 3, 8, 5, 0, 0, 0, time.UTC), parsed.UTC())
	require.Equal(t, "America/New_York", parsed.Location().String())
}

func TestGroupUsageYesterdayStartHandlesDST(t *testing.T) {
	useGroupUsageTestTimezone(t, "America/New_York")

	todayStart := time.Date(2026, 3, 9, 4, 0, 0, 0, time.UTC)
	yesterdayStart := svc_orchestration.GroupUsageYesterdayStart(todayStart)

	require.Equal(t, time.Date(2026, 3, 8, 5, 0, 0, 0, time.UTC), yesterdayStart)
	require.Equal(t, 23*time.Hour, todayStart.Sub(yesterdayStart))
	require.Equal(t, "America/New_York", svc_orchestration.GroupUsageTimezoneName())
}
