package billing

import (
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service/account"
	"github.com/Wei-Shaw/sub2api/internal/service/pricing"
)

type Channel = account.Channel
type ChannelRepository = account.ChannelRepository
type GroupRepository = account.GroupRepository
type APIKeyAuthCacheInvalidator = account.APIKeyAuthCacheInvalidator
type ChannelCachePubSub = account.ChannelCachePubSub
type ChannelTimePricing = account.ChannelTimePricing
type ChannelTimePricingPeriod = account.ChannelTimePricingPeriod
type LiteLLMModelPricing = pricing.LiteLLMModelPricing

const (
	StatusActive      = domain.StatusActive
	PlatformAnthropic = domain.PlatformAnthropic
	PlatformOpenAI    = domain.PlatformOpenAI
	PlatformGrok      = domain.PlatformGrok
	PlatformGemini    = domain.PlatformGemini
	PlatformComposite = domain.PlatformComposite
	PlatformDeepseek  = domain.PlatformDeepseek
)

var ErrChannelNotFound = account.ErrChannelNotFound

func NewChannelService(r ChannelRepository, g GroupRepository, a APIKeyAuthCacheInvalidator, p *PricingService, c ChannelCachePubSub) *ChannelService {
	return account.NewChannelService(r, g, a, p, c)
}
func testPtrFloat64(v float64) *float64 { return &v }
func testPtrInt(v int) *int             { return &v }

func intPtr(v int) *int                    { return &v }
func boolPtr(v bool) *bool                 { return &v }
func pricingMultiplier(v float64) *float64 { return &v }
func validateChannelTimePricing(p *ChannelTimePricing) error {
	return account.ValidateChannelTimePricing(p)
}

var NewPricingService = pricing.NewPricingService
