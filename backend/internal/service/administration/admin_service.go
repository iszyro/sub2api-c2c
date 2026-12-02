package administration

import (
	context "context"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	http "net/http"
	time "time"
)

type AdminGroupOperation string

const (
	AdminGroupOperationBasic          AdminGroupOperation = "basic"
	AdminGroupOperationDuplicate      AdminGroupOperation = "duplicate"
	AdminGroupOperationCompositeRoute AdminGroupOperation = "composite_route"
	AdminGroupOperationMultiplier     AdminGroupOperation = "multiplier"
	AdminGroupOperationRPMOverride    AdminGroupOperation = "rpm_override"
	AdminGroupOperationSort           AdminGroupOperation = "sort"
)

func ValidateSimpleModeGroupOperation(cfg *config.Config, operation AdminGroupOperation) error {
	if cfg != nil && cfg.RunMode == config.RunModeSimple && operation != AdminGroupOperationBasic {
		return infraerrors.New(http.StatusForbidden, "SIMPLE_MODE_OPERATION_UNSUPPORTED", "This operation is not supported in simple mode")
	}
	return nil
}

type GroupExistenceBatchReader interface {
	ExistsByIDs(ctx context.Context, ids []int64) (map[int64]bool, error)
}

type ProxyQualityTarget struct {
	Target          string
	URL             string
	Method          string
	AllowedStatuses map[int]struct{}
}

var ProxyQualityTargets = []ProxyQualityTarget{
	{
		Target: "openai",
		URL:    "https://api.openai.com/v1/models",
		Method: http.MethodGet,
		AllowedStatuses: map[int]struct{}{
			http.StatusUnauthorized: {},
		},
	},
	{
		Target: "anthropic",
		URL:    "https://api.anthropic.com/v1/messages",
		Method: http.MethodGet,
		AllowedStatuses: map[int]struct{}{
			http.StatusUnauthorized:     {},
			http.StatusMethodNotAllowed: {},
			http.StatusNotFound:         {},
			http.StatusBadRequest:       {},
		},
	},
	{
		Target: "gemini",
		URL:    "https://generativelanguage.googleapis.com/$discovery/rest?version=v1beta",
		Method: http.MethodGet,
		AllowedStatuses: map[int]struct{}{
			http.StatusOK: {},
		},
	},
	{
		Target: "grok",
		URL:    "https://api.x.ai/v1/models",
		Method: http.MethodGet,
		AllowedStatuses: map[int]struct{}{
			http.StatusUnauthorized: {},
		},
	},
}

const (
	proxyQualityRequestTimeout        = 15 * time.Second
	proxyQualityResponseHeaderTimeout = 10 * time.Second
	proxyQualityMaxBodyBytes          = int64(8 * 1024)
	proxyQualityClientUserAgent       = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36"
)

var ErrRPMStatusUnavailable = infraerrors.New(http.StatusNotImplemented, "RPM_STATUS_UNAVAILABLE", "RPM cache not available")

// adminServiceImpl implements AdminService
type AdminServiceImpl struct {
	Cfg                          *config.Config                              `json:"-" yaml:"-" xml:"-"`
	UserRepo                     svc_contracts.UserRepository                `json:"-" yaml:"-" xml:"-"`
	InternalGroupRepo            svc_contracts.GroupRepository               `json:"-" yaml:"-" xml:"-"`
	GroupDuplicateRepo           GroupDuplicateRepository                    `json:"-" yaml:"-" xml:"-"`
	EmptyGroupDeleteRepo         EmptyGroupDeleteRepository                  `json:"-" yaml:"-" xml:"-"`
	InternalAccountRepo          svc_contracts.AccountRepository             `json:"-" yaml:"-" xml:"-"`
	AccountDuplicateRepo         AccountDuplicateRepository                  `json:"-" yaml:"-" xml:"-"`
	AccountBillingRepo           AccountBillingSettingsRepository            `json:"-" yaml:"-" xml:"-"`
	ProxyRepo                    svc_contracts.ProxyRepository               `json:"-" yaml:"-" xml:"-"`
	ApiKeyRepo                   svc_contracts.APIKeyRepository              `json:"-" yaml:"-" xml:"-"`
	RedeemCodeRepo               svc_contracts.RedeemCodeRepository          `json:"-" yaml:"-" xml:"-"`
	InternalUserGroupRateRepo    svc_contracts.UserGroupRateRepository       `json:"-" yaml:"-" xml:"-"`
	InternalUserRPMCache         svc_contracts.UserRPMCache                  `json:"-" yaml:"-" xml:"-"`
	InternalBillingCacheService  *svc_entitlement.BillingCacheService        `json:"-" yaml:"-" xml:"-"`
	ProxyProber                  svc_contracts.ProxyExitInfoProber           `json:"-" yaml:"-" xml:"-"`
	InternalProxyLatencyCache    svc_contracts.ProxyLatencyCache             `json:"-" yaml:"-" xml:"-"`
	AuthCacheInvalidator         svc_contracts.APIKeyAuthCacheInvalidator    `json:"-" yaml:"-" xml:"-"`
	InternalEntClient            *dbent.Client                               `json:"-" yaml:"-" xml:"-"` // 用于开启数据库事务
	InternalSettingService       *svc_settings.SettingService                `json:"-" yaml:"-" xml:"-"`
	DefaultSubAssigner           svc_contracts.DefaultSubscriptionAssigner   `json:"-" yaml:"-" xml:"-"`
	UserSubRepo                  svc_contracts.UserSubscriptionRepository    `json:"-" yaml:"-" xml:"-"`
	InternalPrivacyClientFactory svc_contracts.PrivacyClientFactory          `json:"-" yaml:"-" xml:"-"`
	RuntimeBlocker               svc_contracts.AccountRuntimeBlocker         `json:"-" yaml:"-" xml:"-"`
	InternalAffiliateService     AdminRechargeAffiliateAccruer               `json:"-" yaml:"-" xml:"-"`
	CompositeRouteRepo           svc_contracts.CompositeModelRouteRepository `json:"-" yaml:"-" xml:"-"`
	CompositeResolver            *svc_contracts.CompositeRouteResolver       `json:"-" yaml:"-" xml:"-"`
	// 分组平台变更后用来失效渠道缓存；可为 nil（缓存会在 TTL 到期后自然重建）
	InternalChannelCacheInvalidator svc_contracts.ChannelCacheInvalidator `json:"-" yaml:"-" xml:"-"`
}

type AdminRechargeAffiliateAccruer interface {
	AccrueInviteRebate(ctx context.Context, inviteeUserID int64, baseRechargeAmount float64) (float64, error)
}

type UserGroupRateBatchReader interface {
	GetByUserIDs(ctx context.Context, userIDs []int64) (map[int64]map[int64]float64, error)
}
