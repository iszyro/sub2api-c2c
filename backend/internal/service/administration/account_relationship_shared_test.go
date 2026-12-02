package administration_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
)

type groupCapacityAccountRepoStub struct {
	svc_contracts.AccountRepository
	rows      []svc_orchestration.GroupAccountCapacityRow
	requested []int64
}

func (s *groupCapacityAccountRepoStub) ListSchedulableCapacityByGroupIDs(_ context.Context, groupIDs []int64) ([]svc_orchestration.GroupAccountCapacityRow, error) {
	s.requested = append([]int64(nil), groupIDs...)
	return append([]svc_orchestration.GroupAccountCapacityRow(nil), s.rows...), nil
}

type groupCapacityGroupRepoStub struct {
	svc_contracts.GroupRepository
	groupIDs  []int64
	listCalls int
}

func (s *groupCapacityGroupRepoStub) ListActiveIDs(context.Context) ([]int64, error) {
	s.listCalls++
	return append([]int64(nil), s.groupIDs...), nil
}

func validTimePricingForTest() *svc_orchestration.ChannelTimePricing {
	return &svc_orchestration.ChannelTimePricing{Timezone: "Asia/Shanghai", Periods: []svc_orchestration.ChannelTimePricingPeriod{{StartTime: "09:00", EndTime: "12:00", Multiplier: 2}}}
}
