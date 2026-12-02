package contracts

import (
	strings "strings"
)

// nativeAnthropicMessagesURL 由已校验的 Anthropic 协议基址拼出 messages 端点，转发与
// 连接测试共用。按模型分流的聚合平台（OpenCode、Command Code 等）的基址可能沿用带 /v1
// 的 Chat Completions 基址，用版本感知拼接避免 /v1/v1/messages；其余供应商朴素拼接。
func NativeAnthropicMessagesURL(account *Account, validatedBaseURL string) string {
	if account.RoutesByModel() {
		return BuildOpenAIEndpointURL(validatedBaseURL, "/v1/messages")
	}
	return strings.TrimRight(validatedBaseURL, "/") + "/v1/messages"
}
