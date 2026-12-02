package gateway

import (
	context "context"
	json "encoding/json"
	antigravity "github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	logger "github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	io "io"
	http "net/http"
	strings "strings"
	time "time"
)

type Antigravity429Category string

const (
	Antigravity429Unknown        Antigravity429Category = "unknown"
	Antigravity429RateLimited    Antigravity429Category = "rate_limited"
	Antigravity429QuotaExhausted Antigravity429Category = "quota_exhausted"
)

var (
	antigravityQuotaExhaustedKeywords = []string{
		"quota_exhausted",
		"quota exhausted",
	}

	creditsExhaustedKeywords = []string{
		"google_one_ai",
		"insufficient credit",
		"insufficient credits",
		"not enough credit",
		"not enough credits",
		"credit exhausted",
		"credits exhausted",
		"credit balance",
		"minimumcreditamountforusage",
		"minimum credit amount for usage",
		"minimum credit",
		"resource has been exhausted",
	}
)

// setCreditsExhausted 标记账号积分耗尽：写入 model_rate_limits["AICredits"] + 更新缓存。
func (s *AntigravityGatewayService) setCreditsExhausted(ctx context.Context, account *svc_contracts.Account) {
	if account == nil || account.ID == 0 {
		return
	}
	resetAt := time.Now().Add(creditsExhaustedDuration)
	if err := s.InternalAccountRepo.SetModelRateLimit(ctx, account.ID, svc_contracts.CreditsExhaustedKey, resetAt); err != nil {
		logger.LegacyPrintf("service.antigravity_gateway", "set credits exhausted failed: account=%d err=%v", account.ID, err)
		return
	}
	s.UpdateAccountModelRateLimitInCache(ctx, account, svc_contracts.CreditsExhaustedKey, resetAt)
	logger.LegacyPrintf("service.antigravity_gateway", "credits_exhausted_marked account=%d reset_at=%s",
		account.ID, resetAt.UTC().Format(time.RFC3339))
}

// clearCreditsExhausted 清除账号的 AICredits 限流 key。
func (s *AntigravityGatewayService) ClearCreditsExhausted(ctx context.Context, account *svc_contracts.Account) {
	if account == nil || account.ID == 0 || account.Extra == nil {
		return
	}
	rawLimits, ok := account.Extra[svc_contracts.ModelRateLimitsKey].(map[string]any)
	if !ok {
		return
	}
	if _, exists := rawLimits[svc_contracts.CreditsExhaustedKey]; !exists {
		return
	}
	delete(rawLimits, svc_contracts.CreditsExhaustedKey)
	account.Extra[svc_contracts.ModelRateLimitsKey] = rawLimits
	if err := s.InternalAccountRepo.UpdateExtra(ctx, account.ID, map[string]any{
		svc_contracts.ModelRateLimitsKey: rawLimits,
	}); err != nil {
		logger.LegacyPrintf("service.antigravity_gateway", "clear credits exhausted failed: account=%d err=%v", account.ID, err)
	}
}

// classifyAntigravity429 将 Antigravity 的 429 响应归类为配额耗尽、限流或未知。
func ClassifyAntigravity429(body []byte) Antigravity429Category {
	if len(body) == 0 {
		return Antigravity429Unknown
	}
	lowerBody := strings.ToLower(string(body))
	for _, keyword := range antigravityQuotaExhaustedKeywords {
		if strings.Contains(lowerBody, keyword) {
			return Antigravity429QuotaExhausted
		}
	}
	if info := ParseAntigravitySmartRetryInfo(body); info != nil && !info.IsModelCapacityExhausted {
		return Antigravity429RateLimited
	}
	return Antigravity429Unknown
}

// injectEnabledCreditTypes 在已序列化的 v1internal JSON body 中注入 AI Credits 类型。
func InjectEnabledCreditTypes(body []byte) []byte {
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil
	}
	payload["enabledCreditTypes"] = []string{"GOOGLE_ONE_AI"}
	result, err := json.Marshal(payload)
	if err != nil {
		return nil
	}
	return result
}

// resolveCreditsOveragesModelKey 解析当前请求对应的 overages 状态模型 key。
func resolveCreditsOveragesModelKey(ctx context.Context, account *svc_contracts.Account, upstreamModelName, requestedModel string) string {
	modelKey := strings.TrimSpace(upstreamModelName)
	if modelKey != "" {
		return modelKey
	}
	if account == nil {
		return ""
	}
	modelKey = ResolveFinalAntigravityModelKey(ctx, account, requestedModel)
	if strings.TrimSpace(modelKey) != "" {
		return modelKey
	}
	return resolveAntigravityModelKey(requestedModel)
}

