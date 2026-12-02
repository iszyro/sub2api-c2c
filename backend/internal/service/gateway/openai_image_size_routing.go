package gateway

import (
	context "context"
	errors "errors"
	fmt "fmt"
	slices "slices"
	strings "strings"

	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	time "time"
)

type OpenAIImageSizeRoutingCtxKey struct{}

// WithOpenAIImageSizeRouting 记录生图请求的尺寸参数，OpenAI 选号据此按账号尺寸档位分流。
func WithOpenAIImageSizeRouting(ctx context.Context, size string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, OpenAIImageSizeRoutingCtxKey{}, strings.TrimSpace(size))
}

func openAIImageSizeRoutingFromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	size, ok := ctx.Value(OpenAIImageSizeRoutingCtxKey{}).(string)
	return size, ok
}

// withOpenAIImageSizeStickyAccount 在未指定尺寸的选号轮次中标记请求已粘在 accountID 上
// （会话粘性、previous_response_id），档位偏好不约束这些账号；其他请求原样返回 ctx。
func withOpenAIImageSizeStickyAccount(ctx context.Context, accountID int64) context.Context {
	if ctx == nil || accountID <= 0 {
		return ctx
	}
	if pass, _ := ctx.Value(svc_contracts.OpenAIImageSizePassCtxKey{}).(*svc_contracts.OpenAIImageSizePass); pass == nil || pass.Tier != "" {
		return ctx
	}
	prev, _ := ctx.Value(svc_contracts.OpenAIImageSizeStickyAccountsCtxKey{}).([]int64)
	if slices.Contains(prev, accountID) {
		return ctx
	}
	ids := make([]int64, len(prev), len(prev)+1)
	copy(ids, prev)
	return context.WithValue(ctx, svc_contracts.OpenAIImageSizeStickyAccountsCtxKey{}, append(ids, accountID))
}

// openAIImageSizePreferenceRanks 是未指定尺寸请求的选号层级数，见 openAIImageSizePreferenceRank。
const openAIImageSizePreferenceRanks = 4

// openAIImageSizeRoutingUsesPreference 报告 ctx 记录的生图尺寸是否按偏好层级逐层选号（未传、auto 或无法识别的尺寸）。
func openAIImageSizeRoutingUsesPreference(ctx context.Context) bool {
	size, ok := openAIImageSizeRoutingFromContext(ctx)
	if !ok {
		return false
	}
	_, explicit := ClassifyImageBillingTier(size)
	return !explicit
}

// openAIImageSizeSpilloverPass 报告本轮是否在较早轮次只拿到排队结果之后进行。这些轮次选号时不写会话粘性绑定，
// 抢到槽位后由 bindOpenAIImageSizeSpilloverAccount 处理绑定。
func openAIImageSizeSpilloverPass(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	pass, _ := ctx.Value(svc_contracts.OpenAIImageSizePassCtxKey{}).(*svc_contracts.OpenAIImageSizePass)
	return pass != nil && len(pass.QueuedIDs) > 0
}

// bindOpenAIImageSizeSpilloverAccount 处理溢出轮次抢到槽位的选号结果的会话粘性绑定：会话仍绑定在首轮选号前的
// 账号 initialAccountID 上时保留该绑定，溢出选中的账号只服务本次请求；首轮选号前没有绑定，或绑定已在选号过程中
// 被清除、改写时，绑定选中的账号。选号结果带利润门时由 handler 在终检通过后绑定，会话保留守护父账号绑定时不改写，
// 这两种情况这里都不绑定。
func (s *OpenAIGatewayService) bindOpenAIImageSizeSpilloverAccount(ctx context.Context, groupID *int64, sessionHash string, initialAccountID int64, selection *AccountSelectionResult) {
	if strings.TrimSpace(sessionHash) == "" || selection == nil || selection.Account == nil || selection.Account.ID <= 0 {
		return
	}
	if selection.ProfitGateActive() || preserveOpenAIGuardianParentBinding(ctx, sessionHash) {
		return
	}
	if initialAccountID > 0 {
		if current, err := s.GetStickySessionAccountID(ctx, groupID, sessionHash); err == nil && current == initialAccountID {
			return
		}
	}
	_ = s.BindStickySession(ctx, groupID, sessionHash, selection.Account.ID)
}

type OpenAIAccountSelectFunc func(ctx context.Context) (*AccountSelectionResult, OpenAIAccountScheduleDecision, error)

