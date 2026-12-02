//go:build unit

package gateway_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	require "github.com/stretchr/testify/require"
	math "math"
	testing "testing"
)

func TestReasoningEffortBillingMultiplier(t *testing.T) {
	multipliers := map[string]float64{"none": 0.5, "minimal": 0.75, "low": 0.9, "medium": 1.25, "high": 1.5, "xhigh": 2, "max": 3}
	for _, tc := range []struct {
		effort string
		want   float64
	}{
		{"none", 0.5}, {"minimal", 0.75}, {"low", 0.9}, {"medium", 1.25},
		{"high", 1.5}, {"xhigh", 2}, {"max", 3}, {" Extra-High ", 2},
		{" MAX ", 3}, {"", 1}, {"unknown", 1},
	} {
		t.Run(tc.effort, func(t *testing.T) {
			require.Equal(t, tc.want, svc_gateway.ReasoningEffortBillingMultiplier(tc.effort, multipliers))
		})
	}
	require.Equal(t, 1.0, svc_gateway.ReasoningEffortBillingMultiplier("max", nil))
	for _, invalid := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		require.Equal(t, 1.0, svc_gateway.ReasoningEffortBillingMultiplier("max", map[string]float64{"max": invalid}))
	}
}

func TestReasoningEffortBillingSupportsAllModelsAndLevels(t *testing.T) {
	for _, model := range []string{"claude-fable-5-1", "gpt-5.4", "gemini-2.5-pro", "custom-model"} {
		t.Run(model, func(t *testing.T) {
			bs, resolver := newTokenCostTestEnv(t, svc_contracts.PlatformOpenAI, []svc_contracts.ChannelModelPricing{{
				Platform: svc_contracts.PlatformOpenAI, Models: []string{model}, BillingMode: svc_contracts.BillingModeToken,
				InputPrice: testPtrFloat64(1e-6), OutputPrice: testPtrFloat64(2e-6),
				ReasoningEffortMultipliers: map[string]float64{"none": 0.5, "high": 1.5, "max": 3},
			}}, nil)
			group := &svc_contracts.Group{ID: 100, Platform: svc_contracts.PlatformOpenAI}
			for effort, multiplier := range map[string]float64{"none": 0.5, "high": 1.5, "max": 3, "low": 1, "": 1} {
				cost, err := bs.CalculateTokenCostForRequest(svc_gateway.TokenCostRequest{
					Ctx: context.Background(), Model: model, Group: group, Resolver: resolver,
					Tokens: svc_gateway.UsageTokens{InputTokens: 1000, OutputTokens: 200}, RateMultiplier: 0.8,
					ReasoningEffort: effort,
				})
				require.NoError(t, err)
				require.InDelta(t, 0.0014*multiplier, cost.TotalCost, 1e-12, effort)
				require.InDelta(t, cost.TotalCost*0.8, cost.ActualCost, 1e-12, effort)
			}
		})
	}
}

func TestReasoningEffortBillingGroupOverrideAndUnitBilling(t *testing.T) {
	for _, mode := range []svc_orchestration.BillingMode{svc_contracts.BillingModeToken, svc_contracts.BillingModePerRequest, svc_contracts.BillingModeImage, svc_gateway.BillingModeVideo} {
		t.Run(string(mode), func(t *testing.T) {
			bs, resolver := newTokenCostTestEnv(t, svc_contracts.PlatformOpenAI, []svc_contracts.ChannelModelPricing{{
				Platform: svc_contracts.PlatformOpenAI, Models: []string{"custom-model"}, BillingMode: mode,
				InputPrice: testPtrFloat64(1e-6), PerRequestPrice: testPtrFloat64(0.1),
				ReasoningEffortMultipliers: map[string]float64{"high": 2, "max": 3},
			}}, nil)
			group := &svc_contracts.Group{ID: 100, Platform: svc_contracts.PlatformOpenAI, ModelPricing: []svc_contracts.ChannelModelPricing{{
				Models: []string{"custom-model"}, BillingMode: mode,
				InputPrice: testPtrFloat64(1e-6), PerRequestPrice: testPtrFloat64(0.1),
				ReasoningEffortMultipliers: map[string]float64{"high": 1.25},
			}}}
			for effort, multiplier := range map[string]float64{"high": 1.25, "max": 1} {
				input := svc_gateway.CostInput{
					Ctx: context.Background(), Model: "custom-model", Group: group, GroupID: &group.ID,
					Tokens: svc_gateway.UsageTokens{InputTokens: 1000}, RequestCount: 2, RateMultiplier: 0.8,
					ReasoningEffort: effort, Resolver: resolver,
				}
				cost, err := bs.CalculateCostUnified(input)
				require.NoError(t, err)
				base := 0.2
				if mode == svc_contracts.BillingModeToken {
					base = 0.001
				}
				require.InDelta(t, base*multiplier, cost.TotalCost, 1e-12)
				require.InDelta(t, cost.TotalCost*0.8, cost.ActualCost, 1e-12)
			}
		})
	}
}

