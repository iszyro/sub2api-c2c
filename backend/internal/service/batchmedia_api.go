// Compatibility facade for the extracted batchmedia domain.
package service

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_batchmedia "github.com/Wei-Shaw/sub2api/internal/service/batchmedia"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"

	http "net/http"
)

const BatchImageItemStatusCancelled = svc_batchmedia.BatchImageItemStatusCancelled

const BatchImageItemStatusFailed = svc_batchmedia.BatchImageItemStatusFailed

const BatchImageItemStatusPending = svc_batchmedia.BatchImageItemStatusPending

const BatchImageItemStatusSuccess = svc_batchmedia.BatchImageItemStatusSuccess

const BatchImageJobStatusCancelled = svc_batchmedia.BatchImageJobStatusCancelled

const BatchImageJobStatusCompleted = svc_batchmedia.BatchImageJobStatusCompleted

const BatchImageJobStatusCreated = svc_batchmedia.BatchImageJobStatusCreated

const BatchImageJobStatusFailed = svc_batchmedia.BatchImageJobStatusFailed

const BatchImageJobStatusIndexing = svc_batchmedia.BatchImageJobStatusIndexing

const BatchImageJobStatusOutputDeleted = svc_batchmedia.BatchImageJobStatusOutputDeleted

const BatchImageJobStatusRunning = svc_batchmedia.BatchImageJobStatusRunning

const BatchImageJobStatusSettling = svc_batchmedia.BatchImageJobStatusSettling

const BatchImageJobStatusSubmitted = svc_batchmedia.BatchImageJobStatusSubmitted

const BatchImageJobStatusUploading = svc_batchmedia.BatchImageJobStatusUploading

const BatchImageParsedStatusFailed = svc_batchmedia.BatchImageParsedStatusFailed

const BatchImageParsedStatusSucceeded = svc_batchmedia.BatchImageParsedStatusSucceeded

const BatchImageProviderGeminiAPI = svc_batchmedia.BatchImageProviderGeminiAPI

const BatchImageProviderVertex = svc_batchmedia.BatchImageProviderVertex

const BatchProviderStateCancelled = svc_batchmedia.BatchProviderStateCancelled

const BatchProviderStateExpired = svc_batchmedia.BatchProviderStateExpired

const BatchProviderStateFailed = svc_batchmedia.BatchProviderStateFailed

const BatchProviderStateQueued = svc_batchmedia.BatchProviderStateQueued

const BatchProviderStateRunning = svc_batchmedia.BatchProviderStateRunning

const BatchProviderStateSucceeded = svc_batchmedia.BatchProviderStateSucceeded

const CleanupTargetAll = svc_batchmedia.CleanupTargetAll

const CleanupTargetInput = svc_batchmedia.CleanupTargetInput

const CleanupTargetOutput = svc_batchmedia.CleanupTargetOutput

func BatchImageCaptureRequestID(batchID string) string {
	return svc_batchmedia.BatchImageCaptureRequestID(batchID)
}

func BatchImageContentDispositionAttachment(filename string) string {
	return svc_batchmedia.BatchImageContentDispositionAttachment(filename)
}

func BatchImageHoldRequestID(batchID string) string {
	return svc_batchmedia.BatchImageHoldRequestID(batchID)
}

func BatchImageItemToPublic(item *svc_batchmedia.BatchImageItem) svc_batchmedia.BatchImagePublicItem {
	return svc_batchmedia.BatchImageItemToPublic(item)
}

func BatchImageJobToPublic(job *svc_batchmedia.BatchImageJob) *svc_batchmedia.BatchImagePublicBatch {
	return svc_batchmedia.BatchImageJobToPublic(job)
}

func BatchImageReleaseRequestID(batchID string) string {
	return svc_batchmedia.BatchImageReleaseRequestID(batchID)
}

func BatchImageSafeDownloadFilename(customID, extension string) string {
	return svc_batchmedia.BatchImageSafeDownloadFilename(customID, extension)
}

func BatchImageSettlementRequestID(batchID string) string {
	return svc_batchmedia.BatchImageSettlementRequestID(batchID)
}

