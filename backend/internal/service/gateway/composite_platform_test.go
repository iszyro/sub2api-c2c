package gateway_test

import (
	context "context"
	ctxkey "github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

type compositeOwnershipAccountRepo struct {
	svc_contracts.AccountRepository
	accounts []svc_contracts.Account
}

func (r *compositeOwnershipAccountRepo) ListModelAvailabilityCandidates(context.Context, *int64, []string, bool) ([]svc_contracts.Account, error) {
	return r.accounts, nil
}

// Scenario: 唯一平台的精确别名可路由
func TestResolveCompositeModelOwnershipKeepsProviderAccountsIsolated(t *testing.T) {
	groupID := int64(7)
	repo := &compositeOwnershipAccountRepo{
		accounts: []svc_contracts.Account{
			{
				ID:       1,
				Platform: svc_contracts.PlatformOpenAI,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"gpt-public": "gpt-5"},
				},
			},
			{
				ID:       2,
				Platform: svc_contracts.PlatformDeepseek,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"reasoning-alias": "deepseek-v4-pro"},
				},
			},
		},
	}
	svc := &svc_gateway.GatewayService{InternalAccountRepo: repo}

	deepSeekOwnership, err := svc.ResolveCompositeModelOwnership(context.Background(), groupID, "reasoning-alias")
	require.NoError(t, err)
	require.Equal(t, svc_gateway.CompositeModelOwnership{TargetPlatform: svc_contracts.PlatformDeepseek, Matched: true}, deepSeekOwnership)

	openAIOwnership, err := svc.ResolveCompositeModelOwnership(context.Background(), groupID, "gpt-public")
	require.NoError(t, err)
	require.Equal(t, svc_gateway.CompositeModelOwnership{TargetPlatform: svc_contracts.PlatformOpenAI, Matched: true}, openAIOwnership)
}

// Scenario: 通配符和空映射不声明所有权
func TestResolveCompositeModelOwnershipRequiresNonEmptyExactMappings(t *testing.T) {
	groupID := int64(7)
	repo := &compositeOwnershipAccountRepo{
		accounts: []svc_contracts.Account{
			{
				ID:       1,
				Platform: svc_contracts.PlatformOpenAI,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"*": "gpt-5", "gpt-*": "gpt-5", "empty-alias": ""},
				},
			},
			{
				ID:       2,
				Platform: svc_contracts.PlatformGrok,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"grok-public": "grok-4"},
				},
			},
		},
	}
	svc := &svc_gateway.GatewayService{InternalAccountRepo: repo}

	for _, model := range []string{"gpt-5", "empty-alias", "unknown-alias"} {
		ownership, err := svc.ResolveCompositeModelOwnership(context.Background(), groupID, model)
		require.NoError(t, err)
		require.Equal(t, svc_gateway.CompositeModelOwnership{}, ownership, "model=%s", model)
	}

	ownership, err := svc.ResolveCompositeModelOwnership(context.Background(), groupID, "grok-public")
	require.NoError(t, err)
	require.Equal(t, svc_gateway.CompositeModelOwnership{TargetPlatform: svc_contracts.PlatformGrok, Matched: true}, ownership)
}

func TestResolveCompositeModelOwnershipAllowsSamePlatformAndRejectsCrossPlatformAliases(t *testing.T) {
	groupID := int64(7)
	repo := &compositeOwnershipAccountRepo{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformOpenAI, Credentials: map[string]any{"model_mapping": map[string]any{"shared-openai": "gpt-5", "ambiguous": "gpt-5"}}},
			{ID: 2, Platform: svc_contracts.PlatformOpenAI, Credentials: map[string]any{"model_mapping": map[string]any{"shared-openai": "gpt-5.1"}}},
			{ID: 3, Platform: svc_contracts.PlatformDeepseek, Credentials: map[string]any{"model_mapping": map[string]any{"ambiguous": "deepseek-v4-pro"}}},
		},
	}
	svc := &svc_gateway.GatewayService{InternalAccountRepo: repo}

	samePlatform, err := svc.ResolveCompositeModelOwnership(context.Background(), groupID, "shared-openai")
	require.NoError(t, err)
	require.Equal(t, svc_gateway.CompositeModelOwnership{TargetPlatform: svc_contracts.PlatformOpenAI, Matched: true}, samePlatform)

	ambiguous, err := svc.ResolveCompositeModelOwnership(context.Background(), groupID, "ambiguous")
	require.NoError(t, err)
	require.Equal(t, svc_gateway.CompositeModelOwnership{Ambiguous: true}, ambiguous)
}

