CREATE TABLE podcasts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id UUID REFERENCES documents(id) ON DELETE CASCADE NOT NULL,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    title TEXT NOT NULL,
    status TEXT DEFAULT 'GENERATING' NOT NULL, -- GENERATING, READY, FAILED
    is_public BOOLEAN DEFAULT false NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

CREATE TABLE podcast_dialogues (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    podcast_id UUID REFERENCES podcasts(id) ON DELETE CASCADE NOT NULL,
    line_index INTEGER NOT NULL,
    speaker_name TEXT NOT NULL, -- e.g., "Host A", "Host B"
    text_content TEXT NOT NULL,
    audio_url TEXT,
    status TEXT DEFAULT 'pending' NOT NULL, -- pending, generating, ready
    created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

-- RLS
ALTER TABLE podcasts ENABLE ROW LEVEL SECURITY;
ALTER TABLE podcast_dialogues ENABLE ROW LEVEL SECURITY;

CREATE POLICY "Users can manage own podcasts" ON podcasts FOR ALL USING (auth.uid() = user_id);
CREATE POLICY "Anyone can view public podcasts" ON podcasts FOR SELECT USING (is_public = true);

CREATE POLICY "Users can view dialogues for own podcasts" ON podcast_dialogues FOR SELECT USING (
    EXISTS (SELECT 1 FROM podcasts WHERE podcasts.id = podcast_dialogues.podcast_id AND podcasts.user_id = auth.uid())
);
CREATE POLICY "Anyone can view dialogues for public podcasts" ON podcast_dialogues FOR SELECT USING (
    EXISTS (SELECT 1 FROM podcasts WHERE podcasts.id = podcast_dialogues.podcast_id AND podcasts.is_public = true)
);