func BuildBatchImageSettlementManifestHash(job *svc_batchmedia.BatchImageJob) string {
	return svc_batchmedia.BuildBatchImageSettlementManifestHash(job)
}

func BuildGeminiBatchJSONL(input svc_batchmedia.BatchImageInput) ([]byte, error) {
	return svc_batchmedia.BuildGeminiBatchJSONL(input)
}

func BuildVertexBatchJSONL(input svc_batchmedia.BatchImageInput) ([]byte, error) {
	return svc_batchmedia.BuildVertexBatchJSONL(input)
}

func BuildVertexBatchPredictionJobsEndpoint(baseURL, projectID, location string) (string, error) {
	return svc_batchmedia.BuildVertexBatchPredictionJobsEndpoint(baseURL, projectID, location)
}

func CanTransitionBatchImageJob(from, to string) bool {
	return svc_batchmedia.CanTransitionBatchImageJob(from, to)
}

func ExtractBatchImagePartsFromResultLine(line []byte) (*svc_batchmedia.BatchImageLineImages, error) {
	return svc_batchmedia.ExtractBatchImagePartsFromResultLine(line)
}

func HashBatchImageSubmitRequest(req svc_batchmedia.BatchImageSubmitRequest) string {
	return svc_batchmedia.HashBatchImageSubmitRequest(req)
}

func IsSupportedBatchImageProvider(provider string) bool {
	return svc_batchmedia.IsSupportedBatchImageProvider(provider)
}

func IsTerminalBatchImageJobStatus(status string) bool {
	return svc_batchmedia.IsTerminalBatchImageJobStatus(status)
}

func IsValidBatchImageID(batchID string) bool { return svc_batchmedia.IsValidBatchImageID(batchID) }

func NewBatchImageCleanupService(repo svc_batchmedia.BatchImageRepository, accountRepo svc_contracts.AccountRepository, cfg *config.Config) *svc_batchmedia.BatchImageCleanupService {
	return svc_batchmedia.NewBatchImageCleanupService(repo, accountRepo, cfg)
}

func NewBatchImageDownloadService(repo svc_batchmedia.BatchImageRepository, accountRepo svc_contracts.AccountRepository, limiter svc_batchmedia.BatchImageDownloadLimiter, cfg *config.Config) *svc_batchmedia.BatchImageDownloadService {
	return svc_batchmedia.NewBatchImageDownloadService(repo, accountRepo, limiter, cfg)
}

func NewBatchImageID() (string, error) { return svc_batchmedia.NewBatchImageID() }

func NewBatchImageProviderRegistry(providers ...svc_batchmedia.BatchImageProvider) *svc_batchmedia.BatchImageProviderRegistry {
	return svc_batchmedia.NewBatchImageProviderRegistry(providers...)
}

func NewBatchImageProviderRegistryFromConfig(cfg *config.Config) *svc_batchmedia.BatchImageProviderRegistry {
	return svc_batchmedia.NewBatchImageProviderRegistryFromConfig(cfg)
}

func NewBatchImagePublicService(repo svc_batchmedia.BatchImageRepository, accountRepo svc_contracts.AccountRepository, groupRepo svc_contracts.GroupRepository, userGroupRateRepo svc_contracts.UserGroupRateRepository, queue svc_batchmedia.BatchImageQueue, pricing *svc_batchmedia.BatchImageModelPricingResolver, billingRepo svc_contracts.UsageBillingRepository, authCache svc_contracts.APIKeyAuthCacheInvalidator, cfg *config.Config) *svc_batchmedia.BatchImagePublicService {
	return svc_batchmedia.NewBatchImagePublicService(repo, accountRepo, groupRepo, userGroupRateRepo, queue, pricing, billingRepo, authCache, cfg)
}

func NewBatchImageService(repo svc_batchmedia.BatchImageRepository, queue svc_batchmedia.BatchImageQueue) *svc_batchmedia.BatchImageService {
	return svc_batchmedia.NewBatchImageService(repo, queue)
}

