package orchestration

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	scheduler "github.com/Wei-Shaw/sub2api/internal/service/scheduler"
)

var ErrSchedulerCacheNotReady = scheduler.ErrSchedulerCacheNotReady

var ErrSchedulerFallbackLimited = scheduler.ErrSchedulerFallbackLimited

var ErrSchedulerGroupLifecycleLeaseBusy = scheduler.ErrSchedulerGroupLifecycleLeaseBusy

var ErrSchedulerBucketRebuildBusy = scheduler.ErrSchedulerBucketRebuildBusy

func NewSchedulerSnapshotService(
	cache svc_contracts.SchedulerCache,
	outboxRepo SchedulerOutboxRepository,
	accountRepo svc_contracts.AccountRepository,
	groupRepo svc_contracts.GroupRepository,
	cfg *config.Config,
) *svc_contracts.SchedulerSnapshotService {
	return scheduler.NewSchedulerSnapshotService(cache, outboxRepo, accountRepo, groupRepo, cfg)
}

func SchedulerSnapshotPlatforms() []string { return scheduler.SchedulerSnapshotPlatforms() }

func SchedulerCanonicalBuckets(groupID int64) []SchedulerBucket {
	return scheduler.SchedulerCanonicalBuckets(groupID)
}

const SchedulerModeSingle = scheduler.SchedulerModeSingle

const SchedulerModeMixed = scheduler.SchedulerModeMixed

const SchedulerModeForced = scheduler.SchedulerModeForced

var ErrSchedulerBucketRetired = scheduler.ErrSchedulerBucketRetired

var ErrSchedulerBucketWriteFenced = scheduler.ErrSchedulerBucketWriteFenced

var ErrSchedulerGroupLifecycleLeaseInvalid = scheduler.ErrSchedulerGroupLifecycleLeaseInvalid

var ErrSchedulerGroupLifecycleLeaseLost = scheduler.ErrSchedulerGroupLifecycleLeaseLost

type SchedulerBucketWriteToken = scheduler.SchedulerBucketWriteToken

type SchedulerGroupLifecycleLease = scheduler.SchedulerGroupLifecycleLease

type SchedulerBucket = scheduler.SchedulerBucket

func ParseSchedulerBucket(raw string) (SchedulerBucket, bool) {
	return scheduler.ParseSchedulerBucket(raw)
}

const SchedulerOutboxEventAccountChanged = scheduler.SchedulerOutboxEventAccountChanged

const SchedulerOutboxEventAccountGroupsChanged = scheduler.SchedulerOutboxEventAccountGroupsChanged

const SchedulerOutboxEventAccountBulkChanged = scheduler.SchedulerOutboxEventAccountBulkChanged

const SchedulerOutboxEventAccountLastUsed = scheduler.SchedulerOutboxEventAccountLastUsed

const SchedulerOutboxEventGroupChanged = scheduler.SchedulerOutboxEventGroupChanged

const SchedulerOutboxEventFullRebuild = scheduler.SchedulerOutboxEventFullRebuild

type SchedulerOutboxEvent = scheduler.SchedulerOutboxEvent

type SchedulerOutboxRepository = scheduler.SchedulerOutboxRepository

type SchedulerOutboxCleanupLease = scheduler.SchedulerOutboxCleanupLease
