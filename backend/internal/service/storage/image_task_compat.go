package storage

import (
	http "net/http"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	imagetasks "github.com/Wei-Shaw/sub2api/internal/service/imagetasks"
)

const defaultImageMaxDownloadBytes = imagetasks.DefaultImageMaxDownloadBytes

type ImageStorage = imagetasks.ImageStorage

func NewImageResultUploader(storage ImageStorage, prefix string, maxDownloadBytes int64, httpClient *http.Client) *svc_contracts.ImageResultUploader {
	return imagetasks.NewImageResultUploader(storage, prefix, maxDownloadBytes, httpClient)
}
