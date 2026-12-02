package credentials

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	strconv "strconv"
)

// OpenAITokenCacheKey 生成 OpenAI OAuth 账号的缓存键
// 格式: "openai:account:{account_id}"
func OpenAITokenCacheKey(account *svc_contracts.Account) string {
	return "openai:account:" + strconv.FormatInt(account.ID, 10)
}

// ClaudeTokenCacheKey 生成 Claude (Anthropic) OAuth 账号的缓存键
// 格式: "claude:account:{account_id}"
func ClaudeTokenCacheKey(account *svc_contracts.Account) string {
	return "claude:account:" + strconv.FormatInt(account.ID, 10)
}
