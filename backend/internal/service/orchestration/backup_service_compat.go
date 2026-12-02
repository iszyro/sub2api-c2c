package orchestration

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	backup "github.com/Wei-Shaw/sub2api/internal/service/backup"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

const SettingKeyBackupS3Config = backup.SettingKeyBackupS3Config

var ErrBackupS3NotConfigured = backup.ErrBackupS3NotConfigured

var ErrBackupNotFound = backup.ErrBackupNotFound

var ErrBackupInProgress = backup.ErrBackupInProgress

var ErrRestoreInProgress = backup.ErrRestoreInProgress

var ErrBackupRecordsCorrupt = backup.ErrBackupRecordsCorrupt

var ErrBackupS3ConfigCorrupt = backup.ErrBackupS3ConfigCorrupt

var ErrBackupArchiveProtected = backup.ErrBackupArchiveProtected

type DBDumper = backup.DBDumper

type BackupObjectStore = backup.BackupObjectStore

type BackupObjectStoreFactory = backup.BackupObjectStoreFactory

type BackupScheduleConfig = backup.BackupScheduleConfig

type BackupRecord = backup.BackupRecord

type BackupDownloadPart = backup.BackupDownloadPart

type BackupDownloadResponse = backup.BackupDownloadResponse

func NewBackupService(
	settingRepo svc_contracts.SettingRepository,
	cfg *config.Config,
	encryptor svc_contracts.SecretEncryptor,
	storeFactory BackupObjectStoreFactory,
	dumper DBDumper,
) *svc_contracts.BackupService {
	return backup.NewBackupService(settingRepo, cfg, encryptor, storeFactory, dumper)
}

type BackupPart = backup.BackupPart

type BackupMonthlyArchiveConfig = backup.BackupMonthlyArchiveConfig

type BackupMonthlyArchive = backup.BackupMonthlyArchive
