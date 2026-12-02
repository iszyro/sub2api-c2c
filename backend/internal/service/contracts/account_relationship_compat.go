package contracts

import (
	context "context"

	account "github.com/Wei-Shaw/sub2api/internal/service/account"
)

type GroupRepository = account.GroupRepository

type GroupSortOrderUpdate = account.GroupSortOrderUpdate

type ChannelRepository = account.ChannelRepository

type ChannelService = account.ChannelService

type ProxyRepository = account.ProxyRepository

type ProxyLatencyCache = account.ProxyLatencyCache

type SessionLimitCache = account.SessionLimitCache

type RPMCache = account.RPMCache

const CompositeRouteSourceAccount = account.CompositeRouteSourceAccount

type CompositeModelRoute = account.CompositeModelRoute

type CompositeRoutePreviewRequest = account.CompositeRoutePreviewRequest

type CompositeRouteDecision = account.CompositeRouteDecision

type CompositeRouteInput = account.CompositeRouteInput

type CompositeModelRouteRepository = account.CompositeModelRouteRepository

type CompositeRouteResolver = account.CompositeRouteResolver

func RequestedPublicModelFromContext(ctx context.Context) (string, bool) {
	return account.RequestedPublicModelFromContext(ctx)
}

func CompositeRouteSourceFromContext(ctx context.Context) (string, bool) {
	return account.CompositeRouteSourceFromContext(ctx)
}

func IsConcreteRequestPlatform(platform string) bool {
	return account.IsConcreteRequestPlatform(platform)
}
