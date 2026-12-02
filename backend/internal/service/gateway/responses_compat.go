package gateway

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	apicompat "github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	responsescompat "github.com/Wei-Shaw/sub2api/internal/service/responsescompat"
	gin "github.com/gin-gonic/gin"
	gjson "github.com/tidwall/gjson"
)

type CodexOAuthTransformOptions = responsescompat.CodexOAuthTransformOptions

var OpenAIChatGPTInternalUnsupportedFields = responsescompat.OpenAIChatGPTInternalUnsupportedFields

func applyCodexOAuthTransformWithOptions(reqBody map[string]any, opts CodexOAuthTransformOptions) svc_contracts.CodexTransformResult {
	return responsescompat.ApplyCodexOAuthTransformWithOptions(reqBody, opts)
}

func isCodexSparkModel(model string) bool { return responsescompat.IsCodexSparkModel(model) }

func HasOpenAIImageGenerationTool(reqBody map[string]any) bool {
	return responsescompat.HasOpenAIImageGenerationTool(reqBody)
}

func stripOpenAIImageGenerationTools(reqBody map[string]any) bool {
	return responsescompat.StripOpenAIImageGenerationTools(reqBody)
}

func StripOpenAIImageGenerationToolsFromRawPayload(payload []byte) ([]byte, bool, error) {
	return responsescompat.StripOpenAIImageGenerationToolsFromRawPayload(payload)
}

func stripCodexSparkImageGenerationTools(reqBody map[string]any) bool {
	return responsescompat.StripCodexSparkImageGenerationTools(reqBody)
}

func validateCodexSparkInput(reqBody map[string]any, model string) error {
	return responsescompat.ValidateCodexSparkInput(reqBody, model)
}

func normalizeOpenAIResponsesImageGenerationTools(reqBody map[string]any) bool {
	return responsescompat.NormalizeOpenAIResponsesImageGenerationTools(reqBody)
}

func normalizeOpenAIResponseFormatSchemas(reqBody map[string]any) bool {
	return responsescompat.NormalizeOpenAIResponseFormatSchemas(reqBody)
}

func ensureOpenAIResponsesImageGenerationTool(reqBody map[string]any) bool {
	return responsescompat.EnsureOpenAIResponsesImageGenerationTool(reqBody)
}

func ensureOpenAIResponsesImageGenerationToolChoiceAuto(reqBody map[string]any) bool {
	return responsescompat.EnsureOpenAIResponsesImageGenerationToolChoiceAuto(reqBody)
}

func applyCodexImageGenerationBridgeInstructions(reqBody map[string]any) bool {
	return responsescompat.ApplyCodexImageGenerationBridgeInstructions(reqBody)
}

func validateOpenAIResponsesImageModel(reqBody map[string]any, model string) error {
	return responsescompat.ValidateOpenAIResponsesImageModel(reqBody, model)
}

func NormalizeOpenAIResponsesImageOnlyModel(reqBody map[string]any) bool {
	return responsescompat.NormalizeOpenAIResponsesImageOnlyModel(reqBody)
}

func SupportsVerbosity(model string) bool { return responsescompat.SupportsVerbosity(model) }

func extractPromptLikeInstructionsFromInput(reqBody map[string]any) string {
	return responsescompat.ExtractPromptLikeInstructionsFromInput(reqBody)
}

func DefaultCodexSynthInstructions(model string) string {
	return responsescompat.DefaultCodexSynthInstructions(model)
}

type ToolContinuationSignals = responsescompat.ToolContinuationSignals

func isCodexToolCallContextItemType(typ string) bool {
	return responsescompat.IsCodexToolCallContextItemType(typ)
}

func isCodexToolCallOutputItemType(typ string) bool {
	return responsescompat.IsCodexToolCallOutputItemType(typ)
}

func NeedsToolContinuation(reqBody map[string]any) bool {
	return responsescompat.NeedsToolContinuation(reqBody)
}

func AnalyzeToolContinuationSignals(reqBody map[string]any) ToolContinuationSignals {
	return responsescompat.AnalyzeToolContinuationSignals(reqBody)
}

type ToolCallOutputContextCoverage = responsescompat.ToolCallOutputContextCoverage

func AnalyzeToolCallOutputContextCoverageBytes(body []byte) ToolCallOutputContextCoverage {
	return responsescompat.AnalyzeToolCallOutputContextCoverageBytes(body)
}

