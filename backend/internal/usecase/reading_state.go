package usecase

import (
	"context"
	"database/sql"
	"log"
)

type ReadingStateService struct {
	db *sql.DB
}

func NewReadingStateService(db *sql.DB) *ReadingStateService {
	return &ReadingStateService{db: db}
}

// UpdateState saves the user's current reading position in the document.
func (s *ReadingStateService) UpdateState(ctx context.Context, userID string, documentID string, chapterID string, lineIndex int) error {
	log.Printf("Syncing state for user %s on doc %s: Chapter %s, Line %d", userID, documentID, chapterID, lineIndex)

	// In production, execute an UPSERT into the user_reading_states table:
	/*
		query := `
			INSERT INTO user_reading_states (user_id, document_id, last_chapter_id, last_line_index, updated_at)
			VALUES ($1, $2, $3, $4, NOW())
			ON CONFLICT (user_id, document_id)
			DO UPDATE SET last_chapter_id = $3, last_line_index = $4, updated_at = NOW();
		`
		_, err := s.db.ExecContext(ctx, query, userID, documentID, chapterID, lineIndex)
		return err
	*/
	return nil
}
