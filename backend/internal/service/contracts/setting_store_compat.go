package contracts

import (
	settingstore "github.com/Wei-Shaw/sub2api/internal/service/settingstore"
)

var ErrSettingNotFound = settingstore.ErrSettingNotFound

type SettingRepository = settingstore.SettingRepository

const SettingKeySiteName = settingstore.SettingKeySiteName
