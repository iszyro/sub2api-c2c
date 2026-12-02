package gateway_test

import (
	context "context"
	json "encoding/json"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	ctxkey "github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	testing "testing"
)

type openAIFastPolicyRepoStub struct {
	values map[string]string
}

func (s *openAIFastPolicyRepoStub) Get(ctx context.Context, key string) (*svc_settings.Setting, error) {
	panic("unexpected Get call")
}

func (s *openAIFastPolicyRepoStub) GetValue(ctx context.Context, key string) (string, error) {
	if v, ok := s.values[key]; ok {
		return v, nil
	}
	return "", svc_contracts.ErrSettingNotFound
}

func (s *openAIFastPolicyRepoStub) Set(ctx context.Context, key, value string) error {
	if s.values == nil {
		s.values = map[string]string{}
	}
	s.values[key] = value
	return nil
}

func (s *openAIFastPolicyRepoStub) GetMultiple(ctx context.Context, keys []string) (map[string]string, error) {
	result := make(map[string]string, len(keys))
	for _, key := range keys {
		if value, ok := s.values[key]; ok {
			result[key] = value
		}
	}
	return result, nil
}

func (s *openAIFastPolicyRepoStub) SetMultiple(ctx context.Context, settings map[string]string) error {
	panic("unexpected SetMultiple call")
}

func (s *openAIFastPolicyRepoStub) GetAll(ctx context.Context) (map[string]string, error) {
	panic("unexpected GetAll call")
}

func (s *openAIFastPolicyRepoStub) Delete(ctx context.Context, key string) error {
	panic("unexpected Delete call")
}

func newOpenAIGatewayServiceWithSettings(t *testing.T, settings *svc_contracts.OpenAIFastPolicySettings) *svc_gateway.OpenAIGatewayService {
	t.Helper()
	repo := &openAIFastPolicyRepoStub{values: map[string]string{}}
	if settings != nil {
		raw, err := json.Marshal(settings)
		require.NoError(t, err)
		repo.values[svc_contracts.SettingKeyOpenAIFastPolicySettings] = string(raw)
	}
	return &svc_gateway.OpenAIGatewayService{
		InternalSettingService: svc_settings.NewSettingService(repo, &config.Config{}),
	}
}

func openAIFastFilterPriorityPolicy() *svc_contracts.OpenAIFastPolicySettings {
	return &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{{
			ServiceTier:    svc_contracts.OpenAIFastTierPriority,
			Action:         svc_contracts.BetaPolicyActionFilter,
			Scope:          svc_contracts.BetaPolicyScopeAll,
			ModelWhitelist: []string{},
			FallbackAction: svc_contracts.BetaPolicyActionPass,
		}},
	}
}

func TestEvaluateOpenAIFastPolicy_DefaultPassesKnownTiers(t *testing.T) {
	require.Empty(t, svc_settings.DefaultOpenAIFastPolicySettings().Rules, "default policy must not rewrite service_tier unless admin configured rules")

	svc := newOpenAIGatewayServiceWithSettings(t, svc_settings.DefaultOpenAIFastPolicySettings())
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}

	action, _ := svc.EvaluateOpenAIFastPolicy(context.Background(), account, "gpt-5.5", svc_contracts.OpenAIFastTierPriority)
	require.Equal(t, svc_contracts.BetaPolicyActionPass, action)

	action, _ = svc.EvaluateOpenAIFastPolicy(context.Background(), account, "gpt-5.5-turbo", svc_contracts.OpenAIFastTierPriority)
	require.Equal(t, svc_contracts.BetaPolicyActionPass, action)

	action, _ = svc.EvaluateOpenAIFastPolicy(context.Background(), account, "gpt-4", svc_contracts.OpenAIFastTierPriority)
	require.Equal(t, svc_contracts.BetaPolicyActionPass, action)

	action, _ = svc.EvaluateOpenAIFastPolicy(context.Background(), account, "gpt-5.5", svc_contracts.OpenAIFastTierFlex)
	require.Equal(t, svc_contracts.BetaPolicyActionPass, action)

	action, _ = svc.EvaluateOpenAIFastPolicy(context.Background(), account, "gpt-5.6-sol", svc_contracts.OpenAIFastTierUltrafast)
	require.Equal(t, svc_contracts.BetaPolicyActionPass, action)

	// empty tier → pass
	action, _ = svc.EvaluateOpenAIFastPolicy(context.Background(), account, "gpt-5.5", "")
	require.Equal(t, svc_contracts.BetaPolicyActionPass, action)
}

