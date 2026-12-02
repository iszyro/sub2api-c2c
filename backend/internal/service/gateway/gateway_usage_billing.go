package gateway

import (
	context "context"

	config "github.com/Wei-Shaw/sub2api/internal/config"
	ctxkey "github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	pkghttputil "github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	logger "github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	timezone "github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_entitlement "github.com/Wei-Shaw/sub2api/internal/service/entitlement"
	slog "log/slog"
	strings "strings"
	time "time"
)

func (s *GatewayService) GetUserGroupRateMultiplier(ctx context.Context, userID, groupID int64, groupDefaultMultiplier float64) float64 {
	if s == nil {
		return groupDefaultMultiplier
	}
	resolver := s.UserGroupRateResolver
	if resolver == nil {
		resolver = NewUserGroupRateResolver(
			s.InternalUserGroupRateRepo,
			s.UserGroupRateCache,
			ResolveUserGroupRateCacheTTL(s.Cfg),
			&s.userGroupRateSF,
			"service.gateway",
		)
	}
	return resolver.Resolve(ctx, userID, groupID, groupDefaultMultiplier)
}

// ResolveUserGroupRateMultiplier resolves the same cached multiplier used by usage billing.
func (s *GatewayService) ResolveUserGroupRateMultiplier(ctx context.Context, userID, groupID int64, groupDefaultMultiplier float64) float64 {
	return s.GetUserGroupRateMultiplier(ctx, userID, groupID, groupDefaultMultiplier)
}

// RecordUsageInput 记录使用量的输入参数。
// 异步 worker 只接收计费所需快照，不能持有 ParsedRequest/RequestBodyRef 这类大请求体引用。
type RecordUsageInput struct {
	Result             *ForwardResult
	APIKey             *svc_contracts.APIKey
	User               *svc_contracts.User
	Account            *svc_contracts.Account
	Subscription       *svc_contracts.UserSubscription  // 可选：订阅信息
	PricingAt          time.Time                        // token 售价固定时刻；零值保持既有的记录时刻语义
	InboundEndpoint    string                           // 入站端点（客户端请求路径）
	UpstreamEndpoint   string                           // 上游端点（标准化后的上游路径）
	UserAgent          string                           // 请求的 User-Agent
	IPAddress          string                           // 请求的客户端 IP 地址
	SessionID          string                           // 客户端显式会话标识（session_id / X-Session-Id 等请求头），仅用于用量行会话关联
	RequestPayloadHash string                           // 请求体语义哈希，用于降低 request_id 误复用时的静默误去重风险
	ForceCacheBilling  bool                             // 强制缓存计费：将 input_tokens 转为 cache_read 计费（用于粘性会话切换）
	APIKeyService      svc_contracts.APIKeyQuotaUpdater // 可选：用于更新API Key配额
	QuotaPlatform      string                           // user×platform 配额计量平台：handler 在请求 ctx 内经 QuotaPlatform() 算定后传入（后扣运行在 worker 池 background ctx 上，取不到 ForcePlatform）

	ChannelUsageFields // 渠道映射信息（由 handler 在 Forward 前解析）
}

func simpleModeKeyRateLimitBillingEnabled(cfg *config.Config, apiKey *svc_contracts.APIKey) bool {
	return cfg != nil && cfg.RunMode == config.RunModeSimple && cfg.SimpleModeKeyRateLimitEnabled && apiKey != nil && apiKey.HasRateLimits()
}

// PlatformFromAPIKey 从 APIKey 关联的 Group 推导 platform 名称。
// apiKey 为 nil 或 Group 信息缺失时返回空串（调用方据此 short-circuit quota 累加）。
// 导出供 handler 层调用。
func PlatformFromAPIKey(apiKey *svc_contracts.APIKey) string {
	if apiKey == nil || apiKey.Group == nil {
		return ""
	}
	return apiKey.Group.Platform
}

// QuotaPlatform 返回 user×platform 配额计量使用的平台标识。
// 强制平台路由（如 /antigravity）优先按 ctx 中的 ForcePlatform 计量，否则回退到
// APIKey 关联 Group 的平台。
//
// 注意：必须用带 ForcePlatform 的请求 context 调用（如 handler 的 c.Request.Context()）。
// 后扣运行在 worker 池的 background ctx 上没有 ForcePlatform，因此后扣平台由 handler
// 预先算定、经 RecordUsageInput.QuotaPlatform 传入，不要在后扣链路用 worker ctx 调用本函数。
func QuotaPlatform(ctx context.Context, apiKey *svc_contracts.APIKey) string {
	if ctx != nil {
		if fp, ok := ctx.Value(ctxkey.ForcePlatform).(string); ok && fp != "" {
			return fp
		}
	}
	if platform, ok := ResolvedTargetPlatformFromContext(ctx); ok {
		return platform
	}
	platform := PlatformFromAPIKey(apiKey)
	if platform == svc_contracts.PlatformComposite {
		return ""
	}
	return platform
}

func ResolveUsageBillingRequestID(ctx context.Context, upstreamRequestID string) string {
	// Forced durable money-event IDs must win over client/local context IDs so
	// standalone web_search / async video cannot collapse under a reused client id.
	if requestID := strings.TrimSpace(upstreamRequestID); requestID != "" {
		if IsForcedUsageBillingRequestID(requestID) {
			return requestID
		}
	}
	if ctx != nil {
		if clientRequestID, _ := ctx.Value(ctxkey.ClientRequestID).(string); strings.TrimSpace(clientRequestID) != "" {
			return "client:" + strings.TrimSpace(clientRequestID)
		}
		if requestID, _ := ctx.Value(ctxkey.RequestID).(string); strings.TrimSpace(requestID) != "" {
			return "local:" + strings.TrimSpace(requestID)
		}
	}
	if requestID := strings.TrimSpace(upstreamRequestID); requestID != "" {
		return requestID
	}
	return "generated:" + generateRequestID()
}

func IsForcedUsageBillingRequestID(requestID string) bool {
	id := strings.TrimSpace(requestID)
	return strings.HasPrefix(id, "web_search:") ||
		strings.HasPrefix(id, "grok-video:") ||
		strings.HasPrefix(id, "grok_audio:") ||
		strings.HasPrefix(id, "grok_realtime:") ||
		strings.HasPrefix(id, GeminiCachedContentUsageRequestIDPrefix)
}

