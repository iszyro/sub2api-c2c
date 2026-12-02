package batchmedia

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	batchqueue "github.com/Wei-Shaw/sub2api/internal/service/batchqueue"
	time "time"
)

const BatchImageProviderGeminiAPI = batchqueue.BatchImageProviderGeminiAPI

const BatchImageProviderVertex = batchqueue.BatchImageProviderVertex

const BatchImageJobStatusCreated = batchqueue.BatchImageJobStatusCreated

const BatchImageJobStatusUploading = batchqueue.BatchImageJobStatusUploading

const BatchImageJobStatusSubmitted = batchqueue.BatchImageJobStatusSubmitted

const BatchImageJobStatusRunning = batchqueue.BatchImageJobStatusRunning

const BatchImageJobStatusIndexing = batchqueue.BatchImageJobStatusIndexing

const BatchImageJobStatusSettling = batchqueue.BatchImageJobStatusSettling

const BatchImageJobStatusCompleted = batchqueue.BatchImageJobStatusCompleted

const BatchImageJobStatusFailed = batchqueue.BatchImageJobStatusFailed

const BatchImageJobStatusCancelled = batchqueue.BatchImageJobStatusCancelled

const BatchImageJobStatusOutputDeleted = batchqueue.BatchImageJobStatusOutputDeleted

const BatchImageItemStatusPending = batchqueue.BatchImageItemStatusPending

const BatchImageItemStatusSuccess = batchqueue.BatchImageItemStatusSuccess

const BatchImageItemStatusFailed = batchqueue.BatchImageItemStatusFailed

const BatchImageItemStatusCancelled = batchqueue.BatchImageItemStatusCancelled

var ErrBatchImageJobNotFound = batchqueue.ErrBatchImageJobNotFound

var ErrBatchImageJobExists = batchqueue.ErrBatchImageJobExists

var ErrBatchImageItemExists = batchqueue.ErrBatchImageItemExists

var ErrBatchImageInvalidTransition = batchqueue.ErrBatchImageInvalidTransition

var ErrBatchImageInvalidProvider = batchqueue.ErrBatchImageInvalidProvider

var ErrBatchImageMissingProviderJobName = batchqueue.ErrBatchImageMissingProviderJobName

var ErrBatchImageMissingAccountID = batchqueue.ErrBatchImageMissingAccountID

var ErrBatchImageUnsupportedProvider = batchqueue.ErrBatchImageUnsupportedProvider

var ErrBatchImageIndexOutputMissing = batchqueue.ErrBatchImageIndexOutputMissing

var ErrBatchImageIndexParseFailed = batchqueue.ErrBatchImageIndexParseFailed

var ErrBatchImageIndexNoResultLines = batchqueue.ErrBatchImageIndexNoResultLines

var ErrBatchImageDuplicateCustomID = batchqueue.ErrBatchImageDuplicateCustomID

var ErrBatchImageIndexStateConflict = batchqueue.ErrBatchImageIndexStateConflict

var ErrBatchImageSettlementInvalidStatus = batchqueue.ErrBatchImageSettlementInvalidStatus

var ErrBatchImageSettlementManifestConflict = batchqueue.ErrBatchImageSettlementManifestConflict

var ErrBatchImageSettlementPricingMissing = batchqueue.ErrBatchImageSettlementPricingMissing

var ErrBatchImageSettlementBillingFailed = batchqueue.ErrBatchImageSettlementBillingFailed

var ErrBatchImageAlreadySettled = batchqueue.ErrBatchImageAlreadySettled

var ErrBatchImageSettlementMissingAPIKeyID = batchqueue.ErrBatchImageSettlementMissingAPIKeyID

var ErrBatchImageSettlementMissingAccountID = batchqueue.ErrBatchImageSettlementMissingAccountID

var ErrBatchImageSettlementInvalidCounts = batchqueue.ErrBatchImageSettlementInvalidCounts

var ErrBatchImageSettlementCostExceedsHold = batchqueue.ErrBatchImageSettlementCostExceedsHold

var ErrBatchImageBillingHoldFailed = batchqueue.ErrBatchImageBillingHoldFailed

var ErrBatchImageInsufficientBalance = batchqueue.ErrBatchImageInsufficientBalance

var ErrBatchImageDisabled = batchqueue.ErrBatchImageDisabled

var ErrBatchImageGroupDisabled = batchqueue.ErrBatchImageGroupDisabled

var ErrBatchImageInvalidModel = batchqueue.ErrBatchImageInvalidModel

var ErrBatchImageNoAccountAvailable = batchqueue.ErrBatchImageNoAccountAvailable

var ErrBatchImageInvalidItems = batchqueue.ErrBatchImageInvalidItems

var ErrBatchImageDuplicateCustomIDInRequest = batchqueue.ErrBatchImageDuplicateCustomIDInRequest

var ErrBatchImagePromptTooLong = batchqueue.ErrBatchImagePromptTooLong

var ErrBatchImageInvalidReferenceImage = batchqueue.ErrBatchImageInvalidReferenceImage

var ErrBatchImageTooManyReferenceImages = batchqueue.ErrBatchImageTooManyReferenceImages

var ErrBatchImageReferenceImagesTooLarge = batchqueue.ErrBatchImageReferenceImagesTooLarge

var ErrBatchImageTooManyOutputImages = batchqueue.ErrBatchImageTooManyOutputImages

