package identity

import (
	context "context"
	mailer "github.com/Wei-Shaw/sub2api/internal/service/mailer"
)

var ErrVerifyCodeTooFrequent = mailer.ErrVerifyCodeTooFrequent

var ErrInvalidResetToken = mailer.ErrInvalidResetToken

type VerificationCodeData = mailer.VerificationCodeData

const verifyCodeTTL = mailer.VerifyCodeTTL

const verifyCodeCooldown = mailer.VerifyCodeCooldown

func firstEmailLocale(locales []string) string { return mailer.FirstEmailLocale(locales) }

func verifyCodeWithAttempts(
	ctx context.Context, email, code string,
	get func(context.Context, string) (*VerificationCodeData, error),
	incr func(context.Context, string) (int, error),
	onSuccess func(),
) error {
	return mailer.VerifyCodeWithAttempts(ctx, email, code, get, incr, onSuccess)
}

const NotificationEmailEventNotificationEmailVerifyCode = mailer.NotificationEmailEventNotificationEmailVerifyCode