// StableGrokAudioBillingRequestID is the durable usage_logs / dedup key for one
// voice HTTP call (TTS/STT). Prefer an upstream request id when present.
func StableGrokAudioBillingRequestID(upstreamRequestID string) string {
	upstreamRequestID = strings.TrimSpace(upstreamRequestID)
	if strings.HasPrefix(upstreamRequestID, "grok_audio:") {
		return upstreamRequestID
	}
	if upstreamRequestID == "" {
		upstreamRequestID = generateRequestID()
	}
	return "grok_audio:" + upstreamRequestID
}

// StableGrokRealtimeBillingRequestID is the durable usage_logs / dedup key for
// one realtime WebSocket session.
func StableGrokRealtimeBillingRequestID(sessionID string) string {
	sessionID = strings.TrimSpace(sessionID)
	if strings.HasPrefix(sessionID, "grok_realtime:") {
		return sessionID
	}
	if sessionID == "" {
		sessionID = generateRequestID()
	}
	return "grok_realtime:" + sessionID
}

func resolveUsageBillingPayloadFingerprint(ctx context.Context, requestPayloadHash string) string {
	if payloadHash := strings.TrimSpace(requestPayloadHash); payloadHash != "" {
		return payloadHash
	}
	if ctx != nil {
		if clientRequestID, _ := ctx.Value(ctxkey.ClientRequestID).(string); strings.TrimSpace(clientRequestID) != "" {
			return "client:" + strings.TrimSpace(clientRequestID)
		}
		if requestID, _ := ctx.Value(ctxkey.RequestID).(string); strings.TrimSpace(requestID) != "" {
			return "local:" + strings.TrimSpace(requestID)
		}
	}
	return ""
}

func DetachStreamUpstreamContext(ctx context.Context, stream bool) (context.Context, context.CancelFunc) {
	if ctx == nil {
		return context.Background(), func() {}
	}
	if !stream {
		return ctx, func() {}
	}
	return pkghttputil.DetachUpstreamContext(ctx), func() {}
}

func DetachUpstreamContext(ctx context.Context, drainTimeout ...time.Duration) (context.Context, context.CancelFunc) {
	if ctx == nil {
		return context.Background(), func() {}
	}
	return pkghttputil.DetachUpstreamContext(ctx, drainTimeout...), func() {}
}

func (s *GatewayService) billingDeps() *svc_entitlement.BillingDeps {
	return &svc_entitlement.BillingDeps{
		InternalAccountRepo:          s.InternalAccountRepo,
		UserRepo:                     s.userRepo,
		UserSubRepo:                  s.userSubRepo,
		InternalBillingCacheService:  s.InternalBillingCacheService,
		InternalDeferredService:      s.InternalDeferredService,
		InternalBalanceNotifyService: s.balanceNotifyService,
		UserPlatformQuotaRepo:        s.userPlatformQuotaRepo,
		Cfg:                          s.Cfg,
	}
}

// RecordUsage 记录使用量并扣费（或更新订阅用量）
func (s *GatewayService) RecordUsage(ctx context.Context, input *RecordUsageInput) error {
	return s.recordUsageCore(ctx, &RecordUsageCoreInput{
		Result:             input.Result,
		APIKey:             input.APIKey,
		User:               input.User,
		Account:            input.Account,
		Subscription:       input.Subscription,
		PricingAt:          input.PricingAt,
		InboundEndpoint:    input.InboundEndpoint,
		UpstreamEndpoint:   input.UpstreamEndpoint,
		UserAgent:          input.UserAgent,
		IPAddress:          input.IPAddress,
		SessionID:          input.SessionID,
		RequestPayloadHash: input.RequestPayloadHash,
		ForceCacheBilling:  input.ForceCacheBilling,
		APIKeyService:      input.APIKeyService,
		QuotaPlatform:      input.QuotaPlatform,
		ChannelUsageFields: input.ChannelUsageFields,
	})
}

// recordUsageCoreInput 是 recordUsageCore 的公共输入字段，从两种输入结构体中提取。
type RecordUsageCoreInput struct {
	Result             *ForwardResult
	APIKey             *svc_contracts.APIKey
	User               *svc_contracts.User
	Account            *svc_contracts.Account
	Subscription       *svc_contracts.UserSubscription
	PricingAt          time.Time
	InboundEndpoint    string
	UpstreamEndpoint   string
	UserAgent          string
	IPAddress          string
	SessionID          string
	RequestPayloadHash string
	ForceCacheBilling  bool
	APIKeyService      svc_contracts.APIKeyQuotaUpdater
	QuotaPlatform      string
	ChannelUsageFields
}

// responseModelBillingCostEpsilon 吸收两次成本计算之间的浮点末位误差，
// 避免同价模型因浮点误差被判成"更贵"而白白放弃采纳。
const responseModelBillingCostEpsilon = 1e-12

// responseModelBillingDeclaration 返回可用于计费的上游响应模型；返回空字符串表示
// 必须沿用基线计费模型。两条计费主干（Anthropic 系 / OpenAI 系）共用本准入判断。
//
// 渠道把 billing_model_source 设为 response_model，等于把"按哪个模型计价"的一部分
// 决定权交给上游，因此准入条件必须收紧：
//   - 只在渠道显式开启该模式时生效，其余模式一律不看响应模型；
//   - 一次请求内出现过互相冲突的模型声明时不采纳（无法确定上游究竟服务了哪个模型）；
//   - 图片 / 视频 / 网页搜索 / 语音 / 搜索附加费这类按次按量计费的请求不采纳：它们按张、
//     按秒、按次定价，与本模式的 token 定价准入检查不是同一套价格表，混用会让一个只验过
//     token 价的模型名去决定媒体单价。新增按次计费形态时必须同步扩这个入参。
//
// 调用方还必须额外满足两条：模型能被价格表确定性识别（见
// hasIdentifiedResponseModelPricing / hasIdentifiedOpenAIResponsePricing），以及通过
// responseModelBillingAdoptable 的成本准入。
func ResponseModelBillingDeclaration(source, responseModel string, conflict, mediaBilled bool) string {
	if source != BillingModelSourceResponse || conflict || mediaBilled {
		return ""
	}
	return strings.TrimSpace(responseModel)
}

