package orchestration

import (
	fmt "fmt"

	time "time"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	collection "github.com/zeromicro/go-zero/core/collection"
)

var NewTimingWheel = collection.NewTimingWheel

// NewTimingWheelService creates a new TimingWheelService instance
func NewTimingWheelService() (*svc_contracts.TimingWheelService, error) {
	// 1 second tick, 3600 slots = supports up to 1 hour delay
	// execute function: runs func() type tasks
	tw, err := NewTimingWheel(1*time.Second, 3600, func(key, value any) {
		if fn, ok := value.(func()); ok {
			fn()
		}
	})
	if err != nil {
		return nil, fmt.Errorf("创建 timing wheel 失败: %w", err)
	}
	return &svc_contracts.TimingWheelService{Tw: tw}, nil
}
