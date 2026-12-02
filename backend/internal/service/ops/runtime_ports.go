package ops

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service/concurrency"
	"github.com/Wei-Shaw/sub2api/internal/service/mailer"
)

// Account is a credential-free view used for monitoring and immutable proxy attribution.
type Account struct {
	ID                                                      int64
	Name, Platform, Status, ErrorMessage                    string
	Concurrency                                             int
	LoadCapacity                                            int
	Schedulable                                             bool
	TempUnschedulableUntil, RateLimitResetAt, OverloadUntil *time.Time
	Groups                                                  []*Group
	ProxyID                                                 *int64
	Proxy                                                   *Proxy
}

func (a *Account) EffectiveLoadFactor() int { return a.LoadCapacity }

type Group struct {
	ID             int64
	Name, Platform string
}
type Proxy struct {
	ID   int64
	Name string
}
type User struct {
	ID              int64
	Email, Username string
	Concurrency     int
}
type UserListFilters struct{ Status string }

type AccountRepository interface {
	ListWithFilters(context.Context, pagination.PaginationParams, string, string, string, string, int64, string) ([]Account, *pagination.PaginationResult, error)
}
type UserRepository interface {
	ListWithFilters(context.Context, pagination.PaginationParams, UserListFilters) ([]User, *pagination.PaginationResult, error)
}
type UserService interface {
	GetFirstAdmin(context.Context) (*User, error)
}
type ProxyRepository interface {
	CountExpired(context.Context) (int64, error)
	CountExpiringSoon(context.Context, time.Time) (int64, error)
}
type AuthInvalidationHealthSource interface {
	Health(context.Context) AuthCacheInvalidationHealth
}
type APIKeyHealthSource interface {
	AuthCacheInvalidationSubscriberHealth() AuthCacheInvalidationSubscriberHealth
	AuthLookupMetrics() APIKeyAuthLookupMetrics
	InvalidAuthAbuseHealth() InvalidAuthAbuseHealth
}

func (s *OpsService) SetAuthCacheHealthSources(outbox AuthInvalidationHealthSource, keys APIKeyHealthSource) {
	if s == nil {
		return
	}
	s.authCacheInvalidationWorker, s.apiKeyService = outbox, keys
}

type AccountLoadInfo = concurrency.AccountLoadInfo
type UserLoadInfo = concurrency.UserLoadInfo
type UserWithConcurrency = concurrency.UserWithConcurrency
type EmailService = mailer.EmailService
type NotificationEmailSendInput = mailer.NotificationEmailSendInput

const (
	StatusActive                             = domain.StatusActive
	StatusError                              = domain.StatusError
	NotificationEmailEventOpsAlert           = mailer.NotificationEmailEventOpsAlert
	NotificationEmailEventOpsScheduledReport = mailer.NotificationEmailEventOpsScheduledReport
	GatewayFailureStageAccountAuth           = "account_auth"
)

const SettingKeyOpsQueryModeDefault = "ops_query_mode_default"

const SettingKeyOpsRealtimeMonitoringEnabled = "ops_realtime_monitoring_enabled"

const SettingKeyOpsEmailNotificationConfig = "ops_email_notification_config"

const SettingKeyOpsAlertRuntimeSettings = "ops_alert_runtime_settings"
