package gateway

import (
	context "context"
	json "encoding/json"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	slog "log/slog"
	http "net/http"
	strings "strings"
	time "time"
)

const (
	OpenAIImagesInsufficientBalanceReason  GatewayFailureReason = "openai_images_insufficient_balance"
	OpenAIImagesInsufficientBalanceCode                         = "insufficient_balance"
	OpenAIImagesInsufficientBalanceMessage                      = "Upstream image account has insufficient balance"
	OpenAIImagesBalanceCooldown                                 = 5 * time.Minute
	OpenAIImagesBalanceRateLimitReason                          = "openai_images_insufficient_balance"
)

// isOpenAIImagesInsufficientBalance only accepts explicit values in structured
// error fields. This avoids treating echoed prompts or other arbitrary text as
// an account balance signal.
func IsOpenAIImagesInsufficientBalance(body []byte) bool {
	var value any
	if len(body) == 0 || json.Unmarshal(body, &value) != nil {
		return false
	}
	return hasOpenAIImagesInsufficientBalance(value, 0)
}

func hasOpenAIImagesInsufficientBalance(value any, depth int) bool {
	if depth > 6 {
		return false
	}
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			normalizedKey := strings.ToLower(strings.TrimSpace(key))
			if text, ok := child.(string); ok {
				normalizedValue := strings.ToLower(strings.Trim(strings.TrimSpace(text), "."))
				switch normalizedKey {
				case "errorkey", "error_key", "code":
					if normalizedValue == OpenAIImagesInsufficientBalanceCode {
						return true
					}
				}
			}
			if isOpenAIImagesErrorContainer(normalizedKey) && hasOpenAIImagesInsufficientBalance(child, depth+1) {
				return true
			}
		}
	case []any:
		for _, child := range typed {
			if hasOpenAIImagesInsufficientBalance(child, depth+1) {
				return true
			}
		}
	}
	return false
}

func isOpenAIImagesErrorContainer(key string) bool {
	switch key {
	case "error", "errors", "cause", "detail", "details", "inner", "innererror", "inner_error", "response":
		return true
	default:
		return false
	}
}

func (s *OpenAIGatewayService) coolOpenAIImagesInsufficientBalance(ctx context.Context, account *svc_contracts.Account) {
	if s == nil || s.InternalAccountRepo == nil || account == nil {
		return
	}
	now := time.Now()
	resetAt := now.Add(OpenAIImagesBalanceCooldown)
	SetAccountModelRateLimitSnapshot(account, OpenAIImageGenerationRateLimitKey, resetAt, OpenAIImagesBalanceRateLimitReason, now)
	if err := s.InternalAccountRepo.SetModelRateLimit(ctx, account.ID, OpenAIImageGenerationRateLimitKey, resetAt, OpenAIImagesBalanceRateLimitReason); err != nil {
		slog.Warn("openai_images_balance_cooldown_failed", "account_id", account.ID, "error", err)
	}
}

func newOpenAIImagesInsufficientBalanceFailoverError(statusCode int, headers http.Header, body []byte) *UpstreamFailoverError {
	return &UpstreamFailoverError{
		StatusCode:        statusCode,
		ResponseHeaders:   headers.Clone(),
		ResponseBody:      body,
		Reason:            OpenAIImagesInsufficientBalanceReason,
		ClientStatusCode:  402,
		ClientMessage:     OpenAIImagesInsufficientBalanceMessage,
		NextAccountAction: NextAccountRetry,
	}
}
