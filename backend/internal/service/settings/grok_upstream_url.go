package settings

import (
	context "context"

	config "github.com/Wei-Shaw/sub2api/internal/config"
	xai "github.com/Wei-Shaw/sub2api/internal/pkg/xai"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func BuildGrokResponsesURL(account *svc_contracts.Account, cfg *config.Config, settings ...*SettingService) (string, error) {
	validator, err := svc_contracts.GrokBaseURLValidator(account, cfg)
	if err != nil {
		return "", err
	}
	baseURL := account.GetGrokBaseURL()
	if len(settings) > 0 && settings[0] != nil {
		baseURL = settings[0].ResolveGrokBaseURL(context.Background(), account)
	}
	return xai.BuildResponsesURLWithValidator(baseURL, validator)
}

func BuildGrokChatCompletionsURL(account *svc_contracts.Account, cfg *config.Config, settings ...*SettingService) (string, error) {
	validator, err := svc_contracts.GrokBaseURLValidator(account, cfg)
	if err != nil {
		return "", err
	}
	baseURL := account.GetGrokBaseURL()
	if len(settings) > 0 && settings[0] != nil {
		baseURL = settings[0].ResolveGrokBaseURL(context.Background(), account)
	}
	return xai.BuildChatCompletionsURLWithValidator(baseURL, validator)
}
