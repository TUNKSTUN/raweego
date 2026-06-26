package usecase

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	"github.com/google/uuid"
)

type NarrationService struct {
	db *sql.DB
}

func NewNarrationService(db *sql.DB) *NarrationService {
	return &NarrationService{db: db}
}

func (s *NarrationService) GetAudioManifest(ctx context.Context, userID, docID uuid.UUID) ([]byte, error) {
	// 1. Try to fetch from audio_manifest_cache
	var manifestJSON []byte
	queryCache := `
		SELECT manifest_json FROM audio_manifest_cache c
		JOIN narrations n ON n.document_id = c.document_id AND n.voice_pack_id = c.voice_pack_id
		JOIN documents d ON d.id = c.document_id
		WHERE c.document_id = $1 AND d.user_id = $2 AND c.expires_at > NOW()
		LIMIT 1
	`
	err := s.db.QueryRowContext(ctx, queryCache, docID, userID).Scan(&manifestJSON)
	if err == nil {
		return manifestJSON, nil
	}

	if err != sql.ErrNoRows {
		log.Printf("Error checking manifest cache: %v", err)
	}

	// 2. Cache miss -> Generate manifest dynamically
	// Find the narration for this doc
	var narrationID uuid.UUID
	var voicePackID uuid.UUID
	err = s.db.QueryRowContext(ctx, `
		SELECT n.id, n.voice_pack_id FROM narrations n
		JOIN documents d ON d.id = n.document_id
		WHERE n.document_id = $1 AND d.user_id = $2
		LIMIT 1
	`, docID, userID).Scan(&narrationID, &voicePackID)

	if err != nil {
		return nil, fmt.Errorf("narration not found or unauthorized: %w", err)
	}

	// Fetch all chunks
	rows, err := s.db.QueryContext(ctx, `
		SELECT 
			c.id, c.start_sentence, c.end_sentence, c.audio_url, c.actual_duration, c.status,
			(SELECT string_agg(ds.text, ' ' ORDER BY ds.sentence_index) 
			 FROM document_sentences ds 
			 WHERE ds.document_id = n.document_id 
			   AND ds.sentence_index >= c.start_sentence 
			   AND ds.sentence_index <= c.end_sentence) AS chunk_text
		FROM audio_chunks c
		JOIN narrations n ON n.id = c.narration_id
		WHERE c.narration_id = $1 
		ORDER BY c.start_sentence ASC
	`, narrationID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch chunks: %w", err)
	}
	defer rows.Close()

	type ChunkMeta struct {
		ID       string  `json:"id"`
		StartIdx int     `json:"start_index"`
		EndIdx   int     `json:"end_index"`
		AudioURL string  `json:"audio_url"`
		Duration float64 `json:"duration"`
		Status   string  `json:"status"`
		Text     string  `json:"text"`
	}

	var chunks []ChunkMeta
	for rows.Next() {
		var c ChunkMeta
		var url *string
		var dur *float64
		var txt *string
		err := rows.Scan(&c.ID, &c.StartIdx, &c.EndIdx, &url, &dur, &c.Status, &txt)
		if err != nil {
			log.Printf("Error scanning chunk: %v", err)
			continue
		}
		if url != nil {
			c.AudioURL = *url
		}
		if dur != nil {
			c.Duration = *dur
		}
		if txt != nil {
			c.Text = *txt
		}
		chunks = append(chunks, c)
	}

	manifest := map[string]interface{}{
		"narration_id": narrationID.String(),
		"document_id":  docID.String(),
		"chunks":       chunks,
	}

	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal manifest: %w", err)
	}

	// Check if all chunks are done
	allDone := true
	for _, c := range chunks {
		if c.Status == "pending" || c.Status == "processing" {
			allDone = false
			break
		}
	}

	// 3. Cache the generated manifest ONLY if all chunks are fully processed
	if len(chunks) > 0 && allDone {
		insertCache := `
			INSERT INTO audio_manifest_cache (document_id, voice_pack_id, manifest_json, expires_at)
			VALUES ($1, $2, $3, NOW() + INTERVAL '1 hour')
			ON CONFLICT (document_id, voice_pack_id) 
			DO UPDATE SET manifest_json = EXCLUDED.manifest_json, expires_at = EXCLUDED.expires_at, generated_at = NOW()
		`
		_, err = s.db.ExecContext(ctx, insertCache, docID, voicePackID, manifestBytes)
		if err != nil {
			log.Printf("Failed to cache manifest: %v", err)
		}
	}

	return manifestBytes, nil
}

func (s *NarrationService) SyncPlaybackState(ctx context.Context, userID, narrationID uuid.UUID, chunkID *uuid.UUID, offsetMs, sentenceIdx int) error {
	upsertQuery := `
		INSERT INTO narration_progress (user_id, narration_id, current_sentence_index, current_chunk_id, current_offset_ms, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (user_id, narration_id) 
		DO UPDATE SET 
			current_sentence_index = EXCLUDED.current_sentence_index,
			current_chunk_id = EXCLUDED.current_chunk_id,
			current_offset_ms = EXCLUDED.current_offset_ms,
			updated_at = NOW()
	`
	_, err := s.db.ExecContext(ctx, upsertQuery, userID, narrationID, sentenceIdx, chunkID, offsetMs)
	return err
}
