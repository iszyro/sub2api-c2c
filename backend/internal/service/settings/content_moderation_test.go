package settings_test

import (
	context "context"

	sync "sync"

	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	time "time"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_moderation "github.com/Wei-Shaw/sub2api/internal/service/moderation"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
)

type contentModerationTestSettingRepo struct {
	values map[string]string
}

func (r *contentModerationTestSettingRepo) Get(ctx context.Context, key string) (*svc_settings.Setting, error) {
	if value, ok := r.values[key]; ok {
		return &svc_settings.Setting{Key: key, Value: value}, nil
	}
	return nil, svc_contracts.ErrSettingNotFound
}

func (r *contentModerationTestSettingRepo) GetValue(ctx context.Context, key string) (string, error) {
	if value, ok := r.values[key]; ok {
		return value, nil
	}
	return "", svc_contracts.ErrSettingNotFound
}

func (r *contentModerationTestSettingRepo) Set(ctx context.Context, key, value string) error {
	if r.values == nil {
		r.values = map[string]string{}
	}
	r.values[key] = value
	return nil
}

func (r *contentModerationTestSettingRepo) GetMultiple(ctx context.Context, keys []string) (map[string]string, error) {
	out := map[string]string{}
	for _, key := range keys {
		if value, ok := r.values[key]; ok {
			out[key] = value
		}
	}
	return out, nil
}

func (r *contentModerationTestSettingRepo) SetMultiple(ctx context.Context, settings map[string]string) error {
	if r.values == nil {
		r.values = map[string]string{}
	}
	for key, value := range settings {
		r.values[key] = value
	}
	return nil
}

func (r *contentModerationTestSettingRepo) GetAll(ctx context.Context) (map[string]string, error) {
	out := make(map[string]string, len(r.values))
	for key, value := range r.values {
		out[key] = value
	}
	return out, nil
}

func (r *contentModerationTestSettingRepo) Delete(ctx context.Context, key string) error {
	delete(r.values, key)
	return nil
}

type contentModerationTestRepo struct {
	mu   sync.Mutex
	logs []svc_moderation.ContentModerationLog
}

func (r *contentModerationTestRepo) CreateLog(ctx context.Context, log *svc_moderation.ContentModerationLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if log != nil {
		r.logs = append(r.logs, *log)
	}
	return nil
}

func (r *contentModerationTestRepo) ListLogs(ctx context.Context, filter svc_moderation.ContentModerationLogFilter) ([]svc_moderation.ContentModerationLog, *pagination.PaginationResult, error) {
	return nil, nil, nil
}

func (r *contentModerationTestRepo) CountFlaggedByUserSince(ctx context.Context, userID int64, since time.Time, excludeCyberPolicy bool) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for _, log := range r.logs {
		if log.UserID == nil || *log.UserID != userID || !log.Flagged || log.Action == svc_moderation.ContentModerationActionHashBlock {
			continue
		}
		if excludeCyberPolicy && log.Action == svc_moderation.ContentModerationActionCyberPolicy {
			continue
		}
		if log.CreatedAt.IsZero() || log.CreatedAt.Before(since) {
			continue
		}
		count++
	}
	return count, nil
}

func (r *contentModerationTestRepo) CleanupExpiredLogs(ctx context.Context, hitBefore time.Time, nonHitBefore time.Time) (*svc_moderation.ContentModerationCleanupResult, error) {
	return &svc_moderation.ContentModerationCleanupResult{}, nil
}

func (r *contentModerationTestRepo) UpdateLogEmailSent(ctx context.Context, id int64, sent bool) error {
	return nil
}

func (r *contentModerationTestRepo) snapshotLogs() []svc_moderation.ContentModerationLog {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]svc_moderation.ContentModerationLog, len(r.logs))
	copy(out, r.logs)
	return out
}
