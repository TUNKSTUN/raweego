package usecase

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/raweego/backend/internal/domain"
)

type ChunkService struct {
	db *sql.DB
}

func NewChunkService(db *sql.DB) *ChunkService {
	return &ChunkService{db: db}
}

// GetOrCreateChunk checks if a chunk exists; if not, it creates a pending chunk record
func (s *ChunkService) GetOrCreateChunk(ctx context.Context, narrationID uuid.UUID, start, end int) (*domain.AudioChunk, error) {
	// First, try to fetch the chunk
	query := `
		SELECT id, narration_id, start_sentence, end_sentence, audio_url, actual_duration, status, created_at
		FROM audio_chunks
		WHERE narration_id = $1 AND start_sentence = $2 AND end_sentence = $3
	`
	var chunk domain.AudioChunk
	err := s.db.QueryRowContext(ctx, query, narrationID, start, end).Scan(
		&chunk.ID, &chunk.NarrationID, &chunk.StartSentence, &chunk.EndSentence,
		&chunk.AudioURL, &chunk.ActualDuration, &chunk.Status, &chunk.CreatedAt,
	)

	if err == nil {
		return &chunk, nil // Cache hit!
	}

	if err != sql.ErrNoRows {
		return nil, err // DB Error
	}

	// Cache Miss: Create pending chunk
	insertQuery := `
		INSERT INTO audio_chunks (narration_id, start_sentence, end_sentence, status)
		VALUES ($1, $2, $3, 'pending')
		RETURNING id, narration_id, start_sentence, end_sentence, audio_url, actual_duration, status, created_at
	`
	err = s.db.QueryRowContext(ctx, insertQuery, narrationID, start, end).Scan(
		&chunk.ID, &chunk.NarrationID, &chunk.StartSentence, &chunk.EndSentence,
		&chunk.AudioURL, &chunk.ActualDuration, &chunk.Status, &chunk.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create pending chunk: %w", err)
	}

	return &chunk, nil
}

// GetChunkByID retrieves a chunk by its UUID
func (s *ChunkService) GetChunkByID(ctx context.Context, id uuid.UUID) (*domain.AudioChunk, error) {
	query := `
		SELECT id, narration_id, start_sentence, end_sentence, audio_url, actual_duration, status, created_at, provider_used
		FROM audio_chunks
		WHERE id = $1
	`
	var chunk domain.AudioChunk
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&chunk.ID, &chunk.NarrationID, &chunk.StartSentence, &chunk.EndSentence,
		&chunk.AudioURL, &chunk.ActualDuration, &chunk.Status, &chunk.CreatedAt, &chunk.ProviderUsed,
	)
	if err != nil {
		return nil, err
	}
	return &chunk, nil
}

// UpdateChunk fully updates an AudioChunk record
func (s *ChunkService) UpdateChunk(ctx context.Context, chunk *domain.AudioChunk) error {
	query := `
		UPDATE audio_chunks 
		SET audio_url = $1, status = $2, provider_used = $3, actual_duration = $4
		WHERE id = $5
	`
	_, err := s.db.ExecContext(ctx, query, chunk.AudioURL, chunk.Status, chunk.ProviderUsed, chunk.ActualDuration, chunk.ID)
	return err
}

// UpdateChunkURL marks a chunk as ready with its generated audio URL
func (s *ChunkService) UpdateChunkURL(ctx context.Context, chunkID uuid.UUID, audioURL string) error {
	query := `UPDATE audio_chunks SET audio_url = $1, status = 'ready' WHERE id = $2`
	_, err := s.db.ExecContext(ctx, query, audioURL, chunkID)
	return err
}
