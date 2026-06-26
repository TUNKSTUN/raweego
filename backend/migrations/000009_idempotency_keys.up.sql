-- Migration 009: Idempotency keys table for POST/PUT deduplication

CREATE TABLE IF NOT EXISTS idempotency_keys (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key             TEXT NOT NULL UNIQUE,
    response_body   BYTEA NOT NULL,
    response_status INTEGER NOT NULL DEFAULT 200,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMPTZ NOT NULL
);

-- Auto-expire old keys with a partial index (Postgres will vacuum them)
CREATE INDEX IF NOT EXISTS idx_idempotency_expires
    ON idempotency_keys(expires_at)
    WHERE expires_at > NOW();

-- Clean up expired keys daily (can also be done via pg_cron in Supabase)
-- SELECT cron.schedule('cleanup-idempotency', '0 3 * * *',
--   $$ DELETE FROM idempotency_keys WHERE expires_at < NOW() $$);

-- RLS
ALTER TABLE idempotency_keys ENABLE ROW LEVEL SECURITY;
-- Backend service role bypasses RLS — no user-level policy needed
