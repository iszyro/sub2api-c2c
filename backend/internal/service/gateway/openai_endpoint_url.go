package gateway

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func buildOpenAIResponsesInputTokensURL(base string) string {
	return svc_contracts.BuildOpenAIEndpointURL(base, "/v1/responses/input_tokens")
}
