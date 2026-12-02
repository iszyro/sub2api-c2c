package gateway

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	imagetasks "github.com/Wei-Shaw/sub2api/internal/service/imagetasks"
	time "time"
)

func detectedImageContentType(data []byte) string { return imagetasks.DetectedImageContentType(data) }

const ImageTaskStatusProcessing = imagetasks.ImageTaskStatusProcessing

const ImageTaskStatusCompleted = imagetasks.ImageTaskStatusCompleted

const ImageTaskStatusFailed = imagetasks.ImageTaskStatusFailed

const DefaultImageTaskTTL = imagetasks.DefaultImageTaskTTL

const DefaultImageTaskExecutionTimeout = imagetasks.DefaultImageTaskExecutionTimeout

var ErrImageTaskNotFound = imagetasks.ErrImageTaskNotFound

var ErrImageTaskForbidden = imagetasks.ErrImageTaskForbidden

var ErrImageTaskUnavailable = imagetasks.ErrImageTaskUnavailable

type ImageTaskRecord = imagetasks.ImageTaskRecord

type ImageTask = imagetasks.ImageTask

type ImageTaskOwner = imagetasks.ImageTaskOwner

type ImageTaskStore = imagetasks.ImageTaskStore

type ImageTaskService = imagetasks.ImageTaskService

func NewImageTaskService(store ImageTaskStore) *ImageTaskService {
	return imagetasks.NewImageTaskService(store)
}

func NewImageTaskServiceWithOptions(store ImageTaskStore, ttl, executionTimeout time.Duration) *ImageTaskService {
	return imagetasks.NewImageTaskServiceWithOptions(store, ttl, executionTimeout)
}

func NewImageTaskServiceWithUploader(store ImageTaskStore, uploader *svc_contracts.ImageResultUploader, ttl, executionTimeout time.Duration) *ImageTaskService {
	return imagetasks.NewImageTaskServiceWithUploader(store, uploader, ttl, executionTimeout)
}

func NewImageTaskServiceWithResolver(store ImageTaskStore, resolve svc_contracts.ImageStorageResolver, ttl, executionTimeout time.Duration) *ImageTaskService {
	return imagetasks.NewImageTaskServiceWithResolver(store, resolve, ttl, executionTimeout)
}
