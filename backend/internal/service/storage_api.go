// Compatibility facade for the extracted storage domain.
package service

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"

	svc_storage "github.com/Wei-Shaw/sub2api/internal/service/storage"

	http "net/http"
)

func NewImageResultUploader(storage svc_storage.ImageStorage, prefix string, maxDownloadBytes int64, httpClient *http.Client) *svc_contracts.ImageResultUploader {
	return svc_storage.NewImageResultUploader(storage, prefix, maxDownloadBytes, httpClient)
}

func NewImageStorageSettingService(
	settingRepo svc_contracts.SettingRepository,
	encryptor svc_contracts.SecretEncryptor,
	backup *svc_contracts.BackupService,
	factory svc_storage.ImageStorageFactory,
	fallback config.ImageStorageConfig,
) *svc_storage.ImageStorageSettingService {
	return svc_storage.NewImageStorageSettingService(settingRepo, encryptor, backup, factory, fallback)
}

type BackupS3Config = svc_storage.BackupS3Config

type ImageStorage = svc_storage.ImageStorage

type ImageStorageFactory = svc_storage.ImageStorageFactory

type ImageStorageSettingService = svc_storage.ImageStorageSettingService

type ImageStorageSettings = svc_storage.ImageStorageSettings

var ErrImageStorageIncomplete = svc_storage.ErrImageStorageIncomplete

var ErrSecretEncryptionKeyNotConfigured = svc_storage.ErrSecretEncryptionKeyNotConfigured
