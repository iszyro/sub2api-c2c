package administration

import (
	account "github.com/Wei-Shaw/sub2api/internal/service/account"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

type GroupDuplicateRepository = account.GroupDuplicateRepository

type EmptyGroupDeleteRepository = account.EmptyGroupDeleteRepository

func validatePricingEntries(pricing []svc_contracts.ChannelModelPricing) error {
	return account.ValidatePricingEntries(pricing)
}

var ErrProxyInUse = account.ErrProxyInUse

type ProxyLatencyInfo = account.ProxyLatencyInfo

var ErrCompositeRouteNotFound = account.ErrCompositeRouteNotFound

func normalizeCompositeRouteInput(input svc_contracts.CompositeRouteInput) svc_contracts.CompositeRouteInput {
	return account.NormalizeCompositeRouteInput(input)
}

func NewCompositeRouteResolver(repo svc_contracts.CompositeModelRouteRepository) *svc_contracts.CompositeRouteResolver {
	return account.NewCompositeRouteResolver(repo)
}
