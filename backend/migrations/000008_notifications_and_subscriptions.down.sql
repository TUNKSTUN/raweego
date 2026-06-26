-- Rollback migration 008

DROP TABLE IF EXISTS ai_requests CASCADE;
DROP TABLE IF EXISTS purchase_log CASCADE;
DROP TABLE IF EXISTS user_app_settings CASCADE;
DROP TABLE IF EXISTS notification_preferences CASCADE;
DROP TABLE IF EXISTS notification_log CASCADE;
DROP TABLE IF EXISTS push_tokens CASCADE;

ALTER TABLE users
  DROP COLUMN IF EXISTS display_name,
  DROP COLUMN IF EXISTS plan,
  DROP COLUMN IF EXISTS subscription_status,
  DROP COLUMN IF EXISTS trial_ends_at,
  DROP COLUMN IF EXISTS subscription_started_at,
  DROP COLUMN IF EXISTS subscription_renews_at,
  DROP COLUMN IF EXISTS subscription_canceled_at,
  DROP COLUMN IF EXISTS subscription_renewal_amount,
  DROP COLUMN IF EXISTS consent_accepted_at,
  DROP COLUMN IF EXISTS consent_version,
  DROP COLUMN IF EXISTS analytics_opt_in,
  DROP COLUMN IF EXISTS marketing_opt_in;

ALTER TABLE documents
  DROP COLUMN IF EXISTS author,
  DROP COLUMN IF EXISTS file_type,
  DROP COLUMN IF EXISTS file_size_bytes,
  DROP COLUMN IF EXISTS word_count,
  DROP COLUMN IF EXISTS processing_state;

ALTER TABLE document_sentences
  DROP COLUMN IF EXISTS chapter_index,
  DROP COLUMN IF EXISTS paragraph_break;

ALTER TABLE settings
  DROP COLUMN IF EXISTS use_premium_narrator,
  DROP COLUMN IF EXISTS elevenlabs_api_key_encrypted;
