//go:build unit

package gateway_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestBillingModelForRestriction_Requested(t *testing.T) {
	t.Parallel()
	got := svc_gateway.BillingModelForRestriction(svc_gateway.BillingModelSourceRequested, "claude-sonnet-4-5", "claude-sonnet-4-6")
	require.Equal(t, "claude-sonnet-4-5", got)
}

func TestBillingModelForRestriction_ChannelMapped(t *testing.T) {
	t.Parallel()
	got := svc_gateway.BillingModelForRestriction(svc_gateway.BillingModelSourceChannelMapped, "claude-sonnet-4-5", "claude-sonnet-4-6")
	require.Equal(t, "claude-sonnet-4-6", got)
}

func TestBillingModelForRestriction_Upstream(t *testing.T) {
	t.Parallel()
	got := svc_gateway.BillingModelForRestriction(svc_gateway.BillingModelSourceUpstream, "claude-sonnet-4-5", "claude-sonnet-4-6")
	require.Equal(t, "", got, "upstream should return empty (per-account check needed)")
}

func TestBillingModelForRestriction_ResponseModelUsesMappedPrecheck(t *testing.T) {
	t.Parallel()
	got := svc_gateway.BillingModelForRestriction(svc_gateway.BillingModelSourceResponse, "claude-fable-5", "claude-fable-5")
	require.Equal(t, "claude-fable-5", got)
}

func TestBillingModelForRestriction_Empty(t *testing.T) {
	t.Parallel()
	got := svc_gateway.BillingModelForRestriction("", "claude-sonnet-4-5", "claude-sonnet-4-6")
	require.Equal(t, "claude-sonnet-4-6", got, "empty source defaults to channel_mapped")
}

func TestResolveAccountUpstreamModel_Antigravity(t *testing.T) {
	t.Parallel()
	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformAntigravity,
	}
	// Antigravity 平台使用 DefaultAntigravityModelMapping
	got := svc_gateway.ResolveAccountUpstreamModel(account, "claude-sonnet-4-6")
	require.Equal(t, "claude-sonnet-4-6", got)
}

func TestResolveAccountUpstreamModel_Antigravity_Unsupported(t *testing.T) {
	t.Parallel()
	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformAntigravity,
	}
	got := svc_gateway.ResolveAccountUpstreamModel(account, "totally-unknown-model")
	require.Equal(t, "", got, "unsupported model should return empty")
}

func TestResolveAccountUpstreamModel_NonAntigravity(t *testing.T) {
	t.Parallel()
	account := &svc_contracts.Account{
		Platform: svc_contracts.PlatformAnthropic,
	}
	got := svc_gateway.ResolveAccountUpstreamModel(account, "claude-sonnet-4-6")
	require.Equal(t, "claude-sonnet-4-6", got, "no mapping = passthrough")
}

func TestCheckChannelPricingRestriction_NilGroupID(t *testing.T) {
	t.Parallel()
	svc := &svc_gateway.GatewayService{InternalChannelService: &svc_contracts.ChannelService{}}
	require.False(t, svc.CheckChannelPricingRestriction(context.Background(), nil, "claude-sonnet-4"))
}

func TestCheckChannelPricingRestriction_NilChannelService(t *testing.T) {
	t.Parallel()
	svc := &svc_gateway.GatewayService{}
	gid := int64(10)
	require.False(t, svc.CheckChannelPricingRestriction(context.Background(), &gid, "claude-sonnet-4"))
}

func TestCheckChannelPricingRestriction_EmptyModel(t *testing.T) {
	t.Parallel()
	svc := &svc_gateway.GatewayService{InternalChannelService: &svc_contracts.ChannelService{}}
	gid := int64(10)
	require.False(t, svc.CheckChannelPricingRestriction(context.Background(), &gid, ""))
}

func TestCheckChannelPricingRestriction_ChannelMapped_Restricted(t *testing.T) {
	t.Parallel()
	// 渠道映射 claude-sonnet-4-5 → claude-sonnet-4-6，但定价列表只有 claude-opus-4-6
	ch := svc_gateway.Channel{
		ID:                 1,
		Status:             svc_contracts.StatusActive,
		GroupIDs:           []int64{10},
		RestrictModels:     true,
		BillingModelSource: svc_gateway.BillingModelSourceChannelMapped,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: "anthropic", Models: []string{"claude-opus-4-6"}},
		},
		ModelMapping: map[string]map[string]string{
			"anthropic": {"claude-sonnet-4-5": "claude-sonnet-4-6"},
		},
	}
	channelSvc := newTestChannelService(makeStandardRepo(ch, map[int64]string{10: "anthropic"}))
	svc := &svc_gateway.GatewayService{InternalChannelService: channelSvc}

	gid := int64(10)
	require.True(t, svc.CheckChannelPricingRestriction(context.Background(), &gid, "claude-sonnet-4-5"),
		"mapped model claude-sonnet-4-6 is NOT in pricing → restricted")
}

