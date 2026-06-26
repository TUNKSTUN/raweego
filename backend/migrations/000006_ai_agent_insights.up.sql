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