func TestEvaluateOpenAIFastPolicy_BlockRuleCarriesMessage(t *testing.T) {
	settings := &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{{
			ServiceTier:    svc_contracts.OpenAIFastTierPriority,
			Action:         svc_contracts.BetaPolicyActionBlock,
			Scope:          svc_contracts.BetaPolicyScopeAll,
			ErrorMessage:   "fast mode is not allowed",
			ModelWhitelist: []string{"gpt-5.5"},
			FallbackAction: svc_contracts.BetaPolicyActionPass,
		}},
	}
	svc := newOpenAIGatewayServiceWithSettings(t, settings)
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}

	action, msg := svc.EvaluateOpenAIFastPolicy(context.Background(), account, "gpt-5.5", svc_contracts.OpenAIFastTierPriority)
	require.Equal(t, svc_contracts.BetaPolicyActionBlock, action)
	require.Equal(t, "fast mode is not allowed", msg)
}

func TestEvaluateOpenAIFastPolicy_ScopeFiltersOAuth(t *testing.T) {
	settings := &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{{
			ServiceTier: svc_contracts.OpenAIFastTierAny,
			Action:      svc_contracts.BetaPolicyActionFilter,
			Scope:       svc_contracts.BetaPolicyScopeOAuth,
		}},
	}
	svc := newOpenAIGatewayServiceWithSettings(t, settings)

	// OAuth account → rule matches
	oauthAccount := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	action, _ := svc.EvaluateOpenAIFastPolicy(context.Background(), oauthAccount, "gpt-4", svc_contracts.OpenAIFastTierPriority)
	require.Equal(t, svc_contracts.BetaPolicyActionFilter, action)

	// API Key account → rule skipped → pass
	apiKeyAccount := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	action, _ = svc.EvaluateOpenAIFastPolicy(context.Background(), apiKeyAccount, "gpt-4", svc_contracts.OpenAIFastTierPriority)
	require.Equal(t, svc_contracts.BetaPolicyActionPass, action)
}

func TestEvaluateOpenAIFastPolicy_UserScopedRuleOverridesGlobalRule(t *testing.T) {
	settings := &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{
			{
				ServiceTier: svc_contracts.OpenAIFastTierPriority,
				Action:      svc_contracts.BetaPolicyActionFilter,
				Scope:       svc_contracts.BetaPolicyScopeAll,
			},
			{
				ServiceTier: svc_contracts.OpenAIFastTierPriority,
				Action:      svc_contracts.BetaPolicyActionPass,
				Scope:       svc_contracts.BetaPolicyScopeAll,
				UserIDs:     []int64{42},
			},
		},
	}
	svc := newOpenAIGatewayServiceWithSettings(t, settings)
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}

	allowedUserCtx := context.WithValue(context.Background(), ctxkey.UserID, int64(42))
	action, _ := svc.EvaluateOpenAIFastPolicy(allowedUserCtx, account, "gpt-5.5", svc_contracts.OpenAIFastTierPriority)
	require.Equal(t, svc_contracts.BetaPolicyActionPass, action)

	otherUserCtx := context.WithValue(context.Background(), ctxkey.UserID, int64(43))
	action, _ = svc.EvaluateOpenAIFastPolicy(otherUserCtx, account, "gpt-5.5", svc_contracts.OpenAIFastTierPriority)
	require.Equal(t, svc_contracts.BetaPolicyActionFilter, action)

	action, _ = svc.EvaluateOpenAIFastPolicy(context.Background(), account, "gpt-5.5", svc_contracts.OpenAIFastTierPriority)
	require.Equal(t, svc_contracts.BetaPolicyActionFilter, action)
}

