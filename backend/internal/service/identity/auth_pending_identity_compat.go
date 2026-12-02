package identity

import (
	dbent "github.com/Wei-Shaw/sub2api/ent"
	pendingauth "github.com/Wei-Shaw/sub2api/internal/service/pendingauth"
)

var ErrPendingAuthSessionNotFound = pendingauth.ErrPendingAuthSessionNotFound

var ErrPendingAuthSessionExpired = pendingauth.ErrPendingAuthSessionExpired

var ErrPendingAuthSessionConsumed = pendingauth.ErrPendingAuthSessionConsumed

var ErrPendingAuthCodeInvalid = pendingauth.ErrPendingAuthCodeInvalid

var ErrPendingAuthCodeExpired = pendingauth.ErrPendingAuthCodeExpired

var ErrPendingAuthCodeConsumed = pendingauth.ErrPendingAuthCodeConsumed

var ErrPendingAuthBrowserMismatch = pendingauth.ErrPendingAuthBrowserMismatch

type PendingAuthIdentityKey = pendingauth.PendingAuthIdentityKey

type CreatePendingAuthSessionInput = pendingauth.CreatePendingAuthSessionInput

type IssuePendingAuthCompletionCodeInput = pendingauth.IssuePendingAuthCompletionCodeInput

type IssuePendingAuthCompletionCodeResult = pendingauth.IssuePendingAuthCompletionCodeResult

type PendingIdentityAdoptionDecisionInput = pendingauth.PendingIdentityAdoptionDecisionInput

type AuthPendingIdentityService = pendingauth.AuthPendingIdentityService

func NewAuthPendingIdentityService(entClient *dbent.Client) *AuthPendingIdentityService {
	return pendingauth.NewAuthPendingIdentityService(entClient)
}
