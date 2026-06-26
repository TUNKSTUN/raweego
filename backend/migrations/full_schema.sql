CREATE TABLE users (
    id UUID PRIMARY KEY REFERENCES auth.users(id) ON DELETE CASCADE,
    email TEXT UNIQUE NOT NULL,
    name TEXT,
    avatar_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

CREATE TABLE documents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    title TEXT NOT NULL,
    storage_path TEXT NOT NULL,
    hash TEXT NOT NULL,
    status TEXT NOT NULL, -- e.g., 'processing', 'ready', 'failed'
    total_sentences INTEGER DEFAULT 0 NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

CREATE TABLE document_sentences (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    document_id UUID REFERENCES documents(id) ON DELETE CASCADE NOT NULL,
    sentence_index INTEGER NOT NULL,
    text TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

CREATE INDEX idx_document_sentences_doc_idx ON document_sentences(document_id, sentence_index);

CREATE TABLE reading_progress (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    document_id UUID REFERENCES documents(id) ON DELETE CASCADE NOT NULL,
    sentence_index INTEGER NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    UNIQUE(user_id, document_id)
);

CREATE TABLE bookmarks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    document_id UUID REFERENCES documents(id) ON DELETE CASCADE NOT NULL,
    sentence_index INTEGER NOT NULL,
    preview TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

CREATE TABLE settings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL UNIQUE,
    speech_rate REAL DEFAULT 1.0,
    sentence_gap INTEGER DEFAULT 250,
    paragraph_gap INTEGER DEFAULT 500,
    widget_enabled BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

-- Setup Row Level Security (RLS)
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_sentences ENABLE ROW LEVEL SECURITY;
ALTER TABLE reading_progress ENABLE ROW LEVEL SECURITY;
ALTER TABLE bookmarks ENABLE ROW LEVEL SECURITY;
ALTER TABLE settings ENABLE ROW LEVEL SECURITY;

-- Create Policies
CREATE POLICY "Users can view own profile" ON users FOR SELECT USING (auth.uid() = id);
CREATE POLICY "Users can update own profile" ON users FOR UPDATE USING (auth.uid() = id);

CREATE POLICY "Users can view own documents" ON documents FOR SELECT USING (auth.uid() = user_id);
CREATE POLICY "Users can insert own documents" ON documents FOR INSERT WITH CHECK (auth.uid() = user_id);
CREATE POLICY "Users can delete own documents" ON documents FOR DELETE USING (auth.uid() = user_id);

CREATE POLICY "Users can view sentences for own documents" ON document_sentences FOR SELECT USING (
    EXISTS (SELECT 1 FROM documents WHERE documents.id = document_sentences.document_id AND documents.user_id = auth.uid())
);

CREATE POLICY "Users can view own progress" ON reading_progress FOR SELECT USING (auth.uid() = user_id);
CREATE POLICY "Users can insert/update own progress" ON reading_progress FOR ALL USING (auth.uid() = user_id);

CREATE POLICY "Users can manage own bookmarks" ON bookmarks FOR ALL USING (auth.uid() = user_id);

CREATE POLICY "Users can manage own settings" ON settings FOR ALL USING (auth.uid() = user_id);
-- 1. Document States
ALTER TABLE documents ADD COLUMN IF NOT EXISTS processing_state TEXT DEFAULT 'UPLOADED' NOT NULL;

-- 2. Audio Profiles
CREATE TABLE audio_profiles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    speech_rate REAL DEFAULT 1.0,
    pitch REAL DEFAULT 1.0,
    provider_settings JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

-- 3. Voices (with Capabilities)
CREATE TABLE voices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    provider TEXT NOT NULL,
    provider_voice_id TEXT NOT NULL,
    version INTEGER DEFAULT 1 NOT NULL,
    display_name TEXT NOT NULL,
    language TEXT DEFAULT 'en-US',
    gender TEXT,
    accent TEXT,
    description TEXT,
    capabilities JSONB DEFAULT '{}'::jsonb,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    UNIQUE(provider, provider_voice_id, version)
);

-- 4. Voice Packs
CREATE TABLE voice_packs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    default_voice_id UUID REFERENCES voices(id) ON DELETE SET NULL,
    audio_profile_id UUID REFERENCES audio_profiles(id) ON DELETE SET NULL,
    metadata JSONB DEFAULT '{}'::jsonb,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

-- 4.5 Narration Preferences
CREATE TABLE narration_preferences (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    voice_pack_id UUID REFERENCES voice_packs(id) ON DELETE CASCADE NOT NULL,
    is_preferred BOOLEAN DEFAULT true,
    UNIQUE(user_id, voice_pack_id)
);

-- 5. Manifests
CREATE TABLE audio_manifests (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    document_id UUID REFERENCES documents(id) ON DELETE CASCADE NOT NULL,
    document_hash TEXT NOT NULL,
    voice_pack_id UUID REFERENCES voice_packs(id) ON DELETE CASCADE NOT NULL,
    manifest_version INTEGER DEFAULT 1 NOT NULL,
    manifest_url TEXT, -- Link to JSON file in storage
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    UNIQUE(document_id, voice_pack_id, manifest_version)
);

-- 6. Narrations (The central entity)
CREATE TABLE narrations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    document_id UUID REFERENCES documents(id) ON DELETE CASCADE NOT NULL,
    voice_pack_id UUID REFERENCES voice_packs(id) ON DELETE CASCADE NOT NULL,
    manifest_id UUID REFERENCES audio_manifests(id) ON DELETE SET NULL,
    status TEXT DEFAULT 'CREATED' NOT NULL, -- CREATED, QUEUED, GENERATING, PARTIALLY_READY, READY, FAILED, ARCHIVED
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    UNIQUE(document_id, voice_pack_id)
);

