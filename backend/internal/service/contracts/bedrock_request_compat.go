package contracts

import (
	bedrockcompat "github.com/Wei-Shaw/sub2api/internal/service/bedrockcompat"
)

const DefaultBedrockRegion = bedrockcompat.DefaultBedrockRegion

func BedrockRuntimeRegion(account *Account) string {
	return bedrockcompat.BedrockRuntimeRegion(bedrockAccountSource(account))
}

func ResolveBedrockModelID(account *Account, requestedModel string) (string, bool) {
	return bedrockcompat.ResolveBedrockModelID(bedrockAccountSource(account), requestedModel)
}

func BuildBedrockURL(region, modelID string, stream bool) string {
	return bedrockcompat.BuildBedrockURL(region, modelID, stream)
}

func bedrockAccountSource(account *Account) bedrockcompat.AccountSource {
	if account == nil {
		return nil
	}
	return account
}
