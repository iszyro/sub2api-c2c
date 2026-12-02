//go:build unit

package settings_test

import (
	openai "github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	strings "strings"
	testing "testing"
)

func TestCodexVersionConstants_Consistency(t *testing.T) {
	require.True(t, strings.Contains(svc_contracts.CodexCLIUserAgent, openai.CodexDefaultOriginator+"/"+svc_contracts.CodexCLIVersion),
		"codexCLIUserAgent must embed codexCLIVersion")

	require.True(t, strings.Contains(svc_settings.DefaultOpenAICodexUserAgent, svc_contracts.CodexCLIVersion),
		"DefaultOpenAICodexUserAgent must embed codexCLIVersion")
}
