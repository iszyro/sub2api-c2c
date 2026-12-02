package identity

import (
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var ErrEmailBlocked = infraerrors.BadRequest("EMAIL_BLOCKED", "this email address is not allowed")
