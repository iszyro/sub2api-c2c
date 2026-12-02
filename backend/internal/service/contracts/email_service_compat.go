package contracts

import (
	mailer "github.com/Wei-Shaw/sub2api/internal/service/mailer"
)

type EmailCache = mailer.EmailCache

type EmailService = mailer.EmailService

func EmailRecipientName(email string) string { return mailer.EmailRecipientName(email) }

type EmailQueueService = mailer.EmailQueueService

type NotificationEmailService = mailer.NotificationEmailService

type NotificationEmailSendInput = mailer.NotificationEmailSendInput

func ShouldFallbackNotificationEmail(err error) bool {
	return mailer.ShouldFallbackNotificationEmail(err)
}

func NotificationEmailHash(value string) string { return mailer.NotificationEmailHash(value) }

func SanitizeEmailHeader(s string) string { return mailer.SanitizeEmailHeader(s) }