func NewBatchImageWorker(queue svc_batchmedia.BatchImageQueue, processor svc_batchmedia.BatchImageProcessor, opts svc_batchmedia.BatchImageWorkerOptions) *svc_batchmedia.BatchImageWorker {
	return svc_batchmedia.NewBatchImageWorker(queue, processor, opts)
}

func NewBatchImageWorkerOptionsFromConfig(cfg *config.Config) svc_batchmedia.BatchImageWorkerOptions {
	return svc_batchmedia.NewBatchImageWorkerOptionsFromConfig(cfg)
}

func NewBatchImageWorkerRuntime(worker *svc_batchmedia.BatchImageWorker, cfg *config.Config) *svc_batchmedia.BatchImageWorkerRuntime {
	return svc_batchmedia.NewBatchImageWorkerRuntime(worker, cfg)
}

func NewDefaultBatchImageProviderRegistry() *svc_batchmedia.BatchImageProviderRegistry {
	return svc_batchmedia.NewDefaultBatchImageProviderRegistry()
}

func NewGeminiAPIBatchImageProvider(client svc_batchmedia.GeminiBatchClient) *svc_batchmedia.GeminiAPIBatchImageProvider {
	return svc_batchmedia.NewGeminiAPIBatchImageProvider(client)
}

func NewGeminiBatchHTTPClient(baseURL string, client *http.Client) *svc_batchmedia.GeminiBatchHTTPClient {
	return svc_batchmedia.NewGeminiBatchHTTPClient(baseURL, client)
}

func NewVertexBatchHTTPClient(baseURL string, client *http.Client) *svc_batchmedia.VertexBatchHTTPClient {
	return svc_batchmedia.NewVertexBatchHTTPClient(baseURL, client)
}

func NewVertexBatchImageProvider(opts svc_batchmedia.VertexBatchImageProviderOptions, client svc_batchmedia.VertexBatchClient, objectStore svc_batchmedia.VertexBatchObjectStore, tokenCache svc_contracts.GeminiTokenCache) *svc_batchmedia.VertexBatchImageProvider {
	return svc_batchmedia.NewVertexBatchImageProvider(opts, client, objectStore, tokenCache)
}

func NewVertexBatchImageProviderFromConfig(cfg *config.Config, client svc_batchmedia.VertexBatchClient, objectStore svc_batchmedia.VertexBatchObjectStore, tokenCache svc_contracts.GeminiTokenCache) *svc_batchmedia.VertexBatchImageProvider {
	return svc_batchmedia.NewVertexBatchImageProviderFromConfig(cfg, client, objectStore, tokenCache)
}

func NewVertexBatchImageProviderOptionsFromConfig(cfg *config.Config) svc_batchmedia.VertexBatchImageProviderOptions {
	return svc_batchmedia.NewVertexBatchImageProviderOptionsFromConfig(cfg)
}

func NewVertexGCSObjectStore(baseURL string, client *http.Client) *svc_batchmedia.VertexGCSObjectStore {
	return svc_batchmedia.NewVertexGCSObjectStore(baseURL, client)
}

func NormalizeVertexBatchModelPath(model string) string {
	return svc_batchmedia.NormalizeVertexBatchModelPath(model)
}

func ParseBatchImageResultLine(line []byte, lineNumber int) (*svc_batchmedia.ParsedBatchImageResult, error) {
	return svc_batchmedia.ParseBatchImageResultLine(line, lineNumber)
}

func ProvideBatchImageWorkerRuntime(
	repo svc_batchmedia.BatchImageRepository,
	accountRepo svc_contracts.AccountRepository,
	queue svc_batchmedia.BatchImageQueue,
	billingRepo svc_contracts.UsageBillingRepository,
	usageLogRepo svc_contracts.UsageLogRepository,
	pricing *svc_batchmedia.BatchImageModelPricingResolver,
	authCache svc_contracts.APIKeyAuthCacheInvalidator,
	cfg *config.Config,
) *svc_batchmedia.BatchImageWorkerRuntime {
	return svc_batchmedia.ProvideBatchImageWorkerRuntime(repo, accountRepo, queue, billingRepo, usageLogRepo, pricing, authCache, cfg)
}