func TestApplyOpenAIFastPolicyToBody_DefaultPassesPriorityAndFast(t *testing.T) {
	svc := newOpenAIGatewayServiceWithSettings(t, svc_settings.DefaultOpenAIFastPolicySettings())
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}

	body := []byte(`{"model":"gpt-5.5","service_tier":"priority","messages":[]}`)
	updated, err := svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.5", body)
	require.NoError(t, err)
	require.Equal(t, string(body), string(updated))

	body = []byte(`{"model":"gpt-5.5","service_tier":"fast"}`)
	updated, err = svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.5", body)
	require.NoError(t, err)
	require.Equal(t, "priority", gjson.GetBytes(updated, "service_tier").String())

	body = []byte(`{"model":"gpt-4","service_tier":"priority"}`)
	updated, err = svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-4", body)
	require.NoError(t, err)
	require.Equal(t, string(body), string(updated))

	// No service_tier → no-op
	body = []byte(`{"model":"gpt-5.5"}`)
	updated, err = svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.5", body)
	require.NoError(t, err)
	require.Equal(t, string(body), string(updated))
}

func TestApplyOpenAIFastPolicyToBody_ForcePriorityInjectsMissingTier(t *testing.T) {
	settings := &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{{
			ServiceTier: svc_contracts.OpenAIFastTierMissing,
			Action:      svc_contracts.OpenAIFastPolicyActionForcePriority,
			Scope:       svc_contracts.BetaPolicyScopeAll,
			UserIDs:     []int64{42},
		}},
	}
	svc := newOpenAIGatewayServiceWithSettings(t, settings)
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	body := []byte(`{"model":"gpt-5.5"}`)

	matchingCtx := context.WithValue(context.Background(), ctxkey.UserID, int64(42))
	updated, err := svc.ApplyOpenAIFastPolicyToBody(matchingCtx, account, "gpt-5.5", body)
	require.NoError(t, err)
	require.Equal(t, svc_contracts.OpenAIFastTierPriority, gjson.GetBytes(updated, "service_tier").String())

	otherCtx := context.WithValue(context.Background(), ctxkey.UserID, int64(43))
	updated, err = svc.ApplyOpenAIFastPolicyToBody(otherCtx, account, "gpt-5.5", body)
	require.NoError(t, err)
	require.False(t, gjson.GetBytes(updated, "service_tier").Exists())
}

func TestApplyOpenAIFastPolicyToBody_LegacyAllRuleDoesNotInjectMissingTier(t *testing.T) {
	settings := &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{{
			ServiceTier: svc_contracts.OpenAIFastTierAny,
			Action:      svc_contracts.OpenAIFastPolicyActionForcePriority,
			Scope:       svc_contracts.BetaPolicyScopeAll,
		}},
	}
	svc := newOpenAIGatewayServiceWithSettings(t, settings)
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	body := []byte(`{"model":"gpt-5.5"}`)

	updated, err := svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.5", body)

	require.NoError(t, err)
	require.Equal(t, string(body), string(updated))

	// Explicitly selected tiers continue to be forced by the existing rule.
	body = []byte(`{"model":"gpt-5.5","service_tier":"flex"}`)
	updated, err = svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.5", body)
	require.NoError(t, err)
	require.Equal(t, svc_contracts.OpenAIFastTierPriority, gjson.GetBytes(updated, "service_tier").String())
}

func TestApplyOpenAIFastPolicyToBody_MissingTierIgnoresNonForceRule(t *testing.T) {
	svc := newOpenAIGatewayServiceWithSettings(t, openAIFastFilterPriorityPolicy())
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	body := []byte(`{"model":"gpt-5.5"}`)

	updated, err := svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.5", body)
	require.NoError(t, err)
	require.Equal(t, string(body), string(updated))
}