func TestCheckChannelPricingRestriction_ChannelMapped_Allowed(t *testing.T) {
	t.Parallel()
	// 渠道映射 claude-sonnet-4-5 → claude-sonnet-4-6，定价列表包含 claude-sonnet-4-6
	ch := svc_gateway.Channel{
		ID:                 1,
		Status:             svc_contracts.StatusActive,
		GroupIDs:           []int64{10},
		RestrictModels:     true,
		BillingModelSource: svc_gateway.BillingModelSourceChannelMapped,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: "anthropic", Models: []string{"claude-sonnet-4-6"}},
		},
		ModelMapping: map[string]map[string]string{
			"anthropic": {"claude-sonnet-4-5": "claude-sonnet-4-6"},
		},
	}
	channelSvc := newTestChannelService(makeStandardRepo(ch, map[int64]string{10: "anthropic"}))
	svc := &svc_gateway.GatewayService{InternalChannelService: channelSvc}

	gid := int64(10)
	require.False(t, svc.CheckChannelPricingRestriction(context.Background(), &gid, "claude-sonnet-4-5"),
		"mapped model claude-sonnet-4-6 IS in pricing → allowed")
}

func TestCheckChannelPricingRestriction_Requested_Restricted(t *testing.T) {
	t.Parallel()
	// billing_model_source=requested，定价列表有 claude-sonnet-4-6 但请求的是 claude-sonnet-4-5
	ch := svc_gateway.Channel{
		ID:                 1,
		Status:             svc_contracts.StatusActive,
		GroupIDs:           []int64{10},
		RestrictModels:     true,
		BillingModelSource: svc_gateway.BillingModelSourceRequested,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: "anthropic", Models: []string{"claude-sonnet-4-6"}},
		},
	}
	channelSvc := newTestChannelService(makeStandardRepo(ch, map[int64]string{10: "anthropic"}))
	svc := &svc_gateway.GatewayService{InternalChannelService: channelSvc}

	gid := int64(10)
	require.True(t, svc.CheckChannelPricingRestriction(context.Background(), &gid, "claude-sonnet-4-5"),
		"requested model claude-sonnet-4-5 is NOT in pricing → restricted")
}

func TestCheckChannelPricingRestriction_Requested_Allowed(t *testing.T) {
	t.Parallel()
	ch := svc_gateway.Channel{
		ID:                 1,
		Status:             svc_contracts.StatusActive,
		GroupIDs:           []int64{10},
		RestrictModels:     true,
		BillingModelSource: svc_gateway.BillingModelSourceRequested,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: "anthropic", Models: []string{"claude-sonnet-4-5"}},
		},
	}
	channelSvc := newTestChannelService(makeStandardRepo(ch, map[int64]string{10: "anthropic"}))
	svc := &svc_gateway.GatewayService{InternalChannelService: channelSvc}

	gid := int64(10)
	require.False(t, svc.CheckChannelPricingRestriction(context.Background(), &gid, "claude-sonnet-4-5"),
		"requested model IS in pricing → allowed")
}

func TestCheckChannelPricingRestriction_Upstream_SkipsPreCheck(t *testing.T) {
	t.Parallel()
	// upstream 模式：预检查始终跳过（返回 false），需逐账号检查
	ch := svc_gateway.Channel{
		ID:                 1,
		Status:             svc_contracts.StatusActive,
		GroupIDs:           []int64{10},
		RestrictModels:     true,
		BillingModelSource: svc_gateway.BillingModelSourceUpstream,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: "anthropic", Models: []string{"claude-opus-4-6"}},
		},
	}
	channelSvc := newTestChannelService(makeStandardRepo(ch, map[int64]string{10: "anthropic"}))
	svc := &svc_gateway.GatewayService{InternalChannelService: channelSvc}

	gid := int64(10)
	require.False(t, svc.CheckChannelPricingRestriction(context.Background(), &gid, "unknown-model"),
		"upstream mode should skip pre-check (per-account check needed)")
}

