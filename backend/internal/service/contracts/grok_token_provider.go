package contracts

import (
	errors "errors"
)

var (
	ErrGrokOAuthRefreshNotConfigured = errors.New("grok oauth refresh is not configured")
	ErrGrokOAuthRefreshTokenMissing  = errors.New("grok oauth refresh token is missing")
	ErrGrokOAuthAccessTokenMissing   = errors.New("grok oauth access token is missing")
	ErrGrokOAuthAccessTokenExpired   = errors.New("grok oauth access token is expired")
	ErrGrokOAuthConfiguredProxyMiss  = errors.New("grok oauth configured proxy is missing")
)
