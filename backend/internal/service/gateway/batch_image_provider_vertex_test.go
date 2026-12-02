//go:build unit

package gateway_test

import (
	context "context"

	errors "errors"

	strings "strings"

	time "time"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func vertexServiceAccount() *svc_contracts.Account {
	return &svc_contracts.Account{
		Platform: svc_contracts.PlatformGemini,
		Type:     svc_contracts.AccountTypeServiceAccount,
		Credentials: map[string]any{
			"service_account_json": map[string]any{
				"type":         "service_account",
				"project_id":   "proj",
				"private_key":  "-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----\n",
				"client_email": "svc@proj.iam.gserviceaccount.com",
			},
		},
	}
}

type fakeGeminiTokenCache struct {
	token string
}

func (f *fakeGeminiTokenCache) GetAccessToken(context.Context, string) (string, error) {
	if strings.TrimSpace(f.token) == "" {
		return "", errors.New("missing token")
	}
	return f.token, nil
}

func (f *fakeGeminiTokenCache) SetAccessToken(context.Context, string, string, time.Duration) error {
	return nil
}

func (f *fakeGeminiTokenCache) DeleteAccessToken(context.Context, string) error {
	return nil
}

func (f *fakeGeminiTokenCache) AcquireRefreshLock(context.Context, string, time.Duration) (bool, error) {
	return false, nil
}

func (f *fakeGeminiTokenCache) ReleaseRefreshLock(context.Context, string) error {
	return nil
}