// Scenario: 只有 OpenAI 网关族的 OAuth 声明方会被标记（API Key 上游可能兼容多协议，
// Anthropic / Antigravity 的 OAuth 在默认 Anthropic handler 中可正常转发）
func TestResolveCompositeModelOwnershipFlagsOpenAIGatewayOAuthClaimants(t *testing.T) {
	groupID := int64(7)
	repo := &compositeOwnershipAccountRepo{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"model_mapping": map[string]any{"gpt-6-astra": "gpt-6-astra"}}},
			{ID: 2, Platform: svc_contracts.PlatformDeepseek, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{"model_mapping": map[string]any{"gpt-6-astra": "deepseek-v4-pro", "apikey-only": "deepseek-v4-pro"}}},
			{ID: 3, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{"model_mapping": map[string]any{"apikey-only": "gpt-5"}}},
			// Antigravity 账号创建时会把默认映射（含 claude-*）写入 model_mapping。
			{ID: 4, Platform: svc_contracts.PlatformAntigravity, Type: svc_contracts.AccountTypeOAuth, Credentials: map[string]any{"model_mapping": map[string]any{"claude-opus-4-8": "claude-opus-4-8"}}},
			{ID: 5, Platform: svc_contracts.PlatformAnthropic, Type: svc_contracts.AccountTypeSetupToken, Credentials: map[string]any{"model_mapping": map[string]any{"claude-opus-4-8": "claude-opus-4-8"}}},
		},
	}
	svc := &svc_gateway.GatewayService{InternalAccountRepo: repo}

	withOAuth, err := svc.ResolveCompositeModelOwnership(context.Background(), groupID, "gpt-6-astra")
	require.NoError(t, err)
	require.Equal(t, svc_gateway.CompositeModelOwnership{Ambiguous: true, OpenAIGatewayOAuthClaimed: true}, withOAuth)

	apiKeyOnly, err := svc.ResolveCompositeModelOwnership(context.Background(), groupID, "apikey-only")
	require.NoError(t, err)
	require.Equal(t, svc_gateway.CompositeModelOwnership{Ambiguous: true}, apiKeyOnly)

	anthropicFamily, err := svc.ResolveCompositeModelOwnership(context.Background(), groupID, "claude-opus-4-8")
	require.NoError(t, err)
	require.Equal(t, svc_gateway.CompositeModelOwnership{Ambiguous: true}, anthropicFamily)
}

func TestNewGatewayServiceWiresCompositeModelOwnershipResolver(t *testing.T) {
	groupID := int64(7)
	repo := &compositeOwnershipAccountRepo{
		accounts: []svc_contracts.Account{{
			ID:          1,
			Platform:    svc_contracts.PlatformDeepseek,
			Credentials: map[string]any{"model_mapping": map[string]any{"reasoning-alias": "deepseek-v4-pro"}},
		}},
	}
	resolver := svc_administration.NewCompositeRouteResolver(nil)
	svc := svc_gateway.NewGatewayService(
		repo,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		resolver,
		nil,
		nil,
	)
	require.Same(t, resolver, svc.CompositeResolver)

	decision, err := resolver.Resolve(context.Background(), groupID, "reasoning-alias", svc_gateway.CompositeRouteEndpointResponses)
	require.NoError(t, err)
	require.True(t, decision.Matched)
	require.Equal(t, svc_contracts.CompositeRouteSourceAccount, decision.Source)
	require.Equal(t, svc_contracts.PlatformDeepseek, decision.TargetPlatform)
}

