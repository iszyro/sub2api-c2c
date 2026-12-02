package account

import (
	"time"
)

const (
	OllamaCloudUsageSessionExtraKey     = "ollama_cloud_usage_session"
	OllamaCloudUsageAutoRefreshExtraKey = "ollama_cloud_usage_auto_refresh"
	OllamaCloudUsageSnapshotExtraKey    = "ollama_cloud_usage_snapshot"

	// OllamaCloudUsageMinFetchInterval is the hard floor between two successful
	// fetches of the same group, mirroring the floor nextOllamaCloudUsageDelay
	// applies to next_refresh_at. Activity may bring a refresh forward to this
	// bound but never past it. Exported so the repository can apply the same
	// floor inside the SQL due filter.

	// TempUnschedState 临时不可调度状态

	// 解除时间（Unix 时间戳）
	// 触发时间（Unix 时间戳）
	// 触发的错误码
	// 匹配的关键词
	// 触发的规则索引

	OllamaCloudUsageMinFetchInterval = OllamaCloudUsageMinIntervalMinutes *

		// 错误消息

		time.Minute

	OllamaCloudUsageSettingsURL = "https://ollama.com/settings"

	// 本次触发累计命中次数

	OllamaCloudUsageDefaultIntervalMinutes = 60
	OllamaCloudUsageMinIntervalMinutes     = 15
	OllamaCloudUsageMaxIntervalMinutes     =

	// 触发阈值

	24 * 60
	OllamaCloudUsageDefaultDebounceMinutes =

	// 计数窗口（分钟）

	1
	OllamaCloudUsageMinDebounceMinutes = 1
	OllamaCloudUsageMaxDebounceMinutes = 60
	OllamaCloudUsageCycleInterval      =

	// 隔离粒度：account / model

	time.Minute
	OllamaCloudUsageManualRefreshInterval = 30 * time.Second

	// 模型级时被冷却的模型键

	OllamaCloudUsageRequestTimeout  = 15 * time.Second
	OllamaCloudUsageMaxBodyBytes    = 512 * 1024
	OllamaCloudUsageMaxSessionBytes = 16 * 1024
	OllamaCloudUsageMaxPerCycle     = 20
	OllamaCloudUsageConcurrency     = 4
	OllamaCloudUsageMaxDelay        = 24 * time.Hour
	OllamaCloudUsageLeaderLockKey   = "ollama:cloud:usage:leader"
	OllamaCloudUsageLeaderLockTTL   = 2 * time.Minute
)

type TempUnschedState struct {
	UntilUnix            int64  `json:"until_unix"`
	TriggeredAtUnix      int64  `json:"triggered_at_unix"`
	StatusCode           int    `json:"status_code"`
	MatchedKeyword       string `json:"matched_keyword"`
	RuleIndex            int    `json:"rule_index"`
	ErrorMessage         string `json:"error_message"`
	TriggerCount         int64  `json:"trigger_count,omitempty"`
	TriggerThreshold     int    `json:"trigger_threshold,omitempty"`
	TriggerWindowMinutes int    `json:"trigger_window_minutes,omitempty"`
	Scope                string `json:"scope,omitempty"`
	Model                string `json:"model,omitempty"`
}
