package service_test

import (
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestDomainRuntimeStateRemainsOutsideJSON(t *testing.T) {
	cfg := &config.Config{}
	settings := &service.SettingService{Cfg: cfg}
	settings.SetOnUpdateCallback(func() {})
	anthropic := &service.GatewayService{Cfg: cfg}
	openai := &service.OpenAIGatewayService{Cfg: cfg}

	for _, tc := range []struct {
		name   string
		value  any
		config func() *config.Config
	}{
		{"settings", settings, func() *config.Config { return settings.Cfg }},
		{"anthropic", anthropic, func() *config.Config { return anthropic.Cfg }},
		{"openai", openai, func() *config.Config { return openai.Cfg }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.value)
			require.NoError(t, err)
			require.JSONEq(t, `{}`, string(raw))

			require.NoError(t, json.Unmarshal([]byte(`{"Cfg":null}`), tc.value))
			require.Same(t, cfg, tc.config())
		})
	}
}
