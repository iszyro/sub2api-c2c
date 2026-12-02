package contracts_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestResolveBedrockModelID(t *testing.T) {
	t.Run("sonnet 5.5 uses the global inference profile in every region", func(t *testing.T) {
		for _, region := range []string{"us-east-1", "eu-west-1", "ap-southeast-2"} {
			account := &svc_contracts.Account{
				Platform: svc_contracts.PlatformAnthropic,
				Type:     svc_contracts.AccountTypeBedrock,
				Credentials: map[string]any{
					"aws_region": region,
				},
			}
			modelID, ok := svc_contracts.ResolveBedrockModelID(account, "claude-sonnet-5-5")
			require.True(t, ok, region)
			assert.Equal(t, "global.anthropic.claude-sonnet-5-5", modelID, region)
		}
	})

	t.Run("explicit global sonnet 5.5 profile is not rewritten", func(t *testing.T) {
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformAnthropic,
			Type:     svc_contracts.AccountTypeBedrock,
			Credentials: map[string]any{
				"aws_region": "eu-west-1",
				"model_mapping": map[string]any{
					"public-sonnet": "global.anthropic.claude-sonnet-5-5",
				},
			},
		}
		modelID, ok := svc_contracts.ResolveBedrockModelID(account, "public-sonnet")
		require.True(t, ok)
		assert.Equal(t, "global.anthropic.claude-sonnet-5-5", modelID)
	})

	t.Run("default alias resolves and adjusts region", func(t *testing.T) {
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformAnthropic,
			Type:     svc_contracts.AccountTypeBedrock,
			Credentials: map[string]any{
				"aws_region": "eu-west-1",
			},
		}

		modelID, ok := svc_contracts.ResolveBedrockModelID(account, "claude-sonnet-4-5")
		require.True(t, ok)
		assert.Equal(t, "eu.anthropic.claude-sonnet-4-5-20250929-v1:0", modelID)
	})

	t.Run("custom alias mapping reuses default bedrock mapping", func(t *testing.T) {
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformAnthropic,
			Type:     svc_contracts.AccountTypeBedrock,
			Credentials: map[string]any{
				"aws_region": "ap-southeast-2",
				"model_mapping": map[string]any{
					"claude-*": "claude-opus-4-6",
				},
			},
		}

		modelID, ok := svc_contracts.ResolveBedrockModelID(account, "claude-opus-4-6-thinking")
		require.True(t, ok)
		assert.Equal(t, "au.anthropic.claude-opus-4-6-v1", modelID)
	})

	t.Run("default opus 4.8 mapping uses regional Bedrock model id", func(t *testing.T) {
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformAnthropic,
			Type:     svc_contracts.AccountTypeBedrock,
			Credentials: map[string]any{
				"aws_region": "eu-west-1",
			},
		}

		modelID, ok := svc_contracts.ResolveBedrockModelID(account, "claude-opus-4-8")
		require.True(t, ok)
		assert.Equal(t, "eu.anthropic.claude-opus-4-8-v1", modelID)
	})

	t.Run("默认 Fable 5 映射使用官方 Bedrock 模型 ID", func(t *testing.T) {
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformAnthropic,
			Type:     svc_contracts.AccountTypeBedrock,
			Credentials: map[string]any{
				"aws_region": "eu-west-1",
			},
		}

		modelID, ok := svc_contracts.ResolveBedrockModelID(account, "claude-fable-5")
		require.True(t, ok)
		assert.Equal(t, "anthropic.claude-fable-5", modelID)
	})

	t.Run("默认 Fable 5.1 映射使用官方 Bedrock 模型 ID", func(t *testing.T) {
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformAnthropic,
			Type:     svc_contracts.AccountTypeBedrock,
			Credentials: map[string]any{
				"aws_region": "eu-west-1",
			},
		}

		modelID, ok := svc_contracts.ResolveBedrockModelID(account, "claude-fable-5-1")
		require.True(t, ok)
		assert.Equal(t, "anthropic.claude-fable-5-1", modelID)
	})

	t.Run("force global rewrites anthropic regional model id", func(t *testing.T) {
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformAnthropic,
			Type:     svc_contracts.AccountTypeBedrock,
			Credentials: map[string]any{
				"aws_region":       "us-east-1",
				"aws_force_global": "true",
				"model_mapping": map[string]any{
					"claude-sonnet-4-6": "us.anthropic.claude-sonnet-4-6",
				},
			},
		}

		modelID, ok := svc_contracts.ResolveBedrockModelID(account, "claude-sonnet-4-6")
		require.True(t, ok)
		assert.Equal(t, "global.anthropic.claude-sonnet-4-6", modelID)
	})

	t.Run("direct bedrock model id passes through", func(t *testing.T) {
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformAnthropic,
			Type:     svc_contracts.AccountTypeBedrock,
			Credentials: map[string]any{
				"aws_region": "us-east-1",
			},
		}

		modelID, ok := svc_contracts.ResolveBedrockModelID(account, "anthropic.claude-haiku-4-5-20251001-v1:0")
		require.True(t, ok)
		assert.Equal(t, "anthropic.claude-haiku-4-5-20251001-v1:0", modelID)
	})

	t.Run("unsupported alias returns false", func(t *testing.T) {
		account := &svc_contracts.Account{
			Platform: svc_contracts.PlatformAnthropic,
			Type:     svc_contracts.AccountTypeBedrock,
			Credentials: map[string]any{
				"aws_region": "us-east-1",
			},
		}

		_, ok := svc_contracts.ResolveBedrockModelID(account, "claude-3-5-sonnet-20241022")
		assert.False(t, ok)
	})
}

// A typed nil account must remain absent when passed through the new interface boundary.
func TestBedrockAccountSourceNil(t *testing.T) {
	var account *svc_contracts.Account
	model, ok := svc_contracts.ResolveBedrockModelID(account, "claude-sonnet-5-5")
	require.False(t, ok)
	require.Empty(t, model)
	require.Equal(t, svc_contracts.DefaultBedrockRegion, svc_contracts.BedrockRuntimeRegion(account))
}
