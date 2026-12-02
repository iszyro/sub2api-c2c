package gateway

import (
	context "context"
	fmt "fmt"
	logger "github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gocache "github.com/patrickmn/go-cache"
	singleflight "golang.org/x/sync/singleflight"
	time "time"
)

type UserGroupRateResolver struct {
	repo         svc_contracts.UserGroupRateRepository
	Cache        *gocache.Cache      `json:"-" yaml:"-" xml:"-"`
	CacheTTL     time.Duration       `json:"-" yaml:"-" xml:"-"`
	Sf           *singleflight.Group `json:"-" yaml:"-" xml:"-"`
	LogComponent string              `json:"-" yaml:"-" xml:"-"`
}

func NewUserGroupRateResolver(repo svc_contracts.UserGroupRateRepository, cache *gocache.Cache, cacheTTL time.Duration, sf *singleflight.Group, logComponent string) *UserGroupRateResolver {
	if cacheTTL <= 0 {
		cacheTTL = svc_contracts.DefaultUserGroupRateCacheTTL
	}
	if cache == nil {
		cache = gocache.New(cacheTTL, time.Minute)
	}
	if logComponent == "" {
		logComponent = "service.gateway"
	}
	if sf == nil {
		sf = &singleflight.Group{}
	}

	return &UserGroupRateResolver{
		repo:         repo,
		Cache:        cache,
		CacheTTL:     cacheTTL,
		Sf:           sf,
		LogComponent: logComponent,
	}
}

func (r *UserGroupRateResolver) Resolve(ctx context.Context, userID, groupID int64, groupDefaultMultiplier float64) float64 {
	if r == nil || userID <= 0 || groupID <= 0 {
		return groupDefaultMultiplier
	}

	key := fmt.Sprintf("%d:%d", userID, groupID)
	if r.Cache != nil {
		if cached, ok := r.Cache.Get(key); ok {
			if multiplier, castOK := cached.(float64); castOK {
				svc_contracts.UserGroupRateCacheHitTotal.Add(1)
				return multiplier
			}
		}
	}
	if r.repo == nil {
		return groupDefaultMultiplier
	}
	svc_contracts.UserGroupRateCacheMissTotal.Add(1)

	value, err, shared := r.Sf.Do(key, func() (any, error) {
		if r.Cache != nil {
			if cached, ok := r.Cache.Get(key); ok {
				if multiplier, castOK := cached.(float64); castOK {
					svc_contracts.UserGroupRateCacheHitTotal.Add(1)
					return multiplier, nil
				}
			}
		}

		svc_contracts.UserGroupRateCacheLoadTotal.Add(1)
		userRate, repoErr := r.repo.GetByUserAndGroup(ctx, userID, groupID)
		if repoErr != nil {
			return nil, repoErr
		}

		multiplier := groupDefaultMultiplier
		if userRate != nil {
			multiplier = *userRate
		}
		if r.Cache != nil {
			r.Cache.Set(key, multiplier, r.CacheTTL)
		}
		return multiplier, nil
	})
	if shared {
		svc_contracts.UserGroupRateCacheSFSharedTotal.Add(1)
	}
	if err != nil {
		svc_contracts.UserGroupRateCacheFallbackTotal.Add(1)
		logger.LegacyPrintf(r.LogComponent, "get user group rate failed, fallback to group default: user=%d group=%d err=%v", userID, groupID, err)
		return groupDefaultMultiplier
	}

	multiplier, ok := value.(float64)
	if !ok {
		svc_contracts.UserGroupRateCacheFallbackTotal.Add(1)
		return groupDefaultMultiplier
	}
	return multiplier
}
