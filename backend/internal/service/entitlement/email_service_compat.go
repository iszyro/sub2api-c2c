package entitlement

import (
	mailer "github.com/Wei-Shaw/sub2api/internal/service/mailer"
)

var ErrEmailNotConfigured = mailer.ErrEmailNotConfigured

const NotificationEmailEventSubscriptionExpiryReminder = mailer.NotificationEmailEventSubscriptionExpiryReminder

const NotificationEmailEventBalanceLow = mailer.NotificationEmailEventBalanceLow

const NotificationEmailEventAccountQuotaAlert = mailer.NotificationEmailEventAccountQuotaAlert

const DefaultSiteName = mailer.DefaultSiteName
