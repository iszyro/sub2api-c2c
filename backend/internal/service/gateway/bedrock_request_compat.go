package gateway

import (
	bedrockcompat "github.com/Wei-Shaw/sub2api/internal/service/bedrockcompat"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func BedrockCrossRegionPrefix(region string) string {
	return bedrockcompat.BedrockCrossRegionPrefix(region)
}

func AdjustBedrockModelRegionPrefix(modelID, region string) string {
	return bedrockcompat.AdjustBedrockModelRegionPrefix(modelID, region)
}

func PrepareBedrockRequestBody(body []byte, modelID string, betaHeader string) ([]byte, error) {
	return bedrockcompat.PrepareBedrockRequestBody(body, modelID, betaHeader)
}

func PrepareBedrockRequestBodyWithTokens(body []byte, modelID string, betaTokens []string, ccCompat bool) ([]byte, error) {
	return bedrockcompat.PrepareBedrockRequestBodyWithTokens(body, modelID, betaTokens, ccCompat)
}

func ResolveBedrockBetaTokens(betaHeader string, body []byte, modelID string) []string {
	return bedrockcompat.ResolveBedrockBetaTokens(betaHeader, body, modelID)
}

func IsBedrockClaude45OrNewer(modelID string) bool {
	return bedrockcompat.IsBedrockClaude45OrNewer(modelID)
}

func parseAnthropicBetaHeader(header string) []string {
	return bedrockcompat.ParseAnthropicBetaHeader(header)
}

func BedrockModelSupportsToolSearch(modelID string) bool {
	return bedrockcompat.BedrockModelSupportsToolSearch(modelID)
}

func IsBedrockOpus47OrNewer(modelID string) bool {
	return bedrockcompat.IsBedrockOpus47OrNewer(modelID)
}

func SanitizeBedrockThinking(body []byte, modelID string) []byte {
	return bedrockcompat.SanitizeBedrockThinking(body, modelID)
}

func sanitizeBedrockToolUseIDs(body []byte) []byte {
	return bedrockcompat.SanitizeBedrockToolUseIDs(body)
}

func SanitizeBedrockCCFields(body []byte) []byte { return bedrockcompat.SanitizeBedrockCCFields(body) }

func sanitizeBedrockCCBetaTokens(body []byte, modelID string) []byte {
	return bedrockcompat.SanitizeBedrockCCBetaTokens(body, modelID)
}

var _ bedrockcompat.AccountSource = (*svc_contracts.Account)(nil)
