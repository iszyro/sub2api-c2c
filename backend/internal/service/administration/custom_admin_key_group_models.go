package administration

import (
	context "context"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	strings "strings"
)

// ScopedAdminUpdateGroupModels 仅更新模型白名单；仓储在锁内重新验证分组和平台。
func (s *AdminServiceImpl) ScopedAdminUpdateGroupModels(ctx context.Context, id int64, cfg svc_contracts.GroupModelAllowlist) (*svc_contracts.Group, error) {
	if err := s.ValidateSimpleModeGroupOperation(AdminGroupOperationCompositeRoute); err != nil {
		return nil, err
	}
	if len(cfg.Models) > 1024 {
		return nil, infraerrors.BadRequest("SCOPED_GROUP_MODELS_INVALID", "模型数量超过限制")
	}
	for _, model := range cfg.Models {
		if strings.TrimSpace(model) == "" || len(model) > 512 {
			return nil, infraerrors.BadRequest("SCOPED_GROUP_MODELS_INVALID", "模型 ID 格式无效")
		}
	}
	repo, ok := s.InternalGroupRepo.(interface {
		ScopedAdminUpdateGroupModels(context.Context, int64, svc_contracts.GroupModelAllowlist) (*svc_contracts.Group, error)
	})
	if !ok {
		return nil, infraerrors.ServiceUnavailable("SCOPED_GROUP_MODELS_UNAVAILABLE", "受限分组模型服务不可用")
	}
	normalized, err := NormalizeGroupModelAllowlist(cfg)
	if err != nil {
		return nil, err
	}
	updated, err := repo.ScopedAdminUpdateGroupModels(ctx, id, normalized)
	if err != nil {
		return nil, err
	}
	// 仓储返回时事务已提交，避免回滚后缓存已提前失效。
	if s.AuthCacheInvalidator != nil {
		s.AuthCacheInvalidator.InvalidateAuthCacheByGroupID(ctx, id)
	}
	return updated, nil
}

func (s *AdminServiceImpl) ScopedAdminListGroupModels(ctx context.Context, params pagination.PaginationParams, all bool, platform, status, search string) ([]svc_contracts.Group, int64, error) {
	if err := s.ValidateSimpleModeGroupOperation(AdminGroupOperationCompositeRoute); err != nil {
		return nil, 0, err
	}
	repo, ok := s.InternalGroupRepo.(interface {
		ScopedAdminListGroupModels(context.Context, pagination.PaginationParams, bool, string, string, string) ([]svc_contracts.Group, int64, error)
	})
	if !ok {
		return nil, 0, infraerrors.ServiceUnavailable("SCOPED_GROUP_MODELS_UNAVAILABLE", "受限分组模型服务不可用")
	}
	return repo.ScopedAdminListGroupModels(ctx, params, all, platform, status, search)
}