func TestApplyOpenAIFastPolicyToBody_ExplicitFilterRemovesField(t *testing.T) {
	svc := newOpenAIGatewayServiceWithSettings(t, openAIFastFilterPriorityPolicy())
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}

	body := []byte(`{"model":"gpt-5.5","service_tier":"priority","messages":[]}`)
	updated, err := svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.5", body)
	require.NoError(t, err)
	require.NotContains(t, string(updated), `"service_tier"`)

	body = []byte(`{"model":"gpt-5.5","service_tier":"fast"}`)
	updated, err = svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.5", body)
	require.NoError(t, err)
	require.NotContains(t, string(updated), `"service_tier"`)
}

func TestApplyOpenAIFastPolicyToBody_UserScopedRuleOverridesGlobalRule(t *testing.T) {
	settings := &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{
			{
				ServiceTier: svc_contracts.OpenAIFastTierPriority,
				Action:      svc_contracts.BetaPolicyActionFilter,
				Scope:       svc_contracts.BetaPolicyScopeAll,
			},
			{
				ServiceTier: svc_contracts.OpenAIFastTierPriority,
				Action:      svc_contracts.BetaPolicyActionPass,
				Scope:       svc_contracts.BetaPolicyScopeAll,
				UserIDs:     []int64{42},
			},
		},
	}
	svc := newOpenAIGatewayServiceWithSettings(t, settings)
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	body := []byte(`{"model":"gpt-5.5","service_tier":"priority"}`)

	allowedUserCtx := context.WithValue(context.Background(), ctxkey.UserID, int64(42))
	updated, err := svc.ApplyOpenAIFastPolicyToBody(allowedUserCtx, account, "gpt-5.5", body)
	require.NoError(t, err)
	require.Equal(t, "priority", gjson.GetBytes(updated, "service_tier").String())

	otherUserCtx := context.WithValue(context.Background(), ctxkey.UserID, int64(43))
	updated, err = svc.ApplyOpenAIFastPolicyToBody(otherUserCtx, account, "gpt-5.5", body)
	require.NoError(t, err)
	require.NotContains(t, string(updated), `"service_tier"`)
}

func TestApplyOpenAIFastPolicyToBody_PriorityFilterLeavesUltrafast(t *testing.T) {
	svc := newOpenAIGatewayServiceWithSettings(t, openAIFastFilterPriorityPolicy())
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}
	body := []byte(`{"model":"gpt-5.6-sol","service_tier":"ultrafast"}`)

	updated, err := svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.6-sol", body)
	require.NoError(t, err)
	require.Equal(t, svc_contracts.OpenAIFastTierUltrafast, gjson.GetBytes(updated, "service_tier").String())
}

func TestApplyOpenAIFastPolicyToBody_ForcePriorityRewritesKnownTier(t *testing.T) {
	settings := &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{{
			ServiceTier: svc_contracts.OpenAIFastTierAny,
			Action:      svc_contracts.OpenAIFastPolicyActionForcePriority,
			Scope:       svc_contracts.BetaPolicyScopeAll,
		}},
	}
	svc := newOpenAIGatewayServiceWithSettings(t, settings)
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}

	for _, tier := range []string{"flex", "auto", "default", "scale", "fast", "priority", "ultrafast"} {
		body := []byte(`{"model":"gpt-5.5","service_tier":"` + tier + `"}`)
		updated, err := svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.5", body)
		require.NoError(t, err)
		require.Equal(t, svc_contracts.OpenAIFastTierPriority, gjson.GetBytes(updated, "service_tier").String(),
			"tier %q should be forced to priority", tier)
	}
}

func TestApplyOpenAIFastPolicyToBody_GroupForceInjectsAndOverridesTier(t *testing.T) {
	svc := newOpenAIGatewayServiceWithSettings(t, svc_settings.DefaultOpenAIFastPolicySettings())
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	ctx := context.WithValue(context.Background(), ctxkey.Group, &svc_contracts.Group{
		ID: 7, Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive, Hydrated: true, ForceOpenAIFast: true,
	})

	for _, body := range [][]byte{
		[]byte(`{"model":"gpt-5.6-sol","input":"hi"}`),
		[]byte(`{"model":"gpt-5.6-sol","service_tier":"default"}`),
		[]byte(`{"model":"gpt-5.6-sol","service_tier":"flex"}`),
		[]byte(`{"model":"gpt-5.6-sol","service_tier":"client-unknown"}`),
	} {
		updated, err := svc.ApplyOpenAIFastPolicyToBody(ctx, account, "gpt-5.6-sol", body)
		require.NoError(t, err)
		require.Equal(t, svc_contracts.OpenAIFastTierPriority, gjson.GetBytes(updated, "service_tier").String())
	}
}