func TestAccountStatsCustomRulesUseOwnReasoningEffortMultipliers(t *testing.T) {
	for _, mode := range []svc_orchestration.BillingMode{svc_contracts.BillingModeToken, svc_contracts.BillingModePerRequest, svc_contracts.BillingModeImage, svc_gateway.BillingModeVideo} {
		t.Run(string(mode), func(t *testing.T) {
			channel := &svc_gateway.Channel{AccountStatsPricingRules: []svc_gateway.AccountStatsPricingRule{{
				AccountIDs: []int64{1}, Pricing: []svc_contracts.ChannelModelPricing{{
					Models: []string{"claude-fable-5-1"}, BillingMode: mode,
					InputPrice: testPtrFloat64(0.001), PerRequestPrice: testPtrFloat64(0.1),
					ReasoningEffortMultipliers: map[string]float64{"high": 1.5},
				}},
			}}}
			for effort, multiplier := range map[string]float64{"high": 1.5, "max": 1} {
				cost := svc_gateway.TryCustomRules(channel, 1, 100, svc_contracts.PlatformAnthropic, "claude-fable-5-1", svc_gateway.UsageTokens{InputTokens: 100}, 2, effort)
				require.NotNil(t, cost)
				base := 0.2
				if mode == svc_contracts.BillingModeToken {
					base = 0.1
				}
				require.InDelta(t, base*multiplier, *cost, 1e-12)
			}
		})
	}
}

func TestDisplayPricingPreservesConfiguredReasoningEffortMultipliers(t *testing.T) {
	raw := &svc_contracts.ChannelModelPricing{ReasoningEffortMultipliers: map[string]float64{"high": 1.5, "max": 3}}
	for _, mode := range []svc_orchestration.BillingMode{svc_contracts.BillingModeToken, svc_contracts.BillingModePerRequest, svc_contracts.BillingModeImage} {
		raw.BillingMode = mode
		display := svc_orchestration.SynthesizePricingFromLiteLLM(&svc_orchestration.LiteLLMModelPricing{InputCostPerToken: 1e-6, OutputCostPerImage: 0.1}, raw)
		require.Equal(t, raw.ReasoningEffortMultipliers, display.ReasoningEffortMultipliers)
		display.ReasoningEffortMultipliers["high"] = 9
		require.Equal(t, 1.5, raw.ReasoningEffortMultipliers["high"])
	}
	display := svc_reporting.PlazaPricingFromSchedule(raw, &svc_reporting.ContextPricingSchedule{Tiers: []svc_reporting.ContextPricingTier{{Input: testPtrFloat64(1e-6)}}})
	require.Equal(t, raw.ReasoningEffortMultipliers, display.ReasoningEffortMultipliers)
	display.ReasoningEffortMultipliers["max"] = 9
	require.Equal(t, 3.0, raw.ReasoningEffortMultipliers["max"])
}

func TestPlazaUsesGroupReasoningEffortMultipliers(t *testing.T) {
	m := &svc_reporting.PlazaModel{Name: "custom-model", Platform: svc_contracts.PlatformOpenAI, Pricing: &svc_contracts.ChannelModelPricing{
		ReasoningEffortMultipliers: map[string]float64{"max": 3},
	}}
	g := &svc_contracts.Group{ModelPricing: []svc_contracts.ChannelModelPricing{{
		Models: []string{"custom-model"}, BillingMode: svc_contracts.BillingModeToken,
		ReasoningEffortMultipliers: map[string]float64{"high": 1.5},
	}}}
	(&svc_reporting.ModelPlazaService{}).FillDisplayPricing(context.Background(), m, g)
	require.Equal(t, map[string]float64{"high": 1.5}, m.Pricing.ReasoningEffortMultipliers)
	m.Pricing.ReasoningEffortMultipliers["high"] = 9
	require.Equal(t, 1.5, g.ModelPricing[0].ReasoningEffortMultipliers["high"])
}

func TestReasoningEffortBillingPreservesForwardedNoneAndMinimal(t *testing.T) {
	for _, effort := range []string{"none", "minimal"} {
		t.Run(effort, func(t *testing.T) {
			for _, body := range [][]byte{
				[]byte(`{"model":"gpt-5.4","reasoning":{"effort":"` + effort + `"}}`),
				[]byte(`{"model":"gpt-5.4","reasoning_effort":"` + effort + `"}`),
			} {
				got := svc_gateway.ExtractOpenAIReasoningEffortFromBody(body, "gpt-5.4")
				require.NotNil(t, got)
				require.Equal(t, effort, *got)
				require.Equal(t, 0.5, svc_gateway.ReasoningEffortBillingMultiplier(*got, map[string]float64{effort: 0.5}))
				require.Equal(t, got, svc_gateway.ExtractCCReasoningEffortFromBody(body, "gpt-5.4"))
			}
			for _, body := range []map[string]any{
				{"reasoning": map[string]any{"effort": effort}},
				{"reasoning_effort": effort},
			} {
				got := svc_gateway.ExtractOpenAIReasoningEffort(body, "gpt-5.4")
				require.NotNil(t, got)
				require.Equal(t, effort, *got)
			}
			body := []byte(`{"model":"gpt-5.4","reasoning":{"effort":"` + effort + `"}}`)
			got := svc_gateway.ExtractResponsesReasoningEffortFromBody(body, "gpt-5.4")
			require.NotNil(t, got)
			require.Equal(t, effort, *got)
		})
	}

	// A compatibility endpoint that strips none must not bill the removed request preference.
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{"base_url": "https://compat.example/v1"}}
	filtered, err := svc_gateway.FilterOpenAIResponsesNoneReasoningEffortForAccount(account, []byte(`{"model":"custom-model","reasoning":{"effort":"none"}}`))
	require.NoError(t, err)
	require.Nil(t, svc_gateway.ExtractOpenAIReasoningEffortFromBody(filtered, "custom-model"))
}
