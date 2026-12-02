package orchestration

import (
	monitor "github.com/Wei-Shaw/sub2api/internal/service/monitor"
	time "time"
)

const ChannelMonitorV2OtherModel = monitor.ChannelMonitorV2OtherModel

const ChannelMonitorV2TaxonomyVersion = monitor.ChannelMonitorV2TaxonomyVersion

var ErrChannelMonitorV2InvalidRange = monitor.ErrChannelMonitorV2InvalidRange

var ErrChannelMonitorV2InvalidGroupBy = monitor.ErrChannelMonitorV2InvalidGroupBy

var ErrChannelMonitorV2InvalidConfig = monitor.ErrChannelMonitorV2InvalidConfig

var ErrChannelMonitorV2ConfigConflict = monitor.ErrChannelMonitorV2ConfigConflict

type ChannelMonitorV2GroupBy = monitor.ChannelMonitorV2GroupBy

type ChannelMonitorV2PlatformConfig = monitor.ChannelMonitorV2PlatformConfig

type ChannelMonitorV2Config = monitor.ChannelMonitorV2Config

type ChannelMonitorV2Filter = monitor.ChannelMonitorV2Filter

type ChannelMonitorV2Metric = monitor.ChannelMonitorV2Metric

type ChannelMonitorV2Latency = monitor.ChannelMonitorV2Latency

type ChannelMonitorV2Health = monitor.ChannelMonitorV2Health

type ChannelMonitorV2HealthThresholds = monitor.ChannelMonitorV2HealthThresholds

type ChannelMonitorV2Coverage = monitor.ChannelMonitorV2Coverage

type ChannelMonitorV2Bootstrap = monitor.ChannelMonitorV2Bootstrap

type ChannelMonitorV2AggregationWatermark = monitor.ChannelMonitorV2AggregationWatermark

type ChannelMonitorV2TrendPoint = monitor.ChannelMonitorV2TrendPoint

type ChannelMonitorV2Snapshot = monitor.ChannelMonitorV2Snapshot

type ChannelMonitorV2Dimension = monitor.ChannelMonitorV2Dimension

type ChannelMonitorV2GroupDimension = monitor.ChannelMonitorV2GroupDimension

type ChannelMonitorV2Dimensions = monitor.ChannelMonitorV2Dimensions

type ChannelMonitorV2ModelRow = monitor.ChannelMonitorV2ModelRow

type ChannelMonitorV2MatrixRow = monitor.ChannelMonitorV2MatrixRow

type ChannelMonitorV2Matrix = monitor.ChannelMonitorV2Matrix

type ChannelMonitorV2ErrorRow = monitor.ChannelMonitorV2ErrorRow

type ChannelMonitorV2ErrorDetail = monitor.ChannelMonitorV2ErrorDetail

type ChannelMonitorV2UserRow = monitor.ChannelMonitorV2UserRow

type ChannelMonitorV2List[T any] = monitor.ChannelMonitorV2List[T]

type ChannelMonitorV2Repository = monitor.ChannelMonitorV2Repository

func ChannelMonitorV2BootstrapProgress(now, coveredFrom time.Time, hasData bool) *ChannelMonitorV2Bootstrap {
	return monitor.ChannelMonitorV2BootstrapProgress(now, coveredFrom, hasData)
}

type ChannelMonitorV2Service = monitor.ChannelMonitorV2Service

func NewChannelMonitorV2Service(repo ChannelMonitorV2Repository) *ChannelMonitorV2Service {
	return monitor.NewChannelMonitorV2Service(repo)
}

func ParseChannelMonitorV2GroupBy(value string) (ChannelMonitorV2GroupBy, error) {
	return monitor.ParseChannelMonitorV2GroupBy(value)
}

func RedactChannelMonitorV2Dimensions(dims *ChannelMonitorV2Dimensions) {
	monitor.RedactChannelMonitorV2Dimensions(dims)
}

func DefaultChannelMonitorV2HealthThresholds() ChannelMonitorV2HealthThresholds {
	return monitor.DefaultChannelMonitorV2HealthThresholds()
}

func NormalizeChannelMonitorV2HealthThresholds(in ChannelMonitorV2HealthThresholds) ChannelMonitorV2HealthThresholds {
	return monitor.NormalizeChannelMonitorV2HealthThresholds(in)
}

func ChannelMonitorV2IgnoredCategorySet(cfg ChannelMonitorV2Config) map[string]struct{} {
	return monitor.ChannelMonitorV2IgnoredCategorySet(cfg)
}

func ChannelMonitorV2HealthFor(metrics ChannelMonitorV2Metric) ChannelMonitorV2Health {
	return monitor.ChannelMonitorV2HealthFor(metrics)
}

func ChannelMonitorV2HealthForWithThresholds(metrics ChannelMonitorV2Metric, thresholds ChannelMonitorV2HealthThresholds) ChannelMonitorV2Health {
	return monitor.ChannelMonitorV2HealthForWithThresholds(metrics, thresholds)
}

type ChannelMonitorV2ErrorInput = monitor.ChannelMonitorV2ErrorInput

func ClassifyChannelMonitorV2Error(input ChannelMonitorV2ErrorInput) string {
	return monitor.ClassifyChannelMonitorV2Error(input)
}

type ChannelMonitorRuntimeReader = monitor.RuntimeReader

var ErrChannelMonitorDisabled = monitor.ErrChannelMonitorDisabled

const ChannelMonitorModeV2 = monitor.ChannelMonitorModeV2

const ChannelMonitorV2GroupByPlatform = monitor.ChannelMonitorV2GroupByPlatform

const ChannelMonitorV2GroupByPlatformGroup = monitor.ChannelMonitorV2GroupByPlatformGroup

const ChannelMonitorV2GroupByPlatformModel = monitor.ChannelMonitorV2GroupByPlatformModel

const ChannelMonitorV2GroupByPlatformGroupModel = monitor.ChannelMonitorV2GroupByPlatformGroupModel

var ChannelMonitorV2ErrorCategories = monitor.ChannelMonitorV2ErrorCategories

const ChannelMonitorV2BootstrapProductWindow = monitor.ChannelMonitorV2BootstrapProductWindow

var DefaultChannelMonitorV2IgnoredErrorCategories = monitor.DefaultChannelMonitorV2IgnoredErrorCategories