// shouldMarkCreditsExhausted 判断一次 credits 请求失败是否应标记为 credits 耗尽。
func ShouldMarkCreditsExhausted(resp *http.Response, respBody []byte, reqErr error) bool {
	if reqErr != nil || resp == nil {
		return false
	}
	if resp.StatusCode >= 500 || resp.StatusCode == http.StatusRequestTimeout {
		return false
	}
	// 注意：不再检查 isURLLevelRateLimit。此函数仅在积分重试失败后调用，
	// 如果注入 enabledCreditTypes 后仍返回 "Resource has been exhausted"，
	// 说明积分也已耗尽，应该标记。clearCreditsExhausted 会在后续成功时自动清除。
	if info := ParseAntigravitySmartRetryInfo(respBody); info != nil {
		return false
	}
	bodyLower := strings.ToLower(string(respBody))
	for _, keyword := range creditsExhaustedKeywords {
		if strings.Contains(bodyLower, keyword) {
			return true
		}
	}
	return false
}

type CreditsOveragesRetryResult struct {
	handled bool
	resp    *http.Response
}

// attemptCreditsOveragesRetry 在确认免费配额耗尽后，尝试注入 AI Credits 继续请求。
func (s *AntigravityGatewayService) attemptCreditsOveragesRetry(
	p svc_settings.AntigravityRetryLoopParams,
	baseURL string,
	modelName string,
	waitDuration time.Duration,
	originalStatusCode int,
	respBody []byte,
) *CreditsOveragesRetryResult {
	creditsBody := InjectEnabledCreditTypes(p.InternalBody)
	if creditsBody == nil {
		return &CreditsOveragesRetryResult{handled: false}
	}
	modelKey := resolveCreditsOveragesModelKey(p.Ctx, p.InternalAccount, modelName, p.InternalRequestedModel)
	logger.LegacyPrintf("service.antigravity_gateway", "%s status=429 credit_overages_retry model=%s account=%d (injecting enabledCreditTypes)",
		p.InternalPrefix, modelKey, p.InternalAccount.ID)

	creditsReq, err := antigravity.NewAPIRequestWithURL(p.Ctx, baseURL, p.InternalAction, p.InternalAccessToken, creditsBody)
	if err != nil {
		logger.LegacyPrintf("service.antigravity_gateway", "%s credit_overages_failed model=%s account=%d build_request_err=%v",
			p.InternalPrefix, modelKey, p.InternalAccount.ID, err)
		return &CreditsOveragesRetryResult{handled: true}
	}

	creditsResp, err := p.HttpUpstream.Do(creditsReq, p.InternalProxyURL, p.InternalAccount.ID, p.InternalAccount.Concurrency)
	if err == nil && creditsResp != nil && creditsResp.StatusCode < 400 {
		s.ClearCreditsExhausted(p.Ctx, p.InternalAccount)
		logger.LegacyPrintf("service.antigravity_gateway", "%s status=%d credit_overages_success model=%s account=%d",
			p.InternalPrefix, creditsResp.StatusCode, modelKey, p.InternalAccount.ID)
		return &CreditsOveragesRetryResult{handled: true, resp: creditsResp}
	}

	s.handleCreditsRetryFailure(p.Ctx, p.InternalPrefix, modelKey, p.InternalAccount, creditsResp, err)
	return &CreditsOveragesRetryResult{handled: true}
}

func (s *AntigravityGatewayService) handleCreditsRetryFailure(
	ctx context.Context,
	prefix string,
	modelKey string,
	account *svc_contracts.Account,
	creditsResp *http.Response,
	reqErr error,
) {
	var creditsRespBody []byte
	creditsStatusCode := 0
	if creditsResp != nil {
		creditsStatusCode = creditsResp.StatusCode
		if creditsResp.Body != nil {
			creditsRespBody, _ = io.ReadAll(io.LimitReader(creditsResp.Body, 64<<10))
			_ = creditsResp.Body.Close()
		}
	}

	if ShouldMarkCreditsExhausted(creditsResp, creditsRespBody, reqErr) && account != nil {
		s.setCreditsExhausted(ctx, account)
		logger.LegacyPrintf("service.antigravity_gateway", "%s credit_overages_failed model=%s account=%d marked_exhausted=true status=%d body=%s",
			prefix, modelKey, account.ID, creditsStatusCode, truncateForLog(creditsRespBody, 200))
		return
	}
	if account != nil {
		logger.LegacyPrintf("service.antigravity_gateway", "%s credit_overages_failed model=%s account=%d marked_exhausted=false status=%d err=%v body=%s",
			prefix, modelKey, account.ID, creditsStatusCode, reqErr, truncateForLog(creditsRespBody, 200))
	}
}
