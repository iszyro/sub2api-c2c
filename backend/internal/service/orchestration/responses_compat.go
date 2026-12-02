package orchestration

import (
	apicompat "github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	responsescompat "github.com/Wei-Shaw/sub2api/internal/service/responsescompat"
	gin "github.com/gin-gonic/gin"
	gjson "github.com/tidwall/gjson"
)

const CodexImageGenerationBridgeMarker = responsescompat.CodexImageGenerationBridgeMarker

func ApplyCodexOAuthTransform(reqBody map[string]any, isCodexCLI bool, isCompact bool) svc_contracts.CodexTransformResult {
	return responsescompat.ApplyCodexOAuthTransform(reqBody, isCodexCLI, isCompact)
}

func HasCodexImageGenerationFunctionTool(reqBody map[string]any) bool {
	return responsescompat.HasCodexImageGenerationFunctionTool(reqBody)
}

type CodexInputFilterOptions = responsescompat.CodexInputFilterOptions

func FilterCodexInputWithOptions(input []any, opts CodexInputFilterOptions) []any {
	return responsescompat.FilterCodexInputWithOptions(input, opts)
}

type FunctionCallOutputValidation = responsescompat.FunctionCallOutputValidation

func ValidateFunctionCallOutputContextBytes(body []byte) FunctionCallOutputValidation {
	return responsescompat.ValidateFunctionCallOutputContextBytes(body)
}

func ValidateFunctionCallOutputContext(reqBody map[string]any) FunctionCallOutputValidation {
	return responsescompat.ValidateFunctionCallOutputContext(reqBody)
}

func HasToolCallContext(reqBody map[string]any) bool {
	return responsescompat.HasToolCallContext(reqBody)
}

func FunctionCallOutputCallIDs(reqBody map[string]any) []string {
	return responsescompat.FunctionCallOutputCallIDs(reqBody)
}

func HasFunctionCallOutputMissingCallID(reqBody map[string]any) bool {
	return responsescompat.HasFunctionCallOutputMissingCallID(reqBody)
}

func HasItemReferenceForCallIDs(reqBody map[string]any, callIDs []string) bool {
	return responsescompat.HasItemReferenceForCallIDs(reqBody, callIDs)
}

const CodexPythonToolAlias = responsescompat.CodexPythonToolAlias

func GjsonToolsContainWebSearch(tools gjson.Result) bool {
	return responsescompat.GjsonToolsContainWebSearch(tools)
}

func ShouldStripOpenAIResponsesInputItemID(itemType, id string) bool {
	return responsescompat.ShouldStripOpenAIResponsesInputItemID(itemType, id)
}

const OpenAICompatClaudeCodeTodoGuardMarker = responsescompat.OpenAICompatClaudeCodeTodoGuardMarker

func IsExplicitImageGenerationIntent(endpoint string, requestedModel string, body []byte) bool {
	return responsescompat.IsExplicitImageGenerationIntent(endpoint, requestedModel, body)
}

func IsImageGenerationEndpoint(endpoint string) bool {
	return responsescompat.IsImageGenerationEndpoint(endpoint)
}

const OpenAIResponsesInputTextMaxChars = responsescompat.OpenAIResponsesInputTextMaxChars

func SetOpenAIResponsesNamespaceNames(c *gin.Context, names map[string]apicompat.ResponsesNamespaceName) {
	responsescompat.SetOpenAIResponsesNamespaceNames(c, names)
}

func OpenAIResponsesNamespaceNames(c *gin.Context) map[string]apicompat.ResponsesNamespaceName {
	return responsescompat.OpenAIResponsesNamespaceNames(c)
}

func NormalizeOpenAIResponsesLegacyIngress(body []byte) ([]byte, bool, error) {
	return responsescompat.NormalizeOpenAIResponsesLegacyIngress(body)
}

const OpenAIImagesResponsesMainModel = responsescompat.OpenAIImagesResponsesMainModel
