CREATE TABLE IF NOT EXISTS private_resource_oauth_sessions (
    id VARCHAR(64) PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    platform VARCHAR(50) NOT NULL,
    payload TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_private_resource_oauth_sessions_expires
    ON private_resource_oauth_sessions(expires_at);

-- Match existing account-pause semantics: keep authorization refreshable while
-- preventing scheduling. User DTOs expose active+schedulable=false as paused.
UPDATE accounts SET status = 'active', schedulable = FALSE
WHERE owner_user_id IS NOT NULL AND status = 'paused' AND deleted_at IS NULL;
