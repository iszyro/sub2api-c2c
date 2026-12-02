//go:build unit

package accounttest_test

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
)

func rawChatCompletionsTestConfig() *config.Config {
	return &config.Config{
		Security: config.SecurityConfig{
			URLAllowlist: config.URLAllowlistConfig{
				Enabled:           false,
				AllowInsecureHTTP: true,
			},
		},
	}
}
