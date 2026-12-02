package bedrockcompat

// AccountSource is the account information needed to resolve Bedrock models.
// The caller owns credential storage and model mapping policy.
type AccountSource interface {
	GetCredential(key string) string
	GetMappedModel(model string) string
}