// responseModelBillingAdoptable 判定按响应模型重算出的成本能否取代基线成本。
// 三条不变式，任一不满足都必须沿用基线（即开启本模式前的既有行为）：
//
//  1. 不得更贵——上游声明永远不能抬高用户费用；epsilon 吸收两次计算之间的浮点末位误差。
//  2. 不得把一笔本应计费的请求归零。价格表里存在把 token 价显式写成 0 的条目
//     （TokenPricingAbsent 只在 input/output 价**都缺失**时才为真，显式 0 算"有价"因而
//     能通过确定性识别那道门），放任归零等于让上游自报一个免费模型名就能白嫖。
//     基线本身就是 0 时不受影响，采纳与否都不改变金额。
//  3. 不得把计费从管理员显式配置的渠道定价切到全局价格表。渠道定价查表只做精确键与
//     前缀通配、**不剥日期后缀**，而全局价格表的确定性识别**会剥** 8 位日期后缀；上游
//     普遍自报带日期的模型 ID（如 claude-opus-4-5-20251101），若允许跨源比较，渠道加价
//     会被这类自报名字静默绕过。管理员若确实想让降级目标享受折扣，为它显式配一条渠道
//     定价即可——那是一次可审计的显式授权。
func ResponseModelBillingAdoptable(baseline, response *svc_contracts.CostBreakdown, baselineChannelPriced, responseChannelPriced bool) bool {
	if baseline == nil || response == nil {
		return false
	}
	if response.TotalCost > baseline.TotalCost+responseModelBillingCostEpsilon {
		return false
	}
	if response.TotalCost <= 0 && baseline.TotalCost > 0 {
		return false
	}
	return !baselineChannelPriced || responseChannelPriced
}

// logResponseModelBillingApplied 记录一次实际生效的响应模型计费切换。
// 本模式下的少收由上游声明驱动，必须留下可审计痕迹；计费基准未变时不记录，避免刷屏。
func logResponseModelBillingApplied(component string, account *svc_contracts.Account, requestID, baselineModel, responseModel string, baselineCost, responseCost *svc_contracts.CostBreakdown) {
	baselineModel = strings.TrimSpace(baselineModel)
	responseModel = strings.TrimSpace(responseModel)
	if strings.EqualFold(baselineModel, responseModel) {
		return
	}
	attrs := []any{
		"component", component,
		"request_id", strings.TrimSpace(requestID),
		"baseline_model", baselineModel,
		"response_model", responseModel,
	}
	if baselineCost != nil && responseCost != nil {
		attrs = append(attrs, "baseline_cost", baselineCost.TotalCost, "billed_cost", responseCost.TotalCost)
	}
	if account != nil {
		attrs = append(attrs, "platform", account.Platform, "account_id", account.ID)
	}
	slog.Info("billing.response_model_applied", attrs...)
}

