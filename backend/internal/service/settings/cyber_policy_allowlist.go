package settings

import (
	context "context"
)

func (s *SettingService) IsCyberPolicyUserAllowlisted(ctx context.Context, userID int64) bool {
	if s == nil || s.SettingRepo == nil || userID <= 0 {
		return false
	}
	s.GetCyberSessionBlockRuntime(ctx)
	if cached, ok := s.CyberSessionBlockRuntimeCache.Load().(*CachedCyberSessionBlockRuntime); ok && cached != nil {
		_, allowed := cached.allowlistedUsers[userID]
		return allowed
	}
	return false
}
