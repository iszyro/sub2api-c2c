package orchestration

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	mailer "github.com/Wei-Shaw/sub2api/internal/service/mailer"
)

var ErrInvalidVerifyCode = mailer.ErrInvalidVerifyCode

var ErrVerifyCodeMaxAttempts = mailer.ErrVerifyCodeMaxAttempts

type PasswordResetTokenData = mailer.PasswordResetTokenData

type SMTPConfig = mailer.SMTPConfig

func NewEmailService(settingRepo svc_contracts.SettingRepository, cache svc_contracts.EmailCache) *svc_contracts.EmailService {
	return mailer.NewEmailService(settingRepo, cache)
}

func HashPasswordResetToken(token string) string { return mailer.HashPasswordResetToken(token) }

const TaskTypeVerifyCode = mailer.TaskTypeVerifyCode

const TaskTypePasswordReset = mailer.TaskTypePasswordReset

type EmailTask = mailer.EmailTask

func NewEmailQueueService(emailService *svc_contracts.EmailService, workers int) *svc_contracts.EmailQueueService {
	return mailer.NewEmailQueueService(emailService, workers)
}

const NotificationEmailEventAuthVerifyCode = mailer.NotificationEmailEventAuthVerifyCode

const NotificationEmailEventAuthPasswordReset = mailer.NotificationEmailEventAuthPasswordReset

const NotificationEmailEventOpsAlert = mailer.NotificationEmailEventOpsAlert

const NotificationEmailEventOpsScheduledReport = mailer.NotificationEmailEventOpsScheduledReport

var notificationEmailOpsSummaryPlaceholders = mailer.NotificationEmailOpsSummaryPlaceholders

type NotificationEmailEventInfo = mailer.NotificationEmailEventInfo

type NotificationEmailTemplate = mailer.NotificationEmailTemplate

type NotificationEmailPreview = mailer.NotificationEmailPreview

type NotificationEmailPreviewInput = mailer.NotificationEmailPreviewInput

type NotificationEmailUnsubscribeResult = mailer.NotificationEmailUnsubscribeResult

func NewNotificationEmailService(settingRepo svc_contracts.SettingRepository, emailService *svc_contracts.EmailService) *svc_contracts.NotificationEmailService {
	return mailer.NewNotificationEmailService(settingRepo, emailService)
}

func renderNotificationEmail(event, subject, htmlBody string, variables map[string]string, rawHTMLVariables map[string]string) (NotificationEmailPreview, error) {
	return mailer.RenderNotificationEmail(event, subject, htmlBody, variables, rawHTMLVariables)
}
