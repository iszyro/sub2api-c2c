package settings

import (
	context "context"
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	slog "log/slog"
	strconv "strconv"
	strings "strings"
	time "time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// NormalizeRegistrationEmailBlacklist 校验并归一管理员提交的名单：按归一后的地址去重并保持
// 原有顺序；任一项格式不合法或超过条数上限都整体拒绝。
func NormalizeRegistrationEmailBlacklist(raw []string) ([]string, error) {
	out := make([]string, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	var invalid []string
	for _, item := range raw {
		if strings.TrimSpace(item) == "" {
			continue
		}
		email, ok := svc_contracts.NormalizeRegistrationEmailBlacklistEntry(item)
		if !ok {
			invalid = append(invalid, strings.TrimSpace(item))
			continue
		}
		if _, dup := seen[email]; dup {
			continue
		}
		seen[email] = struct{}{}
		out = append(out, email)
	}
	if len(invalid) > 0 {
		sample := invalid
		if len(sample) > svc_contracts.RegistrationEmailBlacklistErrorSample {
			sample = sample[:svc_contracts.RegistrationEmailBlacklistErrorSample]
		}
		return nil, infraerrors.BadRequest(
			"EMAIL_BLACKLIST_INVALID_ENTRY",
			fmt.Sprintf("invalid email address (%d): %s", len(invalid), strings.Join(sample, ", ")),
		).WithMetadata(map[string]string{
			"invalid_count":   strconv.Itoa(len(invalid)),
			"invalid_entries": strings.Join(sample, ","),
		})
	}
	if len(out) > svc_contracts.MaxRegistrationEmailBlacklistSize {
		return nil, infraerrors.BadRequest(
			"EMAIL_BLACKLIST_TOO_LARGE",
			fmt.Sprintf("email blacklist cannot exceed %d entries", svc_contracts.MaxRegistrationEmailBlacklistSize),
		).WithMetadata(map[string]string{
			"max": strconv.Itoa(svc_contracts.MaxRegistrationEmailBlacklistSize),
		})
	}
	return out, nil
}

// ParseRegistrationEmailBlacklist 解析已持久化的 JSON 名单；非法项被跳过，不影响其余项生效。
func ParseRegistrationEmailBlacklist(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}
	var items []string
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return []string{}
	}
	out := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		email, ok := svc_contracts.NormalizeRegistrationEmailBlacklistEntry(item)
		if !ok {
			continue
		}
		if _, dup := seen[email]; dup {
			continue
		}
		seen[email] = struct{}{}
		out = append(out, email)
	}
	return out
}

const (
	registrationEmailBlacklistCacheTTL  = 60 * time.Second
	RegistrationEmailBlacklistErrorTTL  = 5 * time.Second
	registrationEmailBlacklistDBTimeout = 5 * time.Second
)

// registrationEmailBlacklistIndex 是精确黑名单的进程内缓存条目：只保留收件箱身份集合，
// 不保留原始 JSON。
type RegistrationEmailBlacklistIndex struct {
	Identities        map[string]struct{} `json:"-" yaml:"-" xml:"-"`
	InternalExpiresAt int64               `json:"-" yaml:"-" xml:"-"` // unix nano
}

func (idx *RegistrationEmailBlacklistIndex) contains(email string) bool {
	if idx == nil || len(idx.Identities) == 0 {
		return false
	}
	if _, _, ok := svc_contracts.SplitEmailForPolicy(email); !ok {
		return false
	}
	_, hit := idx.Identities[svc_contracts.NormalizeEmailForAliasDedup(email)]
	return hit
}

func (s *SettingService) storeRegistrationEmailBlacklistIndex(identities map[string]struct{}, ttl time.Duration) *RegistrationEmailBlacklistIndex {
	idx := &RegistrationEmailBlacklistIndex{
		Identities:        identities,
		InternalExpiresAt: time.Now().Add(ttl).UnixNano(),
	}
	s.RegistrationEmailBlacklistCache.Store(idx)
	return idx
}

