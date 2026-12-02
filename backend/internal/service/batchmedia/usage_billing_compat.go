package batchmedia

import (
	billingcommand "github.com/Wei-Shaw/sub2api/internal/service/billingcommand"
)

var ErrUsageBillingRequestConflict = billingcommand.ErrUsageBillingRequestConflict

type BatchImageBalanceHoldCommand = billingcommand.BatchImageBalanceHoldCommand