func HasFunctionCallOutput(reqBody map[string]any) bool {
	return responsescompat.HasFunctionCallOutput(reqBody)
}

func aliasOpenAIOAuthReservedToolNamesBody(body []byte) ([]byte, map[string]string, bool, error) {
	return responsescompat.AliasOpenAIOAuthReservedToolNamesBody(body)
}

func setCodexToolNameReverse(c *gin.Context, reverse map[string]string) {
	responsescompat.SetCodexToolNameReverse(c, reverse)
}

func mergeCodexToolNameReverse(c *gin.Context, reverse map[string]string) {
	responsescompat.MergeCodexToolNameReverse(c, reverse)
}

func updateCodexToolNameReverseForWSFrame(c *gin.Context, frame []byte, reverse map[string]string) {
	responsescompat.UpdateCodexToolNameReverseForWSFrame(c, frame, reverse)
}

func restoreCodexToolNamesFromContext(c *gin.Context, data []byte) []byte {
	return responsescompat.RestoreCodexToolNamesFromContext(c, data)
}

func restoreCodexToolNamesFromSSEContext(c *gin.Context, data []byte, eventType string) []byte {
	return responsescompat.RestoreCodexToolNamesFromSSEContext(c, data, eventType)
}

func ensureOpenAIOAuthWebSearchToolForHistoryBody(body []byte, responsesLite bool) ([]byte, bool, error) {
	return responsescompat.EnsureOpenAIOAuthWebSearchToolForHistoryBody(body, responsesLite)
}

func shouldStripOpenAIResponsesNonPairCallID(itemType string) bool {
	return responsescompat.ShouldStripOpenAIResponsesNonPairCallID(itemType)
}

func SanitizeOpenAIResponsesInputItemIDs(body []byte) ([]byte, bool, error) {
	return responsescompat.SanitizeOpenAIResponsesInputItemIDs(body)
}

func isOpenAICompatMessagesBridgeBody(body []byte) bool {
	return responsescompat.IsOpenAICompatMessagesBridgeBody(body)
}

func setOpenAICompatMessagesBridgeContext(c *gin.Context, enabled bool) {
	responsescompat.SetOpenAICompatMessagesBridgeContext(c, enabled)
}

func IsOpenAICompatMessagesBridgeContext(c *gin.Context) bool {
	return responsescompat.IsOpenAICompatMessagesBridgeContext(c)
}

func appendOpenAICompatClaudeCodeTodoGuard(req *apicompat.ResponsesRequest) bool {
	return responsescompat.AppendOpenAICompatClaudeCodeTodoGuard(req)
}

func appendOpenAICompatClaudeCodeTodoGuardToRequestBody(reqBody map[string]any) bool {
	return responsescompat.AppendOpenAICompatClaudeCodeTodoGuardToRequestBody(reqBody)
}

const OpenAIResponsesEndpoint = responsescompat.OpenAIResponsesEndpoint

const ResponsesLiteHeader = responsescompat.ResponsesLiteHeader

const ResponsesLiteHeaderKey = responsescompat.ResponsesLiteHeaderKey

const responsesLiteWSMetadataKey = responsescompat.ResponsesLiteWSMetadataKey

func IsOpenAIResponsesLiteHeader(value string) bool {
	return responsescompat.IsOpenAIResponsesLiteHeader(value)
}

func IsOpenAIResponsesLiteWebSocketPayload(body []byte) bool {
	return responsescompat.IsOpenAIResponsesLiteWebSocketPayload(body)
}

func ImageGenerationPermissionMessage() string {
	return responsescompat.ImageGenerationPermissionMessage()
}

func IsImageGenerationIntent(endpoint string, requestedModel string, body []byte) bool {
	return responsescompat.IsImageGenerationIntent(endpoint, requestedModel, body)
}

func IsImageGenerationIntentForPlatform(endpoint string, requestedModel string, body []byte, platform string) bool {
	return responsescompat.IsImageGenerationIntentForPlatform(endpoint, requestedModel, body, platform)
}

func IsImageGenerationIntentMap(endpoint string, requestedModel string, reqBody map[string]any) bool {
	return responsescompat.IsImageGenerationIntentMap(endpoint, requestedModel, reqBody)
}

func openAIRequestBodyHasImageGenerationDeclaration(body []byte) bool {
	return responsescompat.OpenAIRequestBodyHasImageGenerationDeclaration(body)
}

func openAIRequestBodyImageGenerationToolNeedsNormalization(body []byte) bool {
	return responsescompat.OpenAIRequestBodyImageGenerationToolNeedsNormalization(body)
}

