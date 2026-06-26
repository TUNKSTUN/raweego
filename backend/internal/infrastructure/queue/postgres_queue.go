package queue

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/raweego/backend/internal/domain"
)

// PostgresQueue implements a robust, priority-based queuing system directly inside Postgres.
// It leverages `FOR UPDATE SKIP LOCKED` to enable high-concurrency pull workers without deadlocks.
type PostgresQueue struct {
	db *sql.DB
}

// NewPostgresQueue initializes a queue bound to the given database.
func NewPostgresQueue(db *sql.DB) *PostgresQueue {
	return &PostgresQueue{db: db}
}

// Enqueue adds a standard background generation job with default priority (10).
func (q *PostgresQueue) Enqueue(ctx context.Context, chunkID uuid.UUID, text string) error {
	return q.EnqueueWithPriority(ctx, chunkID, text, 10)
}

// EnqueueWithPriority allows submitting critical playback jobs (priority 100)
// or Warm Cache pre-generation jobs (priority 50).
func (q *PostgresQueue) EnqueueWithPriority(ctx context.Context, chunkID uuid.UUID, text string, priority int) error {
	query := `
		INSERT INTO voice_generation_queue (chunk_id, text_payload, priority, status)
		VALUES ($1, $2, $3, 'queued')
	`
	_, err := q.db.ExecContext(ctx, query, chunkID, text, priority)
	return err
}

// Dequeue securely pops the highest priority job from the queue.
// It uses `SKIP LOCKED` to bypass rows currently being processed by other worker nodes.
func (q *PostgresQueue) Dequeue(ctx context.Context) (*domain.VoiceGenerationJob, error) {
	query := `
		UPDATE voice_generation_queue
		SET status = 'processing', updated_at = NOW(), attempts = attempts + 1
		WHERE id = (
			SELECT id FROM voice_generation_queue
			WHERE (status = 'queued') 
			   OR (status = 'processing' AND updated_at < NOW() - INTERVAL '5 minutes')
			   OR (status = 'failed' AND attempts < 3 AND updated_at < NOW() - (INTERVAL '1 minute' * POWER(2, attempts)))
			ORDER BY priority DESC, created_at ASC
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		RETURNING id, chunk_id, text_payload, status, attempts, created_at, updated_at
	`

	row := q.db.QueryRowContext(ctx, query)
	var job domain.VoiceGenerationJob
	err := row.Scan(
		&job.ID,
		&job.ChunkID,
		&job.TextPayload,
		&job.Status,
		&job.Attempts,
		&job.CreatedAt,
		&job.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil // No jobs available
	}
	if err != nil {
		return nil, err
	}

	return &job, nil
}

// Heartbeat keeps the job alive to prevent other workers from stealing it
func (q *PostgresQueue) Heartbeat(ctx context.Context, jobID uuid.UUID) error {
	_, err := q.db.ExecContext(ctx, `UPDATE voice_generation_queue SET updated_at = NOW() WHERE id = $1 AND status = 'processing'`, jobID)
	return err
}

// TransitionToGenerating safely moves the stage
func (q *PostgresQueue) TransitionToGenerating(ctx context.Context, jobID uuid.UUID) error {
	res, err := q.db.ExecContext(ctx, `UPDATE voice_generation_queue SET current_stage = 'generating', updated_at = NOW() WHERE id = $1 AND status = 'processing'`, jobID)
	if err != nil { return err }
	rows, _ := res.RowsAffected()
	if rows == 0 { return fmt.Errorf("invalid state transition to generating for job %s", jobID) }
	return nil
}

// TransitionToEncoding safely moves the stage
func (q *PostgresQueue) TransitionToEncoding(ctx context.Context, jobID uuid.UUID) error {
	res, err := q.db.ExecContext(ctx, `UPDATE voice_generation_queue SET current_stage = 'encoding', updated_at = NOW() WHERE id = $1 AND status = 'processing' AND current_stage = 'generating'`, jobID)
	if err != nil { return err }
	rows, _ := res.RowsAffected()
	if rows == 0 { return fmt.Errorf("invalid state transition to encoding for job %s", jobID) }
	return nil
}

// TransitionToUploading safely moves the stage
func (q *PostgresQueue) TransitionToUploading(ctx context.Context, jobID uuid.UUID) error {
	res, err := q.db.ExecContext(ctx, `UPDATE voice_generation_queue SET current_stage = 'uploading', updated_at = NOW() WHERE id = $1 AND status = 'processing' AND current_stage = 'encoding'`, jobID)
	if err != nil { return err }
	rows, _ := res.RowsAffected()
	if rows == 0 { return fmt.Errorf("invalid state transition to uploading for job %s", jobID) }
	return nil
}

// MarkComplete removes the job from the pending queue entirely or flags it completed.
func (q *PostgresQueue) MarkComplete(ctx context.Context, jobID uuid.UUID) error {
	_, err := q.db.ExecContext(ctx, `UPDATE voice_generation_queue SET status = 'completed', updated_at = NOW() WHERE id = $1`, jobID)
	return err
}

// MarkCancelled marks the job as cancelled with an explicit reason
func (q *PostgresQueue) MarkCancelled(ctx context.Context, jobID uuid.UUID, reason string) error {
	_, err := q.db.ExecContext(ctx, `UPDATE voice_generation_queue SET status = 'cancelled', cancel_reason = $1, updated_at = NOW() WHERE id = $2`, reason, jobID)
	return err
}

// LogStageHistory records the metrics for a specific execution stage
func (q *PostgresQueue) LogStageHistory(ctx context.Context, jobID uuid.UUID, stage string, startedAt, endedAt time.Time, durationMs int, errorText *string) error {
	query := `INSERT INTO stage_history (job_id, stage, started_at, ended_at, duration_ms, error) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := q.db.ExecContext(ctx, query, jobID, stage, startedAt, endedAt, durationMs, errorText)
	return err
}

// MarkFailed updates the job status, applying DLQ (Dead Letter Queue) logic if attempts max out.
func (q *PostgresQueue) MarkFailed(ctx context.Context, jobID uuid.UUID, attempts int, errorReason string) error {
	status := "failed"
	if attempts >= 3 {
		status = "dlq"
	}
	_, err := q.db.ExecContext(ctx, `UPDATE voice_generation_queue SET status = $1, last_error = $2, updated_at = NOW() WHERE id = $3`, status, errorReason, jobID)
	return err
}
