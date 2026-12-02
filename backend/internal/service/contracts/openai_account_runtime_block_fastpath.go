package contracts

import (
	context "context"

	time "time"
)

const (
	OpenAIAccountStateUpdateTimeout       = 5 * time.Second
	OpenAIOAuth429FallbackCooldown        = 5 * time.Second
	OpenAIOAuth429RetryWindow             = 2 * time.Minute
	OpenAIOAuth429RetryDelay              = 500 * time.Millisecond
	OpenAIOAuth429MaxRetryDelay           = 8 * time.Second
	OpenAIOAuth429MaxAccountAttempts      = 3
	OpenAIStopSchedulingBridgeCooldown    = 2 * time.Minute
	OpenAIOAuth429StormWindow             = 10 * time.Second
	OpenAIOAuth429StormMaxAccountSwitches = 1
)

func OpenAIAccountStateContext(ctx context.Context) (context.Context, context.CancelFunc) {
	base := context.Background()
	if ctx != nil {
		base = context.WithoutCancel(ctx)
	}
	return context.WithTimeout(base, OpenAIAccountStateUpdateTimeout)
}

func IsGrokOAuthAccount(account *Account) bool {
	return account != nil && account.Platform == PlatformGrok && account.Type == AccountTypeOAuth
}
