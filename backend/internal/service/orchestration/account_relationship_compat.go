package orchestration

import (
	account "github.com/Wei-Shaw/sub2api/internal/service/account"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	time "time"
)

type AdminGroupRepository = account.AdminGroupRepository

type CreateGroupRequest = account.CreateGroupRequest

type UpdateGroupRequest = account.UpdateGroupRequest

type GroupService = account.GroupService

func NewGroupService(groupRepo svc_contracts.GroupRepository, authCacheInvalidator svc_contracts.APIKeyAuthCacheInvalidator) *GroupService {
	return account.NewGroupService(groupRepo, authCacheInvalidator)
}

type GroupCapacitySummary = account.GroupCapacitySummary

type GroupAccountCapacityRow = account.GroupAccountCapacityRow

type GroupCapacityService = account.GroupCapacityService

var ErrChannelNotFound = account.ErrChannelNotFound

var ErrChannelExists = account.ErrChannelExists

var ErrGroupAlreadyInChannel = account.ErrGroupAlreadyInChannel

func normalizeChannelPricingModelName(model string) string {
	return account.NormalizeChannelPricingModelName(model)
}

type ChannelCachePubSub = account.ChannelCachePubSub

func NewChannelService(repo svc_contracts.ChannelRepository, groupRepo svc_contracts.GroupRepository, authCacheInvalidator svc_contracts.APIKeyAuthCacheInvalidator, pricingService *svc_contracts.PricingService, cachePubSub ChannelCachePubSub) *svc_contracts.ChannelService {
	return account.NewChannelService(repo, groupRepo, authCacheInvalidator, pricingService, cachePubSub)
}

func MatchingPlatforms(groupPlatform string) []string {
	return account.MatchingPlatforms(groupPlatform)
}

type CreateChannelInput = account.CreateChannelInput

type UpdateChannelInput = account.UpdateChannelInput

type AvailableGroupRef = account.AvailableGroupRef

type AvailableChannel = account.AvailableChannel

func SynthesizePricingFromLiteLLM(lp *LiteLLMModelPricing, existing *svc_contracts.ChannelModelPricing) *svc_contracts.ChannelModelPricing {
	return account.SynthesizePricingFromLiteLLM(lp, existing)
}

func reasoningEffortMultipliersFromPricing(pricing *svc_contracts.ChannelModelPricing) map[string]float64 {
	return account.ReasoningEffortMultipliersFromPricing(pricing)
}

var ErrProxyNotFound = account.ErrProxyNotFound

type CreateProxyRequest = account.CreateProxyRequest

type UpdateProxyRequest = account.UpdateProxyRequest

type ProxyService = account.ProxyService

func NewProxyService(proxyRepo svc_contracts.ProxyRepository) *ProxyService {
	return account.NewProxyService(proxyRepo)
}

type ProxyExpiryService = account.ProxyExpiryService

func NewProxyExpiryService(proxyRepo svc_contracts.ProxyRepository, interval time.Duration) *ProxyExpiryService {
	return account.NewProxyExpiryService(proxyRepo, interval)
}

func ResolveProxyFallbackTarget(start svc_contracts.Proxy, byID map[int64]svc_contracts.Proxy, now time.Time) (*int64, bool) {
	return account.ResolveProxyFallbackTarget(start, byID, now)
}

const CompositeRouteMatchExact = account.CompositeRouteMatchExact

const CompositeRouteEndpointMessages = account.CompositeRouteEndpointMessages

const CompositeRouteEndpointCountTokens = account.CompositeRouteEndpointCountTokens

const CompositeRouteEndpointChatCompletions = account.CompositeRouteEndpointChatCompletions

const CompositeRouteEndpointEmbeddings = account.CompositeRouteEndpointEmbeddings

const CompositeRouteEndpointImages = account.CompositeRouteEndpointImages

const CompositeRouteEndpointGemini = account.CompositeRouteEndpointGemini

const CompositeRouteSourceExplicit = account.CompositeRouteSourceExplicit

type CompositeModelOwnershipResolver = account.CompositeModelOwnershipResolver

var ErrCompositeRouteExists = account.ErrCompositeRouteExists

const CompositeRouteReasonAmbiguous = account.CompositeRouteReasonAmbiguous

const CompositeRouteReasonOAuthAmbiguous = account.CompositeRouteReasonOAuthAmbiguous
