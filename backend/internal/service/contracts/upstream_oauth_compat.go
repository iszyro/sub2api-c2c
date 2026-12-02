package contracts

import (
	context "context"
	upstreamauth "github.com/Wei-Shaw/sub2api/internal/service/upstreamauth"
)

type OAuthService = upstreamauth.OAuthService

const GeminiTierGoogleOneFree = upstreamauth.GeminiTierGoogleOneFree

const GeminiTierGoogleAIPro = upstreamauth.GeminiTierGoogleAIPro

const GeminiTierGoogleAIUltra = upstreamauth.GeminiTierGoogleAIUltra

const GeminiTierGCPStandard = upstreamauth.GeminiTierGCPStandard

const GeminiTierGCPEnterprise = upstreamauth.GeminiTierGCPEnterprise

const GeminiTierAIStudioFree = upstreamauth.GeminiTierAIStudioFree

const GeminiTierAIStudioPaid = upstreamauth.GeminiTierAIStudioPaid

type GeminiOAuthService = upstreamauth.GeminiOAuthService

func canonicalGeminiTierID(raw string) string { return upstreamauth.CanonicalGeminiTierID(raw) }

type GrokOAuthService = upstreamauth.GrokOAuthService

type OpenAIOAuthService = upstreamauth.OpenAIOAuthService

type OpenAITokenInfo = upstreamauth.OpenAITokenInfo

type PrivacyClientFactory = upstreamauth.PrivacyClientFactory

func ShouldSkipOpenAIPrivacyEnsure(extra map[string]any) bool {
	return upstreamauth.ShouldSkipOpenAIPrivacyEnsure(extra)
}

func DisableOpenAITraining(ctx context.Context, clientFactory PrivacyClientFactory, accessToken, proxyURL string) string {
	return upstreamauth.DisableOpenAITraining(ctx, clientFactory, accessToken, proxyURL)
}

func NormalizeOpenAIPersonalAccessTokenCredentials(account *Account, tokenInfo *OpenAITokenInfo, credentials map[string]any) map[string]any {
	return upstreamauth.NormalizeOpenAIPersonalAccessTokenCredentials(account, tokenInfo, credentials)
}

type AntigravityOAuthService = upstreamauth.AntigravityOAuthService

func SetAntigravityPrivacy(ctx context.Context, accessToken, projectID, proxyURL string) string {
	return upstreamauth.SetAntigravityPrivacy(ctx, accessToken, projectID, proxyURL)
}

func ApplyAntigravityPrivacyMode(account *Account, mode string) {
	upstreamauth.ApplyAntigravityPrivacyMode(account, mode)
}
