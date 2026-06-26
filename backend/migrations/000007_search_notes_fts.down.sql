DROP TABLE IF EXISTS notes;
DROP INDEX IF EXISTS idx_sentences_fts;
DROP INDEX IF EXISTS idx_sentences_text;
ALTER TABLE document_sentences DROP COLUMN IF EXISTS tsv;
