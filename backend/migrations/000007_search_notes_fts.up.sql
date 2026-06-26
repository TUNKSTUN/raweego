-- Module 6: Full-Text Search
-- Add tsvector column for full-text search on sentences
ALTER TABLE document_sentences ADD COLUMN IF NOT EXISTS tsv tsvector
    GENERATED ALWAYS AS (to_tsvector('english', coalesce(text, ''))) STORED;

-- GIN index for fast full-text search
CREATE INDEX IF NOT EXISTS idx_sentences_fts ON document_sentences USING GIN(tsv);

-- Also add a plain text index for ILIKE fallback
CREATE INDEX IF NOT EXISTS idx_sentences_text ON document_sentences USING GIN(to_tsvector('english', text));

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