func TestApplyOpenAIFastPolicyToBody_GroupForceStillHonorsGlobalPolicy(t *testing.T) {
	svc := newOpenAIGatewayServiceWithSettings(t, openAIFastFilterPriorityPolicy())
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	ctx := context.WithValue(context.Background(), ctxkey.Group, &svc_contracts.Group{
		ID: 7, Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive, Hydrated: true, ForceOpenAIFast: true,
	})

	updated, err := svc.ApplyOpenAIFastPolicyToBody(ctx, account, "gpt-5.6-sol", []byte(`{"model":"gpt-5.6-sol"}`))
	require.NoError(t, err)
	require.False(t, gjson.GetBytes(updated, "service_tier").Exists(),
		"the global filter remains authoritative after the group requests priority")
}

func TestApplyOpenAIFastPolicyToBody_GroupForceRequiresHydratedGroup(t *testing.T) {
	svc := newOpenAIGatewayServiceWithSettings(t, svc_settings.DefaultOpenAIFastPolicySettings())
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}
	body := []byte(`{"model":"gpt-5.6-sol"}`)
	ctx := context.WithValue(context.Background(), ctxkey.Group, &svc_contracts.Group{
		ID: 7, Platform: svc_contracts.PlatformOpenAI, Status: svc_contracts.StatusActive, ForceOpenAIFast: true,
	})

	updated, err := svc.ApplyOpenAIFastPolicyToBody(ctx, account, "gpt-5.6-sol", body)
	require.NoError(t, err)
	require.Equal(t, string(body), string(updated))
}

func TestApplyOpenAIFastPolicyToBody_GroupForceOnlyTargetsOpenAIAccounts(t *testing.T) {
	svc := newOpenAIGatewayServiceWithSettings(t, svc_settings.DefaultOpenAIFastPolicySettings())
	body := []byte(`{"model":"grok-4.1"}`)
	ctx := context.WithValue(context.Background(), ctxkey.Group, &svc_contracts.Group{
		ID: 7, Platform: svc_contracts.PlatformComposite, Status: svc_contracts.StatusActive, Hydrated: true, ForceOpenAIFast: true,
	})

	updated, err := svc.ApplyOpenAIFastPolicyToBody(
		ctx,
		&svc_contracts.Account{Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth},
		"grok-4.1",
		body,
	)
	require.NoError(t, err)
	require.Equal(t, string(body), string(updated))
}

func TestApplyOpenAIFastPolicyToBody_GroupForceRequiresSupportedGroupPlatform(t *testing.T) {
	svc := newOpenAIGatewayServiceWithSettings(t, svc_settings.DefaultOpenAIFastPolicySettings())
	body := []byte(`{"model":"gpt-5.6-sol"}`)
	ctx := context.WithValue(context.Background(), ctxkey.Group, &svc_contracts.Group{
		ID: 7, Platform: svc_contracts.PlatformAnthropic, Status: svc_contracts.StatusActive, Hydrated: true, ForceOpenAIFast: true,
	})

	updated, err := svc.ApplyOpenAIFastPolicyToBody(
		ctx,
		&svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth},
		"gpt-5.6-sol",
		body,
	)
	require.NoError(t, err)
	require.Equal(t, string(body), string(updated))
}

