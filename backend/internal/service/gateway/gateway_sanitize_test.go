package gateway_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	strings "strings"
	testing "testing"
)

func TestSanitizeOpenCodeText_RewritesCanonicalSentence(t *testing.T) {
	in := "You are OpenCode, the best coding agent on the planet."
	got := svc_gateway.SanitizeSystemText(in)
	require.Equal(t, strings.TrimSpace(svc_contracts.ClaudeCodeSystemPrompt), got)
}
