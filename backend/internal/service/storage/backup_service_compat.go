package storage

import (
	backup "github.com/Wei-Shaw/sub2api/internal/service/backup"
)

var ErrSecretEncryptionKeyNotConfigured = backup.ErrSecretEncryptionKeyNotConfigured

type BackupS3Config = backup.BackupS3Config
