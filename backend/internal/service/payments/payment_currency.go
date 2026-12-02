package payments

import (
	dbent "github.com/Wei-Shaw/sub2api/ent"
	payment "github.com/Wei-Shaw/sub2api/internal/payment"
)

func PaymentOrderCurrency(order *dbent.PaymentOrder) string {
	if snapshot := psOrderProviderSnapshot(order); snapshot != nil {
		if currency, err := payment.NormalizePaymentCurrency(snapshot.Currency); err == nil {
			return currency
		}
	}
	return payment.DefaultPaymentCurrency
}
