package accountusage

import (
	upstreamauth "github.com/Wei-Shaw/sub2api/internal/service/upstreamauth"
)

const GeminiTierGoogleOneUnknown = upstreamauth.GeminiTierGoogleOneUnknown

func canonicalGeminiTierIDForOAuthType(oauthType, tierID string) string {
	return upstreamauth.CanonicalGeminiTierIDForOAuthType(oauthType, tierID)
}

func truncate(s string, n int) string { return upstreamauth.Truncate(s, n) }