func PublicBatchImageStatus(status string) string {
	return svc_batchmedia.PublicBatchImageStatus(status)
}

type BatchImageAccountLookup = svc_batchmedia.BatchImageAccountLookup

type BatchImageAccountRepositoryResolver = svc_batchmedia.BatchImageAccountRepositoryResolver

type BatchImageAccountResolver = svc_batchmedia.BatchImageAccountResolver

type BatchImageAccountSelectionRepository = svc_batchmedia.BatchImageAccountSelectionRepository

type BatchImageBalanceHoldCommand = svc_batchmedia.BatchImageBalanceHoldCommand

type BatchImageBillingRecoveryService = svc_batchmedia.BatchImageBillingRecoveryService

type BatchImageCleanupRunResult = svc_batchmedia.BatchImageCleanupRunResult

type BatchImageCleanupService = svc_batchmedia.BatchImageCleanupService

type BatchImageContentStream = svc_batchmedia.BatchImageContentStream

type BatchImageCounts = svc_batchmedia.BatchImageCounts

type BatchImageDownloadLimiter = svc_batchmedia.BatchImageDownloadLimiter

type BatchImageDownloadPermit = svc_batchmedia.BatchImageDownloadPermit

type BatchImageDownloadService = svc_batchmedia.BatchImageDownloadService

type BatchImageEvent = svc_batchmedia.BatchImageEvent

type BatchImageGroupPricingRepository = svc_batchmedia.BatchImageGroupPricingRepository

type BatchImageIndexResult = svc_batchmedia.BatchImageIndexResult

type BatchImageInlineImage = svc_batchmedia.BatchImageInlineImage

type BatchImageInput = svc_batchmedia.BatchImageInput

type BatchImageInputItem = svc_batchmedia.BatchImageInputItem

type BatchImageItem = svc_batchmedia.BatchImageItem

type BatchImageItemFilter = svc_batchmedia.BatchImageItemFilter

type BatchImageItemsQuery = svc_batchmedia.BatchImageItemsQuery

type BatchImageJob = svc_batchmedia.BatchImageJob

type BatchImageJobFilter = svc_batchmedia.BatchImageJobFilter

type BatchImageJobLock = svc_batchmedia.BatchImageJobLock

type BatchImageJobLockRefresher = svc_batchmedia.BatchImageJobLockRefresher

type BatchImageJobsQuery = svc_batchmedia.BatchImageJobsQuery

type BatchImageLineImages = svc_batchmedia.BatchImageLineImages

type BatchImageModelPricingResolver = svc_batchmedia.BatchImageModelPricingResolver

type BatchImageOwner = svc_batchmedia.BatchImageOwner

type BatchImagePipelineProcessor = svc_batchmedia.BatchImagePipelineProcessor

type BatchImagePricingResolver = svc_batchmedia.BatchImagePricingResolver

type BatchImagePricingSnapshot = svc_batchmedia.BatchImagePricingSnapshot

type BatchImageProcessResult = svc_batchmedia.BatchImageProcessResult

type BatchImageProcessor = svc_batchmedia.BatchImageProcessor

type BatchImageProvider = svc_batchmedia.BatchImageProvider

type BatchImageProviderProcessor = svc_batchmedia.BatchImageProviderProcessor

type BatchImageProviderRegistry = svc_batchmedia.BatchImageProviderRegistry

type BatchImagePublicBatch = svc_batchmedia.BatchImagePublicBatch

type BatchImagePublicError = svc_batchmedia.BatchImagePublicError

type BatchImagePublicItem = svc_batchmedia.BatchImagePublicItem

type BatchImagePublicItemsResponse = svc_batchmedia.BatchImagePublicItemsResponse

type BatchImagePublicListResponse = svc_batchmedia.BatchImagePublicListResponse

type BatchImagePublicModel = svc_batchmedia.BatchImagePublicModel

type BatchImagePublicModelsResponse = svc_batchmedia.BatchImagePublicModelsResponse

type BatchImagePublicService = svc_batchmedia.BatchImagePublicService

