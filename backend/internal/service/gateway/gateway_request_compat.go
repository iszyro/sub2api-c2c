package gateway

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gatewayrequest "github.com/Wei-Shaw/sub2api/internal/service/gatewayrequest"
	gjson "github.com/tidwall/gjson"
)

type SessionContext = gatewayrequest.SessionContext

type RequestBodyRef = gatewayrequest.RequestBodyRef

func NewRequestBodyRef(data []byte) *RequestBodyRef { return gatewayrequest.NewRequestBodyRef(data) }

func DescribeInvalidJSON(body []byte) error { return gatewayrequest.DescribeInvalidJSON(body) }

func NormalizeSessionUserAgent(raw string) string {
	return gatewayrequest.NormalizeSessionUserAgent(raw)
}

func ParseGatewayRequest(body *RequestBodyRef, protocol string) (*svc_contracts.ParsedRequest, error) {
	return gatewayrequest.ParseGatewayRequest(body, protocol)
}

func sliceRawFromBody(body []byte, r gjson.Result) []byte {
	return gatewayrequest.SliceRawFromBody(body, r)
}

func StripEmptyTextBlocks(body []byte) []byte { return gatewayrequest.StripEmptyTextBlocks(body) }

func isClaude55SignedThinkingModel(model string) bool {
	return gatewayrequest.IsClaude55SignedThinkingModel(model)
}

func ValidateClaude55Request(body []byte, model string) error {
	return gatewayrequest.ValidateClaude55Request(body, model)
}

func FilterThinkingBlocks(body []byte, mappedModel string) []byte {
	return gatewayrequest.FilterThinkingBlocks(body, mappedModel)
}

func FilterThinkingBlocksForRetry(body []byte, mappedModel string) []byte {
	return gatewayrequest.FilterThinkingBlocksForRetry(body, mappedModel)
}

func SanitizeAnthropicBodyForBetaTokens(body []byte, anthropicBetaHeader string) ([]byte, bool) {
	return gatewayrequest.SanitizeAnthropicBodyForBetaTokens(body, anthropicBetaHeader)
}

func AnthropicBetaTokensContains(header, token string) bool {
	return gatewayrequest.AnthropicBetaTokensContains(header, token)
}

func FilterSignatureSensitiveBlocksForRetry(body []byte, mappedModel string) []byte {
	return gatewayrequest.FilterSignatureSensitiveBlocksForRetry(body, mappedModel)
}

func NormalizeClaudeOutputEffort(raw string) *string {
	return gatewayrequest.NormalizeClaudeOutputEffort(raw)
}

func DefaultEffortForThinkingEnabled(mappedModel string) *string {
	return gatewayrequest.DefaultEffortForThinkingEnabled(mappedModel)
}

func OpenAIBodyHasThinkingEnabled(body []byte) bool {
	return gatewayrequest.OpenAIBodyHasThinkingEnabled(body)
}

func ApplyThinkingEnabledFallback(effort *string, body []byte, mappedModel string) *string {
	return gatewayrequest.ApplyThinkingEnabledFallback(effort, body, mappedModel)
}

func NormalizeGLMOpenAIReasoningEffort(body []byte, mappedModel string) ([]byte, bool) {
	return gatewayrequest.NormalizeGLMOpenAIReasoningEffort(body, mappedModel)
}

func NormalizeGLM53AnthropicThinking(body []byte, mappedModel string) ([]byte, bool) {
	return gatewayrequest.NormalizeGLM53AnthropicThinking(body, mappedModel)
}

const BudgetRectifyBudgetTokens = gatewayrequest.BudgetRectifyBudgetTokens

const BudgetRectifyMaxTokens = gatewayrequest.BudgetRectifyMaxTokens

const BudgetRectifyMinMaxTokens = gatewayrequest.BudgetRectifyMinMaxTokens

func isThinkingBudgetConstraintError(errMsg string) bool {
	return gatewayrequest.IsThinkingBudgetConstraintError(errMsg)
}

func RectifyThinkingBudget(body []byte) ([]byte, bool) {
	return gatewayrequest.RectifyThinkingBudget(body)
}

func NormalizeChineseLLMThinking(body []byte, mappedModel string) ([]byte, bool) {
	return gatewayrequest.NormalizeChineseLLMThinking(body, mappedModel)
}

type ThinkingProtocol = gatewayrequest.ThinkingProtocol

const ThinkingProtocolUnknown = gatewayrequest.ThinkingProtocolUnknown

const ThinkingProtocolAnthropicStrict = gatewayrequest.ThinkingProtocolAnthropicStrict

const ThinkingProtocolPassbackRequired = gatewayrequest.ThinkingProtocolPassbackRequired

func ResolveThinkingProtocol(modelID string) ThinkingProtocol {
	return gatewayrequest.ResolveThinkingProtocol(modelID)
}

func ShouldPreFilterThinkingBlocks(modelID string) bool {
	return gatewayrequest.ShouldPreFilterThinkingBlocks(modelID)
}

func ShouldRectifyThinkingSignatureError(modelID string) bool {
	return gatewayrequest.ShouldRectifyThinkingSignatureError(modelID)
}

func ShouldApplyRetryFilters(modelID string) bool {
	return gatewayrequest.ShouldApplyRetryFilters(modelID)
}
