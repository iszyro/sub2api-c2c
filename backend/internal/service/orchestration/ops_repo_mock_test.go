package orchestration_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	time "time"
)

// opsRepoMock is a test-only OpsRepository implementation with optional function hooks.
type opsRepoMock struct {
	InsertErrorLogFn              func(ctx context.Context, input *svc_orchestration.OpsInsertErrorLogInput) (int64, error)
	BatchInsertErrorLogsFn        func(ctx context.Context, inputs []*svc_orchestration.OpsInsertErrorLogInput) (int64, error)
	GetErrorLogByIDFn             func(ctx context.Context, id int64) (*svc_orchestration.OpsErrorLogDetail, error)
	BatchInsertSystemLogsFn       func(ctx context.Context, inputs []*svc_orchestration.OpsInsertSystemLogInput) (int64, error)
	ListSystemLogsFn              func(ctx context.Context, filter *svc_orchestration.OpsSystemLogFilter) (*svc_orchestration.OpsSystemLogList, error)
	DeleteSystemLogsFn            func(ctx context.Context, filter *svc_orchestration.OpsSystemLogCleanupFilter) (int64, error)
	InsertSystemLogCleanupAuditFn func(ctx context.Context, input *svc_orchestration.OpsSystemLogCleanupAudit) error
}

func (m *opsRepoMock) InsertErrorLog(ctx context.Context, input *svc_orchestration.OpsInsertErrorLogInput) (int64, error) {
	if m.InsertErrorLogFn != nil {
		return m.InsertErrorLogFn(ctx, input)
	}
	return 0, nil
}

func (m *opsRepoMock) BatchInsertErrorLogs(ctx context.Context, inputs []*svc_orchestration.OpsInsertErrorLogInput) (int64, error) {
	if m.BatchInsertErrorLogsFn != nil {
		return m.BatchInsertErrorLogsFn(ctx, inputs)
	}
	return int64(len(inputs)), nil
}

func (m *opsRepoMock) ListErrorLogs(ctx context.Context, filter *svc_orchestration.OpsErrorLogFilter) (*svc_orchestration.OpsErrorLogList, error) {
	return &svc_orchestration.OpsErrorLogList{Errors: []*svc_orchestration.OpsErrorLog{}, Page: 1, PageSize: 20}, nil
}

func (m *opsRepoMock) GetErrorLogByID(ctx context.Context, id int64) (*svc_orchestration.OpsErrorLogDetail, error) {
	if m.GetErrorLogByIDFn != nil {
		return m.GetErrorLogByIDFn(ctx, id)
	}
	return &svc_orchestration.OpsErrorLogDetail{}, nil
}

func (m *opsRepoMock) ListRequestDetails(ctx context.Context, filter *svc_orchestration.OpsRequestDetailFilter) ([]*svc_orchestration.OpsRequestDetail, int64, error) {
	return []*svc_orchestration.OpsRequestDetail{}, 0, nil
}

func (m *opsRepoMock) BatchInsertSystemLogs(ctx context.Context, inputs []*svc_orchestration.OpsInsertSystemLogInput) (int64, error) {
	if m.BatchInsertSystemLogsFn != nil {
		return m.BatchInsertSystemLogsFn(ctx, inputs)
	}
	return int64(len(inputs)), nil
}

func (m *opsRepoMock) ListSystemLogs(ctx context.Context, filter *svc_orchestration.OpsSystemLogFilter) (*svc_orchestration.OpsSystemLogList, error) {
	if m.ListSystemLogsFn != nil {
		return m.ListSystemLogsFn(ctx, filter)
	}
	return &svc_orchestration.OpsSystemLogList{Logs: []*svc_orchestration.OpsSystemLog{}, Total: 0, Page: 1, PageSize: 50}, nil
}

func (m *opsRepoMock) DeleteSystemLogs(ctx context.Context, filter *svc_orchestration.OpsSystemLogCleanupFilter) (int64, error) {
	if m.DeleteSystemLogsFn != nil {
		return m.DeleteSystemLogsFn(ctx, filter)
	}
	return 0, nil
}

func (m *opsRepoMock) InsertSystemLogCleanupAudit(ctx context.Context, input *svc_orchestration.OpsSystemLogCleanupAudit) error {
	if m.InsertSystemLogCleanupAuditFn != nil {
		return m.InsertSystemLogCleanupAuditFn(ctx, input)
	}
	return nil
}

func (m *opsRepoMock) UpdateErrorResolution(ctx context.Context, errorID int64, resolved bool, resolvedByUserID *int64, resolvedAt *time.Time) error {
	return nil
}

func (m *opsRepoMock) GetWindowStats(ctx context.Context, filter *svc_orchestration.OpsDashboardFilter) (*svc_orchestration.OpsWindowStats, error) {
	return &svc_orchestration.OpsWindowStats{}, nil
}

func (m *opsRepoMock) GetRealtimeTrafficSummary(ctx context.Context, filter *svc_orchestration.OpsDashboardFilter) (*svc_orchestration.OpsRealtimeTrafficSummary, error) {
	return &svc_orchestration.OpsRealtimeTrafficSummary{}, nil
}

func (m *opsRepoMock) GetDashboardOverview(ctx context.Context, filter *svc_orchestration.OpsDashboardFilter) (*svc_orchestration.OpsDashboardOverview, error) {
	return &svc_orchestration.OpsDashboardOverview{}, nil
}

