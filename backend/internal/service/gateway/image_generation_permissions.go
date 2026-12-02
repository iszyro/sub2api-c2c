package gateway

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// GroupAllowsImageGeneration preserves ungrouped-key behavior and enforces the flag when a group is present.
func GroupAllowsImageGeneration(group *svc_contracts.Group) bool {
	return group == nil || group.AllowImageGeneration
}

func getAPIKeyFromContext(c interface{ Get(string) (any, bool) }) *svc_contracts.APIKey {
	if c == nil {
		return nil
	}
	v, exists := c.Get("api_key")
	if !exists {
		return nil
	}
	apiKey, _ := v.(*svc_contracts.APIKey)
	return apiKey
}

func apiKeyGroup(apiKey *svc_contracts.APIKey) *svc_contracts.Group {
	if apiKey == nil {
		return nil
	}
	return apiKey.Group
}
