package contracts

import (
	context "context"

	slices "slices"

	atomic "sync/atomic"
)

const openAIImageSizeTierUnsupportedReason = "image_size_tier_unsupported"

type OpenAIImageSizePassCtxKey struct{}

type OpenAIImageSizeStickyAccountsCtxKey struct{}

func isOpenAIImageSizeStickyAccount(ctx context.Context, account *Account) bool {
	if ctx == nil || account == nil {
		return false
	}
	ids, _ := ctx.Value(OpenAIImageSizeStickyAccountsCtxKey{}).([]int64)
	return slices.Contains(ids, account.ID)
}

// openAIImageSizePass 是一轮选号的尺寸档位约束。
type OpenAIImageSizePass struct {
	// tier 非空时只放行允许该档位的账号（请求尺寸可识别）。
	Tier string `json:"-" yaml:"-" xml:"-"`
	// rank 在 tier 为空时生效：只放行档位偏好层级等于 rank 的账号，
	// 请求已粘在其上的账号（会话粘性、previous_response_id）不受约束。
	Rank int `json:"-" yaml:"-" xml:"-"`
	// queuedIDs 是较早轮次只能排队的账号，本轮不再选它们。
	QueuedIDs map[int64]struct{} `json:"-" yaml:"-" xml:"-"`
	// nextRank 是本轮排除过的后续层级中最小的一级；为 openAIImageSizePreferenceRanks 时后续各轮没有候选。
	NextRank atomic.Int32 `json:"-" yaml:"-" xml:"-"`
}

func (p *OpenAIImageSizePass) noteLaterRank(rank int) {
	for {
		current := p.NextRank.Load()
		if int32(rank) >= current || p.NextRank.CompareAndSwap(current, int32(rank)) {
			return
		}
	}
}

// openAIImageSizePreferenceRank 返回账号在未指定尺寸请求中的偏好层级：
// 不限档位为 0，允许 4K 为 1，允许 2K（不含 4K）为 2，仅 1K 为 3。
func openAIImageSizePreferenceRank(tiers []string) int {
	switch {
	case tiers == nil:
		return 0
	case slices.Contains(tiers, ImageBillingSize4K):
		return 1
	case slices.Contains(tiers, ImageBillingSize2K):
		return 2
	default:
		return 3
	}
}

// openAIImageSizeVetoReason 判定账号是否被当前选号轮次的尺寸档位约束排除。
func OpenAIImageSizeVetoReason(ctx context.Context, account *Account) (bool, string) {
	if ctx == nil || account == nil {
		return false, ""
	}
	pass, _ := ctx.Value(OpenAIImageSizePassCtxKey{}).(*OpenAIImageSizePass)
	if pass == nil {
		return false, ""
	}
	tiers := account.OpenAIImageSizeTiers()
	if pass.Tier != "" {
		if tiers == nil || slices.Contains(tiers, pass.Tier) {
			return false, ""
		}
		return true, openAIImageSizeTierUnsupportedReason
	}
	if _, queued := pass.QueuedIDs[account.ID]; queued {
		return true, openAIImageSizeTierUnsupportedReason
	}
	if isOpenAIImageSizeStickyAccount(ctx, account) {
		return false, ""
	}
	rank := openAIImageSizePreferenceRank(tiers)
	if rank == pass.Rank {
		return false, ""
	}
	if rank > pass.Rank {
		pass.noteLaterRank(rank)
	}
	return true, openAIImageSizeTierUnsupportedReason
}
