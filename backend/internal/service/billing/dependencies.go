package billing

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service/account"
	"github.com/Wei-Shaw/sub2api/internal/service/imagebilling"
	"github.com/Wei-Shaw/sub2api/internal/service/modelname"
	"github.com/Wei-Shaw/sub2api/internal/service/pricing"
)

type Group = account.Group
type ChannelModelPricing = account.ChannelModelPricing
type BillingMode = account.BillingMode
type PricingInterval = account.PricingInterval
type VideoPriceConfig = account.VideoPriceConfig
type ChannelService = account.ChannelService
type PricingService = pricing.PricingService

const (
	BillingModeToken            = account.BillingModeToken
	BillingModePerRequest       = account.BillingModePerRequest
	BillingModeImage            = account.BillingModeImage
	BillingModeVideo            = account.BillingModeVideo
	ImageBillingSize1K          = account.ImageBillingSize1K
	ImageBillingSize2K          = account.ImageBillingSize2K
	ImageBillingSize4K          = account.ImageBillingSize4K
	VideoBillingResolution480P  = account.VideoBillingResolution480P
	VideoBillingResolution720P  = account.VideoBillingResolution720P
	VideoBillingResolution1080P = account.VideoBillingResolution1080P
	OpenAIFastTierUltrafast     = "ultrafast"
)

func normalizeKnownOpenAICodexModel(m string) string {
	return modelname.NormalizeKnownOpenAICodexModel(m)
}
func isOpenAIGPT56Model(m string) bool     { return modelname.IsOpenAIGPT56Model(m) }
func isOpenAIGPT6AstraModel(m string) bool { return modelname.IsOpenAIGPT6AstraModel(m) }
func lastSegment(m string) string          { return modelname.LastSegment(m) }
func normalizeAntigravityClaudeTierAlias(m string) string {
	return pricing.NormalizeAntigravityClaudeTierAlias(m)
}
func NormalizeVideoBillingResolutionOrDefault(v string) string {
	return account.NormalizeVideoBillingResolutionOrDefault(v)
}
func LookupVideoModelPrice(v map[string]map[string]float64, m, r string) *float64 {
	return account.LookupVideoModelPrice(v, m, r)
}
func NormalizeImageBillingTierOrDefault(v string) string {
	return imagebilling.NormalizeImageBillingTierOrDefault(v)
}
func normalizeChannelPricingModelName(m string) string {
	return account.NormalizeChannelPricingModelName(m)
}
func FindMatchingInterval(iv []PricingInterval, n int) *PricingInterval {
	return account.FindMatchingInterval(iv, n)
}

func WithResolvedTargetPlatform(ctx context.Context, p string) context.Context {
	return account.WithResolvedTargetPlatform(ctx, p)
}
func loadChannelTimePricingLocation(n string) (*time.Location, error) {
	return account.LoadChannelTimePricingLocation(n)
}
func parseChannelTime(v string, end bool) (int, error) { return account.ParseChannelTime(v, end) }
func reasoningEffortMultipliersFromPricing(p *ChannelModelPricing) map[string]float64 {
	return account.ReasoningEffortMultipliersFromPricing(p)
}
