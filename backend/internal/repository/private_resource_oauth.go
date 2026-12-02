package repository

import (
	"context"
	"database/sql"
	"errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"time"
)

func (r *accountRepository) SaveResourceOAuthSession(ctx context.Context, id string, userID int64, platform, payload string, expires time.Time) error {
	if _, err := r.sql.ExecContext(ctx, "DELETE FROM private_resource_oauth_sessions WHERE expires_at <= NOW()"); err != nil {
		return err
	}
	_, err := r.sql.ExecContext(ctx, "INSERT INTO private_resource_oauth_sessions (id, user_id, platform, payload, expires_at) VALUES ($1,$2,$3,$4,$5)", id, userID, platform, payload, expires)
	return err
}

func (r *accountRepository) ClaimResourceOAuthSession(ctx context.Context, id string, userID int64) (string, string, error) {
	var platform, payload string
	err := scanSingleRow(ctx, r.sql, "DELETE FROM private_resource_oauth_sessions WHERE id = $1 AND user_id = $2 AND expires_at > NOW() RETURNING platform, payload", []any{id, userID}, &platform, &payload)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", service.ErrResourceNotFound
	}
	return platform, payload, err
}
