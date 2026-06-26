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