func (m *opsRepoMock) GetThroughputTrend(ctx context.Context, filter *svc_orchestration.OpsDashboardFilter, bucketSeconds int) (*svc_orchestration.OpsThroughputTrendResponse, error) {
	return &svc_orchestration.OpsThroughputTrendResponse{}, nil
}

func (m *opsRepoMock) GetLatencyHistogram(ctx context.Context, filter *svc_orchestration.OpsDashboardFilter) (*svc_orchestration.OpsLatencyHistogramResponse, error) {
	return &svc_orchestration.OpsLatencyHistogramResponse{}, nil
}

func (m *opsRepoMock) GetErrorTrend(ctx context.Context, filter *svc_orchestration.OpsDashboardFilter, bucketSeconds int) (*svc_orchestration.OpsErrorTrendResponse, error) {
	return &svc_orchestration.OpsErrorTrendResponse{}, nil
}

func (m *opsRepoMock) GetErrorDistribution(ctx context.Context, filter *svc_orchestration.OpsDashboardFilter) (*svc_orchestration.OpsErrorDistributionResponse, error) {
	return &svc_orchestration.OpsErrorDistributionResponse{}, nil
}

func (m *opsRepoMock) GetOpenAITokenStats(ctx context.Context, filter *svc_orchestration.OpsOpenAITokenStatsFilter) (*svc_orchestration.OpsOpenAITokenStatsResponse, error) {
	return &svc_orchestration.OpsOpenAITokenStatsResponse{}, nil
}

func (m *opsRepoMock) InsertSystemMetrics(ctx context.Context, input *svc_orchestration.OpsInsertSystemMetricsInput) error {
	return nil
}

func (m *opsRepoMock) GetLatestSystemMetrics(ctx context.Context, windowMinutes int) (*svc_orchestration.OpsSystemMetricsSnapshot, error) {
	return &svc_orchestration.OpsSystemMetricsSnapshot{}, nil
}

func (m *opsRepoMock) UpsertJobHeartbeat(ctx context.Context, input *svc_orchestration.OpsUpsertJobHeartbeatInput) error {
	return nil
}

func (m *opsRepoMock) ListJobHeartbeats(ctx context.Context) ([]*svc_orchestration.OpsJobHeartbeat, error) {
	return []*svc_orchestration.OpsJobHeartbeat{}, nil
}

func (m *opsRepoMock) ListAlertRules(ctx context.Context) ([]*svc_orchestration.OpsAlertRule, error) {
	return []*svc_orchestration.OpsAlertRule{}, nil
}

func (m *opsRepoMock) CreateAlertRule(ctx context.Context, input *svc_orchestration.OpsAlertRule) (*svc_orchestration.OpsAlertRule, error) {
	return input, nil
}

func (m *opsRepoMock) UpdateAlertRule(ctx context.Context, input *svc_orchestration.OpsAlertRule) (*svc_orchestration.OpsAlertRule, error) {
	return input, nil
}

func (m *opsRepoMock) DeleteAlertRule(ctx context.Context, id int64) error {
	return nil
}

func (m *opsRepoMock) ListAlertEvents(ctx context.Context, filter *svc_orchestration.OpsAlertEventFilter) ([]*svc_orchestration.OpsAlertEvent, error) {
	return []*svc_orchestration.OpsAlertEvent{}, nil
}

func (m *opsRepoMock) GetAlertEventByID(ctx context.Context, eventID int64) (*svc_orchestration.OpsAlertEvent, error) {
	return &svc_orchestration.OpsAlertEvent{}, nil
}

func (m *opsRepoMock) GetActiveAlertEvent(ctx context.Context, ruleID int64) (*svc_orchestration.OpsAlertEvent, error) {
	return nil, nil
}

func (m *opsRepoMock) GetLatestAlertEvent(ctx context.Context, ruleID int64) (*svc_orchestration.OpsAlertEvent, error) {
	return nil, nil
}

func (m *opsRepoMock) CreateAlertEvent(ctx context.Context, event *svc_orchestration.OpsAlertEvent) (*svc_orchestration.OpsAlertEvent, error) {
	return event, nil
}

func (m *opsRepoMock) UpdateAlertEventStatus(ctx context.Context, eventID int64, status string, resolvedAt *time.Time) error {
	return nil
}

func (m *opsRepoMock) UpdateAlertEventEmailSent(ctx context.Context, eventID int64, emailSent bool) error {
	return nil
}

func (m *opsRepoMock) CreateAlertSilence(ctx context.Context, input *svc_orchestration.OpsAlertSilence) (*svc_orchestration.OpsAlertSilence, error) {
	return input, nil
}

func (m *opsRepoMock) IsAlertSilenced(ctx context.Context, ruleID int64, platform string, groupID *int64, region *string, now time.Time) (bool, error) {
	return false, nil
}

func (m *opsRepoMock) UpsertHourlyMetrics(ctx context.Context, startTime, endTime time.Time) error {
	return nil
}

func (m *opsRepoMock) UpsertDailyMetrics(ctx context.Context, startTime, endTime time.Time) error {
	return nil
}

func (m *opsRepoMock) GetLatestHourlyBucketStart(ctx context.Context) (time.Time, bool, error) {
	return time.Time{}, false, nil
}

func (m *opsRepoMock) GetLatestDailyBucketDate(ctx context.Context) (time.Time, bool, error) {
	return time.Time{}, false, nil
}

var _ svc_contracts.OpsRepository = (*opsRepoMock)(nil)
