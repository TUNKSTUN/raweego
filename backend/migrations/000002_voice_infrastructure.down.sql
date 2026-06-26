DROP TABLE IF EXISTS timing_extraction_queue;
DROP TABLE IF EXISTS voice_generation_queue;
DROP TABLE IF EXISTS document_processing_queue;
DROP TABLE IF EXISTS voice_profiles;
DROP TABLE IF EXISTS audio_chunks;
DROP TABLE IF EXISTS narration_progress;
DROP TABLE IF EXISTS narrations;
DROP TABLE IF EXISTS audio_manifests;
DROP TABLE IF EXISTS narration_preferences;
DROP TABLE IF EXISTS voice_packs;
DROP TABLE IF EXISTS voices;
DROP TABLE IF EXISTS audio_profiles;

ALTER TABLE documents DROP COLUMN IF EXISTS processing_state;
