package settings

import (
	paymentconfig "github.com/Wei-Shaw/sub2api/internal/service/paymentconfig"
)

const SettingPaymentEnabled = paymentconfig.SettingPaymentEnabled

const SettingBalancePayDisabled = paymentconfig.SettingBalancePayDisabled

const SettingPaymentVisibleMethodAlipaySource = paymentconfig.SettingPaymentVisibleMethodAlipaySource

const SettingPaymentVisibleMethodWxpaySource = paymentconfig.SettingPaymentVisibleMethodWxpaySource

const SettingPaymentVisibleMethodAlipayEnabled = paymentconfig.SettingPaymentVisibleMethodAlipayEnabled

const SettingPaymentVisibleMethodWxpayEnabled = paymentconfig.SettingPaymentVisibleMethodWxpayEnabled

func NormalizeVisibleMethodSource(method, source string) string {
	return paymentconfig.NormalizeVisibleMethodSource(method, source)
}

func normalizeVisibleMethodSettingSource(method, source string, enabled bool) (string, error) {
	return paymentconfig.NormalizeVisibleMethodSettingSource(method, source, enabled)
}
