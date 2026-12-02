package orchestration

import (
	context "context"

	model "github.com/Wei-Shaw/sub2api/internal/model"
	logger "github.com/Wei-Shaw/sub2api/internal/pkg/logger"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// NewTLSFingerprintProfileService 创建 TLS 指纹模板服务
func NewTLSFingerprintProfileService(
	repo svc_contracts.TLSFingerprintProfileRepository,
	cache svc_contracts.TLSFingerprintProfileCache,
) *svc_contracts.TLSFingerprintProfileService {
	svc := &svc_contracts.TLSFingerprintProfileService{
		InternalRepo: repo,
		Cache:        cache,
		LocalCache:   make(map[int64]*model.TLSFingerprintProfile),
	}

	ctx := context.Background()
	if err := svc.ReloadFromDB(ctx); err != nil {
		logger.LegacyPrintf("service.tls_fp_profile", "[TLSFPProfileService] Failed to load profiles from DB on startup: %v", err)
		if fallbackErr := svc.RefreshLocalCache(ctx); fallbackErr != nil {
			logger.LegacyPrintf("service.tls_fp_profile", "[TLSFPProfileService] Failed to load profiles from cache fallback on startup: %v", fallbackErr)
		}
	}

	if cache != nil {
		cache.SubscribeUpdates(ctx, func() {
			if err := svc.RefreshLocalCache(context.Background()); err != nil {
				logger.LegacyPrintf("service.tls_fp_profile", "[TLSFPProfileService] Failed to refresh cache on notification: %v", err)
			}
		})
	}

	return svc
}
