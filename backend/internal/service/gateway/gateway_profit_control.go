package gateway

import (
	context "context"
	ctxkey "github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	slog "log/slog"
)

// withGatewayProfitControlGate installs the gate only for explicitly marked
// token requests. This keeps media, metadata, and models-list paths outside
// the profit-control surface by construction.
func (s *GatewayService) WithGatewayProfitControlGate(ctx context.Context, groupID *int64) context.Context {
	if _, ok := InternalGatewayTokenRequestPricingAtFromContext(ctx); !ok || groupID == nil || *groupID <= 0 {
		return ctx
	}
	if existing, ok := ctx.Value(svc_contracts.OpenAIProfitControlGateCtxKey{}).(*svc_contracts.OpenAIProfitControlGate); ok && existing != nil && existing.InternalGroupID == *groupID {
		return ctx
	}

	group, err := s.resolveProfitControlGroup(ctx, *groupID)
	if err != nil {
		slog.Warn("profit_control_group_load_failed", "group_id", *groupID, "error", err)
		return s.clearForeignProfitControlGate(ctx, groupID)
	}
	if group == nil || !group.ProfitControlEnabled || !svc_contracts.ProfitControlPlatformSupported(group.Platform) {
		return s.clearForeignProfitControlGate(ctx, groupID)
	}

	pricingAt, _ := InternalGatewayTokenRequestPricingAtFromContext(ctx)
	billingGroup := gatewayTokenRequestBillingGroupFromContext(ctx)
	if billingGroup == nil {
		if ctxGroup, ok := ctx.Value(ctxkey.Group).(*svc_contracts.Group); ok && IsGroupContextValid(ctxGroup) {
			billingGroup = ctxGroup
		} else {
			billingGroup = group
		}
	}

	downstream := billingGroup.RateMultiplier
	if userID, _ := ctx.Value(ctxkey.UserID).(int64); userID > 0 {
		downstream = s.ResolveUserGroupRateMultiplier(ctx, userID, billingGroup.ID, billingGroup.RateMultiplier)
	}
	downstream *= billingGroup.PeakMultiplierAt(pricingAt)
	threshold := svc_contracts.ClampProfitControlThreshold(downstream * (1 - group.ProfitMinMargin - group.ProfitSafetyBuffer))

	gate := &svc_contracts.OpenAIProfitControlGate{
		InternalGroupID:   group.ID,
		InternalPlatform:  group.Platform,
		Threshold:         threshold,
		InternalPricingAt: pricingAt,
	}
	svc_contracts.OpenAIProfitControlObserverInstance.RecordInstall(gate.InternalGroupID, gate.InternalPlatform, gate.Threshold)
	return context.WithValue(ctx, svc_contracts.OpenAIProfitControlGateCtxKey{}, gate)
}

func (s *GatewayService) clearForeignProfitControlGate(ctx context.Context, groupID *int64) context.Context {
	existing, ok := ctx.Value(svc_contracts.OpenAIProfitControlGateCtxKey{}).(*svc_contracts.OpenAIProfitControlGate)
	if !ok || existing == nil || groupID == nil || existing.InternalGroupID == *groupID {
		return ctx
	}
	return context.WithValue(ctx, svc_contracts.OpenAIProfitControlGateCtxKey{}, (*svc_contracts.OpenAIProfitControlGate)(nil))
}

func (s *GatewayService) resolveProfitControlGroup(ctx context.Context, groupID int64) (*svc_contracts.Group, error) {
	if group, ok := ctx.Value(ctxkey.Group).(*svc_contracts.Group); ok && IsGroupContextValid(group) && group.ID == groupID {
		return group, nil
	}
	if s.SchedulerSnapshot != nil {
		// Lite 读取：门只用平台/倍率/利润/高峰字段，不需要账号计数聚合。
		return s.SchedulerSnapshot.GetGroupByIDLite(ctx, groupID)
	}
	return s.resolveGroupByID(ctx, groupID)
}

// GatewayProfitControlVetoLatest performs the terminal post-slot check against
// the latest scheduler snapshot. Snapshot read failures are deliberately
// fail-open to preserve availability, but are observable.
func (s *GatewayService) GatewayProfitControlVetoLatest(ctx context.Context, selected *svc_contracts.Account) (*svc_contracts.Account, bool, string) {
	return InternalProfitControlVetoLatest(ctx, selected, s.SchedulerSnapshot)
}

func InternalProfitControlVetoLatest(ctx context.Context, selected *svc_contracts.Account, snapshot *svc_contracts.SchedulerSnapshotService) (*svc_contracts.Account, bool, string) {
	gate, _ := ctx.Value(svc_contracts.OpenAIProfitControlGateCtxKey{}).(*svc_contracts.OpenAIProfitControlGate)
	if gate == nil || selected == nil {
		return selected, false, ""
	}
	latest := selected
	if snapshot != nil {
		refreshed, err := snapshot.GetAccount(ctx, selected.ID)
		if err != nil || refreshed == nil {
			slog.Warn("profit_control_account_refresh_failed", "group_id", gate.InternalGroupID, "platform", gate.InternalPlatform, "account_id", selected.ID, "error", err)
			svc_contracts.OpenAIProfitControlObserverInstance.RecordRefreshFailure(gate.InternalGroupID, gate.InternalPlatform, gate.Threshold)
		} else if !refreshed.UpdatedAt.Before(selected.UpdatedAt) {
			// 选号路径可能已做过 DB recheck，selected 比缓存快照更新鲜；只有
			// 快照不落后时才替换，避免终检把新鲜账号换回较旧的缓存对象。
			latest = refreshed
		}
	}
	vetoed, reason := svc_contracts.OpenAIProfitControlVetoReason(ctx, latest)
	return latest, vetoed, reason
}

func (s *GatewayService) IsGatewayAccountProfitEligible(ctx context.Context, account *svc_contracts.Account) bool {
	vetoed, _ := svc_contracts.OpenAIProfitControlVetoReason(ctx, account)
	return !vetoed
}

func gatewayProfitControlGateActive(ctx context.Context) bool {
	gate, _ := ctx.Value(svc_contracts.OpenAIProfitControlGateCtxKey{}).(*svc_contracts.OpenAIProfitControlGate)
	return gate != nil
}
