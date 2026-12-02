//go:build unit

package paymentconfig

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeRechargeBonusTiers(t *testing.T) {
	t.Run("sorts ascending by min amount", func(t *testing.T) {
		out, err := NormalizeRechargeBonusTiers([]RechargeBonusTier{
			{MinAmount: 1000, BonusPercent: 35},
			{MinAmount: 100, BonusPercent: 20},
			{MinAmount: 500, BonusPercent: 30},
		})
		require.NoError(t, err)
		require.Equal(t, []RechargeBonusTier{
			{MinAmount: 100, BonusPercent: 20},
			{MinAmount: 500, BonusPercent: 30},
			{MinAmount: 1000, BonusPercent: 35},
		}, out)
	})

	t.Run("empty input yields empty non-nil slice", func(t *testing.T) {
		out, err := NormalizeRechargeBonusTiers(nil)
		require.NoError(t, err)
		require.NotNil(t, out)
		require.Len(t, out, 0)
	})

	t.Run("allows zero threshold and zero percent", func(t *testing.T) {
		out, err := NormalizeRechargeBonusTiers([]RechargeBonusTier{{MinAmount: 0, BonusPercent: 0}})
		require.NoError(t, err)
		require.Len(t, out, 1)
	})

	t.Run("rejects invalid values", func(t *testing.T) {
		cases := map[string][]RechargeBonusTier{
			"negative min":        {{MinAmount: -1, BonusPercent: 10}},
			"min three decimals":  {{MinAmount: 100.123, BonusPercent: 10}},
			"negative percent":    {{MinAmount: 100, BonusPercent: -5}},
			"percent over limit":  {{MinAmount: 100, BonusPercent: 1000.01}},
			"percent 3 decimals":  {{MinAmount: 100, BonusPercent: 12.345}},
			"duplicate min":       {{MinAmount: 100, BonusPercent: 10}, {MinAmount: 100, BonusPercent: 20}},
			"duplicate min 2 dec": {{MinAmount: 100, BonusPercent: 10}, {MinAmount: 100.00, BonusPercent: 20}},
		}
		for name, tiers := range cases {
			_, err := NormalizeRechargeBonusTiers(tiers)
			require.Error(t, err, name)
		}
	})

	t.Run("rejects too many tiers", func(t *testing.T) {
		tiers := make([]RechargeBonusTier, 0, maxRechargeBonusTiers+1)
		for i := 0; i <= maxRechargeBonusTiers; i++ {
			tiers = append(tiers, RechargeBonusTier{MinAmount: float64(i + 1), BonusPercent: 1})
		}
		_, err := NormalizeRechargeBonusTiers(tiers)
		require.Error(t, err)
	})
}

func TestParseRechargeBonusTiers(t *testing.T) {
	t.Run("empty or invalid json yields empty slice", func(t *testing.T) {
		require.NotNil(t, parseRechargeBonusTiers(""))
		require.Len(t, parseRechargeBonusTiers(""), 0)
		require.Len(t, parseRechargeBonusTiers("not json"), 0)
	})

	t.Run("drops invalid entries keeps first duplicate and sorts", func(t *testing.T) {
		raw := `[{"min_amount":500,"bonus_percent":30},{"min_amount":-1,"bonus_percent":5},` +
			`{"min_amount":100,"bonus_percent":20},{"min_amount":100,"bonus_percent":99},` +
			`{"min_amount":50,"bonus_percent":5000}]`
		out := parseRechargeBonusTiers(raw)
		require.Equal(t, []RechargeBonusTier{
			{MinAmount: 100, BonusPercent: 20},
			{MinAmount: 500, BonusPercent: 30},
		}, out)
	})

	t.Run("round trips encode", func(t *testing.T) {
		tiers := []RechargeBonusTier{{MinAmount: 100, BonusPercent: 20}, {MinAmount: 500, BonusPercent: 30}}
		encoded, err := encodeRechargeBonusTiers(tiers)
		require.NoError(t, err)
		require.Equal(t, tiers, parseRechargeBonusTiers(encoded))

		empty, err := encodeRechargeBonusTiers(nil)
		require.NoError(t, err)
		require.Equal(t, "", empty)
	})
}

