package orchestration

import (
	domain "github.com/Wei-Shaw/sub2api/internal/domain"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// DomainGroupModelAllowlist 把 service 白名单转换为 ent 持久化使用的 domain 类型。
func DomainGroupModelAllowlist(cfg svc_contracts.GroupModelAllowlist) domain.GroupModelAllowlist {
	return domain.GroupModelAllowlist{Enabled: cfg.Enabled, Models: cfg.Models}
}

// GroupModelAllowlistFromDomain 把 ent 读出的 domain 白名单转换为 service 类型。
func GroupModelAllowlistFromDomain(cfg domain.GroupModelAllowlist) svc_contracts.GroupModelAllowlist {
	return svc_contracts.GroupModelAllowlist{Enabled: cfg.Enabled, Models: cfg.Models}
}
