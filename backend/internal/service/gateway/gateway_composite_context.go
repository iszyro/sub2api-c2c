package gateway

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func (s *GatewayService) resolveCompositeRouteDecision(ctx context.Context, group *svc_contracts.Group, requestedModel, endpoint string) (svc_contracts.CompositeRouteDecision, bool, error) {
	if group == nil || group.Platform != svc_contracts.PlatformComposite {
		return svc_contracts.CompositeRouteDecision{}, false, nil
	}
	if platform, ok := ResolvedTargetPlatformFromContext(ctx); ok {
		upstreamModel := requestedModel
		if resolvedModel, modelOK := ResolvedUpstreamModelFromContext(ctx); modelOK {
			upstreamModel = resolvedModel
		}
		source := CompositeRouteSourceDetector
		if resolvedSource, sourceOK := svc_contracts.CompositeRouteSourceFromContext(ctx); sourceOK {
			source = resolvedSource
		}
		return svc_contracts.CompositeRouteDecision{
			Matched:        true,
			Source:         source,
			GroupID:        group.ID,
			PublicModel:    requestedModel,
			TargetPlatform: platform,
			UpstreamModel:  upstreamModel,
			Endpoint:       normalizeCompositeRouteEndpoint(endpoint),
		}, true, nil
	}
	decision, err := s.CompositeResolver.Resolve(ctx, group.ID, requestedModel, endpoint)
	if err != nil {
		return decision, false, err
	}
	return decision, decision.Matched, nil
}