// recordUsageCore 是 RecordUsage 的核心实现。
func (s *GatewayService) recordUsageCore(ctx context.Context, input *RecordUsageCoreInput) error {
	result := input.Result
	apiKey := input.APIKey
	user := input.User
	account := input.Account
	subscription := input.Subscription
	ApplyForwardImageBillingResolution(result)
	logServiceTierBillingDowngrade("service.gateway", account, result.RequestID, ApplyForwardServiceTierBillingResolution(result))

	// 强制缓存计费：将 input_tokens 转为 cache_read_input_tokens
	// 用于粘性会话切换时的特殊计费处理
	if input.ForceCacheBilling && result.Usage.InputTokens > 0 {
		logger.LegacyPrintf("service.gateway", "force_cache_billing: %d input_tokens → cache_read_input_tokens (account=%d)",
			result.Usage.InputTokens, account.ID)
		result.Usage.CacheReadInputTokens += result.Usage.InputTokens
		result.Usage.InputTokens = 0
	}

	// Cache TTL Override: 确保计费时 token 分类与账号设置一致。
	// 账号级设置优先；全局 1h 请求注入开启时，默认把 usage 计费归回 5m。
	cacheTTLOverridden := false
	if overrideTarget, ok := s.ResolveCacheTTLUsageOverrideTarget(ctx, account); ok {
		applyCacheTTLOverride(&result.Usage, overrideTarget)
		cacheTTLOverridden = (result.Usage.CacheCreation5mTokens + result.Usage.CacheCreation1hTokens) > 0
	}

	multiplier, imageMultiplier, pricingAt := s.recordUsageMultipliers(ctx, apiKey, user, input.PricingAt)
	billingModel := s.recordUsageBillingModel(ctx, apiKey, result, input.ChannelUsageFields)
	cacheStorageCost := s.cacheStorageCost(result, billingModel)

	// 确定 RequestedModel（渠道映射前的原始模型）
	requestedModel := result.Model
	if input.OriginalModel != "" {
		requestedModel = input.OriginalModel
	}

	// 计算费用
	cost := s.CalculateRecordUsageCost(ctx, result, apiKey, billingModel, multiplier, imageMultiplier, pricingAt)
	// response_model：按上游成功响应自报的模型计费（渠道显式开启才生效）。
	// 采纳条件见 responseModelBillingDeclaration + hasIdentifiedResponseModelPricing
	// + responseModelBillingAdoptable。任一条件不满足都静默回落基线，即开启本模式前的
	// 既有行为。响应模型与基线同名时直接跳过：重算必然同价，白跑一次定价解析。
	if responseModel := ResponseModelBillingDeclaration(
		input.BillingModelSource,
		result.UpstreamResponseModel,
		result.UpstreamResponseModelConflict,
		result.ImageCount > 0 || result.AudioUsage != nil || result.SearchCount > 0 || result.CacheStorageTokenHours > 0,
	); responseModel != "" && !strings.EqualFold(responseModel, strings.TrimSpace(billingModel)) {
		if identified, responseChannelPriced := s.hasIdentifiedResponseModelPricing(ctx, responseModel, apiKey); identified {
			responseCost := s.CalculateRecordUsageCost(ctx, result, apiKey, responseModel, multiplier, imageMultiplier, pricingAt)
			baselineChannelPriced := s.resolveChannelPricing(ctx, billingModel, apiKey) != nil
			if ResponseModelBillingAdoptable(cost, responseCost, baselineChannelPriced, responseChannelPriced) {
				// billingModel 到此为止只是定价查表的入参，后续流程只消费 cost，
				// 因此这里不改写它，改由日志记录实际生效的计费基准。
				logResponseModelBillingApplied("service.gateway", account, result.RequestID, billingModel, responseModel, cost, responseCost)
				cost = responseCost
			}
		}
	}

	// 判断计费方式：订阅模式 vs 余额模式
	isSubscriptionBilling := subscription != nil && apiKey.Group != nil && apiKey.Group.IsSubscriptionType()
	billingType := svc_contracts.BillingTypeBalance
	if isSubscriptionBilling {
		billingType = svc_contracts.BillingTypeSubscription
	}

	// 创建使用日志
	accountRateMultiplier := account.BillingRateMultiplier()
	usageLog := s.buildRecordUsageLog(ctx, input, result, apiKey, user, account, subscription,
		requestedModel, multiplier, imageMultiplier, accountRateMultiplier, billingType, cacheTTLOverridden, cost)

	// 计算账号统计定价费用（使用最终上游模型匹配自定义规则）。纯存储费不是一次模型请求，
	// 账号统计成本回落 total_cost（官方存储价）。
	if apiKey.GroupID != nil && !isCacheStorageOnlyResult(result) {
		ApplyAccountStatsCost(ctx, usageLog, s.InternalChannelService, s.InternalBillingService,
			account.ID, *apiKey.GroupID, result.UpstreamModel, result.Model,
			// Anthropic's input_tokens excludes cache_read and cache_creation (billed separately);
			// OpenAI gateway uses actualInputTokens which also excludes cache_read for the same reason.
			UsageTokens{
				InputTokens:         result.Usage.InputTokens,
				OutputTokens:        result.Usage.OutputTokens,
				CacheCreationTokens: result.Usage.CacheCreationInputTokens,
				CacheReadTokens:     result.Usage.CacheReadInputTokens,
				ImageOutputTokens:   result.Usage.ImageOutputTokens,
			},
			cost.TotalCost-cacheStorageCost, pricingAt,
			AccountStatsLongContextPricingEnabled(nil),
		)
		addCacheStorageToAccountStatsCost(usageLog, cacheStorageCost)
	}

	simpleModeKeyRateLimitOnly := simpleModeKeyRateLimitBillingEnabled(s.Cfg, apiKey)
	if s.Cfg != nil && s.Cfg.RunMode == config.RunModeSimple && !simpleModeKeyRateLimitOnly {
		svc_contracts.WriteUsageLogBestEffort(ctx, s.InternalUsageLogRepo, usageLog, "service.gateway")
		logger.LegacyPrintf("service.gateway", "[SIMPLE MODE] Usage recorded (not billed): user=%d, tokens=%d", usageLog.UserID, usageLog.TotalTokens())
		s.InternalDeferredService.ScheduleLastUsedUpdate(account.ID)
		return nil
	}

	// 配额平台由 handler 在请求 ctx 内经 QuotaPlatform() 算定并通过 input 传入；
	// 后扣运行在 worker 池的 background ctx 上，无法再从 ctx 取 ForcePlatform。
	// 缺省（未设置）时回退到分组平台，保持对其它调用方的兼容。
	quotaPlatform := input.QuotaPlatform
	if quotaPlatform == "" {
		quotaPlatform = PlatformFromAPIKey(apiKey)
		if quotaPlatform == svc_contracts.PlatformComposite && account != nil {
			quotaPlatform = account.Platform
		}
	}
	requestID := usageLog.RequestID
	_, billingErr := svc_entitlement.ApplyUsageBilling(ctx, requestID, usageLog, &svc_contracts.PostUsageBillingParams{
		Cost:                       cost,
		User:                       user,
		APIKey:                     apiKey,
		Account:                    account,
		Subscription:               subscription,
		RequestPayloadHash:         resolveUsageBillingPayloadFingerprint(ctx, input.RequestPayloadHash),
		IsSubscriptionBill:         isSubscriptionBilling && !simpleModeKeyRateLimitOnly,
		AccountRateMultiplier:      accountRateMultiplier,
		APIKeyService:              input.APIKeyService,
		Platform:                   quotaPlatform,
		SimpleModeKeyRateLimitOnly: simpleModeKeyRateLimitOnly,
	}, s.billingDeps(), s.UsageBillingRepo)

	if billingErr != nil {
		usageLog.ActualCost = 0
		svc_contracts.WriteUsageLogBestEffort(ctx, s.InternalUsageLogRepo, usageLog, "service.gateway")
		return billingErr
	}
	svc_contracts.WriteUsageLogBestEffort(ctx, s.InternalUsageLogRepo, usageLog, "service.gateway")

	return nil
}

// recordUsageMultipliers 返回 token / 图片售价倍率（用户专属 > 分组默认 > 系统默认，token 倍率叠加高峰因子）
// 与计价时刻；pricingAt 为零值时取当前时刻。
func (s *GatewayService) recordUsageMultipliers(ctx context.Context, apiKey *svc_contracts.APIKey, user *svc_contracts.User, pricingAt time.Time) (float64, float64, time.Time) {
	multiplier := 1.0
	if s.Cfg != nil {
		multiplier = s.Cfg.Default.RateMultiplier
	}
	if apiKey.GroupID != nil && apiKey.Group != nil {
		multiplier = apiKey.Group.RateMultiplier
		if user != nil {
			multiplier = s.ResolveUserGroupRateMultiplier(ctx, user.ID, *apiKey.GroupID, multiplier)
		}
	}
	// 高峰因子按请求时刻现算，不并入 getUserGroupRateMultiplier，以免污染 user:group 倍率缓存。
	if pricingAt.IsZero() {
		pricingAt = timezone.Now()
	}
	multiplier, imageMultiplier := ComputePeakAwareMultipliers(apiKey, multiplier, pricingAt)
	return multiplier, imageMultiplier, pricingAt
}