type BatchImageQueue = svc_batchmedia.BatchImageQueue

type BatchImageReference = svc_batchmedia.BatchImageReference

type BatchImageReferenceInput = svc_batchmedia.BatchImageReferenceInput

type BatchImageRepository = svc_batchmedia.BatchImageRepository

type BatchImageResultIndexer = svc_batchmedia.BatchImageResultIndexer

type BatchImageService = svc_batchmedia.BatchImageService

type BatchImageSettlementResult = svc_batchmedia.BatchImageSettlementResult

type BatchImageSettlementService = svc_batchmedia.BatchImageSettlementService

type BatchImageSubmitItem = svc_batchmedia.BatchImageSubmitItem

type BatchImageSubmitRequest = svc_batchmedia.BatchImageSubmitRequest

type BatchImageTransitionOptions = svc_batchmedia.BatchImageTransitionOptions

type BatchImageUserGroupRateRepository = svc_batchmedia.BatchImageUserGroupRateRepository

type BatchImageWorker = svc_batchmedia.BatchImageWorker

type BatchImageWorkerOptions = svc_batchmedia.BatchImageWorkerOptions

type BatchImageWorkerRuntime = svc_batchmedia.BatchImageWorkerRuntime

type BatchImageZipOptions = svc_batchmedia.BatchImageZipOptions

type BatchImageZipResult = svc_batchmedia.BatchImageZipResult

type BatchProviderInternalState = svc_batchmedia.BatchProviderInternalState

type BatchProviderJob = svc_batchmedia.BatchProviderJob

type BatchProviderStatus = svc_batchmedia.BatchProviderStatus

type CleanupTarget = svc_batchmedia.CleanupTarget

type CreateBatchImageItemParams = svc_batchmedia.CreateBatchImageItemParams

type CreateBatchImageJobParams = svc_batchmedia.CreateBatchImageJobParams

type GeminiAPIBatchImageProvider = svc_batchmedia.GeminiAPIBatchImageProvider

type GeminiAPIError = svc_batchmedia.GeminiAPIError

type GeminiBatchClient = svc_batchmedia.GeminiBatchClient

type GeminiBatchDest = svc_batchmedia.GeminiBatchDest

type GeminiBatchError = svc_batchmedia.GeminiBatchError

type GeminiBatchHTTPClient = svc_batchmedia.GeminiBatchHTTPClient

type GeminiBatchJob = svc_batchmedia.GeminiBatchJob

type GeminiBatchResponse = svc_batchmedia.GeminiBatchResponse

type GeminiUploadedFile = svc_batchmedia.GeminiUploadedFile

type MarkBatchImageJobSettledParams = svc_batchmedia.MarkBatchImageJobSettledParams

type ParsedBatchImageResult = svc_batchmedia.ParsedBatchImageResult

type ReservedBatchImageJob = svc_batchmedia.ReservedBatchImageJob

type UpdateBatchImageJobProviderSubmitParams = svc_batchmedia.UpdateBatchImageJobProviderSubmitParams

type VertexAPIError = svc_batchmedia.VertexAPIError

type VertexBatchClient = svc_batchmedia.VertexBatchClient

type VertexBatchGCSDestination = svc_batchmedia.VertexBatchGCSDestination

type VertexBatchGCSSource = svc_batchmedia.VertexBatchGCSSource

type VertexBatchHTTPClient = svc_batchmedia.VertexBatchHTTPClient

type VertexBatchImageProvider = svc_batchmedia.VertexBatchImageProvider

type VertexBatchImageProviderOptions = svc_batchmedia.VertexBatchImageProviderOptions

type VertexBatchInputConfig = svc_batchmedia.VertexBatchInputConfig

type VertexBatchInstanceConfig = svc_batchmedia.VertexBatchInstanceConfig

type VertexBatchJobError = svc_batchmedia.VertexBatchJobError

type VertexBatchObjectStore = svc_batchmedia.VertexBatchObjectStore

type VertexBatchOutputConfig = svc_batchmedia.VertexBatchOutputConfig

type VertexBatchPredictionJob = svc_batchmedia.VertexBatchPredictionJob

