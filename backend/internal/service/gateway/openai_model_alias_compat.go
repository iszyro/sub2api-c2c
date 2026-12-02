package gateway

import (
	modelname "github.com/Wei-Shaw/sub2api/internal/service/modelname"
)

func NormalizeKnownOpenAICodexModel(model string) string {
	return modelname.NormalizeKnownOpenAICodexModel(model)
}

func isOpenAIGPT56Model(model string) bool { return modelname.IsOpenAIGPT56Model(model) }

func IsOpenAIGPT6AstraModel(model string) bool { return modelname.IsOpenAIGPT6AstraModel(model) }

func appendUsageBillingModelCandidate(candidates []string, seen map[string]struct{}, model string) []string {
	return modelname.AppendUsageBillingModelCandidate(candidates, seen, model)
}

func UsageBillingModelCandidates(primary string, alternates ...string) []string {
	return modelname.UsageBillingModelCandidates(primary, alternates...)
}

func firstUsageBillingModel(candidates []string) string {
	return modelname.FirstUsageBillingModel(candidates)
}

func isOpenAIGPT6Model(model string) bool { return modelname.IsOpenAIGPT6Model(model) }

func normalizeKnownCodexModel(model string) (string, bool) {
	return modelname.NormalizeKnownCodexModel(model)
}

func codexModelLookupKey(modelID string) string { return modelname.CodexModelLookupKey(modelID) }

func isKnownCodexModelSuffix(suffix string) bool { return modelname.IsKnownCodexModelSuffix(suffix) }

func isCodexDateSuffix(suffix string) bool { return modelname.IsCodexDateSuffix(suffix) }

func getNormalizedCodexModel(modelID string) string {
	return modelname.GetNormalizedCodexModel(modelID)
}

func lastSegment(model string) string { return modelname.LastSegment(model) }
