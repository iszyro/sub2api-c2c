package gateway

import (
	responsestools "github.com/Wei-Shaw/sub2api/internal/service/responsestools"
)

func sanitizeOpenAIResponsesToolSchemasForPlatform(body []byte, platform string) ([]byte, bool, error) {
	return responsestools.SanitizeOpenAIResponsesToolSchemasForPlatform(body, platform)
}

func sanitizeOpenAIResponsesToolSchemaPatterns(body []byte) ([]byte, bool, error) {
	return responsestools.SanitizeOpenAIResponsesToolSchemaPatterns(body)
}

func sanitizeOpenAIResponsesToolParameterTypes(body []byte) ([]byte, bool, error) {
	return responsestools.SanitizeOpenAIResponsesToolParameterTypes(body)
}
