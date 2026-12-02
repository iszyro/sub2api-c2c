package orchestration

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// HTTPUpstreamProfileFromContext resolves the upstream transport profile from ctx.
func HTTPUpstreamProfileFromContext(ctx context.Context) svc_contracts.HTTPUpstreamProfile {
	if ctx == nil {
		return svc_contracts.HTTPUpstreamProfileDefault
	}
	profile, ok := ctx.Value(svc_contracts.HttpUpstreamProfileContextKey{}).(svc_contracts.HTTPUpstreamProfile)
	if !ok {
		return svc_contracts.HTTPUpstreamProfileDefault
	}
	switch profile {
	case svc_contracts.HTTPUpstreamProfileOpenAI, svc_contracts.HTTPUpstreamProfileGrok, svc_contracts.HTTPUpstreamProfileLongStream:
		return profile
	default:
		return svc_contracts.HTTPUpstreamProfileDefault
	}
}

func HTTPUpstreamRedirectsDisabled(ctx context.Context) bool {
	return ctx != nil && ctx.Value(svc_contracts.HttpUpstreamDisableRedirectsContextKey{}) == true
}

func HTTPUpstreamPublicHostsOnly(ctx context.Context) bool {
	return ctx != nil && ctx.Value(svc_contracts.HttpUpstreamPublicHostsOnlyContextKey{}) == true
}
