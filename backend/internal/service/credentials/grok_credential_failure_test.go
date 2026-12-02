//go:build unit

package credentials_test

import (
	time "time"

	xai "github.com/Wei-Shaw/sub2api/internal/pkg/xai"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func expiredGrokOAuthAccountForCredentialTest(id int64) *svc_contracts.Account {
	return &svc_contracts.Account{
		ID:          id,
		Platform:    svc_contracts.PlatformGrok,
		Type:        svc_contracts.AccountTypeOAuth,
		Status:      svc_contracts.StatusActive,
		Schedulable: true,
		Credentials: map[string]any{
			"access_token":  "expired-access-token",
			"refresh_token": "refresh-token",
			"expires_at":    time.Now().Add(-time.Minute).UTC().Format(time.RFC3339),
			"base_url":      xai.DefaultCLIBaseURL,
		},
	}
}
