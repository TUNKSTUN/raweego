DROP POLICY IF EXISTS "Users view manifest cache for own docs" ON audio_manifest_cache;
ALTER TABLE audio_manifest_cache DISABLE ROW LEVEL SECURITY;
DROP TABLE IF EXISTS audio_manifest_cache;
