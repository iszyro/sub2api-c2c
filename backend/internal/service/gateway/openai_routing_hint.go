package gateway

import (
	context "context"
	logger "github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gjson "github.com/tidwall/gjson"
	zap "go.uber.org/zap"
	httpguts "golang.org/x/net/http/httpguts"
	http "net/http"
	strings "strings"
)

const OpenAICodexRoutingHintHeader = "x-codex-routing-hint"

// setOpenAICodexRoutingHint mirrors the Codex backend routing-hint contract for
// OpenAI OAuth requests. The request model must already be the final upstream
// slug and serviceTier must already reflect any local policy rewrite/filter.
func SetOpenAICodexRoutingHint(headers http.Header, account *svc_contracts.Account, model string, serviceTier string) {
	if headers == nil {
		return
	}

	// The routing hint is gateway-owned. Strip every spelling before deciding
	// whether to synthesize it so API-key/provider credential paths cannot pass
	// through a caller- or account-override-supplied hint. http.Header.Del only
	// removes the canonical map key; inbound maps can contain raw lowercase keys.
	deleteOpenAIHeaderEqualFold(headers, OpenAICodexRoutingHintHeader)
	if account == nil || !account.IsOpenAIOAuthLike() {
		return
	}

	model = strings.TrimSpace(model)
	if model == "" || strings.ContainsAny(model, ";=") {
		return
	}

	// Codex treats "default" as an explicit standard-routing sentinel, not as a
	// service tier sent to the backend. Fast follows the gateway's existing
	// canonicalization and therefore becomes "priority"; flex and ultrafast
	// stay as themselves.
	canonicalTier := normalizedOpenAIServiceTierValue(serviceTier)
	// Keep the hint to the effective tiers Codex itself selects. default,
	// missing, auto, and scale remain model-only rather than expanding the
	// ChatGPT routing protocol here.
	switch canonicalTier {
	case svc_contracts.OpenAIFastTierPriority, svc_contracts.OpenAIFastTierFlex, svc_contracts.OpenAIFastTierUltrafast:
	default:
		canonicalTier = ""
	}

	hint := "model=" + model
	if canonicalTier != "" {
		hint += ";tier=" + canonicalTier
	}
	if !httpguts.ValidHeaderFieldValue(hint) {
		return
	}
	headers.Set(OpenAICodexRoutingHintHeader, hint)
}

func deleteOpenAIHeaderEqualFold(headers http.Header, name string) {
	if headers == nil {
		return
	}
	name = strings.TrimSpace(name)
	for key := range headers {
		if strings.EqualFold(strings.TrimSpace(key), name) {
			delete(headers, key)
		}
	}
}

func setOpenAICodexRoutingHintFromBody(headers http.Header, account *svc_contracts.Account, body []byte) {
	fields := gjson.GetManyBytes(body, "model", "service_tier")
	SetOpenAICodexRoutingHint(headers, account, fields[0].String(), fields[1].String())
}

// logOpenAIRoutingDiagnostics records only gateway-derived routing state. In
// particular, it deliberately does not include any header values, tokens, or
// credentials because these diagnostics run on authentication-bearing paths.
func logOpenAIRoutingDiagnostics(
	ctx context.Context,
	account *svc_contracts.Account,
	transport string,
	model string,
	serviceTier string,
	hintGenerated bool,
	wsAffinityDecision string,
) {
	if ctx == nil {
		ctx = context.Background()
	}
	accountID := int64(0)
	if account != nil {
		accountID = account.ID
	}

	logger.FromContext(ctx).Debug("openai routing decision",
		zap.String("component", "service.openai_routing"),
		zap.String("transport", strings.TrimSpace(transport)),
		zap.Int64("account_id", accountID),
		zap.String("final_model", strings.TrimSpace(model)),
		zap.String("final_service_tier", normalizedOpenAIServiceTierValue(serviceTier)),
		zap.Bool("routing_hint_generated", hintGenerated),
		zap.String("ws_affinity_decision", strings.TrimSpace(wsAffinityDecision)),
	)
}

func logOpenAIRoutingDiagnosticsFromBody(
	ctx context.Context,
	account *svc_contracts.Account,
	transport string,
	headers http.Header,
	body []byte,
	wsAffinityDecision string,
) {
	fields := gjson.GetManyBytes(body, "model", "service_tier")
	logOpenAIRoutingDiagnostics(
		ctx,
		account,
		transport,
		fields[0].String(),
		fields[1].String(),
		strings.TrimSpace(headers.Get(OpenAICodexRoutingHintHeader)) != "",
		wsAffinityDecision,
	)
}