// registrationEmailBlacklistIndexCached 返回精确黑名单索引（进程内缓存，60s TTL）。
// 公开的注册与发码接口每次请求都会调用，名单最多两万项，不能每次都从 DB 读出整份 JSON。
// DB 读取失败时沿用最近一次已知名单（没有则视为空名单），并以短 TTL 快速重试。
func (s *SettingService) registrationEmailBlacklistIndexCached(ctx context.Context) *RegistrationEmailBlacklistIndex {
	if cached, ok := s.RegistrationEmailBlacklistCache.Load().(*RegistrationEmailBlacklistIndex); ok && cached != nil {
		if time.Now().UnixNano() < cached.InternalExpiresAt {
			return cached
		}
	}
	result, _, _ := s.registrationEmailBlacklistSF.Do("registration_email_blacklist", func() (any, error) {
		s.registrationEmailBlacklistMu.Lock()
		defer s.registrationEmailBlacklistMu.Unlock()
		prior, _ := s.RegistrationEmailBlacklistCache.Load().(*RegistrationEmailBlacklistIndex)
		if prior != nil && time.Now().UnixNano() < prior.InternalExpiresAt {
			return prior, nil
		}
		// 独立 context：断开请求取消链，避免客户端断连污染缓存
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), registrationEmailBlacklistDBTimeout)
		defer cancel()

		raw, err := s.SettingRepo.GetValue(dbCtx, svc_contracts.SettingKeyRegistrationEmailBlacklist)
		switch {
		case err == nil:
			return s.storeRegistrationEmailBlacklistIndex(
				svc_contracts.RegistrationEmailBlacklistIdentities(ParseRegistrationEmailBlacklist(raw)),
				registrationEmailBlacklistCacheTTL,
			), nil
		case errors.Is(err, svc_contracts.ErrSettingNotFound):
			return s.storeRegistrationEmailBlacklistIndex(map[string]struct{}{}, registrationEmailBlacklistCacheTTL), nil
		default:
			slog.Warn("failed to get registration email blacklist", "error", err)
			fallback := map[string]struct{}{}
			if prior != nil {
				fallback = prior.Identities
			}
			return s.storeRegistrationEmailBlacklistIndex(fallback, RegistrationEmailBlacklistErrorTTL), nil
		}
	})
	idx, _ := result.(*RegistrationEmailBlacklistIndex)
	return idx
}

// GetRegistrationEmailBlacklist 返回已保存的精确邮箱黑名单。
func (s *SettingService) GetRegistrationEmailBlacklist(ctx context.Context) ([]string, error) {
	raw, err := s.SettingRepo.GetValue(ctx, svc_contracts.SettingKeyRegistrationEmailBlacklist)
	if err != nil {
		if errors.Is(err, svc_contracts.ErrSettingNotFound) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("get registration email blacklist: %w", err)
	}
	return ParseRegistrationEmailBlacklist(raw), nil
}

// SetRegistrationEmailBlacklist 整体替换精确邮箱黑名单，返回保存后的名单与相对旧名单新增的项。
func (s *SettingService) SetRegistrationEmailBlacklist(ctx context.Context, emails []string) (saved []string, added []string, err error) {
	normalized, err := NormalizeRegistrationEmailBlacklist(emails)
	if err != nil {
		return nil, nil, err
	}
	previous, err := s.GetRegistrationEmailBlacklist(ctx)
	if err != nil {
		return nil, nil, err
	}
	previousSet := make(map[string]struct{}, len(previous))
	for _, email := range previous {
		previousSet[email] = struct{}{}
	}
	added = make([]string, 0)
	for _, email := range normalized {
		if _, existed := previousSet[email]; !existed {
			added = append(added, email)
		}
	}

	data, err := json.Marshal(normalized)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal registration email blacklist: %w", err)
	}
	if err := s.SettingRepo.Set(ctx, svc_contracts.SettingKeyRegistrationEmailBlacklist, string(data)); err != nil {
		return nil, nil, fmt.Errorf("save registration email blacklist: %w", err)
	}
	identities := svc_contracts.RegistrationEmailBlacklistIdentities(normalized)
	s.registrationEmailBlacklistMu.Lock()
	s.storeRegistrationEmailBlacklistIndex(identities, registrationEmailBlacklistCacheTTL)
	s.registrationEmailBlacklistMu.Unlock()
	return normalized, added, nil
}

// IsRegistrationEmailBlacklisted 判断邮箱（含同一收件箱的别名变体）是否在精确黑名单中。
// 名单在本实例保存后立即生效，其它实例最迟在缓存 TTL 后生效；从未读到名单时不拦截。
func (s *SettingService) IsRegistrationEmailBlacklisted(ctx context.Context, email string) bool {
	if s == nil || s.SettingRepo == nil {
		return false
	}
	return s.registrationEmailBlacklistIndexCached(ctx).contains(email)
}
