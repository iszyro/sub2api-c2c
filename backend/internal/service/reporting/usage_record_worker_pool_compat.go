package reporting

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	usagequeue "github.com/Wei-Shaw/sub2api/internal/service/usagequeue"
)

type UsageRecordTask = usagequeue.UsageRecordTask

type UsageRecordSubmitMode = usagequeue.UsageRecordSubmitMode

const UsageRecordSubmitModeEnqueued = usagequeue.UsageRecordSubmitModeEnqueued

const UsageRecordSubmitModeDropped = usagequeue.UsageRecordSubmitModeDropped

const UsageRecordSubmitModeDroppedStopped = usagequeue.UsageRecordSubmitModeDroppedStopped

const UsageRecordSubmitModeSync = usagequeue.UsageRecordSubmitModeSync

type UsageRecordWorkerPoolOptions = usagequeue.UsageRecordWorkerPoolOptions

type UsageRecordWorkerPoolStats = usagequeue.UsageRecordWorkerPoolStats

type UsageRecordWorkerPool = usagequeue.UsageRecordWorkerPool

func NewUsageRecordWorkerPool(cfg *config.Config) *UsageRecordWorkerPool {
	return usagequeue.NewUsageRecordWorkerPool(cfg)
}

func NewUsageRecordWorkerPoolWithOptions(opts UsageRecordWorkerPoolOptions) *UsageRecordWorkerPool {
	return usagequeue.NewUsageRecordWorkerPoolWithOptions(opts)
}
