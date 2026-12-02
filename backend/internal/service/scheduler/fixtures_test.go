package scheduler

import (
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service/account"
)

type AccountBulkUpdate = account.AccountBulkUpdate

const (
	StatusActive       = domain.StatusActive
	StatusDisabled     = domain.StatusDisabled
	PlatformOpenAI     = domain.PlatformOpenAI
	PlatformKimi       = domain.PlatformKimi
	PlatformZhipu      = domain.PlatformZhipu
	PlatformDeepseek   = domain.PlatformDeepseek
	PlatformMiniMax    = domain.PlatformMiniMax
	PlatformOpenCodeGo = domain.PlatformOpenCodeGo
	PlatformGrok       = domain.PlatformGrok
)

func ptrInt64(v int64) *int64 { return &v }
