package contracts

import (
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	accountdomain "github.com/Wei-Shaw/sub2api/internal/service/account"
)

var (
	ErrResourceNotFound     = infraerrors.NotFound("RESOURCE_NOT_FOUND", "Resource not found")
	ErrResourceUnavailable  = accountdomain.ErrResourceUnavailable
	ErrResourceInvalid      = infraerrors.BadRequest("RESOURCE_INVALID", "Invalid resource name or API key")
	ErrResourceVerification = infraerrors.BadRequest("RESOURCE_VERIFICATION_FAILED", "Upstream verification failed; check API key and connectivity")
)

// Private credentials are decrypted only into the authenticated request scope.
// The account repository and scheduler caches hold ciphertext, never the user key.
type ResourceScope = accountdomain.ResourceScope

// ResourceGroupCounts contains only aggregate counts for a user's own groups.
type ResourceGroupCounts struct {
	AccountCount int64 `json:"account_count"`
	KeyCount     int64 `json:"key_count"`
}
