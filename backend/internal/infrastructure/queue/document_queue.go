package queue

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type DocumentQueue struct {
	db *sql.DB
}

func NewDocumentQueue(db *sql.DB) *DocumentQueue {
	return &DocumentQueue{db: db}
}

func (q *DocumentQueue) Enqueue(ctx context.Context, docID uuid.UUID) error {
	query := `
		INSERT INTO document_processing_queue (document_id, status)
		VALUES ($1, 'queued')
	`
	_, err := q.db.ExecContext(ctx, query, docID)
	return err
}
