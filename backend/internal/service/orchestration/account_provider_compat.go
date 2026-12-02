package orchestration

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	accountprovider "github.com/Wei-Shaw/sub2api/internal/service/account"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gjson "github.com/tidwall/gjson"
	time "time"
)

func NewCNProviderQuotaService(
	accountRepo svc_contracts.AccountRepository,
	proxyRepo svc_contracts.ProxyRepository,
	httpUpstream svc_contracts.HTTPUpstream,
	cfg *config.Config,
) *svc_contracts.CNProviderQuotaService {
	return accountprovider.NewCNProviderQuotaService(accountRepo, proxyRepo, httpUpstream, cfg)
}

func ValidateCodingPlanAccount(account *svc_contracts.Account) error {
	return accountprovider.ValidateCodingPlanAccount(account)
}

func CnQuotaExtraUpdates(provider string, tiers []CNQuotaTier, now time.Time) map[string]any {
	return accountprovider.CnQuotaExtraUpdates(provider, tiers, now)
}

func CnNormalizeResetTime(raw any) string { return accountprovider.CnNormalizeResetTime(raw) }

func CnMillisToRFC3339(n int64) string { return accountprovider.CnMillisToRFC3339(n) }

func NewCNProviderBalanceService(
	accountRepo svc_contracts.AccountRepository,
	proxyRepo svc_contracts.ProxyRepository,
	httpUpstream svc_contracts.HTTPUpstream,
	cfg *config.Config,
) *svc_contracts.CNProviderBalanceService {
	return accountprovider.NewCNProviderBalanceService(accountRepo, proxyRepo, httpUpstream, cfg)
}

func cnBalanceExtraUpdates(provider string, result *CNProviderBalanceResult, now time.Time) map[string]any {
	return accountprovider.CnBalanceExtraUpdates(provider, result, now)
}

func ValidatePayGAccount(account *svc_contracts.Account) error {
	return accountprovider.ValidatePayGAccount(account)
}

type CNProviderBalanceCheckService = accountprovider.CNProviderBalanceCheckService

func NewCNProviderBalanceCheckService(
	accountRepo svc_contracts.AccountRepository,
	balanceService *svc_contracts.CNProviderBalanceService,
	quotaService *svc_contracts.CNProviderQuotaService,
	cfg *config.Config,
	interval time.Duration,
) *CNProviderBalanceCheckService {
	return accountprovider.NewCNProviderBalanceCheckService(accountRepo, balanceService, quotaService, cfg, interval)
}

func cnValidateProbeURL(cfg *config.Config, raw string) (string, error) {
	return accountprovider.CnValidateProbeURL(cfg, raw)
}

const ClineCreditsLowReason = accountprovider.ClineCreditsLowReason

type CNProviderQuotaProbeResult = accountprovider.CNProviderQuotaProbeResult

type CNQuotaTier = accountprovider.CNQuotaTier

type CNProviderBalanceResult = accountprovider.CNProviderBalanceResult

type CNProviderBalanceEntry = accountprovider.CNProviderBalanceEntry

func allCNBalancesBelowThreshold(result *CNProviderBalanceResult, threshold float64) bool {
	return accountprovider.AllCNBalancesBelowThreshold(result, threshold)
}

func ZhipuQuotaURL(baseURL string) string { return accountprovider.ZhipuQuotaURL(baseURL) }

func MinimaxQuotaURL(baseURL string) string { return accountprovider.MinimaxQuotaURL(baseURL) }

func ZhipuQuotaHost(baseURL string) string { return accountprovider.ZhipuQuotaHost(baseURL) }

func ParseKimiUsageTiers(body []byte) []CNQuotaTier { return accountprovider.ParseKimiUsageTiers(body) }

func ParseMiniMaxUsageTiers(body []byte) []CNQuotaTier {
	return accountprovider.ParseMiniMaxUsageTiers(body)
}

func ParseZhipuTokenTiers(data gjson.Result) []CNQuotaTier {
	return accountprovider.ParseZhipuTokenTiers(data)
}

func ParseOpenCodeGoUsageTiers(body []byte) []CNQuotaTier {
	return accountprovider.ParseOpenCodeGoUsageTiers(body)
}

const CnBalanceExtraSuffixBalance = accountprovider.CnBalanceExtraSuffixBalance

func CnBalanceURL(account *svc_contracts.Account) string {
	return accountprovider.CnBalanceURL(account)
}