type VertexCreateBatchPredictionJobRequest = svc_batchmedia.VertexCreateBatchPredictionJobRequest

type VertexGCSObjectStore = svc_batchmedia.VertexGCSObjectStore

var ErrBatchImageAlreadyQueued = svc_batchmedia.ErrBatchImageAlreadyQueued

var ErrBatchImageAlreadySettled = svc_batchmedia.ErrBatchImageAlreadySettled

var ErrBatchImageBillingHoldFailed = svc_batchmedia.ErrBatchImageBillingHoldFailed

var ErrBatchImageCancelFailed = svc_batchmedia.ErrBatchImageCancelFailed

var ErrBatchImageCleanupFailed = svc_batchmedia.ErrBatchImageCleanupFailed

var ErrBatchImageCleanupUnsafePath = svc_batchmedia.ErrBatchImageCleanupUnsafePath

var ErrBatchImageDisabled = svc_batchmedia.ErrBatchImageDisabled

var ErrBatchImageDownloadFailed = svc_batchmedia.ErrBatchImageDownloadFailed

var ErrBatchImageDownloadLimited = svc_batchmedia.ErrBatchImageDownloadLimited

var ErrBatchImageDownloadTooLarge = svc_batchmedia.ErrBatchImageDownloadTooLarge

var ErrBatchImageDuplicateCustomID = svc_batchmedia.ErrBatchImageDuplicateCustomID

var ErrBatchImageDuplicateCustomIDInRequest = svc_batchmedia.ErrBatchImageDuplicateCustomIDInRequest

var ErrBatchImageGroupDisabled = svc_batchmedia.ErrBatchImageGroupDisabled

var ErrBatchImageIdempotencyConflict = svc_batchmedia.ErrBatchImageIdempotencyConflict

var ErrBatchImageIndexNoResultLines = svc_batchmedia.ErrBatchImageIndexNoResultLines

var ErrBatchImageIndexOutputMissing = svc_batchmedia.ErrBatchImageIndexOutputMissing

var ErrBatchImageIndexParseFailed = svc_batchmedia.ErrBatchImageIndexParseFailed

var ErrBatchImageIndexStateConflict = svc_batchmedia.ErrBatchImageIndexStateConflict

var ErrBatchImageInsufficientBalance = svc_batchmedia.ErrBatchImageInsufficientBalance

var ErrBatchImageInvalidItems = svc_batchmedia.ErrBatchImageInvalidItems

var ErrBatchImageInvalidModel = svc_batchmedia.ErrBatchImageInvalidModel

var ErrBatchImageInvalidProvider = svc_batchmedia.ErrBatchImageInvalidProvider

var ErrBatchImageInvalidReferenceImage = svc_batchmedia.ErrBatchImageInvalidReferenceImage

var ErrBatchImageInvalidTransition = svc_batchmedia.ErrBatchImageInvalidTransition

var ErrBatchImageItemExists = svc_batchmedia.ErrBatchImageItemExists

var ErrBatchImageItemFailed = svc_batchmedia.ErrBatchImageItemFailed

var ErrBatchImageItemImageIndexOutOfRange = svc_batchmedia.ErrBatchImageItemImageIndexOutOfRange

var ErrBatchImageItemNotFound = svc_batchmedia.ErrBatchImageItemNotFound

var ErrBatchImageJobExists = svc_batchmedia.ErrBatchImageJobExists

var ErrBatchImageJobNotFound = svc_batchmedia.ErrBatchImageJobNotFound

var ErrBatchImageLockNotAcquired = svc_batchmedia.ErrBatchImageLockNotAcquired

var ErrBatchImageMissingAccountID = svc_batchmedia.ErrBatchImageMissingAccountID

var ErrBatchImageMissingProviderJobName = svc_batchmedia.ErrBatchImageMissingProviderJobName

var ErrBatchImageNoAccountAvailable = svc_batchmedia.ErrBatchImageNoAccountAvailable

var ErrBatchImageNotReady = svc_batchmedia.ErrBatchImageNotReady