// TestApplyOpenAIFastPolicyToBody_OfficialTiersBypassDefaultRule 验证默认配置
// 下客户端显式发送的 OpenAI 官方合法 tier 能透传到上游而不被静默剥离。
func TestApplyOpenAIFastPolicyToBody_OfficialTiersBypassDefaultRule(t *testing.T) {
	svc := newOpenAIGatewayServiceWithSettings(t, svc_settings.DefaultOpenAIFastPolicySettings())
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}

	for _, tier := range []string{"auto", "default", "scale"} {
		body := []byte(`{"model":"gpt-5.5","service_tier":"` + tier + `"}`)
		updated, err := svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.5", body)
		require.NoError(t, err, "tier %q should pass without error", tier)
		require.Contains(t, string(updated), `"service_tier":"`+tier+`"`,
			"tier %q should be preserved in body under default policy", tier)
	}

	// evaluate 层也应判定为 pass（默认配置没有内置规则）。
	for _, tier := range []string{"auto", "default", "scale"} {
		action, _ := svc.EvaluateOpenAIFastPolicy(context.Background(), account, "gpt-5.5", tier)
		require.Equal(t, svc_contracts.BetaPolicyActionPass, action, "tier %q should evaluate to pass", tier)
	}
}

// TestApplyOpenAIFastPolicyToBody_AllRuleStripsOfficialTiers 验证管理员显式配置
// ServiceTier=all + Action=filter 规则后，auto/default/scale 等官方 tier 也会
// 被剥离。这是符合预期的——首条匹配 short-circuit，"all" 覆盖任意已识别 tier。
func TestApplyOpenAIFastPolicyToBody_AllRuleStripsOfficialTiers(t *testing.T) {
	settings := &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{{
			ServiceTier: svc_contracts.OpenAIFastTierAny,
			Action:      svc_contracts.BetaPolicyActionFilter,
			Scope:       svc_contracts.BetaPolicyScopeAll,
		}},
	}
	svc := newOpenAIGatewayServiceWithSettings(t, settings)
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}

	for _, tier := range []string{"auto", "default", "scale", "priority", "flex"} {
		body := []byte(`{"model":"gpt-5.5","service_tier":"` + tier + `"}`)
		updated, err := svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.5", body)
		require.NoError(t, err)
		require.NotContains(t, string(updated), `"service_tier"`,
			"tier %q should be stripped under ServiceTier=all + filter rule", tier)
	}
}

// TestApplyOpenAIFastPolicyToBody_UnknownTierStripped 验证真未知 tier 仍被剥离
// （normalize 返回 nil → normalizeResponsesBodyServiceTier 删除字段；
// applyOpenAIFastPolicyToBody 在 normTier 为空时直接 no-op，因为字段已不可能存在
// 于经过前置归一化的请求里。这里直接调 apply 验证它对未识别值不会异常）。
func TestApplyOpenAIFastPolicyToBody_UnknownTierStripped(t *testing.T) {
	svc := newOpenAIGatewayServiceWithSettings(t, svc_settings.DefaultOpenAIFastPolicySettings())
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}

	// normalize 阶段会将未知值剥离
	require.Nil(t, svc_gateway.NormalizeOpenAIServiceTier("xxx"))

	// applyOpenAIFastPolicyToBody 收到未识别 tier 时不报错，body 透传不变
	// （不属于本函数职责——上层 normalizeResponsesBodyServiceTier 已剥离）
	body := []byte(`{"model":"gpt-5.5","service_tier":"xxx"}`)
	updated, err := svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.5", body)
	require.NoError(t, err)
	require.Equal(t, string(body), string(updated))
}

func TestApplyOpenAIFastPolicyToBody_BlockReturnsTypedError(t *testing.T) {
	settings := &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{{
			ServiceTier:    svc_contracts.OpenAIFastTierPriority,
			Action:         svc_contracts.BetaPolicyActionBlock,
			Scope:          svc_contracts.BetaPolicyScopeAll,
			ErrorMessage:   "fast mode is blocked for gpt-5.5",
			ModelWhitelist: []string{"gpt-5.5"},
			FallbackAction: svc_contracts.BetaPolicyActionPass,
		}},
	}
	svc := newOpenAIGatewayServiceWithSettings(t, settings)
	account := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}

	body := []byte(`{"model":"gpt-5.5","service_tier":"priority"}`)
	updated, err := svc.ApplyOpenAIFastPolicyToBody(context.Background(), account, "gpt-5.5", body)
	require.Error(t, err)
	var blocked *svc_gateway.OpenAIFastBlockedError
	require.True(t, errors.As(err, &blocked))
	require.Contains(t, blocked.Message, "fast mode is blocked")
	require.Equal(t, string(body), string(updated)) // body not mutated on block
}