// selectOpenAIAccountByImageSizePasses 按尺寸档位约束选号，ctx 未记录生图尺寸时直接选号。
// 可识别档位的请求只选一轮，只放行允许该档位的账号。未传、auto 或无法识别的尺寸按偏好层级逐层选号：
// 先选不限档位的账号，再依次降级到允许 4K、2K、1K 的账号，跳过本轮未见到账号的层级。
// 较早轮次抢到槽位的结果优先；某轮只能排队时把该账号留作后备并继续尝试后续层级，
// 都抢不到槽位时返回最早的排队结果。返回的 LatencyMs 是各轮合计耗时。
func SelectOpenAIAccountByImageSizePasses(ctx context.Context, selectFn OpenAIAccountSelectFunc) (*AccountSelectionResult, OpenAIAccountScheduleDecision, error) {
	size, ok := openAIImageSizeRoutingFromContext(ctx)
	if !ok {
		return selectFn(ctx)
	}
	if tier, explicit := ClassifyImageBillingTier(size); explicit {
		return selectFn(context.WithValue(ctx, svc_contracts.OpenAIImageSizePassCtxKey{}, &svc_contracts.OpenAIImageSizePass{Tier: tier}))
	}
	start := time.Now()
	var (
		waiting         *AccountSelectionResult
		waitingDecision OpenAIAccountScheduleDecision
		lastDecision    OpenAIAccountScheduleDecision
		lastErr         error
	)
	queuedIDs := make(map[int64]struct{})
	finish := func(selection *AccountSelectionResult, decision OpenAIAccountScheduleDecision, err error) (*AccountSelectionResult, OpenAIAccountScheduleDecision, error) {
		decision.LatencyMs = time.Since(start).Milliseconds()
		return selection, decision, err
	}
	for rank := 0; rank < openAIImageSizePreferenceRanks; {
		pass := &svc_contracts.OpenAIImageSizePass{Rank: rank, QueuedIDs: queuedIDs}
		pass.NextRank.Store(openAIImageSizePreferenceRanks)
		selection, decision, err := selectFn(context.WithValue(ctx, svc_contracts.OpenAIImageSizePassCtxKey{}, pass))
		switch {
		case err == nil && selection != nil && selection.Account != nil:
			if selection.Acquired || selection.WaitPlan == nil {
				return finish(selection, decision, nil)
			}
			if waiting == nil {
				waiting, waitingDecision = selection, decision
			}
			queuedIDs[selection.Account.ID] = struct{}{}
		case err != nil && !errors.Is(err, ErrNoAvailableAccounts) && !errors.Is(err, ErrNoAvailableCompactAccounts):
			if waiting != nil {
				return finish(waiting, waitingDecision, nil)
			}
			return finish(selection, decision, err)
		default:
			lastDecision, lastErr = decision, err
		}
		rank = int(pass.NextRank.Load())
	}
	if waiting != nil {
		return finish(waiting, waitingDecision, nil)
	}
	return finish(nil, lastDecision, lastErr)
}

// OpenAIImageSizeTierUnsupported 报告分组内持久可调度、支持该模型且具备所需端点与生图能力的
// OpenAI 账号是否都不允许 size 所属档位，并返回该档位。查询绕过调度快照、忽略限流冷却等临时状态；
// 尺寸无法识别、分组内没有满足模型与能力的账号或查询失败时返回 false。
func (s *OpenAIGatewayService) OpenAIImageSizeTierUnsupported(
	ctx context.Context,
	groupID *int64,
	requestedModel string,
	size string,
	requiredCapability svc_contracts.OpenAIEndpointCapability,
	requiredImageCapability svc_contracts.OpenAIImagesCapability,
) (string, bool) {
	tier, ok := ClassifyImageBillingTier(size)
	if !ok || s == nil || s.InternalAccountRepo == nil {
		return "", false
	}
	requestedModel = strings.TrimSpace(requestedModel)
	queryGroupID := groupID
	includeGrouped := false
	if s.Cfg != nil && s.Cfg.RunMode == config.RunModeSimple {
		queryGroupID = nil
		includeGrouped = true
	}
	accounts, err := s.InternalAccountRepo.ListModelAvailabilityCandidates(ctx, queryGroupID, []string{svc_contracts.PlatformOpenAI}, includeGrouped)
	if err != nil {
		return "", false
	}
	hasModelSupport := false
	for i := range accounts {
		if requestedModel != "" && !accounts[i].IsModelSupported(requestedModel) {
			continue
		}
		if !accountSupportsOpenAICapabilities(&accounts[i], requiredCapability, requiredImageCapability) {
			continue
		}
		hasModelSupport = true
		if accounts[i].SupportsOpenAIImageSizeTier(tier) {
			return "", false
		}
	}
	return tier, hasModelSupport
}

// OpenAIImageSizeTierUnsupportedMessage 是分组缺少某尺寸档位账号时返回给客户端的错误信息。
func OpenAIImageSizeTierUnsupportedMessage(size string, tier string) string {
	return fmt.Sprintf("Image size %q (%s tier) is not supported by any account in this group", strings.TrimSpace(size), tier)
}

// OpenAIResponsesImageRequestSize 返回 Responses 请求生图工具声明的尺寸，工具未声明时取顶层 size。
func OpenAIResponsesImageRequestSize(body []byte) string {
	cfg, _ := ResolveOpenAIResponsesImageBillingConfigDetailedFromBody(body, "")
	return cfg.InputSize
}