// recordUsageBillingModel 按计费模型来源、composite 规则与无价兜底确定计费模型。
func (s *GatewayService) recordUsageBillingModel(ctx context.Context, apiKey *svc_contracts.APIKey, result *ForwardResult, fields ChannelUsageFields) string {
	concreteBillingModel := forwardResultBillingModel(result.Model, result.UpstreamModel)
	billingModel := concreteBillingModel
	if fields.BillingModelSource == BillingModelSourceChannelMapped && fields.ChannelMappedModel != "" {
		billingModel = fields.ChannelMappedModel
	}
	if fields.BillingModelSource == BillingModelSourceRequested && fields.OriginalModel != "" {
		billingModel = fields.OriginalModel
	}
	// composite 分组的公开别名（如 all/claude）会经 OriginalModel/ChannelMappedModel
	// 进入上面的来源覆盖：任意别名查无价会静默落 $0，含家族词的别名则被价格表的
	// 家族模糊匹配错计（如 Opus 流量按 Sonnet 兜底价）。除非管理员为别名显式配置了
	// 渠道定价（OpenRouter 式自定价），composite 请求一律按实际转发的具体模型计费。
	if apiKey.Group != nil && apiKey.Group.Platform == svc_contracts.PlatformComposite {
		billingModel = s.CompositeBillableModel(ctx, apiKey, billingModel, concreteBillingModel)
	}
	// 通用兜底（与 OpenAI 路径的 usageBillingModelCandidates 语义对齐）：
	// 选定模型查不到任何价格时回退到实际转发的具体模型。已定价流量不受影响。
	return s.BillableModelWithFallback(ctx, apiKey, billingModel, result.UpstreamModel, result.Model)
}

// cacheStoragePrice 返回计费模型的显式缓存存储单价；计费模型未配置时依次回退到实际转发模型与请求模型。
func (s *GatewayService) cacheStoragePrice(result *ForwardResult, billingModel string) float64 {
	if s.InternalBillingService == nil {
		return 0
	}
	for _, model := range []string{billingModel, result.UpstreamModel, result.Model} {
		if strings.TrimSpace(model) == "" {
			continue
		}
		if price := s.InternalBillingService.CacheStoragePricePerTokenHour(model); price > 0 {
			return price
		}
	}
	return 0
}

// cacheStorageCost 返回 result 的显式缓存存储费（USD，倍率前）。
func (s *GatewayService) cacheStorageCost(result *ForwardResult, billingModel string) float64 {
	if result.CacheStorageTokenHours <= 0 {
		return 0
	}
	return result.CacheStorageTokenHours * s.cacheStoragePrice(result, billingModel)
}

// isCacheStorageOnlyResult 判断 result 是否只有显式缓存存储费（延长有效期）：不含 token 用量，不算一次模型请求。
func isCacheStorageOnlyResult(result *ForwardResult) bool {
	u := result.Usage
	return result.CacheStorageTokenHours > 0 && u.InputTokens == 0 && u.OutputTokens == 0 &&
		u.CacheCreationInputTokens == 0 && u.CacheReadInputTokens == 0 && u.ImageOutputTokens == 0 &&
		result.ImageCount == 0 && result.AudioUsage == nil && result.SearchCount == 0
}

// CacheStoragePriced 判断 RecordUsage 对 input.Result 采用的计费模型（含回退候选）是否配置了显式缓存存储单价。
func (s *GatewayService) CacheStoragePriced(ctx context.Context, input *RecordUsageInput) bool {
	billingModel := s.recordUsageBillingModel(ctx, input.APIKey, input.Result, input.ChannelUsageFields)
	return s.cacheStoragePrice(input.Result, billingModel) > 0
}

// QuoteUsageCost 按与 RecordUsage 相同的倍率、计费模型与定价计算 input.Result 的应付金额（倍率后 USD），不记录也不扣费。
func (s *GatewayService) QuoteUsageCost(ctx context.Context, input *RecordUsageInput) float64 {
	user := input.User
	if user == nil {
		user = input.APIKey.User
	}
	multiplier, imageMultiplier, pricingAt := s.recordUsageMultipliers(ctx, input.APIKey, user, input.PricingAt)
	billingModel := s.recordUsageBillingModel(ctx, input.APIKey, input.Result, input.ChannelUsageFields)
	cost := s.CalculateRecordUsageCost(ctx, input.Result, input.APIKey, billingModel, multiplier, imageMultiplier, pricingAt)
	if cost == nil {
		return 0
	}
	return cost.ActualCost
}

// addCacheStorageToAccountStatsCost 把显式缓存存储费按官方价叠加到账号统计成本。
// 账号统计定价只覆盖 token 部分；统计成本为空时成本统计回落 total_cost，其中已含存储费。
func addCacheStorageToAccountStatsCost(usageLog *svc_contracts.UsageLog, storageCost float64) {
	if usageLog == nil || usageLog.AccountStatsCost == nil || storageCost <= 0 {
		return
	}
	cost := *usageLog.AccountStatsCost + storageCost
	usageLog.AccountStatsCost = &cost
}

