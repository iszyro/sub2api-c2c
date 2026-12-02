package reporting

import (
	billingcommand "github.com/Wei-Shaw/sub2api/internal/service/billingcommand"
)

var ErrUsageBillingRequestIDRequired = billingcommand.ErrUsageBillingRequestIDRequired

const UsageBillingMonetaryScale = billingcommand.UsageBillingMonetaryScale

func QuantizeUsageBillingAmount(v float64) float64 {
	return billingcommand.QuantizeUsageBillingAmount(v)
}

func HashUsageRequestPayload(payload []byte) string {
	return billingcommand.HashUsageRequestPayload(payload)
}

type BatchImageBalanceHoldResult = billingcommand.BatchImageBalanceHoldResult
