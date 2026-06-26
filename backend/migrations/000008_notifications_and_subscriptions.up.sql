-- Migration 008: Notifications, push tokens, app settings, subscription columns, purchase log
-- Run this in your Supabase SQL editor or via migrate CLI

-- ── 1. Add missing columns to users table ──────────────────────────────────
ALTER TABLE users
  ADD COLUMN IF NOT EXISTS display_name           TEXT,
  ADD COLUMN IF NOT EXISTS plan                   TEXT NOT NULL DEFAULT 'free',
  ADD COLUMN IF NOT EXISTS subscription_status    TEXT NOT NULL DEFAULT 'ACTIVE',
  ADD COLUMN IF NOT EXISTS trial_ends_at          TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS subscription_started_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS subscription_renews_at  TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS subscription_canceled_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS subscription_renewal_amount NUMERIC(10,2),
  ADD COLUMN IF NOT EXISTS consent_accepted_at    TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS consent_version        TEXT,
  ADD COLUMN IF NOT EXISTS analytics_opt_in       BOOLEAN DEFAULT TRUE,
  ADD COLUMN IF NOT EXISTS marketing_opt_in       BOOLEAN DEFAULT FALSE;

-- ── 2. Add missing columns to documents table ──────────────────────────────
ALTER TABLE documents
  ADD COLUMN IF NOT EXISTS author          TEXT,
  ADD COLUMN IF NOT EXISTS file_type       TEXT DEFAULT 'pdf',
  ADD COLUMN IF NOT EXISTS file_size_bytes BIGINT DEFAULT 0,
  ADD COLUMN IF NOT EXISTS word_count      INTEGER DEFAULT 0,
  ADD COLUMN IF NOT EXISTS processing_state TEXT DEFAULT 'UPLOADING';

-- ── 3. Add missing columns to document_sentences ───────────────────────────
ALTER TABLE document_sentences
  ADD COLUMN IF NOT EXISTS chapter_index    INTEGER DEFAULT 0,
  ADD COLUMN IF NOT EXISTS paragraph_break  BOOLEAN DEFAULT FALSE;

-- ── 4. Add missing columns to settings table ───────────────────────────────
ALTER TABLE settings
  ADD COLUMN IF NOT EXISTS use_premium_narrator         BOOLEAN DEFAULT FALSE,
  ADD COLUMN IF NOT EXISTS elevenlabs_api_key_encrypted TEXT;

-- ── 5. Push token registry ─────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS push_tokens (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token      TEXT NOT NULL,
  platform   TEXT NOT NULL CHECK (platform IN ('android', 'ios')),
  device_id  TEXT NOT NULL UNIQUE,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  last_seen  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS push_tokens_user_id_idx ON push_tokens(user_id);

-- ── 6. Notification log ────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS notification_log (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  category       TEXT NOT NULL,
  title          TEXT NOT NULL,
  body           TEXT NOT NULL,
  data           JSONB,
  expo_ticket_id TEXT,
  status         TEXT DEFAULT 'sent',
  sent_at        TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS notification_log_user_idx ON notification_log(user_id, sent_at DESC);

-- ── 7. Notification preferences ────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS notification_preferences (
  user_id          UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  document_ready   BOOLEAN DEFAULT TRUE,
  narration_ready  BOOLEAN DEFAULT TRUE,
  trial_reminders  BOOLEAN DEFAULT TRUE,
  streak_reminders BOOLEAN DEFAULT TRUE,
  weekly_digest    BOOLEAN DEFAULT TRUE,
  marketing        BOOLEAN DEFAULT FALSE,
  updated_at       TIMESTAMPTZ DEFAULT NOW()
);

-- ── 8. User app settings (theme, download prefs) ───────────────────────────
CREATE TABLE IF NOT EXISTS user_app_settings (
  user_id               UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  theme                 TEXT DEFAULT 'dark',
  notifications_enabled BOOLEAN DEFAULT TRUE,
  download_on_wifi_only BOOLEAN DEFAULT TRUE,
  updated_at            TIMESTAMPTZ DEFAULT NOW()
);

-- ── 9. Purchase log for IAP receipt validation ─────────────────────────────
CREATE TABLE IF NOT EXISTS purchase_log (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  platform       TEXT NOT NULL,
  product_id     TEXT NOT NULL,
  purchase_token TEXT NOT NULL,
  plan           TEXT NOT NULL,
  expires_at     TIMESTAMPTZ,
  created_at     TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS purchase_log_user_idx    ON purchase_log(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS purchase_log_token_idx   ON purchase_log(purchase_token);

-- ── 10. AI requests tracking (for usage limits in /me) ─────────────────────
CREATE TABLE IF NOT EXISTS ai_requests (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  request_type TEXT NOT NULL, -- 'summary' | 'study' | 'ask' | 'explain'
  document_id UUID REFERENCES documents(id) ON DELETE SET NULL,
  created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS ai_requests_user_idx ON ai_requests(user_id, created_at DESC);

-- ── 11. Narration playback state (needed by /me progress queries) ──────────
-- Only add if the narration_progress table doesn't already have these columns
ALTER TABLE narration_progress
  ADD COLUMN IF NOT EXISTS percentage      NUMERIC(5,2) DEFAULT 0.0,
  ADD COLUMN IF NOT EXISTS last_listened_at TIMESTAMPTZ DEFAULT NOW();

-- ── 12. RLS Policies for new tables ────────────────────────────────────────
ALTER TABLE push_tokens            ENABLE ROW LEVEL SECURITY;
ALTER TABLE notification_log       ENABLE ROW LEVEL SECURITY;
ALTER TABLE notification_preferences ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_app_settings      ENABLE ROW LEVEL SECURITY;
ALTER TABLE purchase_log           ENABLE ROW LEVEL SECURITY;
ALTER TABLE ai_requests            ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS "Users manage own push tokens" ON push_tokens;
CREATE POLICY "Users manage own push tokens"
  ON push_tokens FOR ALL USING (auth.uid() = user_id);

DROP POLICY IF EXISTS "Users view own notification log" ON notification_log;
CREATE POLICY "Users view own notification log"
  ON notification_log FOR SELECT USING (auth.uid() = user_id);

DROP POLICY IF EXISTS "Users manage own notification prefs" ON notification_preferences;
CREATE POLICY "Users manage own notification prefs"
  ON notification_preferences FOR ALL USING (auth.uid() = user_id);

DROP POLICY IF EXISTS "Users manage own app settings" ON user_app_settings;
CREATE POLICY "Users manage own app settings"
  ON user_app_settings FOR ALL USING (auth.uid() = user_id);

DROP POLICY IF EXISTS "Users view own purchases" ON purchase_log;
CREATE POLICY "Users view own purchases"
  ON purchase_log FOR SELECT USING (auth.uid() = user_id);

DROP POLICY IF EXISTS "Users view own ai requests" ON ai_requests;
CREATE POLICY "Users view own ai requests"
  ON ai_requests FOR SELECT USING (auth.uid() = user_id);

-- ── 13. FTS index for document_sentences (if not already present) ──────────
CREATE INDEX IF NOT EXISTS idx_doc_sentences_fts
  ON document_sentences USING GIN (to_tsvector('english', text));