var ErrBatchImageOutputDeleteNotReady = svc_batchmedia.ErrBatchImageOutputDeleteNotReady

var ErrBatchImageOutputDeleted = svc_batchmedia.ErrBatchImageOutputDeleted

var ErrBatchImagePromptTooLong = svc_batchmedia.ErrBatchImagePromptTooLong

var ErrBatchImageProviderCleanupFailed = svc_batchmedia.ErrBatchImageProviderCleanupFailed

var ErrBatchImageProviderInlineResultUnsupported = svc_batchmedia.ErrBatchImageProviderInlineResultUnsupported

var ErrBatchImageProviderInvalidInput = svc_batchmedia.ErrBatchImageProviderInvalidInput

var ErrBatchImageProviderMissingAPIKey = svc_batchmedia.ErrBatchImageProviderMissingAPIKey

var ErrBatchImageProviderMissingJobName = svc_batchmedia.ErrBatchImageProviderMissingJobName

var ErrBatchImageProviderMissingResultRef = svc_batchmedia.ErrBatchImageProviderMissingResultRef

var ErrBatchImageProviderMissingServiceAccount = svc_batchmedia.ErrBatchImageProviderMissingServiceAccount

var ErrBatchImageProviderSubmitFailed = svc_batchmedia.ErrBatchImageProviderSubmitFailed

var ErrBatchImageProviderUnsafeCleanupPath = svc_batchmedia.ErrBatchImageProviderUnsafeCleanupPath

var ErrBatchImageProviderUnsupportedAccount = svc_batchmedia.ErrBatchImageProviderUnsupportedAccount

var ErrBatchImageQueueEmpty = svc_batchmedia.ErrBatchImageQueueEmpty

var ErrBatchImageQueueFailed = svc_batchmedia.ErrBatchImageQueueFailed

var ErrBatchImageRecordDeleteNotReady = svc_batchmedia.ErrBatchImageRecordDeleteNotReady

var ErrBatchImageReferenceImagesTooLarge = svc_batchmedia.ErrBatchImageReferenceImagesTooLarge

var ErrBatchImageResultMissing = svc_batchmedia.ErrBatchImageResultMissing

var ErrBatchImageSettlementBillingFailed = svc_batchmedia.ErrBatchImageSettlementBillingFailed

var ErrBatchImageSettlementCostExceedsHold = svc_batchmedia.ErrBatchImageSettlementCostExceedsHold

var ErrBatchImageSettlementInvalidCounts = svc_batchmedia.ErrBatchImageSettlementInvalidCounts

var ErrBatchImageSettlementInvalidStatus = svc_batchmedia.ErrBatchImageSettlementInvalidStatus

var ErrBatchImageSettlementManifestConflict = svc_batchmedia.ErrBatchImageSettlementManifestConflict

var ErrBatchImageSettlementMissingAPIKeyID = svc_batchmedia.ErrBatchImageSettlementMissingAPIKeyID

var ErrBatchImageSettlementMissingAccountID = svc_batchmedia.ErrBatchImageSettlementMissingAccountID

var ErrBatchImageSettlementPricingMissing = svc_batchmedia.ErrBatchImageSettlementPricingMissing

var ErrBatchImageTooManyOutputImages = svc_batchmedia.ErrBatchImageTooManyOutputImages

var ErrBatchImageTooManyReferenceImages = svc_batchmedia.ErrBatchImageTooManyReferenceImages

var ErrBatchImageUnsupportedProvider = svc_batchmedia.ErrBatchImageUnsupportedProvider

var ErrBatchImageVertexGCSBucketMissing = svc_batchmedia.ErrBatchImageVertexGCSBucketMissing

var ErrBatchImageZipTooManyItems = svc_batchmedia.ErrBatchImageZipTooManyItems

var ErrInvalidBatchImageQueuePayload = svc_batchmedia.ErrInvalidBatchImageQueuePayload

var ErrUnsupportedCleanupTarget = svc_batchmedia.ErrUnsupportedCleanupTarget

var ErrUsageBillingRequestConflict = svc_batchmedia.ErrUsageBillingRequestConflict
