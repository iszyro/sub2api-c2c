package gateway

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	antigravity "github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	geminicli "github.com/Wei-Shaw/sub2api/internal/pkg/geminicli"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	upstreamauth "github.com/Wei-Shaw/sub2api/internal/service/upstreamauth"
)

type OpenAIOAuthClient = upstreamauth.OpenAIOAuthClient

type GrokOAuthClient = upstreamauth.GrokOAuthClient

type ClaudeOAuthClient = upstreamauth.ClaudeOAuthClient

func NewOAuthService(proxyRepo svc_contracts.ProxyRepository, oauthClient ClaudeOAuthClient) *svc_contracts.OAuthService {
	return upstreamauth.NewOAuthService(proxyRepo, oauthClient)
}

type GenerateAuthURLResult = upstreamauth.GenerateAuthURLResult

type ExchangeCodeInput = upstreamauth.ExchangeCodeInput

type CookieAuthInput = upstreamauth.CookieAuthInput

type GeminiOAuthClient = upstreamauth.GeminiOAuthClient

const GB = upstreamauth.GB

const TB = upstreamauth.TB

const StorageTierUnlimited = upstreamauth.StorageTierUnlimited

const StorageTierAIPremium = upstreamauth.StorageTierAIPremium

const StorageTierStandard = upstreamauth.StorageTierStandard

const StorageTierBasic = upstreamauth.StorageTierBasic

const StorageTierFree = upstreamauth.StorageTierFree

type GeminiOAuthCapabilities = upstreamauth.GeminiOAuthCapabilities

func NewGeminiOAuthService(
	proxyRepo svc_contracts.ProxyRepository,
	oauthClient GeminiOAuthClient,
	codeAssist GeminiCliCodeAssistClient,
	driveClient geminicli.DriveClient,
	cfg *config.Config,
) *svc_contracts.GeminiOAuthService {
	return upstreamauth.NewGeminiOAuthService(proxyRepo, oauthClient, codeAssist, driveClient, cfg)
}

type GeminiAuthURLResult = upstreamauth.GeminiAuthURLResult

type GeminiExchangeCodeInput = upstreamauth.GeminiExchangeCodeInput

type GeminiTokenInfo = upstreamauth.GeminiTokenInfo

type GeminiCliCodeAssistClient = upstreamauth.GeminiCliCodeAssistClient

func NewGrokOAuthService(proxyRepo svc_contracts.ProxyRepository, oauthClient GrokOAuthClient, configs ...*config.Config) *svc_contracts.GrokOAuthService {
	return upstreamauth.NewGrokOAuthService(proxyRepo, oauthClient, configs...)
}

type GrokOAuthCapabilities = upstreamauth.GrokOAuthCapabilities

type GrokAuthURLResult = upstreamauth.GrokAuthURLResult

type GrokExchangeCodeInput = upstreamauth.GrokExchangeCodeInput

type GrokTokenInfo = upstreamauth.GrokTokenInfo

type GrokPasswordLoginResult = upstreamauth.GrokPasswordLoginResult

func NewOpenAIOAuthService(proxyRepo svc_contracts.ProxyRepository, oauthClient OpenAIOAuthClient) *svc_contracts.OpenAIOAuthService {
	return upstreamauth.NewOpenAIOAuthService(proxyRepo, oauthClient)
}

type OpenAIAuthURLResult = upstreamauth.OpenAIAuthURLResult

type OpenAIExchangeCodeInput = upstreamauth.OpenAIExchangeCodeInput

func shouldApplyChatGPTAccountInfoPlanType(current, candidate string) bool {
	return upstreamauth.ShouldApplyChatGPTAccountInfoPlanType(current, candidate)
}

func chatGPTAccountInfoBelongsToTokenAccount(tokenInfo *svc_contracts.OpenAITokenInfo, info *ChatGPTAccountInfo) bool {
	return upstreamauth.ChatGPTAccountInfoBelongsToTokenAccount(tokenInfo, info)
}

type ChatGPTAccountInfo = upstreamauth.ChatGPTAccountInfo

var chatGPTAccountsCheckURL = upstreamauth.ChatGPTAccountsCheckURL

var chatGPTSubscriptionsURL = upstreamauth.ChatGPTSubscriptionsURL

func fetchChatGPTAccountInfo(ctx context.Context, clientFactory svc_contracts.PrivacyClientFactory, accessToken, proxyURL, orgID string) *ChatGPTAccountInfo {
	return upstreamauth.FetchChatGPTAccountInfo(ctx, clientFactory, accessToken, proxyURL, orgID)
}

func fetchChatGPTSubscriptionExpiresAt(ctx context.Context, clientFactory svc_contracts.PrivacyClientFactory, accessToken, proxyURL, accountID string) string {
	return upstreamauth.FetchChatGPTSubscriptionExpiresAt(ctx, clientFactory, accessToken, proxyURL, accountID)
}

var OpenAICodexPATWhoamiURL = upstreamauth.OpenAICodexPATWhoamiURL

func NewAntigravityOAuthService(proxyRepo svc_contracts.ProxyRepository) *svc_contracts.AntigravityOAuthService {
	return upstreamauth.NewAntigravityOAuthService(proxyRepo)
}

type AntigravityAuthURLResult = upstreamauth.AntigravityAuthURLResult

type AntigravityExchangeCodeInput = upstreamauth.AntigravityExchangeCodeInput

type AntigravityTokenInfo = upstreamauth.AntigravityTokenInfo

type AntigravitySubscriptionResult = upstreamauth.AntigravitySubscriptionResult

func NormalizeAntigravitySubscription(resp *antigravity.LoadCodeAssistResponse) AntigravitySubscriptionResult {
	return upstreamauth.NormalizeAntigravitySubscription(resp)
}
