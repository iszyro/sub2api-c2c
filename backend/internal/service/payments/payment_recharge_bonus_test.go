//go:build unit

package payments_test

import (
	context "context"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	payment "github.com/Wei-Shaw/sub2api/internal/payment"
	svc_payments "github.com/Wei-Shaw/sub2api/internal/service/payments"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestUpdatePaymentConfigRechargeBonus(t *testing.T) {
	ctx := context.Background()

	t.Run("persists normalized tiers and trimmed notice", func(t *testing.T) {
		repo := &paymentConfigSettingRepoStub{values: map[string]string{}}
		svc := svc_payments.NewPaymentConfigService(nil, repo, nil)
		tiers := []svc_payments.RechargeBonusTier{{MinAmount: 500, BonusPercent: 30}, {MinAmount: 100, BonusPercent: 20}}
		notice := "  活动文案  "
		require.NoError(t, svc.UpdatePaymentConfig(ctx, svc_payments.UpdatePaymentConfigRequest{
			RechargeBonusTiers:  &tiers,
			RechargeBonusNotice: &notice,
		}))
		require.Equal(t, `[{"min_amount":100,"bonus_percent":20},{"min_amount":500,"bonus_percent":30}]`, repo.updates[svc_payments.SettingRechargeBonusTiers])
		require.Equal(t, "活动文案", repo.updates[svc_payments.SettingRechargeBonusNotice])

		cfg, err := svc.GetPaymentConfig(ctx)
		require.NoError(t, err)
		require.Equal(t, []svc_payments.RechargeBonusTier{{MinAmount: 100, BonusPercent: 20}, {MinAmount: 500, BonusPercent: 30}}, cfg.RechargeBonusTiers)
	})

	t.Run("empty tiers clears setting and omitted fields are untouched", func(t *testing.T) {
		repo := &paymentConfigSettingRepoStub{values: map[string]string{
			svc_payments.SettingRechargeBonusTiers:  `[{"min_amount":100,"bonus_percent":20}]`,
			svc_payments.SettingRechargeBonusNotice: "keep me",
		}}
		svc := svc_payments.NewPaymentConfigService(nil, repo, nil)
		empty := []svc_payments.RechargeBonusTier{}
		require.NoError(t, svc.UpdatePaymentConfig(ctx, svc_payments.UpdatePaymentConfigRequest{RechargeBonusTiers: &empty}))
		value, ok := repo.updates[svc_payments.SettingRechargeBonusTiers]
		require.True(t, ok)
		require.Equal(t, "", value)
		_, touched := repo.updates[svc_payments.SettingRechargeBonusNotice]
		require.False(t, touched)
		require.Equal(t, "keep me", repo.values[svc_payments.SettingRechargeBonusNotice])
	})

	t.Run("rejects invalid tiers", func(t *testing.T) {
		repo := &paymentConfigSettingRepoStub{values: map[string]string{}}
		svc := svc_payments.NewPaymentConfigService(nil, repo, nil)
		bad := []svc_payments.RechargeBonusTier{{MinAmount: 100, BonusPercent: 20}, {MinAmount: 100, BonusPercent: 30}}
		err := svc.UpdatePaymentConfig(ctx, svc_payments.UpdatePaymentConfigRequest{RechargeBonusTiers: &bad})
		require.Error(t, err)
		require.Nil(t, repo.updates)
	})
}

func TestAffiliateRebateBaseAmountExcludesRechargeBonus(t *testing.T) {
	require.Equal(t, 100.0, svc_payments.AffiliateRebateBaseAmount(&dbent.PaymentOrder{
		OrderType: payment.OrderTypeBalance, Amount: 130, BonusAmount: 30,
	}))
	require.Equal(t, 130.0, svc_payments.AffiliateRebateBaseAmount(&dbent.PaymentOrder{
		OrderType: payment.OrderTypeBalance, Amount: 130,
	}))

	require.Equal(t, 50.0, svc_payments.AffiliateRebateBaseAmount(&dbent.PaymentOrder{
		OrderType: payment.OrderTypeSubscription, Amount: 50, BonusAmount: 30,
	}))

	require.Equal(t, 0.0, svc_payments.AffiliateRebateBaseAmount(&dbent.PaymentOrder{
		OrderType: payment.OrderTypeBalance, Amount: 10, BonusAmount: 30,
	}))
}

func TestUpdatePaymentConfigRechargeBonusMode(t *testing.T) {
	ctx := context.Background()

	t.Run("persists discount mode with valid tiers", func(t *testing.T) {
		repo := &paymentConfigSettingRepoStub{values: map[string]string{}}
		svc := svc_payments.NewPaymentConfigService(nil, repo, nil)
		mode := "discount"
		tiers := []svc_payments.RechargeBonusTier{{MinAmount: 100, BonusPercent: 20}}
		require.NoError(t, svc.UpdatePaymentConfig(ctx, svc_payments.UpdatePaymentConfigRequest{RechargeBonusTiers: &tiers, RechargeBonusMode: &mode}))
		require.Equal(t, "discount", repo.updates[svc_payments.SettingRechargeBonusMode])
		cfg, err := svc.GetPaymentConfig(ctx)
		require.NoError(t, err)
		require.Equal(t, svc_payments.RechargeBonusModeDiscount, cfg.RechargeBonusMode)
	})

	t.Run("rejects unknown mode", func(t *testing.T) {
		repo := &paymentConfigSettingRepoStub{values: map[string]string{}}
		svc := svc_payments.NewPaymentConfigService(nil, repo, nil)
		mode := "cashback"
		require.Error(t, svc.UpdatePaymentConfig(ctx, svc_payments.UpdatePaymentConfigRequest{RechargeBonusMode: &mode}))
		require.Nil(t, repo.updates)
	})

	t.Run("switching to discount with stored tiers at 100 percent is rejected", func(t *testing.T) {
		repo := &paymentConfigSettingRepoStub{values: map[string]string{
			svc_payments.SettingRechargeBonusTiers: `[{"min_amount":100,"bonus_percent":100}]`,
		}}
		svc := svc_payments.NewPaymentConfigService(nil, repo, nil)
		mode := "discount"
		require.Error(t, svc.UpdatePaymentConfig(ctx, svc_payments.UpdatePaymentConfigRequest{RechargeBonusMode: &mode}))
		require.Nil(t, repo.updates)
	})

	t.Run("saving tiers at 100 percent while stored mode is discount is rejected", func(t *testing.T) {
		repo := &paymentConfigSettingRepoStub{values: map[string]string{svc_payments.SettingRechargeBonusMode: "discount"}}
		svc := svc_payments.NewPaymentConfigService(nil, repo, nil)
		tiers := []svc_payments.RechargeBonusTier{{MinAmount: 100, BonusPercent: 100}}
		require.Error(t, svc.UpdatePaymentConfig(ctx, svc_payments.UpdatePaymentConfigRequest{RechargeBonusTiers: &tiers}))
		require.Nil(t, repo.updates)

		repo.values[svc_payments.SettingRechargeBonusMode] = "bonus"
		require.NoError(t, svc.UpdatePaymentConfig(ctx, svc_payments.UpdatePaymentConfigRequest{RechargeBonusTiers: &tiers}))
	})
}
