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
