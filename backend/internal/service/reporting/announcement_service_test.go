package reporting_test

import (
	context "context"
	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

type announcementRepoStub struct {
	item *svc_reporting.Announcement
}

func (s *announcementRepoStub) Create(_ context.Context, a *svc_reporting.Announcement) error {
	s.item = a
	return nil
}

func (s *announcementRepoStub) GetByID(_ context.Context, _ int64) (*svc_reporting.Announcement, error) {
	if s.item == nil {
		return nil, svc_reporting.ErrAnnouncementNotFound
	}
	return s.item, nil
}

func (s *announcementRepoStub) Update(_ context.Context, a *svc_reporting.Announcement) error {
	s.item = a
	return nil
}

func (*announcementRepoStub) Delete(context.Context, int64) error {
	return nil
}

func (*announcementRepoStub) List(context.Context, pagination.PaginationParams, svc_reporting.AnnouncementListFilters) ([]svc_reporting.Announcement, *pagination.PaginationResult, error) {
	return nil, nil, nil
}

func (*announcementRepoStub) ListActive(context.Context, time.Time) ([]svc_reporting.Announcement, error) {
	return nil, nil
}

func TestAnnouncementServiceCreateRejectsEqualStartEndTimes(t *testing.T) {
	repo := &announcementRepoStub{}
	svc := svc_reporting.NewAnnouncementService(repo, nil, nil, nil)
	now := time.Unix(1776790020, 0)

	_, err := svc.Create(context.Background(), &svc_reporting.CreateAnnouncementInput{
		Title:      "公告",
		Content:    "内容",
		Status:     svc_reporting.AnnouncementStatusActive,
		NotifyMode: svc_reporting.AnnouncementNotifyModePopup,
		StartsAt:   &now,
		EndsAt:     &now,
	})
	require.ErrorIs(t, err, svc_reporting.ErrAnnouncementInvalidSchedule)
}

func TestAnnouncementServiceUpdateRejectsEqualStartEndTimes(t *testing.T) {
	repo := &announcementRepoStub{
		item: &svc_reporting.Announcement{
			ID:         1,
			Title:      "公告",
			Content:    "内容",
			Status:     svc_reporting.AnnouncementStatusActive,
			NotifyMode: svc_reporting.AnnouncementNotifyModePopup,
		},
	}
	svc := svc_reporting.NewAnnouncementService(repo, nil, nil, nil)
	now := time.Unix(1776790020, 0)
	startsAt := &now
	endsAt := &now

	_, err := svc.Update(context.Background(), 1, &svc_reporting.UpdateAnnouncementInput{
		StartsAt: &startsAt,
		EndsAt:   &endsAt,
	})
	require.ErrorIs(t, err, svc_reporting.ErrAnnouncementInvalidSchedule)
}
