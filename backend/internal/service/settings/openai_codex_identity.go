package settings

import (
	openai "github.com/Wei-Shaw/sub2api/internal/pkg/openai"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// buildCodexCLIUserAgent 按版本号拼出规范 Codex CLI User-Agent。
// UA 形态只在 codexCLIUserAgentSuffix 一处定义，避免多处拼装漂移。
func BuildCodexCLIUserAgent(version string) string {
	if version = svc_contracts.NormalizeCodexClientVersion(version); version == "" {
		return svc_contracts.CodexCLIUserAgent
	}
	return openai.CodexDefaultOriginator + "/" + version + CodexCLIUserAgentSuffix
}
