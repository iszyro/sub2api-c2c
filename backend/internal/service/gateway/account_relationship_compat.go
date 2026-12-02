package gateway

import (
	context "context"

	account "github.com/Wei-Shaw/sub2api/internal/service/account"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

type ChannelMappingResult = account.ChannelMappingResult

func ReplaceModelInBody(body []byte, newModel string) []byte {
	return account.ReplaceModelInBody(body, newModel)
}

func RemovePreviousResponseIDFromBody(body []byte) []byte {
	return account.RemovePreviousResponseIDFromBody(body)
}

const CompositeRouteMatchPrefix = account.CompositeRouteMatchPrefix

const CompositeRouteEndpointAny = account.CompositeRouteEndpointAny

const CompositeRouteEndpointResponses = account.CompositeRouteEndpointResponses

const CompositeRouteSourceDetector = account.CompositeRouteSourceDetector

type CompositeModelOwnership = account.CompositeModelOwnership

func normalizeCompositeRouteMatchType(matchType string) string {
	return account.NormalizeCompositeRouteMatchType(matchType)
}

func matchCompositeRoute(routes []svc_contracts.CompositeModelRoute, model, endpoint string) (svc_contracts.CompositeModelRoute, bool) {
	return account.MatchCompositeRoute(routes, model, endpoint)
}

func ResolvedTargetPlatformFromContext(ctx context.Context) (string, bool) {
	return account.ResolvedTargetPlatformFromContext(ctx)
}

func WithCompositeRouteDecision(ctx context.Context, decision svc_contracts.CompositeRouteDecision) context.Context {
	return account.WithCompositeRouteDecision(ctx, decision)
}

func ResolvedUpstreamModelFromContext(ctx context.Context) (string, bool) {
	return account.ResolvedUpstreamModelFromContext(ctx)
}

func DetectModelPlatform(model string) (string, bool) { return account.DetectModelPlatform(model) }

func normalizeCompositeRouteEndpoint(endpoint string) string {
	return account.NormalizeCompositeRouteEndpoint(endpoint)
}