func TestMatchRechargeBonusTier(t *testing.T) {
	tiers := []RechargeBonusTier{
		{MinAmount: 100, BonusPercent: 20},
		{MinAmount: 500, BonusPercent: 30},
		{MinAmount: 1000, BonusPercent: 35},
	}
	cases := []struct {
		amount  float64
		percent float64
		ok      bool
	}{
		{amount: 0, ok: false},
		{amount: 99.99, ok: false},
		{amount: 100, percent: 20, ok: true},
		{amount: 499.99, percent: 20, ok: true},
		{amount: 500, percent: 30, ok: true},
		{amount: 1000, percent: 35, ok: true},
		{amount: 1000000, percent: 35, ok: true},
	}
	for _, tc := range cases {
		tier, ok := matchRechargeBonusTier(tiers, tc.amount)
		require.Equal(t, tc.ok, ok, "amount %v", tc.amount)
		if ok {
			require.Equal(t, tc.percent, tier.BonusPercent, "amount %v", tc.amount)
		}
	}

	t.Run("float boundary 0.1+0.2 still matches 0.3 threshold", func(t *testing.T) {
		_, ok := matchRechargeBonusTier([]RechargeBonusTier{{MinAmount: 0.3, BonusPercent: 1}}, 0.1+0.2)
		require.True(t, ok)
	})

	t.Run("no tiers never matches", func(t *testing.T) {
		_, ok := matchRechargeBonusTier(nil, 100)
		require.False(t, ok)
	})
}

func TestCalculateRechargeBonusRounding(t *testing.T) {
	require.Equal(t, 20.0, calculateRechargeBonus(100, 20))
	require.Equal(t, 120.0, addRechargeBonus(100, 20))

	require.Equal(t, 5.0, calculateRechargeBonus(33.33, 15))
	require.Zero(t, calculateRechargeBonus(100, 0))
	require.Zero(t, calculateRechargeBonus(0, 20))

	cfg := &PaymentConfig{
		BalanceRechargeMultiplier: 0.14,
		RechargeBonusTiers:        []RechargeBonusTier{{MinAmount: 100, BonusPercent: 20}, {MinAmount: 500, BonusPercent: 30}},
	}
	require.Equal(t, RechargeBonusQuote{PayBase: 1000, Credited: 182, Bonus: 42, Percent: 30}, QuoteRechargeBonus(cfg, 1000, "CNY"))

	cfg.RechargeBonusTiers = []RechargeBonusTier{{MinAmount: 10, BonusPercent: 0}}
	require.Equal(t, RechargeBonusQuote{PayBase: 50, Credited: 7}, QuoteRechargeBonus(cfg, 50, "CNY"))
}

func TestParsePaymentConfigRechargeBonus(t *testing.T) {
	svc := &PaymentConfigService{}

	t.Run("defaults", func(t *testing.T) {
		cfg := svc.parsePaymentConfig(map[string]string{})
		require.NotNil(t, cfg.RechargeBonusTiers)
		require.Len(t, cfg.RechargeBonusTiers, 0)
		require.Equal(t, "", cfg.RechargeBonusNotice)
	})

	t.Run("reads tiers and notice", func(t *testing.T) {
		cfg := svc.parsePaymentConfig(map[string]string{
			SettingRechargeBonusTiers:  `[{"min_amount":500,"bonus_percent":30},{"min_amount":100,"bonus_percent":20}]`,
			SettingRechargeBonusNotice: "**满 100 送 20%**",
		})
		require.Equal(t, []RechargeBonusTier{{MinAmount: 100, BonusPercent: 20}, {MinAmount: 500, BonusPercent: 30}}, cfg.RechargeBonusTiers)
		require.Equal(t, "**满 100 送 20%**", cfg.RechargeBonusNotice)
	})
}

func TestNormalizeRechargeBonusMode(t *testing.T) {
	for raw, want := range map[string]string{"": RechargeBonusModeBonus, "bonus": RechargeBonusModeBonus, " Discount ": RechargeBonusModeDiscount} {
		mode, ok := NormalizeRechargeBonusMode(raw)
		require.True(t, ok, raw)
		require.Equal(t, want, mode, raw)
	}
	mode, ok := NormalizeRechargeBonusMode("cashback")
	require.False(t, ok)
	require.Equal(t, RechargeBonusModeBonus, mode)
}

