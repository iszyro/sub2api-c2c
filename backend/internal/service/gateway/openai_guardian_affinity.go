package gateway

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gin "github.com/gin-gonic/gin"
	gjson "github.com/tidwall/gjson"
	strings "strings"
)

const (
	CodexAutoReviewModel      = "codex-auto-review"
	OpenAISubagentHeader      = "x-openai-subagent"
	CodexParentThreadIDHeader = "x-codex-parent-thread-id"
	CodexTurnMetadataHeader   = "x-codex-turn-metadata"
)

type OpenAIGuardianParentAffinityContextKey struct{}

type OpenAIGuardianParentAffinity struct {
	CurrentSessionHash string `json:"-" yaml:"-" xml:"-"`
	legacySessionHash  string
}

// WithOpenAIGuardianParentAffinity records a Codex review request's parent
// thread as a routing hint. The hint is resolved against the current group's
// sticky-session namespace later; client headers never carry an account ID.
func WithOpenAIGuardianParentAffinity(ctx context.Context, c *gin.Context, body []byte, requestedModel string) context.Context {
	if ctx == nil || c == nil || !strings.EqualFold(strings.TrimSpace(requestedModel), CodexAutoReviewModel) {
		return ctx
	}

	headerMetadata := c.GetHeader(CodexTurnMetadataHeader)
	bodyMetadata := svc_contracts.OpenAIRequestPayloadView(body).Get("client_metadata.x-codex-turn-metadata").String()
	if !hasUnambiguousOpenAICodexReviewSubagent(
		c.GetHeader(OpenAISubagentHeader),
		codexSubagentKindFromMetadata(headerMetadata),
		codexSubagentKindFromMetadata(bodyMetadata),
	) {
		return ctx
	}

	parentID := ""
	for _, candidate := range []string{
		strings.TrimSpace(c.GetHeader(CodexParentThreadIDHeader)),
		codexParentThreadIDFromMetadata(headerMetadata),
		codexParentThreadIDFromMetadata(bodyMetadata),
	} {
		if candidate == "" {
			continue
		}
		if parentID != "" && parentID != candidate {
			return ctx
		}
		parentID = candidate
	}
	if parentID == "" {
		return ctx
	}

	currentHash, legacyHash := DeriveOpenAISessionHashes(parentID)
	if currentHash == "" {
		return ctx
	}
	return context.WithValue(ctx, OpenAIGuardianParentAffinityContextKey{}, OpenAIGuardianParentAffinity{
		CurrentSessionHash: currentHash,
		legacySessionHash:  legacyHash,
	})
}

func codexParentThreadIDFromMetadata(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || !gjson.Valid(raw) {
		return ""
	}
	return strings.TrimSpace(gjson.Get(raw, "parent_thread_id").String())
}

func codexSubagentKindFromMetadata(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || !gjson.Valid(raw) {
		return ""
	}
	return strings.TrimSpace(gjson.Get(raw, "subagent_kind").String())
}

func hasUnambiguousOpenAICodexReviewSubagent(candidates ...string) bool {
	subagent := ""
	for _, candidate := range candidates {
		candidate = strings.ToLower(strings.TrimSpace(candidate))
		if candidate == "" {
			continue
		}
		if subagent != "" && subagent != candidate {
			return false
		}
		subagent = candidate
	}
	return subagent == "guardian" || subagent == "review"
}

func OpenAIGuardianParentAffinityFromContext(ctx context.Context) (OpenAIGuardianParentAffinity, bool) {
	if ctx == nil {
		return OpenAIGuardianParentAffinity{}, false
	}
	affinity, ok := ctx.Value(OpenAIGuardianParentAffinityContextKey{}).(OpenAIGuardianParentAffinity)
	return affinity, ok && affinity.CurrentSessionHash != ""
}

func preserveOpenAIGuardianParentBinding(ctx context.Context, sessionHash string) bool {
	affinity, ok := OpenAIGuardianParentAffinityFromContext(ctx)
	if !ok {
		return false
	}
	sessionHash = strings.TrimSpace(sessionHash)
	return sessionHash != "" && (sessionHash == affinity.CurrentSessionHash || sessionHash == affinity.legacySessionHash)
}

func (s *OpenAIGatewayService) resolveOpenAIGuardianParentAccountID(ctx context.Context, groupID *int64) int64 {
	if s == nil || s.Cache == nil {
		return 0
	}
	affinity, ok := OpenAIGuardianParentAffinityFromContext(ctx)
	if !ok {
		return 0
	}
	lookupCtx := WithOpenAILegacySessionHash(ctx, affinity.legacySessionHash)
	accountID, err := s.GetStickySessionAccountID(lookupCtx, groupID, affinity.CurrentSessionHash)
	if err != nil || accountID <= 0 {
		return 0
	}
	return accountID
}
