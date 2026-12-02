package accountusage

import (
	context "context"
	json "encoding/json"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	log "log"
	strings "strings"
	sync "sync"
	time "time"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

const geminiQuotaCacheTTL = time.Minute

type GeminiQuotaOverridesV1 struct {
	Tiers map[string]config.GeminiTierQuotaConfig `json:"tiers"`
}

type GeminiQuotaOverridesV2 struct {
	QuotaRules map[string]svc_contracts.GeminiQuotaRuleOverride `json:"quota_rules"`
}

type GeminiQuotaService struct {
	cfg         *config.Config
	settingRepo svc_contracts.SettingRepository
	mu          sync.Mutex
	cachedAt    time.Time
	policy      *svc_contracts.GeminiQuotaPolicy
}

func NewGeminiQuotaService(cfg *config.Config, settingRepo svc_contracts.SettingRepository) *GeminiQuotaService {
	return &GeminiQuotaService{
		cfg:         cfg,
		settingRepo: settingRepo,
	}
}

func (s *GeminiQuotaService) Policy(ctx context.Context) *svc_contracts.GeminiQuotaPolicy {
	if s == nil {
		return svc_contracts.NewGeminiQuotaPolicy()
	}

	now := time.Now()
	s.mu.Lock()
	if s.policy != nil && now.Sub(s.cachedAt) < geminiQuotaCacheTTL {
		policy := s.policy
		s.mu.Unlock()
		return policy
	}
	s.mu.Unlock()

	policy := svc_contracts.NewGeminiQuotaPolicy()
	if s.cfg != nil {
		policy.ApplyOverrides(s.cfg.Gemini.Quota.Tiers)
		if strings.TrimSpace(s.cfg.Gemini.Quota.Policy) != "" {
			raw := []byte(s.cfg.Gemini.Quota.Policy)
			var overridesV2 GeminiQuotaOverridesV2
			if err := json.Unmarshal(raw, &overridesV2); err == nil && len(overridesV2.QuotaRules) > 0 {
				policy.ApplyQuotaRulesOverrides(overridesV2.QuotaRules)
			} else {
				var overridesV1 GeminiQuotaOverridesV1
				if err := json.Unmarshal(raw, &overridesV1); err != nil {
					log.Printf("gemini quota: parse config policy failed: %v", err)
				} else {
					policy.ApplyOverrides(overridesV1.Tiers)
				}
			}
		}
	}

	if s.settingRepo != nil {
		value, err := s.settingRepo.GetValue(ctx, svc_contracts.SettingKeyGeminiQuotaPolicy)
		if err != nil && !errors.Is(err, svc_contracts.ErrSettingNotFound) {
			log.Printf("gemini quota: load setting failed: %v", err)
		} else if strings.TrimSpace(value) != "" {
			raw := []byte(value)
			var overridesV2 GeminiQuotaOverridesV2
			if err := json.Unmarshal(raw, &overridesV2); err == nil && len(overridesV2.QuotaRules) > 0 {
				policy.ApplyQuotaRulesOverrides(overridesV2.QuotaRules)
			} else {
				var overridesV1 GeminiQuotaOverridesV1
				if err := json.Unmarshal(raw, &overridesV1); err != nil {
					log.Printf("gemini quota: parse setting failed: %v", err)
				} else {
					policy.ApplyOverrides(overridesV1.Tiers)
				}
			}
		}
	}

	s.mu.Lock()
	s.policy = policy
	s.cachedAt = now
	s.mu.Unlock()

	return policy
}

func (s *GeminiQuotaService) QuotaForAccount(ctx context.Context, account *svc_contracts.Account) (svc_contracts.GeminiQuota, bool) {
	if account == nil || account.Platform != svc_contracts.PlatformGemini {
		return svc_contracts.GeminiQuota{}, false
	}

	// Map (oauth_type + tier_id) to a canonical policy tier key.
	// This keeps the policy table stable even if upstream tier_id strings vary.
	tierKey := geminiQuotaTierKeyForAccount(account)
	if tierKey == "" {
		return svc_contracts.GeminiQuota{}, false
	}

	policy := s.Policy(ctx)
	return policy.QuotaForTier(tierKey)
}

func (s *GeminiQuotaService) CooldownForTier(ctx context.Context, tierID string) time.Duration {
	policy := s.Policy(ctx)
	return policy.CooldownForTier(tierID)
}

func (s *GeminiQuotaService) CooldownForAccount(ctx context.Context, account *svc_contracts.Account) time.Duration {
	if s == nil || account == nil || account.Platform != svc_contracts.PlatformGemini {
		return 5 * time.Minute
	}
	tierKey := geminiQuotaTierKeyForAccount(account)
	if strings.TrimSpace(tierKey) == "" {
		return 5 * time.Minute
	}
	return s.CooldownForTier(ctx, tierKey)
}

func geminiQuotaTierKeyForAccount(account *svc_contracts.Account) string {
	if account == nil || account.Platform != svc_contracts.PlatformGemini {
		return ""
	}
	// 本地模拟配额只适用于按 Google 账号等级限额的通道；第三方上游与 Vertex 按量付费不套用。
	if account.IsGeminiThirdPartyAPIKey() || account.IsVertexServiceAccount() {
		return ""
	}

	// Note: GeminiOAuthType() already defaults legacy (project_id present) to code_assist.
	oauthType := strings.ToLower(strings.TrimSpace(account.GeminiOAuthType()))
	rawTier := strings.TrimSpace(account.GeminiTierID())

	// Prefer the canonical tier stored in credentials.
	if tierID := canonicalGeminiTierIDForOAuthType(oauthType, rawTier); tierID != "" && tierID != GeminiTierGoogleOneUnknown {
		return tierID
	}

	// Fallback defaults when tier_id is missing or unknown.
	switch oauthType {
	case "google_one":
		return svc_contracts.GeminiTierGoogleOneFree
	case "code_assist":
		return svc_contracts.GeminiTierGCPStandard
	case "ai_studio":
		return svc_contracts.GeminiTierAIStudioFree
	default:
		// API Key accounts (type=apikey) have empty oauth_type and are treated as AI Studio.
		return svc_contracts.GeminiTierAIStudioFree
	}
}
