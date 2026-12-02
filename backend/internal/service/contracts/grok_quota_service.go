package contracts

import (
	json "encoding/json"

	strings "strings"
)

func BuildGrokQuotaProbeBody(model string) ([]byte, error) {
	model = strings.TrimSpace(model)
	if model == "" {
		model = GrokQuotaDefaultModel
	}
	return json.Marshal(map[string]any{
		"model":  model,
		"input":  GrokQuotaProbeInput,
		"stream": true,
	})
}

func MaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
