package reporting_test

import (
	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestAnnouncementTargeting_Matches_EmptyMatchesAll(t *testing.T) {
	var targeting svc_reporting.AnnouncementTargeting
	require.True(t, targeting.Matches(0, nil))
	require.True(t, targeting.Matches(123.45, map[int64]struct{}{1: {}}))
}

func TestAnnouncementTargeting_NormalizeAndValidate_RejectsEmptyGroup(t *testing.T) {
	targeting := svc_reporting.AnnouncementTargeting{
		AnyOf: []svc_reporting.AnnouncementConditionGroup{
			{AllOf: nil},
		},
	}
	_, err := targeting.NormalizeAndValidate()
	require.Error(t, err)
	require.ErrorIs(t, err, svc_reporting.ErrAnnouncementInvalidTarget)
}

func TestAnnouncementTargeting_NormalizeAndValidate_RejectsInvalidCondition(t *testing.T) {
	targeting := svc_reporting.AnnouncementTargeting{
		AnyOf: []svc_reporting.AnnouncementConditionGroup{
			{
				AllOf: []svc_reporting.AnnouncementCondition{
					{Type: "balance", Operator: "between", Value: 10},
				},
			},
		},
	}
	_, err := targeting.NormalizeAndValidate()
	require.Error(t, err)
	require.ErrorIs(t, err, svc_reporting.ErrAnnouncementInvalidTarget)
}

func TestAnnouncementTargeting_Matches_AndOrSemantics(t *testing.T) {
	targeting := svc_reporting.AnnouncementTargeting{
		AnyOf: []svc_reporting.AnnouncementConditionGroup{
			{
				AllOf: []svc_reporting.AnnouncementCondition{
					{Type: svc_reporting.AnnouncementConditionTypeBalance, Operator: svc_reporting.AnnouncementOperatorGTE, Value: 100},
					{Type: svc_reporting.AnnouncementConditionTypeSubscription, Operator: svc_reporting.AnnouncementOperatorIn, GroupIDs: []int64{10}},
				},
			},
			{
				AllOf: []svc_reporting.AnnouncementCondition{
					{Type: svc_reporting.AnnouncementConditionTypeBalance, Operator: svc_reporting.AnnouncementOperatorLT, Value: 5},
				},
			},
		},
	}

	// 命中第 2 组（balance < 5）
	require.True(t, targeting.Matches(4.99, nil))
	require.False(t, targeting.Matches(5, nil))

	// 命中第 1 组（balance >= 100 AND 订阅 in [10]）
	require.False(t, targeting.Matches(100, map[int64]struct{}{}))
	require.False(t, targeting.Matches(99.9, map[int64]struct{}{10: {}}))
	require.True(t, targeting.Matches(100, map[int64]struct{}{10: {}}))
}