// calculateRecordUsageCost 根据请求类型计算费用。
func (s *GatewayService) CalculateRecordUsageCost(
	ctx context.Context,
	result *ForwardResult,
	apiKey *svc_contracts.APIKey,
	billingModel string,
	multiplier float64,
	imageMultiplier float64,
	pricingAt time.Time,
) *svc_contracts.CostBreakdown {
	// 图片生成：渠道定价为 token 计费时走 token 路径，否则走图片计费。
	// 分组按张计费开关只对专用图片端点生效，混合请求仍按 token 计费。
	if result.ImageCount > 0 {
		if !ImageCountBillingApplies(apiKey, result.ImageEndpoint) {
			if resolved := s.resolveChannelPricing(ctx, billingModel, apiKey); resolved != nil && resolved.Mode == svc_contracts.BillingModeToken {
				return s.calculateTokenCost(ctx, result, apiKey, billingModel, multiplier, pricingAt)
			}
		}
		return s.calculateImageCost(ctx, result, apiKey, billingModel, imageMultiplier)
	}

	// Voice audio (TTS / STT / realtime) when present on the forward result.
	if result.AudioUsage != nil {
		if resolved := s.resolveChannelPricing(ctx, billingModel, apiKey); resolved != nil &&
			resolved.Mode == svc_contracts.BillingModePerRequest {
			gid := apiKey.Group.ID
			cost, err := s.InternalBillingService.CalculateCostUnified(CostInput{
				Ctx: ctx, Model: billingModel, GroupID: &gid, Group: apiKey.Group,
				UsageUnits: result.AudioUsage.DurationOrUnits, SizeTier: result.AudioUsage.Mode,
				RateMultiplier: multiplier, Resolver: s.InternalResolver, Resolved: resolved,
				ReasoningEffort: OptionalStringValue(result.ReasoningEffort),
			})
			if err == nil {
				return cost
			}
		}
		cfg := groupAudioPriceConfigFromAPIKey(apiKey)
		return s.InternalBillingService.CalculateAudioCost(result.AudioUsage.Mode, result.AudioUsage.DurationOrUnits, cfg, multiplier)
	}

	// Token 计费；SearchCount 为叠加 surcharge（不替代 token）。纯存储费不是一次模型请求，不计 token / 按次费用。
	var tokenCost *svc_contracts.CostBreakdown
	if isCacheStorageOnlyResult(result) {
		tokenCost = &svc_contracts.CostBreakdown{}
	} else {
		tokenCost = s.calculateTokenCost(ctx, result, apiKey, billingModel, multiplier, pricingAt)
	}
	if result.SearchCount > 0 {
		price := groupSearchPricePer1kFromAPIKey(apiKey)
		if price != nil && *price == 0 {
			logger.LegacyPrintf("service.gateway", "[Billing] search_price_per_1k explicit 0; search free group_model=%s count=%d", billingModel, result.SearchCount)
		}
		searchCost := s.InternalBillingService.CalculateSearchCost(result.SearchCount, price, multiplier)
		if searchCost != nil && (searchCost.TotalCost > 0 || searchCost.ActualCost > 0) {
			if tokenCost == nil {
				return searchCost
			}
			tokenCost.TotalCost += searchCost.TotalCost
			tokenCost.ActualCost += searchCost.ActualCost
		}
	}
	// 显式缓存存储费同为叠加 surcharge，与 token 费用使用同一计费模型与倍率。
	if storageCost := s.cacheStorageCost(result, billingModel); storageCost > 0 {
		if tokenCost == nil {
			tokenCost = &svc_contracts.CostBreakdown{}
		}
		tokenCost.TotalCost += storageCost
		tokenCost.ActualCost += storageCost * multiplier
	}
	return tokenCost
}

// compositeBillableModel 决定 composite 分组请求的计费模型：来源覆盖把计费模型
// 换成公开别名等非具体模型时，只有管理员为该名字显式配置了渠道定价才按其计费
// （OpenRouter 式自定价），否则回退到实际转发的具体模型，避免别名落入价格表的
// 家族模糊匹配（错价）或查无价（$0）。未发生来源覆盖时原样返回。
func (s *GatewayService) CompositeBillableModel(ctx context.Context, apiKey *svc_contracts.APIKey, billingModel, concreteBillingModel string) string {
	if concreteBillingModel == "" || billingModel == concreteBillingModel {
		return billingModel
	}
	if s.resolveChannelPricing(ctx, billingModel, apiKey) != nil {
		return billingModel
	}
	logger.LegacyPrintf("service.gateway", "[Billing] composite billing model %q has no explicit channel pricing, billing by concrete model %q", billingModel, concreteBillingModel)
	return concreteBillingModel
}

// billableModelWithFallback 在选定计费模型（可能是 composite 公开别名或未定价的映射名）
// 查不到任何价格（渠道价与全局价均无）时，按序回退到实际转发的具体模型，避免静默 $0 计费。
// 所有候选都无价时保持原值，走既有的 warn + 零成本路径。
func (s *GatewayService) BillableModelWithFallback(ctx context.Context, apiKey *svc_contracts.APIKey, billingModel string, fallbacks ...string) string {
	if s.HasResolvableTokenPricing(ctx, billingModel, apiKey) {
		return billingModel
	}
	for _, fallback := range fallbacks {
		fallback = strings.TrimSpace(fallback)
		if fallback == "" || fallback == billingModel {
			continue
		}
		if s.HasResolvableTokenPricing(ctx, fallback, apiKey) {
			logger.LegacyPrintf("service.gateway", "[Billing] billing model %q has no pricing, falling back to concrete model %q", billingModel, fallback)
			return fallback
		}
	}
	return billingModel
}

// hasResolvableTokenPricing 判断模型是否能在渠道定价或全局价格表中解析出 token 价格。
func (s *GatewayService) HasResolvableTokenPricing(ctx context.Context, model string, apiKey *svc_contracts.APIKey) bool {
	if strings.TrimSpace(model) == "" {
		return false
	}
	if s.resolveChannelPricing(ctx, model, apiKey) != nil {
		return true
	}
	if s.InternalBillingService == nil {
		return false
	}
	_, err := s.InternalBillingService.GetModelPricing(model)
	return err == nil
}

// hasIdentifiedResponseModelPricing 判断上游自报的响应模型是否可以作为计费基准，
// 并回传它是否解析到了渠道级定价（供 responseModelBillingAdoptable 的跨定价源守卫使用，
// 避免为此再解析一次）。
// 与 hasResolvableTokenPricing 的区别是刻意更严：只接受管理员为该模型显式配置的
// 渠道定价，或价格表中能被确定性识别的条目；不接受按子串猜出来的系列兜底价。
// 详见 responseModelBillingDeclaration 的说明。
func (s *GatewayService) hasIdentifiedResponseModelPricing(ctx context.Context, model string, apiKey *svc_contracts.APIKey) (identified bool, channelPriced bool) {
	if strings.TrimSpace(model) == "" {
		return false, false
	}
	if s.resolveChannelPricing(ctx, model, apiKey) != nil {
		return true, true
	}
	return s.InternalBillingService.HasIdentifiedTokenPricing(model), false
}

