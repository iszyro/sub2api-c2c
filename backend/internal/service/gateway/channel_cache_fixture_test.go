package gateway_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	sort "sort"
	testing "testing"
	time "time"
)

type channelModelKey struct {
	groupID  int64
	platform string // 平台标识
	model    string // lowercase
}

type channelGroupPlatformKey struct {
	groupID  int64
	platform string
}

type wildcardPricingEntry struct {
	prefix  string
	pricing *svc_contracts.ChannelModelPricing
}

type wildcardMappingEntry struct {
	prefix string
	target string
}

type channelCache struct {
	// 热路径查找
	pricingByGroupModel     map[channelModelKey]*svc_contracts.ChannelModelPricing // (groupID, platform, model) → 定价
	wildcardByGroupPlatform map[channelGroupPlatformKey][]*wildcardPricingEntry    // (groupID, platform) → 通配符定价（按配置顺序，先匹配先使用）
	mappingByGroupModel     map[channelModelKey]string                             // (groupID, platform, model) → 映射目标
	wildcardMappingByGP     map[channelGroupPlatformKey][]*wildcardMappingEntry    // (groupID, platform) → 通配符映射（按配置顺序，先匹配先使用）
	channelByGroupID        map[int64]*svc_gateway.Channel                         // groupID → 渠道
	groupPlatform           map[int64]string                                       // groupID → platform

	// 冷路径（CRUD 操作）
	byID     map[int64]*svc_gateway.Channel
	loadedAt time.Time
}

// newEmptyChannelCache 创建空的渠道缓存（所有 map 已初始化）
func newEmptyChannelCache() *channelCache {
	return &channelCache{
		pricingByGroupModel:     make(map[channelModelKey]*svc_contracts.ChannelModelPricing),
		wildcardByGroupPlatform: make(map[channelGroupPlatformKey][]*wildcardPricingEntry),
		mappingByGroupModel:     make(map[channelModelKey]string),
		wildcardMappingByGP:     make(map[channelGroupPlatformKey][]*wildcardMappingEntry),
		channelByGroupID:        make(map[int64]*svc_gateway.Channel),
		groupPlatform:           make(map[int64]string),
		byID:                    make(map[int64]*svc_gateway.Channel),
	}
}

// The old cache literals remain data fixtures. The actual cache is now built
// through the production repository/constructor path instead of private fields.
type channelFixtureRepository struct {
	svc_contracts.ChannelRepository
	channels  []svc_gateway.Channel
	platforms map[int64]string
}

func (r *channelFixtureRepository) ListAll(context.Context) ([]svc_gateway.Channel, error) {
	return r.channels, nil
}

func (r *channelFixtureRepository) GetGroupPlatforms(context.Context, []int64) (map[int64]string, error) {
	return r.platforms, nil
}

func populateChannelCache(channels []svc_gateway.Channel, platforms map[int64]string) *channelCache {
	c := newEmptyChannelCache()
	c.groupPlatform = platforms
	for i := range channels {
		ch := &channels[i]
		c.byID[ch.ID] = ch
		for _, id := range ch.GroupIDs {
			c.channelByGroupID[id] = ch
		}
	}
	return c
}

func seedChannelService(previous *svc_contracts.ChannelService, c *channelCache) *svc_contracts.ChannelService {
	var groups svc_contracts.GroupRepository
	if previous != nil {
		groups = previous.GroupRepository()
	}
	var ids []int64
	for id := range c.channelByGroupID {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	channels := make([]svc_gateway.Channel, 0, len(ids))
	seenIDs := map[int64]bool{}
	for _, id := range ids {
		base := c.channelByGroupID[id]
		if base == nil {
			continue
		}
		ch := *base.Clone()
		ch.GroupIDs = []int64{id}
		seenIDs[ch.ID] = true
		var keys []channelModelKey
		for key := range c.pricingByGroupModel {
			if key.groupID == id {
				keys = append(keys, key)
			}
		}
		sort.Slice(keys, func(i, j int) bool {
			if keys[i].platform == keys[j].platform {
				return keys[i].model < keys[j].model
			}
			return keys[i].platform < keys[j].platform
		})
		for _, key := range keys {
			p := c.pricingByGroupModel[key]
			if p == nil {
				continue
			}
			copy := p.Clone()
			copy.Platform = key.platform
			copy.Models = []string{key.model}
			ch.ModelPricing = append(ch.ModelPricing, copy)
		}
		for key, entries := range c.wildcardByGroupPlatform {
			if key.groupID != id {
				continue
			}
			for _, entry := range entries {
				if entry == nil || entry.pricing == nil {
					continue
				}
				copy := entry.pricing.Clone()
				copy.Platform = key.platform
				copy.Models = []string{entry.prefix + "*"}
				ch.ModelPricing = append(ch.ModelPricing, copy)
			}
		}
		for key, target := range c.mappingByGroupModel {
			if key.groupID != id {
				continue
			}
			if ch.ModelMapping == nil {
				ch.ModelMapping = map[string]map[string]string{}
			}
			if ch.ModelMapping[key.platform] == nil {
				ch.ModelMapping[key.platform] = map[string]string{}
			}
			ch.ModelMapping[key.platform][key.model] = target
		}
		for key, entries := range c.wildcardMappingByGP {
			if key.groupID != id {
				continue
			}
			if ch.ModelMapping == nil {
				ch.ModelMapping = map[string]map[string]string{}
			}
			if ch.ModelMapping[key.platform] == nil {
				ch.ModelMapping[key.platform] = map[string]string{}
			}
			for _, entry := range entries {
				if entry != nil {
					ch.ModelMapping[key.platform][entry.prefix+"*"] = entry.target
				}
			}
		}
		channels = append(channels, ch)
	}
	for id, ch := range c.byID {
		if ch != nil && !seenIDs[id] {
			channels = append(channels, *ch.Clone())
		}
	}
	return svc_orchestration.NewChannelService(&channelFixtureRepository{channels: channels, platforms: c.groupPlatform}, groups, nil, nil, nil)
}

func repriceChannelService(t *testing.T, s *svc_contracts.ChannelService, gid int64, model string, pricing *svc_contracts.ChannelModelPricing) *svc_contracts.ChannelService {
	t.Helper()
	ch, err := s.GetChannelForGroup(context.Background(), gid)
	require.NoError(t, err)
	require.NotNil(t, ch)
	ch = ch.Clone()
	p := pricing.Clone()
	p.Models = []string{model}
	ch.GroupIDs = []int64{gid}
	ch.ModelPricing = []svc_contracts.ChannelModelPricing{p}
	return svc_orchestration.NewChannelService(&channelFixtureRepository{channels: []svc_gateway.Channel{*ch}, platforms: map[int64]string{gid: p.Platform}}, s.GroupRepository(), nil, nil, nil)
}