func TestCheckChannelPricingRestriction_RestrictModelsDisabled(t *testing.T) {
	t.Parallel()
	ch := svc_gateway.Channel{
		ID:             1,
		Status:         svc_contracts.StatusActive,
		GroupIDs:       []int64{10},
		RestrictModels: false, // 未开启模型限制
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: "anthropic", Models: []string{"claude-opus-4-6"}},
		},
	}
	channelSvc := newTestChannelService(makeStandardRepo(ch, map[int64]string{10: "anthropic"}))
	svc := &svc_gateway.GatewayService{InternalChannelService: channelSvc}

	gid := int64(10)
	require.False(t, svc.CheckChannelPricingRestriction(context.Background(), &gid, "any-model"),
		"RestrictModels=false → always allowed")
}

func TestCheckChannelPricingRestriction_NoChannel(t *testing.T) {
	t.Parallel()
	// 分组没有关联渠道
	repo := &mockChannelRepository{
		listAllFn: func(_ context.Context) ([]svc_gateway.Channel, error) { return nil, nil },
	}
	channelSvc := newTestChannelService(repo)
	svc := &svc_gateway.GatewayService{InternalChannelService: channelSvc}

	gid := int64(999)
	require.False(t, svc.CheckChannelPricingRestriction(context.Background(), &gid, "any-model"),
		"no channel for group → allowed")
}

func TestIsUpstreamModelRestrictedByChannel_Restricted(t *testing.T) {
	t.Parallel()
	ch := svc_gateway.Channel{
		ID:             1,
		Status:         svc_contracts.StatusActive,
		GroupIDs:       []int64{10},
		RestrictModels: true,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: "anthropic", Models: []string{"claude-opus-4-6"}},
		},
	}
	channelSvc := newTestChannelService(makeStandardRepo(ch, map[int64]string{10: "anthropic"}))
	svc := &svc_gateway.GatewayService{InternalChannelService: channelSvc}

	account := &svc_contracts.Account{Platform: svc_contracts.PlatformAntigravity}
	// claude-sonnet-4-6 在 DefaultAntigravityModelMapping 中，映射后仍为 claude-sonnet-4-6
	// 但定价列表只有 claude-opus-4-6
	require.True(t, svc.IsUpstreamModelRestrictedByChannel(context.Background(), 10, account, "claude-sonnet-4-6"),
		"upstream model claude-sonnet-4-6 NOT in pricing → restricted")
}

func TestIsUpstreamModelRestrictedByChannel_Allowed(t *testing.T) {
	t.Parallel()
	ch := svc_gateway.Channel{
		ID:             1,
		Status:         svc_contracts.StatusActive,
		GroupIDs:       []int64{10},
		RestrictModels: true,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: "anthropic", Models: []string{"claude-sonnet-4-6"}},
		},
	}
	channelSvc := newTestChannelService(makeStandardRepo(ch, map[int64]string{10: "anthropic"}))
	svc := &svc_gateway.GatewayService{InternalChannelService: channelSvc}

	account := &svc_contracts.Account{Platform: svc_contracts.PlatformAntigravity}
	require.False(t, svc.IsUpstreamModelRestrictedByChannel(context.Background(), 10, account, "claude-sonnet-4-6"),
		"upstream model claude-sonnet-4-6 IS in pricing → allowed")
}

func TestIsUpstreamModelRestrictedByChannel_UnsupportedModel(t *testing.T) {
	t.Parallel()
	ch := svc_gateway.Channel{
		ID:             1,
		Status:         svc_contracts.StatusActive,
		GroupIDs:       []int64{10},
		RestrictModels: true,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: "anthropic", Models: []string{"claude-opus-4-6"}},
		},
	}
	channelSvc := newTestChannelService(makeStandardRepo(ch, map[int64]string{10: "anthropic"}))
	svc := &svc_gateway.GatewayService{InternalChannelService: channelSvc}

	account := &svc_contracts.Account{Platform: svc_contracts.PlatformAntigravity}
	// totally-unknown-model 不在 DefaultAntigravityModelMapping 中 → 映射结果为空
	require.False(t, svc.IsUpstreamModelRestrictedByChannel(context.Background(), 10, account, "totally-unknown-model"),
		"unmappable model → upstream model empty → not restricted (account filter handles this)")
}
