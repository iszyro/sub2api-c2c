package moderation

import (
	moderationcore "github.com/Wei-Shaw/sub2api/internal/service/moderationcore"
)

func ContentModerationDefaultThresholds() map[string]float64 {
	return moderationcore.ContentModerationDefaultThresholds()
}

func ContentModerationCategories() []string { return moderationcore.ContentModerationCategories() }

type ContentModerationTestAuditResult = moderationcore.ContentModerationTestAuditResult

type ContentModerationModelFilter = moderationcore.ContentModerationModelFilter

type ContentModerationInput = moderationcore.ContentModerationInput

func MatchBlockedKeyword(text string, keywords []string) (string, bool) {
	return moderationcore.MatchBlockedKeyword(text, keywords)
}

func ModerationAPIKeyHash(key string) string { return moderationcore.ModerationAPIKeyHash(key) }

func buildModerationTestInput(prompt string, images []string) (any, int, error) {
	return moderationcore.BuildModerationTestInput(prompt, images)
}

func contentModerationTestHasAuditInput(prompt string, images []string) bool {
	return moderationcore.ContentModerationTestHasAuditInput(prompt, images)
}

func BuildContentModerationTestAuditResult(result *ModerationAPIResult, thresholds map[string]float64) *ContentModerationTestAuditResult {
	return moderationcore.BuildContentModerationTestAuditResult(result, thresholds)
}

type ModerationAPIRequest = moderationcore.ModerationAPIRequest

type ModerationAPIInputPart = moderationcore.ModerationAPIInputPart

type ModerationAPIResponse = moderationcore.ModerationAPIResponse

type ModerationAPIResult = moderationcore.ModerationAPIResult

func evaluateModerationScores(scores map[string]float64, thresholds map[string]float64) (bool, string, float64) {
	return moderationcore.EvaluateModerationScores(scores, thresholds)
}

func mergeContentModerationThresholds(base map[string]float64, override map[string]float64) map[string]float64 {
	return moderationcore.MergeContentModerationThresholds(base, override)
}

func normalizeInt64IDs(ids []int64) []int64 { return moderationcore.NormalizeInt64IDs(ids) }

func normalizeBlockedKeywords(in []string) []string {
	return moderationcore.NormalizeBlockedKeywords(in)
}

func normalizeKeywordBlockingMode(mode string) string {
	return moderationcore.NormalizeKeywordBlockingMode(mode)
}

func normalizeContentModerationModelFilter(filter ContentModerationModelFilter) ContentModerationModelFilter {
	return moderationcore.NormalizeContentModerationModelFilter(filter)
}

func cloneContentModerationModelFilter(filter ContentModerationModelFilter) ContentModerationModelFilter {
	return moderationcore.CloneContentModerationModelFilter(filter)
}

func contentModerationModelListContains(models []string, model string) bool {
	return moderationcore.ContentModerationModelListContains(models, model)
}

func normalizeModerationAPIKeys(keys []string) []string {
	return moderationcore.NormalizeModerationAPIKeys(keys)
}

func normalizeContentModerationAPIKeysMode(mode string) string {
	return moderationcore.NormalizeContentModerationAPIKeysMode(mode)
}

func normalizeContentModerationHash(inputHash string) string {
	return moderationcore.NormalizeContentModerationHash(inputHash)
}

func cloneFloatMap(in map[string]float64) map[string]float64 { return moderationcore.CloneFloatMap(in) }

func cloneInt64Ptr(in *int64) *int64 { return moderationcore.CloneInt64Ptr(in) }

func trimRunes(text string, max int) string { return moderationcore.TrimRunes(text, max) }

func MaskSecretTail(secret string) string { return moderationcore.MaskSecretTail(secret) }

type ContentModerationEngineMeta = moderationcore.ContentModerationEngineMeta

func ExtractContentModerationText(protocol string, body []byte) string {
	return moderationcore.ExtractContentModerationText(protocol, body)
}

func ExtractContentModerationInput(protocol string, body []byte) ContentModerationInput {
	return moderationcore.ExtractContentModerationInput(protocol, body)
}

func ExtractContentModerationKeywordText(protocol string, body []byte) string {
	return moderationcore.ExtractContentModerationKeywordText(protocol, body)
}

func limitContentModerationImages(images []string) []string {
	return moderationcore.LimitContentModerationImages(images)
}

type ContentModerationKeywordMatcher = moderationcore.ContentModerationKeywordMatcher

func newContentModerationKeywordMatcher(keywords []string) *ContentModerationKeywordMatcher {
	return moderationcore.NewContentModerationKeywordMatcher(keywords)
}

func redactContentModerationSecrets(text string) string {
	return moderationcore.RedactContentModerationSecrets(text)
}

const contentModerationAPIKeysModeAppend = moderationcore.ContentModerationAPIKeysModeAppend

const ContentModerationAPIKeysModeReplace = moderationcore.ContentModerationAPIKeysModeReplace

const ContentModerationKeywordModeKeywordOnly = moderationcore.ContentModerationKeywordModeKeywordOnly

const ContentModerationKeywordModeKeywordAndAPI = moderationcore.ContentModerationKeywordModeKeywordAndAPI

const ContentModerationKeywordModeAPIOnly = moderationcore.ContentModerationKeywordModeAPIOnly

const ContentModerationModelFilterAll = moderationcore.ContentModerationModelFilterAll

const ContentModerationModelFilterInclude = moderationcore.ContentModerationModelFilterInclude

const ContentModerationModelFilterExclude = moderationcore.ContentModerationModelFilterExclude

const ContentModerationProtocolAnthropicMessages = moderationcore.ContentModerationProtocolAnthropicMessages

const ContentModerationProtocolOpenAIResponses = moderationcore.ContentModerationProtocolOpenAIResponses

const ContentModerationProtocolOpenAIChat = moderationcore.ContentModerationProtocolOpenAIChat

const ContentModerationProtocolGemini = moderationcore.ContentModerationProtocolGemini

const ContentModerationProtocolOpenAIImages = moderationcore.ContentModerationProtocolOpenAIImages

const ContentModerationProtocolTypeSafeSystemOne = moderationcore.ContentModerationProtocolTypeSafeSystemOne

const maxModerationInputRunes = moderationcore.MaxModerationInputRunes

const maxModerationExcerptRunes = moderationcore.MaxModerationExcerptRunes

const maxContentModerationInputImages = moderationcore.MaxContentModerationInputImages

const maxContentModerationTestImages = moderationcore.MaxContentModerationTestImages

const maxContentModerationTestImageBytes = moderationcore.MaxContentModerationTestImageBytes

const maxContentModerationTestImageDataURLBytes = moderationcore.MaxContentModerationTestImageDataURLBytes

const maxContentModerationBlockedKeywords = moderationcore.MaxContentModerationBlockedKeywords

const maxContentModerationBlockedKeywordRunes = moderationcore.MaxContentModerationBlockedKeywordRunes

const maxContentModerationModelFilterModels = moderationcore.MaxContentModerationModelFilterModels

const maxContentModerationModelFilterRunes = moderationcore.MaxContentModerationModelFilterRunes
