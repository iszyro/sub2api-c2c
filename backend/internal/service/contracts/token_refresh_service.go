package contracts

import (
	time "time"
)

// tokenRefreshTempUnschedDuration token 刷新重试耗尽后临时不可调度的持续时间
const TokenRefreshTempUnschedDuration = 10 * time.Minute

type ProviderConfigurationRefreshError struct {
	InternalErr error `json:"-" yaml:"-" xml:"-"`
}

type ProviderCycleContainmentRefreshError struct {
	InternalErr error `json:"-" yaml:"-" xml:"-"`
}

func (e *ProviderConfigurationRefreshError) Error() string {
	return "provider OAuth configuration rejected"
}

func (e *ProviderCycleContainmentRefreshError) Error() string {
	return "provider OAuth failure contained for this cycle"
}

func (e *ProviderCycleContainmentRefreshError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.InternalErr
}

func (e *ProviderConfigurationRefreshError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.InternalErr
}
