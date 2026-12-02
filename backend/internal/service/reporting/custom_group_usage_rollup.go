package reporting

import (
	context "context"
	appTimezone "github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	time "time"
)

// GroupUsageRollupRepository 是分组日汇总的可选持久化能力。
type GroupUsageRollupRepository interface {
	SyncGroupUsageRollups(ctx context.Context, todayStart time.Time) error
}

// GroupUsageTodayStart 返回指定时刻在服务端配置时区内的自然日 UTC 起点。
func GroupUsageTodayStart(at time.Time) time.Time {
	return appTimezone.StartOfDay(at).UTC()
}
