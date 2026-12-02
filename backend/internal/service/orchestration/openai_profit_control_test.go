package orchestration_test

import (
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func profitControlTestGroup(id int64, margin, buffer float64) *svc_contracts.Group {
	return &svc_contracts.Group{
		ID:                   id,
		Platform:             svc_contracts.PlatformOpenAI,
		Status:               svc_contracts.StatusActive,
		Hydrated:             true,
		RateMultiplier:       1.0,
		SubscriptionType:     svc_administration.SubscriptionTypeStandard,
		ProfitControlEnabled: true,
		ProfitMinMargin:      margin,
		ProfitSafetyBuffer:   buffer,
	}
}

func profitControlTestAccountWithRate(account *svc_contracts.Account, rate float64) *svc_contracts.Account {
	account.RateMultiplier = &rate
	return account
}