func TestSetOpenAIFastPolicySettings_Validation(t *testing.T) {
	repo := &openAIFastPolicyRepoStub{values: map[string]string{}}
	svc := svc_settings.NewSettingService(repo, &config.Config{})

	// Invalid action rejected
	err := svc.SetOpenAIFastPolicySettings(context.Background(), &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{{
			ServiceTier: svc_contracts.OpenAIFastTierPriority,
			Action:      "bogus",
			Scope:       svc_contracts.BetaPolicyScopeAll,
		}},
	})
	require.Error(t, err)

	// Invalid service_tier rejected
	err = svc.SetOpenAIFastPolicySettings(context.Background(), &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{{
			ServiceTier: "turbo",
			Action:      svc_contracts.BetaPolicyActionPass,
			Scope:       svc_contracts.BetaPolicyScopeAll,
		}},
	})
	require.Error(t, err)

	// Non-positive and duplicate user IDs are rejected.
	err = svc.SetOpenAIFastPolicySettings(context.Background(), &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{{
			ServiceTier: svc_contracts.OpenAIFastTierPriority,
			Action:      svc_contracts.BetaPolicyActionPass,
			Scope:       svc_contracts.BetaPolicyScopeAll,
			UserIDs:     []int64{0},
		}},
	})
	require.Error(t, err)

	err = svc.SetOpenAIFastPolicySettings(context.Background(), &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{{
			ServiceTier: svc_contracts.OpenAIFastTierPriority,
			Action:      svc_contracts.BetaPolicyActionPass,
			Scope:       svc_contracts.BetaPolicyScopeAll,
			UserIDs:     []int64{42, 42},
		}},
	})
	require.Error(t, err)

	// Valid settings persisted
	err = svc.SetOpenAIFastPolicySettings(context.Background(), &svc_contracts.OpenAIFastPolicySettings{
		Rules: []svc_contracts.OpenAIFastPolicyRule{
			{
				ServiceTier: svc_contracts.OpenAIFastTierPriority,
				Action:      svc_contracts.OpenAIFastPolicyActionForcePriority,
				Scope:       svc_contracts.BetaPolicyScopeAll,
				UserIDs:     []int64{42, 43},
			},
			{
				ServiceTier: svc_contracts.OpenAIFastTierUltrafast,
				Action:      svc_contracts.BetaPolicyActionPass,
				Scope:       svc_contracts.BetaPolicyScopeAll,
			},
			{
				ServiceTier: svc_contracts.OpenAIFastTierMissing,
				Action:      svc_contracts.OpenAIFastPolicyActionForcePriority,
				Scope:       svc_contracts.BetaPolicyScopeAll,
			},
		},
	})
	require.NoError(t, err)

	got, err := svc.GetOpenAIFastPolicySettings(context.Background())
	require.NoError(t, err)
	require.Len(t, got.Rules, 3)
	require.Equal(t, svc_contracts.OpenAIFastTierPriority, got.Rules[0].ServiceTier)
	require.Equal(t, svc_contracts.OpenAIFastTierUltrafast, got.Rules[1].ServiceTier)
	require.Equal(t, svc_contracts.OpenAIFastTierMissing, got.Rules[2].ServiceTier)
	require.Equal(t, svc_contracts.OpenAIFastPolicyActionForcePriority, got.Rules[0].Action)
	require.Equal(t, []int64{42, 43}, got.Rules[0].UserIDs)
	require.Equal(t, svc_contracts.BetaPolicyActionPass, got.Rules[1].Action)
	require.Equal(t, svc_contracts.OpenAIFastPolicyActionForcePriority, got.Rules[2].Action)
}