func TestValidateRechargeBonusTiersForMode(t *testing.T) {
	tiers := []RechargeBonusTier{{MinAmount: 100, BonusPercent: 20}, {MinAmount: 500, BonusPercent: 100}}
	require.NoError(t, ValidateRechargeBonusTiersForMode(RechargeBonusModeBonus, tiers))
	require.Error(t, ValidateRechargeBonusTiersForMode(RechargeBonusModeDiscount, tiers))
	require.NoError(t, ValidateRechargeBonusTiersForMode(RechargeBonusModeDiscount, tiers[:1]))
}

func TestQuoteRechargeBonus(t *testing.T) {
	tiers := []RechargeBonusTier{{MinAmount: 100, BonusPercent: 20}, {MinAmount: 500, BonusPercent: 50}}

	t.Run("bonus mode keeps pay base and inflates credit", func(t *testing.T) {
		cfg := &PaymentConfig{BalanceRechargeMultiplier: 1, RechargeBonusTiers: tiers, RechargeBonusMode: RechargeBonusModeBonus}
		q := QuoteRechargeBonus(cfg, 100, "USD")
		require.Equal(t, RechargeBonusQuote{PayBase: 100, Credited: 120, Bonus: 20, Percent: 20}, q)

		q = QuoteRechargeBonus(cfg, 50, "USD")
		require.Equal(t, RechargeBonusQuote{PayBase: 50, Credited: 50}, q)
	})

	t.Run("discount mode keeps credit and reduces pay base", func(t *testing.T) {
		cfg := &PaymentConfig{BalanceRechargeMultiplier: 1, RechargeBonusTiers: tiers, RechargeBonusMode: RechargeBonusModeDiscount}
		q := QuoteRechargeBonus(cfg, 500, "USD")
		require.Equal(t, RechargeBonusQuote{PayBase: 250, Credited: 500, Bonus: 250, Percent: 50}, q)

		cfg.BalanceRechargeMultiplier = 0.14
		q = QuoteRechargeBonus(cfg, 1000, "CNY")
		require.Equal(t, RechargeBonusQuote{PayBase: 500, Credited: 140, Bonus: 70, Percent: 50}, q)
		q = QuoteRechargeBonus(cfg, 200, "CNY")
		require.Equal(t, RechargeBonusQuote{PayBase: 160, Credited: 28, Bonus: 5.6, Percent: 20}, q)
	})

	t.Run("discount rounds pay base to currency precision", func(t *testing.T) {
		cfg := &PaymentConfig{BalanceRechargeMultiplier: 1, RechargeBonusTiers: []RechargeBonusTier{{MinAmount: 1, BonusPercent: 15}}, RechargeBonusMode: RechargeBonusModeDiscount}
		require.Equal(t, 85.85, QuoteRechargeBonus(cfg, 101, "USD").PayBase)
		require.Equal(t, 86.0, QuoteRechargeBonus(cfg, 101, "JPY").PayBase)
	})

	t.Run("discount percent at or above 100 is ignored fail-safe", func(t *testing.T) {
		cfg := &PaymentConfig{BalanceRechargeMultiplier: 1, RechargeBonusTiers: []RechargeBonusTier{{MinAmount: 1, BonusPercent: 100}}, RechargeBonusMode: RechargeBonusModeDiscount}
		require.Equal(t, RechargeBonusQuote{PayBase: 100, Credited: 100}, QuoteRechargeBonus(cfg, 100, "USD"))
	})

	t.Run("nil config and empty tiers yield plain conversion", func(t *testing.T) {
		require.Equal(t, RechargeBonusQuote{PayBase: 100, Credited: 100}, QuoteRechargeBonus(nil, 100, "USD"))
		require.Equal(t, RechargeBonusQuote{PayBase: 100, Credited: 14}, QuoteRechargeBonus(&PaymentConfig{BalanceRechargeMultiplier: 0.14}, 100, "CNY"))
	})
}

func TestParsePaymentConfigRechargeBonusMode(t *testing.T) {
	svc := &PaymentConfigService{}
	require.Equal(t, RechargeBonusModeBonus, svc.parsePaymentConfig(map[string]string{}).RechargeBonusMode)
	require.Equal(t, RechargeBonusModeDiscount, svc.parsePaymentConfig(map[string]string{SettingRechargeBonusMode: "discount"}).RechargeBonusMode)
	require.Equal(t, RechargeBonusModeBonus, svc.parsePaymentConfig(map[string]string{SettingRechargeBonusMode: "junk"}).RechargeBonusMode)
}