type OpenAIResponsesImageBillingConfig = responsescompat.OpenAIResponsesImageBillingConfig

func resolveOpenAIResponsesImageBillingConfigDetailed(reqBody map[string]any, fallbackModel string) (OpenAIResponsesImageBillingConfig, error) {
	return responsescompat.ResolveOpenAIResponsesImageBillingConfigDetailed(reqBody, fallbackModel)
}

func ResolveOpenAIResponsesImageBillingConfigDetailedFromBody(body []byte, fallbackModel string) (OpenAIResponsesImageBillingConfig, error) {
	return responsescompat.ResolveOpenAIResponsesImageBillingConfigDetailedFromBody(body, fallbackModel)
}

func sanitizeOpenAIResponsesOrphanToolOutputs(reqBody map[string]any, input []any, hasPreviousResponseID bool) bool {
	return responsescompat.SanitizeOpenAIResponsesOrphanToolOutputs(reqBody, input, hasPreviousResponseID)
}

func truncateOpenAIResponsesInputText(body map[string]any) bool {
	return responsescompat.TruncateOpenAIResponsesInputText(body)
}

func openAIResponsesInputMayNeedTruncation(body []byte) bool {
	return responsescompat.OpenAIResponsesInputMayNeedTruncation(body)
}

func replaceOpenAIRawInput(body []byte, input gjson.Result, items []string) []byte {
	return responsescompat.ReplaceOpenAIRawInput(body, input, items)
}

func hasDuplicateJSONObjectKeys(object gjson.Result) bool {
	return responsescompat.HasDuplicateJSONObjectKeys(object)
}

type OpenAIResponsesLiteValidationError = responsescompat.OpenAIResponsesLiteValidationError

func normalizeOpenAIResponsesLiteToolsPayload(body []byte) ([]byte, bool, error) {
	return responsescompat.NormalizeOpenAIResponsesLiteToolsPayload(body)
}

func normalizeOpenAIResponsesLiteParallelToolCallsPayload(body []byte) ([]byte, bool, error) {
	return responsescompat.NormalizeOpenAIResponsesLiteParallelToolCallsPayload(body)
}

func hasOpenAIResponsesNamespaceToolDeclaration(body []byte) bool {
	return responsescompat.HasOpenAIResponsesNamespaceToolDeclaration(body)
}

func flattenOpenAIResponsesNamespaces(c *gin.Context, body []byte) ([]byte, error) {
	return responsescompat.FlattenOpenAIResponsesNamespaces(c, body)
}

func StripOpenAIResponsesInputNamespaces(body []byte, keepToolCallNamespaces bool) ([]byte, error) {
	return responsescompat.StripOpenAIResponsesInputNamespaces(body, keepToolCallNamespaces)
}

func clearOpenAIResponsesNamespaceNames(c *gin.Context) {
	responsescompat.ClearOpenAIResponsesNamespaceNames(c)
}

func restoreOpenAIResponsesNamespacePayload(c *gin.Context, payload []byte) ([]byte, error) {
	return responsescompat.RestoreOpenAIResponsesNamespacePayload(c, payload)
}

func normalizeOpenAIResponsesLegacyIngressWithConfig(cfg *config.Config, body []byte) ([]byte, bool, error) {
	return responsescompat.NormalizeOpenAIResponsesLegacyIngressWithConfig(cfg, body)
}

func FirstNonEmptyString(values ...any) string { return responsescompat.FirstNonEmptyString(values...) }

func NormalizeOpenAIOAuthResponsesCompatibilityBody(body []byte) ([]byte, bool, error) {
	return responsescompat.NormalizeOpenAIOAuthResponsesCompatibilityBody(body)
}

func OpenAICompatPayloadWithEventType(payload, eventType string) string {
	return responsescompat.OpenAICompatPayloadWithEventType(payload, eventType)
}

func configuredMinOutputTokens(cfg *config.Config) int {
	return responsescompat.ConfiguredMinOutputTokens(cfg)
}

func chatCompletionsToResponses(cfg *config.Config, req *apicompat.ChatCompletionsRequest) (*apicompat.ResponsesRequest, error) {
	return responsescompat.ChatCompletionsToResponses(cfg, req)
}

func anthropicToResponses(cfg *config.Config, req *apicompat.AnthropicRequest) (*apicompat.ResponsesRequest, error) {
	return responsescompat.AnthropicToResponses(cfg, req)
}
