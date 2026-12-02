package settings

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
)

func SettingServiceConfig(settingService *SettingService) *config.Config {
	if settingService == nil {
		return nil
	}
	return settingService.Cfg
}