-- 6.5 Narration Progress (Core Navigation)
CREATE TABLE narration_progress (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    narration_id UUID REFERENCES narrations(id) ON DELETE CASCADE NOT NULL,
    current_sentence_index INTEGER DEFAULT 0 NOT NULL,
    current_chunk_id UUID,
    current_offset_ms INTEGER DEFAULT 0 NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    UNIQUE(user_id, narration_id)
);

-- 7. Audio Chunks
CREATE TABLE audio_chunks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    narration_id UUID REFERENCES narrations(id) ON DELETE CASCADE NOT NULL,
    start_sentence INTEGER NOT NULL,
    end_sentence INTEGER NOT NULL,
    estimated_duration REAL,
    actual_duration REAL,
    audio_url TEXT,
    provider_used TEXT,
    timing_metadata JSONB, -- Embedded JSON arrays for exact sentence boundaries
    status TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    UNIQUE(narration_id, start_sentence, end_sentence)
);

CREATE INDEX idx_audio_chunks_lookup ON audio_chunks(narration_id, start_sentence, end_sentence);

-- 8. Voice Profiles (Custom Clones)
CREATE TABLE voice_profiles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    display_name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'training',
    training_data_location TEXT,
    model_reference TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

-- 9. Queues (with Priorities)
CREATE TABLE document_processing_queue (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    document_id UUID REFERENCES documents(id) ON DELETE CASCADE NOT NULL,
    priority INTEGER DEFAULT 10,
    status TEXT NOT NULL DEFAULT 'queued',
    attempts INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

CREATE INDEX idx_doc_queue_status_prio ON document_processing_queue(status, priority DESC);

CREATE TABLE voice_generation_queue (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chunk_id UUID REFERENCES audio_chunks(id) ON DELETE CASCADE NOT NULL,
    text_payload TEXT NOT NULL,
    priority INTEGER DEFAULT 10,
    status TEXT NOT NULL DEFAULT 'queued',
    attempts INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

CREATE INDEX idx_voice_queue_status_prio ON voice_generation_queue(status, priority DESC);

CREATE TABLE timing_extraction_queue (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chunk_id UUID REFERENCES audio_chunks(id) ON DELETE CASCADE NOT NULL,
    text_payload TEXT NOT NULL,
    audio_duration_ms INTEGER NOT NULL,
    start_sentence_index INTEGER NOT NULL,
    priority INTEGER DEFAULT 10,
    status TEXT NOT NULL DEFAULT 'queued',
    attempts INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

CREATE INDEX idx_timing_queue_status_prio ON timing_extraction_queue(status, priority DESC);

-- Setup Row Level Security (RLS)
ALTER TABLE audio_profiles ENABLE ROW LEVEL SECURITY;
ALTER TABLE voices ENABLE ROW LEVEL SECURITY;
ALTER TABLE voice_packs ENABLE ROW LEVEL SECURITY;
ALTER TABLE narration_preferences ENABLE ROW LEVEL SECURITY;
ALTER TABLE audio_manifests ENABLE ROW LEVEL SECURITY;
ALTER TABLE narrations ENABLE ROW LEVEL SECURITY;
ALTER TABLE narration_progress ENABLE ROW LEVEL SECURITY;
ALTER TABLE audio_chunks ENABLE ROW LEVEL SECURITY;
ALTER TABLE voice_profiles ENABLE ROW LEVEL SECURITY;

-- Policies
CREATE POLICY "Anyone can view active profiles" ON audio_profiles FOR SELECT USING (true);
CREATE POLICY "Anyone can view active voices" ON voices FOR SELECT USING (is_active = true);
CREATE POLICY "Anyone can view active voice packs" ON voice_packs FOR SELECT USING (is_active = true);
CREATE POLICY "Users view manifests for own docs" ON audio_manifests FOR SELECT USING (EXISTS (SELECT 1 FROM documents WHERE documents.id = audio_manifests.document_id AND documents.user_id = auth.uid()));
CREATE POLICY "Users view narrations for own docs" ON narrations FOR SELECT USING (EXISTS (SELECT 1 FROM documents WHERE documents.id = narrations.document_id AND documents.user_id = auth.uid()));
CREATE POLICY "Users manage own narration progress" ON narration_progress FOR ALL USING (auth.uid() = user_id);
CREATE POLICY "Users manage own preferences" ON narration_preferences FOR ALL USING (auth.uid() = user_id);
CREATE POLICY "Users view chunks for own narrations" ON audio_chunks FOR SELECT USING (
    EXISTS (SELECT 1 FROM narrations JOIN documents ON narrations.document_id = documents.id WHERE narrations.id = audio_chunks.narration_id AND documents.user_id = auth.uid())
);
CREATE POLICY "Users manage own voice profiles" ON voice_profiles FOR ALL USING (auth.uid() = owner_user_id);
-- audio_manifest_cache table for lean Edge/Postgres architecture
CREATE TABLE audio_manifest_cache (
    document_id UUID REFERENCES documents(id) ON DELETE CASCADE NOT NULL,
    voice_pack_id UUID REFERENCES voice_packs(id) ON DELETE CASCADE NOT NULL,
    manifest_json JSONB NOT NULL,
    generated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    PRIMARY KEY (document_id, voice_pack_id)
);

-- RLS
ALTER TABLE audio_manifest_cache ENABLE ROW LEVEL SECURITY;

CREATE POLICY "Users view manifest cache for own docs" ON audio_manifest_cache FOR SELECT USING (
    EXISTS (SELECT 1 FROM documents WHERE documents.id = audio_manifest_cache.document_id AND documents.user_id = auth.uid())
);
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE user_wallets (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    standard_credits BIGINT DEFAULT 0 NOT NULL,
    premium_credits BIGINT DEFAULT 0 NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

ALTER TABLE settings ADD COLUMN use_premium_narrator BOOLEAN DEFAULT false;
ALTER TABLE settings ADD COLUMN elevenlabs_api_key_encrypted BYTEA;

-- Enable RLS for user_wallets
ALTER TABLE user_wallets ENABLE ROW LEVEL SECURITY;
CREATE POLICY "Users can view own wallet" ON user_wallets FOR SELECT USING (auth.uid() = user_id);

-- Create a trigger to auto-create wallet when user is created
CREATE OR REPLACE FUNCTION public.handle_new_user_wallet() 
RETURNS TRIGGER AS $$
BEGIN
  INSERT INTO public.user_wallets (user_id, standard_credits, premium_credits)
  VALUES (new.id, 10000, 5000); -- Give starter credits
  RETURN new;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

CREATE TRIGGER on_auth_user_created_wallet
  AFTER INSERT ON public.users
  FOR EACH ROW EXECUTE PROCEDURE public.handle_new_user_wallet();
CREATE TABLE subscription_plans (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    stripe_price_id TEXT UNIQUE NOT NULL,
    name TEXT NOT NULL,
    standard_tokens_per_week BIGINT NOT NULL,
    premium_tokens_per_week BIGINT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

CREATE TABLE user_subscriptions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE UNIQUE NOT NULL,
    stripe_customer_id TEXT UNIQUE NOT NULL,
    stripe_subscription_id TEXT UNIQUE,
    plan_id UUID REFERENCES subscription_plans(id),
    status TEXT NOT NULL DEFAULT 'inactive', -- active, past_due, canceled, inactive
    current_period_end TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    stripe_invoice_id TEXT UNIQUE,
    amount_cents INTEGER NOT NULL,
    currency TEXT NOT NULL,
    status TEXT NOT NULL, -- succeeded, failed
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

ALTER TABLE user_subscriptions ENABLE ROW LEVEL SECURITY;
ALTER TABLE transactions ENABLE ROW LEVEL SECURITY;

CREATE POLICY "Users can view own subscription" ON user_subscriptions FOR SELECT USING (auth.uid() = user_id);
CREATE POLICY "Users can view own transactions" ON transactions FOR SELECT USING (auth.uid() = user_id);

-- Insert Default Plan for testing
INSERT INTO subscription_plans (stripe_price_id, name, standard_tokens_per_week, premium_tokens_per_week)
VALUES ('price_mock_123', 'Pro Weekly', 50000, 10000);
CREATE TABLE document_insights (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    document_id UUID REFERENCES documents(id) ON DELETE CASCADE UNIQUE NOT NULL,
    global_summary TEXT,
    research_brief JSONB, -- Contextual info pulled from web research
    chapter_summaries JSONB, -- Array of summaries per chapter/section
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

ALTER TABLE document_insights ENABLE ROW LEVEL SECURITY;

CREATE POLICY "Users can view insights for own documents" ON document_insights FOR SELECT USING (
    EXISTS (SELECT 1 FROM documents WHERE documents.id = document_insights.document_id AND documents.user_id = auth.uid())
);
-- Module 6: Full-Text Search
-- Add tsvector column for full-text search on sentences
ALTER TABLE document_sentences ADD COLUMN IF NOT EXISTS tsv tsvector
    GENERATED ALWAYS AS (to_tsvector('english'::regconfig, coalesce(text, ''))) STORED;

-- GIN index for fast full-text search
CREATE INDEX IF NOT EXISTS idx_sentences_fts ON document_sentences USING GIN(tsv);

-- Also add a plain text index for ILIKE fallback
CREATE INDEX IF NOT EXISTS idx_sentences_text ON document_sentences USING GIN(to_tsvector('english'::regconfig, text));

-- Module 7: Notes (associated with bookmarks)
CREATE TABLE IF NOT EXISTS notes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    bookmark_id UUID REFERENCES bookmarks(id) ON DELETE CASCADE NOT NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

-- RLS for notes
ALTER TABLE notes ENABLE ROW LEVEL SECURITY;

CREATE POLICY "Users can manage notes on own bookmarks" ON notes FOR ALL USING (
    EXISTS (
        SELECT 1 FROM bookmarks
        WHERE bookmarks.id = notes.bookmark_id
          AND bookmarks.user_id = auth.uid()
    )
);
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
  ON document_sentences USING GIN (to_tsvector('english'::regconfig, text));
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
    ON idempotency_keys(expires_at);

-- Clean up expired keys daily (can also be done via pg_cron in Supabase)
-- SELECT cron.schedule('cleanup-idempotency', '0 3 * * *',
--   $$ DELETE FROM idempotency_keys WHERE expires_at < NOW() $$);

-- RLS
ALTER TABLE idempotency_keys ENABLE ROW LEVEL SECURITY;
-- Backend service role bypasses RLS — no user-level policy needed
-- Create a trigger to sync auth.users to public.users
CREATE OR REPLACE FUNCTION public.handle_new_user() 
RETURNS TRIGGER AS $$
BEGIN
  INSERT INTO public.users (id, email, name)
  VALUES (new.id, new.email, new.raw_user_meta_data->>'name');
  RETURN new;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS on_auth_user_created ON auth.users;
CREATE TRIGGER on_auth_user_created
  AFTER INSERT ON auth.users
  FOR EACH ROW EXECUTE PROCEDURE public.handle_new_user();

-- Manually sync any existing users
INSERT INTO public.users (id, email)
SELECT id, email FROM auth.users
ON CONFLICT (id) DO NOTHING;
