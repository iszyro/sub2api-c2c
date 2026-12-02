package gateway

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func filterRetiredOpenAIModelIDs(accounts []svc_contracts.Account, models []string) []string {
	filtered := make([]string, 0, len(models))
	for _, model := range models {
		if !svc_contracts.OpenAIModelRetiredForAccounts(accounts, model) {
			filtered = append(filtered, model)
		}
	}
	return filtered
}
