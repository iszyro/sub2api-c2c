package gateway_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func directImagesTestAccount() *svc_contracts.Account {
	return &svc_contracts.Account{ID: 35, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth,
		Credentials: map[string]any{"access_token": "test-token", "chatgpt_account_id": "test-account"}}
}
