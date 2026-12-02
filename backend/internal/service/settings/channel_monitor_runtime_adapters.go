package settings

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	monitor "github.com/Wei-Shaw/sub2api/internal/service/monitor"
)

func NewChannelMonitorRunner(svc *svc_contracts.ChannelMonitorService, settings *SettingService) *ChannelMonitorRunner {
	var runtime monitor.RuntimeReader
	if settings != nil {
		runtime = settings
	}
	return monitor.NewChannelMonitorRunner(svc, runtime)
}
