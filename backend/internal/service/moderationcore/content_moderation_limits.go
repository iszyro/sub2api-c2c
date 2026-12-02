package moderationcore

const (
	ContentModerationAPIKeysModeAppend         = "append"
	ContentModerationAPIKeysModeReplace        = "replace"
	ContentModerationKeywordModeKeywordOnly    = "keyword_only"
	ContentModerationKeywordModeKeywordAndAPI  = "keyword_and_api"
	ContentModerationKeywordModeAPIOnly        = "api_only"
	ContentModerationModelFilterAll            = "all"
	ContentModerationModelFilterInclude        = "include"
	ContentModerationModelFilterExclude        = "exclude"
	ContentModerationProtocolAnthropicMessages = "anthropic_messages"
	ContentModerationProtocolOpenAIResponses   = "openai_responses"
	ContentModerationProtocolOpenAIChat        = "openai_chat_completions"
	ContentModerationProtocolGemini            = "gemini"
	ContentModerationProtocolOpenAIImages      = "openai_images"
	ContentModerationProtocolTypeSafeSystemOne = "typesafe_systemone"
	MaxModerationInputRunes                    = 12000
	MaxModerationExcerptRunes                  = 240
	MaxContentModerationInputImages            = 1
	MaxContentModerationTestImages             = MaxContentModerationInputImages
	MaxContentModerationTestImageBytes         = 8 * 1024 * 1024
	MaxContentModerationTestImageDataURLBytes  = 12 * 1024 * 1024
	MaxContentModerationBlockedKeywords        = 10000
	MaxContentModerationBlockedKeywordRunes    = 200
	MaxContentModerationModelFilterModels      = 1000
	MaxContentModerationModelFilterRunes       = 200
)