func TestDetectModelPlatform(t *testing.T) {
	tests := []struct {
		name     string
		model    string
		platform string
		ok       bool
	}{
		{name: "claude", model: "claude-sonnet-4-5", platform: svc_contracts.PlatformAnthropic, ok: true},
		{name: "anthropic prefix", model: "anthropic/claude-opus-4-5", platform: svc_contracts.PlatformAnthropic, ok: true},
		{name: "gpt", model: "gpt-5.1", platform: svc_contracts.PlatformOpenAI, ok: true},
		{name: "o series", model: "o3-mini", platform: svc_contracts.PlatformOpenAI, ok: true},
		{name: "embedding", model: "text-embedding-3-large", platform: svc_contracts.PlatformOpenAI, ok: true},
		{name: "gemini", model: "gemini-3-pro", platform: svc_contracts.PlatformGemini, ok: true},
		{name: "gemini models prefix", model: "models/gemini-2.5-flash", platform: svc_contracts.PlatformGemini, ok: true},
		{name: "learnlm", model: "learnlm-2.0-flash-experimental", platform: svc_contracts.PlatformGemini, ok: true},
		{name: "grok", model: "grok-4", platform: svc_contracts.PlatformGrok, ok: true},
		{name: "xai prefix", model: "xai/grok-4", platform: svc_contracts.PlatformGrok, ok: true},
		{name: "kimi", model: "kimi-k2-thinking", platform: svc_contracts.PlatformKimi, ok: true},
		{name: "kimi code bare k3", model: "K3", platform: svc_contracts.PlatformKimi, ok: true},
		{name: "kimi code bare k3 256k", model: "k3-256k", platform: svc_contracts.PlatformKimi, ok: true},
		{name: "kimi code provider prefix", model: "kimi-code/k3", platform: svc_contracts.PlatformKimi, ok: true},
		{name: "moonshot prefix", model: "moonshot/moonshot-v1-32k", platform: svc_contracts.PlatformKimi, ok: true},
		{name: "zhipu", model: "glm-5.2", platform: svc_contracts.PlatformZhipu, ok: true},
		{name: "deepseek", model: "deepseek-v4-pro", platform: svc_contracts.PlatformDeepseek, ok: true},
		{name: "minimax", model: "MiniMax-M3", platform: svc_contracts.PlatformMiniMax, ok: true},
		{name: "minimax prefix", model: "minimax/MiniMax-M2.5", platform: svc_contracts.PlatformMiniMax, ok: true},
		{name: "abab legacy", model: "abab6.5-chat", platform: svc_contracts.PlatformMiniMax, ok: true},
		{name: "abab7 legacy", model: "abab7-chat-preview", platform: svc_contracts.PlatformMiniMax, ok: true},
		{name: "jev", model: "jev-latest", platform: svc_contracts.PlatformTypeSafe, ok: true},
		{name: "typesafe prefix", model: "typesafe/jev-latest", platform: svc_contracts.PlatformTypeSafe, ok: true},
		{name: "abab unrelated namespace", model: "abab-other", ok: false},
		{name: "unknown k3 alias", model: "k3-preview", ok: false},
		{name: "unknown", model: "llama-4-maverick", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			platform, ok := svc_gateway.DetectModelPlatform(tt.model)
			require.Equal(t, tt.ok, ok)
			require.Equal(t, tt.platform, platform)
		})
	}
}

func TestQuotaPlatformCompositeUsesResolvedOrForceOnly(t *testing.T) {
	apiKey := &svc_contracts.APIKey{Group: &svc_contracts.Group{Platform: svc_contracts.PlatformComposite}}

	require.Equal(t, "", svc_gateway.QuotaPlatform(context.Background(), apiKey))
	require.Equal(t, svc_contracts.PlatformGemini, svc_gateway.QuotaPlatform(svc_identity.WithResolvedTargetPlatform(context.Background(), svc_contracts.PlatformGemini), apiKey))
	require.Equal(t, svc_contracts.PlatformAntigravity, svc_gateway.QuotaPlatform(context.WithValue(context.Background(), ctxkey.ForcePlatform, svc_contracts.PlatformAntigravity), apiKey))

	ctx := svc_identity.WithResolvedTargetPlatform(context.Background(), svc_contracts.PlatformAnthropic)
	ctx = context.WithValue(ctx, ctxkey.ForcePlatform, svc_contracts.PlatformAntigravity)
	require.Equal(t, svc_contracts.PlatformAntigravity, svc_gateway.QuotaPlatform(ctx, apiKey))
}

func TestCompositeGroupSchedulerHasAllCanonicalPlatformBuckets(t *testing.T) {
	seen := make(map[string]struct{})
	for _, bucket := range svc_orchestration.SchedulerCanonicalBuckets(99) {
		seen[bucket.Platform] = struct{}{}
	}
	platforms := make([]string, 0, len(seen))
	for platform := range seen {
		platforms = append(platforms, platform)
	}
	require.ElementsMatch(t,
		[]string{svc_contracts.PlatformAnthropic, svc_contracts.PlatformGemini, svc_contracts.PlatformOpenAI, svc_contracts.PlatformAntigravity, svc_contracts.PlatformGrok, svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo, svc_contracts.PlatformTypeSafe, svc_contracts.PlatformCommandCode, svc_contracts.PlatformCline},
		platforms,
	)
}

func TestCompositeConcretePlatformsIncludeCNProviders(t *testing.T) {
	for _, platform := range []string{svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo, svc_contracts.PlatformTypeSafe, svc_contracts.PlatformCommandCode, svc_contracts.PlatformCline} {
		require.True(t, svc_contracts.IsConcreteRequestPlatform(platform))
		require.True(t, svc_administration.CanCopyAccountsFromGroupPlatform(svc_contracts.PlatformComposite, platform))
	}
}
