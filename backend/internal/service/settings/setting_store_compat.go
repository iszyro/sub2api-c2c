package settings

import (
	settingstore "github.com/Wei-Shaw/sub2api/internal/service/settingstore"
)

type Setting = settingstore.Setting

const SettingKeyFrontendURL = settingstore.SettingKeyFrontendURL

const SettingKeySMTPHost = settingstore.SettingKeySMTPHost

const SettingKeySMTPPort = settingstore.SettingKeySMTPPort

const SettingKeySMTPUsername = settingstore.SettingKeySMTPUsername

const SettingKeySMTPPassword = settingstore.SettingKeySMTPPassword

const SettingKeySMTPFrom = settingstore.SettingKeySMTPFrom

const SettingKeySMTPFromName = settingstore.SettingKeySMTPFromName

const SettingKeySMTPUseTLS = settingstore.SettingKeySMTPUseTLS

const SettingKeyAPIBaseURL = settingstore.SettingKeyAPIBaseURL
