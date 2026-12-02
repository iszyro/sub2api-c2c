package identity

import (
	"context"
	contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	"math"
	"strings"
)

func (s *ResourceService) SetGroupRepository(groups contracts.GroupRepository) { s.groups = groups }
func (s *ResourceService) ListGroups(ctx context.Context, userID int64) ([]contracts.Group, error) {
	if s.groups == nil {
		return nil, contracts.ErrResourceUnavailable
	}
	var groups []contracts.Group
	var err error
	if repo, ok := s.groups.(interface {
		ListOwnedGroups(context.Context, int64) ([]contracts.Group, error)
	}); ok {
		groups, err = repo.ListOwnedGroups(ctx, userID)
	} else {
		groups, err = s.groups.ListActive(ctx)
	}
	if err != nil {
		return nil, err
	}
	out := make([]contracts.Group, 0)
	for _, g := range groups {
		if g.OwnerUserID != nil && *g.OwnerUserID == userID {
			out = append(out, g)
		}
	}
	return out, nil
}
func (s *ResourceService) CreateGroup(ctx context.Context, userID int64, name, platform string, rates ...float64) (*contracts.Group, error) {
	name = strings.TrimSpace(name)
	if s.groups == nil || userID <= 0 || name == "" || len([]rune(name)) > 100 {
		return nil, contracts.ErrResourceInvalid
	}
	valid := false
	for _, p := range ResourcePlatforms() {
		if p.ID == platform {
			valid = true
			break
		}
	}
	if !valid {
		return nil, contracts.ErrResourceInvalid
	}
	rate := 0.0
	if len(rates) > 0 {
		rate = rates[0]
	}
	if !validOwnedGroupRate(rate) {
		return nil, contracts.ErrResourceInvalid
	}
	zero := 0.0
	g := &contracts.Group{OwnerUserID: &userID, Name: name, Platform: platform, RateMultiplier: rate, IsExclusive: true, Status: contracts.StatusActive, SubscriptionType: "standard", AllowMessagesDispatch: true, AllowImageGeneration: true, ImageRateIndependent: true, ImageRateMultiplier: 0, VideoRateIndependent: true, VideoRateMultiplier: 0, DefaultValidityDays: 30, ImagePrice1K: &zero, ImagePrice2K: &zero, ImagePrice4K: &zero, VideoPrice480P: &zero, VideoPrice720P: &zero, VideoPrice1080P: &zero, WebSearchPricePerCall: &zero, SearchPricePer1k: &zero, AudioRealtimePricePerMin: &zero, AudioTTSPricePerMillionChars: &zero, AudioSTTPricePerHour: &zero}
	if err := s.groups.Create(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}
func (s *ResourceService) ownedGroup(ctx context.Context, userID, groupID int64, platform string) (*contracts.Group, error) {
	if s.groups == nil {
		return nil, contracts.ErrResourceUnavailable
	}
	g, err := s.groups.GetByID(ctx, groupID)
	if err != nil || g == nil || g.OwnerUserID == nil || *g.OwnerUserID != userID || g.Platform != platform || g.Status != contracts.StatusActive {
		return nil, contracts.ErrResourceNotFound
	}
	return g, nil
}
func (s *ResourceService) resolveGroup(ctx context.Context, userID int64, groupID *int64, platform string) (*contracts.Group, error) {
	if groupID != nil {
		return s.ownedGroup(ctx, userID, *groupID, platform)
	}
	groups, err := s.ListGroups(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range groups {
		if groups[i].Platform == platform && groups[i].Status == contracts.StatusActive {
			return &groups[i], nil
		}
	}
	return s.CreateGroup(ctx, userID, "My "+platform, platform)
}
func (s *ResourceService) AssignGroup(ctx context.Context, userID, accountID, groupID int64) error {
	a, err := s.Get(ctx, userID, accountID)
	if err != nil {
		return err
	}
	if _, err = s.ownedGroup(ctx, userID, groupID, a.Platform); err != nil {
		return err
	}
	repo, ok := s.owned.(interface {
		AssignOwnedResourceGroup(context.Context, int64, int64, int64) error
	})
	if !ok {
		return contracts.ErrResourceUnavailable
	}
	return repo.AssignOwnedResourceGroup(ctx, userID, accountID, groupID)
}

func (s *ResourceService) ValidateGroup(ctx context.Context, userID, groupID int64, platform string) error {
	_, err := s.ownedGroup(ctx, userID, groupID, platform)
	return err
}

func (s *ResourceService) GroupCounts(ctx context.Context, userID int64) (map[int64]contracts.ResourceGroupCounts, error) {
	if repo, ok := s.groups.(interface {
		GetOwnedGroupCounts(context.Context, int64) (map[int64]contracts.ResourceGroupCounts, error)
	}); ok {
		return repo.GetOwnedGroupCounts(ctx, userID)
	}
	return map[int64]contracts.ResourceGroupCounts{}, nil
}
func validOwnedGroupRate(rate float64) bool {
	return !math.IsNaN(rate) && !math.IsInf(rate, 0) && rate >= 0
}
func (s *ResourceService) SetGroupAuthCacheInvalidator(invalidator contracts.APIKeyAuthCacheInvalidator) {
	s.groupAuthCacheInvalidator = invalidator
}
func (s *ResourceService) RenameGroup(ctx context.Context, userID, groupID int64, name string) (*contracts.Group, error) {
	return s.UpdateGroup(ctx, userID, groupID, name, nil)
}
func (s *ResourceService) UpdateGroup(ctx context.Context, userID, groupID int64, name string, rate *float64) (*contracts.Group, error) {
	if rate != nil && !validOwnedGroupRate(*rate) {
		return nil, contracts.ErrResourceInvalid
	}
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 100 {
		return nil, contracts.ErrResourceInvalid
	}
	if s.groups == nil {
		return nil, contracts.ErrResourceUnavailable
	}
	group, err := s.groups.GetByID(ctx, groupID)
	if err != nil || group == nil || group.OwnerUserID == nil || *group.OwnerUserID != userID {
		return nil, contracts.ErrResourceNotFound
	}
	var updated *contracts.Group
	if repo, ok := s.groups.(interface {
		UpdateOwnedGroup(context.Context, int64, int64, string, *float64) (*contracts.Group, error)
	}); ok {
		updated, err = repo.UpdateOwnedGroup(ctx, userID, groupID, name, rate)
	} else {
		group.Name = name
		if rate != nil {
			group.RateMultiplier = *rate
		}
		err = s.groups.Update(ctx, group)
		updated = group
	}
	if err != nil {
		return nil, err
	}
	if s.groupAuthCacheInvalidator != nil {
		s.groupAuthCacheInvalidator.InvalidateAuthCacheByGroupID(ctx, groupID)
	}
	return updated, nil
}

func (s *ResourceService) DeleteGroup(ctx context.Context, userID, groupID int64) error {
	if s.groups == nil {
		return contracts.ErrResourceUnavailable
	}
	group, err := s.groups.GetByID(ctx, groupID)
	if err != nil || group == nil || group.OwnerUserID == nil || *group.OwnerUserID != userID {
		return contracts.ErrResourceNotFound
	}
	repo, ok := s.groups.(interface {
		DeleteOwnedGroupIfUnused(context.Context, int64, int64) error
	})
	if !ok {
		return contracts.ErrResourceUnavailable
	}
	return repo.DeleteOwnedGroupIfUnused(ctx, userID, groupID)
}
