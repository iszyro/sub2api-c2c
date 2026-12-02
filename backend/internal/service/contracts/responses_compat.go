package contracts

import (
	responsescompat "github.com/Wei-Shaw/sub2api/internal/service/responsescompat"

	gjson "github.com/tidwall/gjson"
)

type CodexTransformResult = responsescompat.CodexTransformResult

func DecodeOpenAIJSONUseNumber(data []byte, dst any) error {
	return responsescompat.DecodeOpenAIJSONUseNumber(data, dst)
}

func ParseRawJSONView(raw []byte) gjson.Result { return responsescompat.ParseRawJSONView(raw) }

func MarshalOpenAIUpstreamJSON(v any) ([]byte, error) {
	return responsescompat.MarshalOpenAIUpstreamJSON(v)
}

func OpenAIImagesResponsesMainModelValue() string {
	return responsescompat.OpenAIImagesResponsesMainModelValue()
}
