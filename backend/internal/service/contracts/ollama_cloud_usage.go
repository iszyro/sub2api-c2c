package contracts

import (
	sha256 "crypto/sha256"

	hex "encoding/hex"

	accountprovider "github.com/Wei-Shaw/sub2api/internal/service/account"
)

func IsOllamaCloudUsageAccount(account *Account) bool {
	return accountprovider.IsOllamaCloudUsageAccount(account)
}

func IsOllamaCloudBaseURL(raw string) bool { return accountprovider.IsOllamaCloudBaseURL(raw) }

func OllamaCloudUsageIdentity(account *Account) map[string]any {
	if !IsOllamaCloudUsageAccount(account) {
		return nil
	}
	apiKey, ok := account.Credentials["api_key"].(string)
	if !ok || apiKey == "" {
		return nil
	}
	return map[string]any{"host": "ollama.com", "api_key": apiKey}
}

func OllamaCloudUsageGroupFingerprint(account *Account) (string, bool) {
	identity := OllamaCloudUsageIdentity(account)
	if identity == nil {
		return "", false
	}
	apiKey, _ := identity["api_key"].(string)
	sum := sha256.Sum256([]byte("ollama.com\x00" + apiKey))
	return hex.EncodeToString(sum[:]), true
}