// resolveChannelPricing 检查指定模型是否存在渠道级别定价。
// 返回非 nil 的 ResolvedPricing 表示有渠道定价，nil 表示走默认定价路径。
func (s *GatewayService) resolveChannelPricing(ctx context.Context, billingModel string, apiKey *svc_contracts.APIKey) *ResolvedPricing {
	if s.InternalResolver == nil || apiKey.Group == nil {
		return nil
	}
	gid := apiKey.Group.ID
	resolved := s.InternalResolver.Resolve(ctx, svc_contracts.PricingInput{Model: billingModel, GroupID: &gid, Group: apiKey.Group})
	if resolved.Source == PricingSourceGroup || resolved.Source == PricingSourceChannel {
		return resolved
	}
	return nil
}

// calculateImageCost 计算图片生成费用：渠道级别定价优先，否则走按次计费。
func (s *GatewayService) calculateImageCost(
	ctx context.Context,
	result *ForwardResult,
	apiKey *svc_contracts.APIKey,
	billingModel string,
	multiplier float64,
) *svc_contracts.CostBreakdown {
	sizeTier := NormalizeImageBillingTierOrDefault(result.ImageSize)
	forcePerImage := ImageCountBillingApplies(apiKey, result.ImageEndpoint)
	resolved := s.resolveChannelPricing(ctx, billingModel, apiKey)
	// 分组定价只有按次/图片模式才能按张结算。token 模式缺少 token 输入时会算出
	// $0，必须回落到分组图片价或默认图片价，避免开关开启后图片完全免费。
	if resolved != nil && resolved.Source == PricingSourceGroup &&
		(resolved.Mode == svc_contracts.BillingModePerRequest || resolved.Mode == svc_contracts.BillingModeImage) {
		gid := apiKey.Group.ID
		cost, err := s.InternalBillingService.CalculateCostUnified(CostInput{
			Ctx: ctx, Model: billingModel, GroupID: &gid, Group: apiKey.Group,
			RequestCount: result.ImageCount, SizeTier: sizeTier,
			RateMultiplier: multiplier, Resolver: s.InternalResolver, Resolved: resolved,
			ReasoningEffort: OptionalStringValue(result.ReasoningEffort),
		})
		if err == nil {
			return cost
		}
	}
	groupConfig := imagePriceConfigFromAPIKey(apiKey)
	if apiKeyHasConfiguredImagePrice(apiKey, sizeTier) {
		return s.InternalBillingService.CalculateImageCost(billingModel, sizeTier, result.ImageCount, groupConfig, multiplier)
	}
	if resolved != nil && resolved.Source == PricingSourceChannel {
		tokens := UsageTokens{
			InputTokens:       result.Usage.InputTokens,
			OutputTokens:      result.Usage.OutputTokens,
			ImageOutputTokens: result.Usage.ImageOutputTokens,
		}
		switch {
		case resolved.Mode == svc_contracts.BillingModePerRequest || resolved.Mode == svc_contracts.BillingModeImage:
			// 按次/图片模式按请求张数结算。Tokens 不参与计价，但尺寸档未命中时
			// calculatePerRequestCost 要用它匹配按上下文分档的单价，不能省略。
			gid := apiKey.Group.ID
			cost, err := s.InternalBillingService.CalculateCostUnified(CostInput{
				Ctx:             ctx,
				Model:           billingModel,
				GroupID:         &gid,
				Group:           apiKey.Group,
				Tokens:          tokens,
				RequestCount:    result.ImageCount,
				SizeTier:        sizeTier,
				ReasoningEffort: OptionalStringValue(result.ReasoningEffort),
				RateMultiplier:  multiplier,
				Resolver:        s.InternalResolver,
				Resolved:        resolved,
			})
			if err != nil {
				logger.LegacyPrintf("service.gateway", "Calculate image channel cost failed: %v", err)
				return &svc_contracts.CostBreakdown{ActualCost: 0}
			}
			return cost
		case !forcePerImage:
			// token 模式且开关未强制按张：保持原 token 计费。
			gid := apiKey.Group.ID
			cost, err := s.InternalBillingService.CalculateCostUnified(CostInput{
				Ctx:             ctx,
				Model:           billingModel,
				GroupID:         &gid,
				Group:           apiKey.Group,
				Tokens:          tokens,
				RequestCount:    result.ImageCount,
				SizeTier:        sizeTier,
				ReasoningEffort: OptionalStringValue(result.ReasoningEffort),
				RateMultiplier:  multiplier,
				Resolver:        s.InternalResolver,
				Resolved:        resolved,
			})
			if err != nil {
				logger.LegacyPrintf("service.gateway", "Calculate image token cost failed: %v", err)
				return &svc_contracts.CostBreakdown{ActualCost: 0}
			}
			return cost
		}
		// token 模式 + 开关强制按张：跳过 token 分支，落到下面的按张计费。
	}

	return s.InternalBillingService.CalculateImageCost(billingModel, sizeTier, result.ImageCount, groupConfig, multiplier)
}

// calculateTokenCost 计算 Token 计费：路径选择（分组/渠道定价 → 内置定价）
// 统一交给 BillingService.CalculateTokenCostForRequest，与模型广场的阶梯表查询同源。
func (s *GatewayService) calculateTokenCost(
	ctx context.Context,
	result *ForwardResult,
	apiKey *svc_contracts.APIKey,
	billingModel string,
	multiplier float64,
	pricingAt time.Time,
) *svc_contracts.CostBreakdown {
	tokens := UsageTokens{
		InputTokens:           result.Usage.InputTokens,
		OutputTokens:          result.Usage.OutputTokens,
		CacheCreationTokens:   result.Usage.CacheCreationInputTokens,
		CacheReadTokens:       result.Usage.CacheReadInputTokens,
		CacheCreation5mTokens: result.Usage.CacheCreation5mTokens,
		CacheCreation1hTokens: result.Usage.CacheCreation1hTokens,
		ImageOutputTokens:     result.Usage.ImageOutputTokens,
	}

	var resolved *ResolvedPricing
	if s.InternalResolver != nil && apiKey.Group != nil {
		gid := apiKey.Group.ID
		resolved = s.InternalResolver.Resolve(ctx, svc_contracts.PricingInput{Model: billingModel, GroupID: &gid, Group: apiKey.Group})
	}

	cost, err := s.InternalBillingService.CalculateTokenCostForRequest(TokenCostRequest{
		Ctx:             ctx,
		Model:           billingModel,
		Group:           apiKey.Group,
		Tokens:          tokens,
		RateMultiplier:  multiplier,
		PricingAt:       pricingAt,
		ServiceTier:     OptionalStringValue(result.ServiceTier),
		ReasoningEffort: OptionalStringValue(result.ReasoningEffort),
		Resolver:        s.InternalResolver,
		Resolved:        resolved,
	})
	if err != nil {
		logger.LegacyPrintf("service.gateway", "Calculate cost failed: %v", err)
		return &svc_contracts.CostBreakdown{ActualCost: 0}
	}
	return cost
}

