package gateway

import (
	context "context"

	http "net/http"

	strings "strings"
	time "time"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// grokRetryableOnSameAccount marks transient 429 classes for the shared
// failover loop. Capacity and ordinary throttles are request/model pressure,
// not evidence that the credential is invalid, so a bounded retry on the same
// account is preferable before switching accounts. Free-usage and billing
// exhaustion deliberately skip same-account retry and fail over immediately.
func GrokRetryableOnSameAccount(account *svc_contracts.Account, statusCode int, responseBody []byte) bool {
	if account == nil || !account.IsGrok() {
		return false
	}
	decision := svc_contracts.ClassifyGrokUpstreamFailure(statusCode, responseBody, "")
	switch decision.Class {
	case svc_contracts.GrokFailureFreeUsage, svc_contracts.GrokFailureBilling, svc_contracts.GrokFailureCompatibility:
		// Quota/entitlement exhaustion is account state, not transient
		// pressure. Retrying the same account only repeats the failure.
		return false
	case svc_contracts.GrokFailureModelCapacity:
		if statusCode == http.StatusTooManyRequests {
			return true
		}
	}
	return account.IsPoolMode() && account.IsPoolModeRetryableStatus(statusCode)
}

func GrokSameAccountRetryMetadata(account *svc_contracts.Account, statusCode int, responseBody []byte) (bool, time.Duration, time.Time, int) {
	if !GrokRetryableOnSameAccount(account, statusCode, responseBody) {
		return false, 0, time.Time{}, 0
	}
	decision := svc_contracts.ClassifyGrokUpstreamFailure(statusCode, responseBody, "")
	if decision.Class != svc_contracts.GrokFailureModelCapacity {
		return true, 0, time.Time{}, 0
	}
	// The error is reconstructed after every upstream attempt, so a deadline
	// stored on the error cannot provide a request-wide window. Cap capacity
	// retries explicitly to one replay; this remains effective even when the
	// first attempt itself takes longer than the nominal 30-second window.
	return true, 500 * time.Millisecond, time.Now().Add(30 * time.Second), 1
}

// shouldMarkGrokTeamModelRateLimit controls the process-local sibling-account
// overlay. Model-capacity responses are request pressure, not a team quota;
// marking them would hide healthy sibling credentials while the bounded
// same-account retry is still in progress. Ordinary 429s and free-usage
// exhaustion retain the existing quota/team isolation behavior.
func ShouldMarkGrokTeamModelRateLimit(statusCode int, responseBody []byte) bool {
	decision := svc_contracts.ClassifyGrokUpstreamFailure(statusCode, responseBody, "")
	if decision.Class == svc_contracts.GrokFailureModelCapacity {
		return false
	}
	return statusCode == http.StatusTooManyRequests || decision.Class == svc_contracts.GrokFailureFreeUsage
}

// applyGrokUpstreamFailureDecision maps a classification onto existing account
// health helpers. Returns true when the decision fully handled the error path
// (caller should not apply the status-code switch defaults again).
func (s *OpenAIGatewayService) applyGrokUpstreamFailureDecision(
	ctx context.Context,
	account *svc_contracts.Account,
	decision svc_contracts.GrokUpstreamFailureDecision,
) bool {
	if s == nil || account == nil || !decision.ShouldCooldown || decision.Cooldown <= 0 {
		return false
	}
	// Keep reasons short and stable for ops UI / temp_unschedulable_reason.
	var reason string
	switch decision.Class {
	case svc_contracts.GrokFailureFreeUsage:
		reason = "grok free usage exhausted"
		// Model-scoped free usage: soft-block only the named model so other
		// models on the same account remain pickable (grok2api ModelQuotaBlock).
		low := strings.ToLower(decision.Reason)
		if decision.Model != "" && IsGrokModelSpecificFreeUsage(low, decision.Model) {
			until := time.Now().Add(decision.Cooldown)
			MarkGrokModelQuotaBlock(account.ID, decision.Model, until)
			// The upstream explicitly scoped exhaustion to this model, so an
			// account-wide cool would incorrectly take healthy sibling models out
			// of rotation.
			return true
		}
	case svc_contracts.GrokFailureBilling:
		low := strings.ToLower(decision.Reason)
		if strings.Contains(low, "spending") || strings.Contains(low, "credits") {
			// Spending-limit/credit exhaustion is a billing-window condition. Keep
			// the account recoverable and let the normal rate-limit recovery clear it.
			s.rateLimitGrok(ctx, account, svc_contracts.GrokSpendingLimitResetAt(account, time.Now()))
			return true
		}
		// Keep the historical 402/payment reason for ops UI + regression tests.
		reason = "grok payment required"
	case svc_contracts.GrokFailureEmptyUpstream:
		reason = "grok empty model output"
	case svc_contracts.GrokFailureModelCapacity:
		// Capacity is scoped to the requested model. Never persist an account-wide
		// unschedulable state for this transient class; the failover loop performs
		// a bounded same-account retry before selecting another account.
		_ = persistGrokTransientModelCooldown(account, decision)
		return true
	case svc_contracts.GrokFailureRateLimit:
		// Pure 429 without free-usage language keeps the existing rate-limit
		// snapshot path (Retry-After / quota headers). Body-only rate-limit
		// phrasing still cools here via ShouldCooldown from the classifier, but
		// the handler only invokes this for non-RateLimit classes.
		return false
	case svc_contracts.GrokFailureServer:
		reason = "grok upstream temporary error"
	case svc_contracts.GrokFailureCompatibility:
		// Deliberately no account mutation. The caller uses ShouldFailover to
		// retry another account; cooling a pool for a request-shape mismatch
		// would remove healthy accounts.
		return true
	default:
		return false
	}
	s.tempUnscheduleGrok(ctx, account, decision.Cooldown, reason)
	return true
}