var ErrBatchImageProviderSubmitFailed = batchqueue.ErrBatchImageProviderSubmitFailed

var ErrBatchImageQueueFailed = batchqueue.ErrBatchImageQueueFailed

var ErrBatchImageIdempotencyConflict = batchqueue.ErrBatchImageIdempotencyConflict

var ErrBatchImageCancelFailed = batchqueue.ErrBatchImageCancelFailed

var ErrBatchImageVertexGCSBucketMissing = batchqueue.ErrBatchImageVertexGCSBucketMissing

var ErrBatchImageNotReady = batchqueue.ErrBatchImageNotReady

var ErrBatchImageOutputDeleted = batchqueue.ErrBatchImageOutputDeleted

var ErrBatchImageItemNotFound = batchqueue.ErrBatchImageItemNotFound

var ErrBatchImageItemFailed = batchqueue.ErrBatchImageItemFailed

var ErrBatchImageResultMissing = batchqueue.ErrBatchImageResultMissing

var ErrBatchImageDownloadLimited = batchqueue.ErrBatchImageDownloadLimited

var ErrBatchImageDownloadFailed = batchqueue.ErrBatchImageDownloadFailed

var ErrBatchImageDownloadTooLarge = batchqueue.ErrBatchImageDownloadTooLarge

var ErrBatchImageItemImageIndexOutOfRange = batchqueue.ErrBatchImageItemImageIndexOutOfRange

var ErrBatchImageZipTooManyItems = batchqueue.ErrBatchImageZipTooManyItems

var ErrBatchImageOutputDeleteNotReady = batchqueue.ErrBatchImageOutputDeleteNotReady

var ErrBatchImageRecordDeleteNotReady = batchqueue.ErrBatchImageRecordDeleteNotReady

var ErrBatchImageCleanupFailed = batchqueue.ErrBatchImageCleanupFailed

var ErrBatchImageCleanupUnsafePath = batchqueue.ErrBatchImageCleanupUnsafePath

var ErrBatchImageProviderCleanupFailed = batchqueue.ErrBatchImageProviderCleanupFailed

type BatchImageJob = batchqueue.BatchImageJob

type CreateBatchImageJobParams = batchqueue.CreateBatchImageJobParams

type BatchImageItem = batchqueue.BatchImageItem

type CreateBatchImageItemParams = batchqueue.CreateBatchImageItemParams

type BatchImageItemFilter = batchqueue.BatchImageItemFilter

type BatchImageJobFilter = batchqueue.BatchImageJobFilter

type BatchImageCounts = batchqueue.BatchImageCounts

type UpdateBatchImageJobProviderSubmitParams = batchqueue.UpdateBatchImageJobProviderSubmitParams

type BatchImageTransitionOptions = batchqueue.BatchImageTransitionOptions

type MarkBatchImageJobSettledParams = batchqueue.MarkBatchImageJobSettledParams

type BatchImageEvent = batchqueue.BatchImageEvent

type BatchImageRepository = batchqueue.BatchImageRepository

func NewBatchImageID() (string, error) { return batchqueue.NewBatchImageID() }

func IsSupportedBatchImageProvider(provider string) bool {
	return batchqueue.IsSupportedBatchImageProvider(provider)
}

func IsTerminalBatchImageJobStatus(status string) bool {
	return batchqueue.IsTerminalBatchImageJobStatus(status)
}

func CanTransitionBatchImageJob(from, to string) bool {
	return batchqueue.CanTransitionBatchImageJob(from, to)
}

var ErrBatchImageQueueEmpty = batchqueue.ErrBatchImageQueueEmpty

var ErrBatchImageAlreadyQueued = batchqueue.ErrBatchImageAlreadyQueued

var ErrBatchImageLockNotAcquired = batchqueue.ErrBatchImageLockNotAcquired

var ErrInvalidBatchImageQueuePayload = batchqueue.ErrInvalidBatchImageQueuePayload

type ReservedBatchImageJob = batchqueue.ReservedBatchImageJob

type BatchImageJobLock = batchqueue.BatchImageJobLock

type BatchImageQueue = batchqueue.BatchImageQueue

type BatchImageService = batchqueue.BatchImageService

func NewBatchImageService(repo BatchImageRepository, queue BatchImageQueue) *BatchImageService {
	return batchqueue.NewBatchImageService(repo, queue)
}

func IsValidBatchImageID(batchID string) bool { return batchqueue.IsValidBatchImageID(batchID) }

type BatchImageProcessor = batchqueue.BatchImageProcessor

type BatchImageProcessResult = batchqueue.BatchImageProcessResult

type BatchImageWorkerOptions = batchqueue.BatchImageWorkerOptions

type BatchImageWorker = batchqueue.BatchImageWorker

func NewBatchImageWorker(queue BatchImageQueue, processor BatchImageProcessor, opts BatchImageWorkerOptions) *BatchImageWorker {
	return batchqueue.NewBatchImageWorker(queue, processor, opts)
}

func NewBatchImageWorkerOptionsFromConfig(cfg *config.Config) BatchImageWorkerOptions {
	return batchqueue.NewBatchImageWorkerOptionsFromConfig(cfg)
}

type BatchImageJobLockRefresher = batchqueue.BatchImageJobLockRefresher

func sleepOrDone(ctx context.Context, d time.Duration) { batchqueue.SleepOrDone(ctx, d) }
