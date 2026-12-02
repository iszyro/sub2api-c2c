package gateway

import (
	accountprovider "github.com/Wei-Shaw/sub2api/internal/service/account"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// scheduleOllamaCloudUsageActivity records that an Ollama Cloud API-key account
// actually attempted an upstream model request (including 429/5xx/transport errors).
// Local auth/validation failures must not call this. DeferredService dedupes writes.
func ScheduleOllamaCloudUsageActivity(deferred *svc_contracts.DeferredService, account *svc_contracts.Account) {
	if deferred == nil || account == nil || !svc_contracts.IsOllamaCloudUsageAccount(account) {
		return
	}
	deferred.ScheduleLastUsedUpdate(account.ID)
}

// isOllamaCloudUsagePlatform 收敛 Ollama Cloud 用量窗口的平台白名单。官方
// ollama.com base_url 除官方两平台外，也允许挂在经 OpenAI 网关转发的国产
// OpenAI 兼容平台下（用户把 Ollama Cloud key 挂在 kimi/zhipu/deepseek 分组
// 里跑托管的 glm/kimi/deepseek 模型）。repository 侧 SQL 白名单
// （ollamaCloudUsagePlatformsSQL）是本列表的镜像，两侧必须同步修改。
func isOllamaCloudUsagePlatform(platform string) bool {
	return accountprovider.IsOllamaCloudUsagePlatform(platform)
}