// buildRecordUsageLog 构建使用日志并设置计费模式。
func (s *GatewayService) buildRecordUsageLog(
	ctx context.Context,
	input *RecordUsageCoreInput,
	result *ForwardResult,
	apiKey *svc_contracts.APIKey,
	user *svc_contracts.User,
	account *svc_contracts.Account,
	subscription *svc_contracts.UserSubscription,
	requestedModel string,
	multiplier float64,
	imageMultiplier float64,
	accountRateMultiplier float64,
	billingType int8,
	cacheTTLOverridden bool,
	cost *svc_contracts.CostBreakdown,
) *svc_contracts.UsageLog {
	durationMs := int(result.Duration.Milliseconds())
	requestID := ResolveUsageBillingRequestID(ctx, result.RequestID)
	sentModel := upstreamSentModel(result.Model, result.UpstreamModel)
	if result.UpstreamResponseModelConflict {
		slog.Warn("upstream_response_model_conflict",
			"platform", account.Platform,
			"account_id", account.ID,
			"request_id", requestID,
			"sent_model", sentModel,
			"selected_response_model", strings.TrimSpace(result.UpstreamResponseModel),
		)
	}
	usageLog := &svc_contracts.UsageLog{
		UserID:                   user.ID,
		APIKeyID:                 apiKey.ID,
		AccountID:                account.ID,
		RequestID:                requestID,
		UpstreamRequestID:        UsageUpstreamRequestIDPtr(account, result.UpstreamHeaders, false),
		Model:                    result.Model,
		RequestedModel:           requestedModel,
		UpstreamModel:            optionalTrimmedStringPtr(result.UpstreamModel),
		UpstreamResponseModel:    optionalTrimmedStringPtr(result.UpstreamResponseModel),
		UpstreamModelMismatch:    InternalUpstreamModelMismatch(sentModel, result.UpstreamResponseModel),
		ServiceTier:              result.ServiceTier,
		ReasoningEffort:          result.ReasoningEffort,
		RequestedReasoningEffort: coalesceRequestedReasoningEffort(result.RequestedReasoningEffort, result.ReasoningEffort),
		InboundEndpoint:          optionalTrimmedStringPtr(input.InboundEndpoint),
		UpstreamEndpoint:         optionalTrimmedStringPtr(input.UpstreamEndpoint),
		InputTokens:              result.Usage.InputTokens,
		OutputTokens:             result.Usage.OutputTokens,
		CacheCreationTokens:      result.Usage.CacheCreationInputTokens,
		CacheReadTokens:          result.Usage.CacheReadInputTokens,
		CacheCreation5mTokens:    result.Usage.CacheCreation5mTokens,
		CacheCreation1hTokens:    result.Usage.CacheCreation1hTokens,
		ImageOutputTokens:        result.Usage.ImageOutputTokens,
		RateMultiplier:           multiplier,
		AccountRateMultiplier:    &accountRateMultiplier,
		BillingType:              billingType,
		BillingMode:              resolveBillingMode(result, cost),
		Stream:                   result.Stream,
		DurationMs:               &durationMs,
		FirstTokenMs:             result.FirstTokenMs,
		ImageCount:               result.ImageCount,
		ImageSize:                optionalTrimmedStringPtr(result.ImageSize),
		ImageInputSize:           optionalTrimmedStringPtr(result.ImageInputSize),
		ImageOutputSize:          optionalTrimmedStringPtr(result.ImageOutputSize),
		ImageSizeSource:          optionalTrimmedStringPtr(result.ImageSizeSource),
		ImageSizeBreakdown:       result.ImageSizeBreakdown,
		CacheTTLOverridden:       cacheTTLOverridden,
		ChannelID:                optionalInt64Ptr(input.ChannelID),
		ModelMappingChain:        optionalTrimmedStringPtr(input.ModelMappingChain),
		UserAgent:                optionalTrimmedStringPtr(input.UserAgent),
		IPAddress:                optionalTrimmedStringPtr(input.IPAddress),
		SessionID:                optionalTrimmedStringPtr(input.SessionID),
		GroupID:                  apiKey.GroupID,
		SubscriptionID:           optionalSubscriptionID(subscription),
		CreatedAt:                time.Now(),
	}
	if result.ImageCount > 0 && (cost == nil || cost.BillingMode != string(svc_contracts.BillingModeToken)) {
		usageLog.RateMultiplier = imageMultiplier
	}
	if cost != nil {
		usageLog.InputCost = cost.InputCost
		usageLog.OutputCost = cost.OutputCost
		usageLog.ImageOutputCost = cost.ImageOutputCost
		usageLog.CacheCreationCost = cost.CacheCreationCost
		usageLog.CacheReadCost = cost.CacheReadCost
		usageLog.TotalCost = cost.TotalCost
		usageLog.ActualCost = cost.ActualCost
		usageLog.LongContextBillingApplied = cost.LongContextBillingApplied
	}

	return usageLog
}

// resolveBillingMode 根据计费结果和请求类型确定计费模式。
func resolveBillingMode(result *ForwardResult, cost *svc_contracts.CostBreakdown) *string {
	var mode string
	switch {
	case cost != nil && cost.BillingMode != "":
		mode = cost.BillingMode
	case result.ImageCount > 0:
		mode = string(svc_contracts.BillingModeImage)
	default:
		mode = string(svc_contracts.BillingModeToken)
	}
	return &mode
}

func optionalSubscriptionID(subscription *svc_contracts.UserSubscription) *int64 {
	if subscription != nil {
		return &subscription.ID
	}
	return nil
}
