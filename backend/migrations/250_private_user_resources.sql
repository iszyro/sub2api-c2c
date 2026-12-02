-- User account and group ownership. Keys only reference groups.
ALTER TABLE accounts ADD COLUMN IF NOT EXISTS owner_user_id BIGINT REFERENCES users(id);
ALTER TABLE groups ADD COLUMN IF NOT EXISTS owner_user_id BIGINT REFERENCES users(id);
CREATE INDEX IF NOT EXISTS idx_groups_owner_user_id ON groups(owner_user_id);
CREATE INDEX IF NOT EXISTS idx_accounts_owner_user_id ON accounts(owner_user_id);

-- User resources have a fixed 1:1 consumption rate. Platform resources retain
-- their existing configurable rates.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'accounts_private_resource_rate_one' AND conrelid = 'accounts'::regclass) THEN
        ALTER TABLE accounts ADD CONSTRAINT accounts_private_resource_rate_one
            CHECK (owner_user_id IS NULL OR rate_multiplier = 1);
    END IF;
END $$;

DROP INDEX IF EXISTS groups_name_unique_active;
CREATE UNIQUE INDEX groups_name_unique_active ON groups(COALESCE(owner_user_id,0),name) WHERE deleted_at IS NULL;
