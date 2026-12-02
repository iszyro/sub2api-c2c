package administration

import (
	context "context"
	fmt "fmt"
	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	strings "strings"
)

// ListProxyOptions 为受限管理密钥提供有界的代理候选。
func (s *AdminServiceImpl) ListProxyOptions(ctx context.Context, page, pageSize int, search string) ([]svc_contracts.Proxy, int64, error) {
	repo, ok := s.ProxyRepo.(interface {
		ListOptions(context.Context, pagination.PaginationParams, string) ([]svc_contracts.Proxy, *pagination.PaginationResult, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("代理分页查询不可用")
	}
	proxies, result, err := repo.ListOptions(ctx, pagination.PaginationParams{Page: page, PageSize: pageSize}, strings.TrimSpace(search))
	if err != nil {
		return nil, 0, err
	}
	return proxies, result.Total, nil
}

// SampleProxyOptions 为不支持分页的受限客户端提供全池随机候选。
func (s *AdminServiceImpl) SampleProxyOptions(ctx context.Context, search string) ([]svc_contracts.Proxy, int64, error) {
	repo, ok := s.ProxyRepo.(interface {
		SampleOptions(context.Context, string) ([]svc_contracts.Proxy, int64, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("随机代理候选查询不可用")
	}
	return repo.SampleOptions(ctx, strings.TrimSpace(search))
}
