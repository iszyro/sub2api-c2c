package contracts

import (
	atomic "sync/atomic"
)

// cachedGatewayForwardingSettings 缓存网关转发行为设置（进程内缓存，60s TTL）
type CachedGatewayForwardingSettings struct {
	InternalOpenAITTFTMode                string `json:"-" yaml:"-" xml:"-"`
	FingerprintUnification                bool   `json:"-" yaml:"-" xml:"-"`
	MetadataPassthrough                   bool   `json:"-" yaml:"-" xml:"-"`
	CchSigning                            bool   `json:"-" yaml:"-" xml:"-"`
	ClaudeOAuthSystemPromptInjection      bool   `json:"-" yaml:"-" xml:"-"`
	InternalClaudeOAuthSystemPrompt       string `json:"-" yaml:"-" xml:"-"`
	InternalClaudeOAuthSystemPromptBlocks string `json:"-" yaml:"-" xml:"-"`
	AnthropicCacheTTL1hInjection          bool   `json:"-" yaml:"-" xml:"-"`
	InternalRewriteMessageCacheControl    bool   `json:"-" yaml:"-" xml:"-"`
	ClientDatelineNormalization           bool   `json:"-" yaml:"-" xml:"-"`
	InternalExpiresAt                     int64  `json:"-" yaml:"-" xml:"-"` // unix nano
}

var GatewayForwardingCache atomic.Value
