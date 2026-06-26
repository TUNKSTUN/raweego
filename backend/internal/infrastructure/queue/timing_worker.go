package queue

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
)

type TimingWorker struct {
	db *sql.DB
}

func NewTimingWorker(db *sql.DB) *TimingWorker {
	return &TimingWorker{db: db}
}

func (w *TimingWorker) Start(ctx context.Context) {
	log.Println("Starting Timing Worker...")
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Timing Worker stopping")
			return
		case <-ticker.C:
			w.processNextJob(ctx)
		}
	}
}

func (w *TimingWorker) processNextJob(ctx context.Context) {
	// Simple dequeue for timing jobs
	query := `
		UPDATE timing_extraction_queue
		SET status = 'processing', updated_at = NOW(), attempts = attempts + 1
		WHERE id = (
			SELECT id FROM timing_extraction_queue
			WHERE status = 'queued' OR (status = 'processing' AND updated_at < NOW() - INTERVAL '5 minutes')
			ORDER BY priority DESC, created_at ASC
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		RETURNING id, chunk_id, text_payload, audio_duration_ms, start_sentence_index
	`

	var id, chunkID uuid.UUID
	var textPayload string
	var audioDurationMs, startSentenceIdx int

	err := w.db.QueryRowContext(ctx, query).Scan(&id, &chunkID, &textPayload, &audioDurationMs, &startSentenceIdx)
	if err == sql.ErrNoRows {
		return // Queue empty
	}
	if err != nil {
		log.Printf("TimingWorker dequeue error: %v", err)
		return
	}

	log.Printf("Extracting timings for chunk %s", chunkID)

	// TIER 2 TIMING ESTIMATION: Proportion based on character count vs total duration
	sentences := splitSentences(textPayload)
	totalChars := len(textPayload)
	if totalChars == 0 {
		totalChars = 1 // avoid div by zero
	}

	var timings []map[string]interface{}

	currentOffsetMs := 0
	for i, s := range sentences {
		charCount := len(s)
		durationProportion := float64(charCount) / float64(totalChars)
		estimatedSentenceDurationMs := int(float64(audioDurationMs) * durationProportion)

		timings = append(timings, map[string]interface{}{
			"index":    startSentenceIdx + i,
			"offset":   currentOffsetMs,
			"duration": estimatedSentenceDurationMs,
		})

		currentOffsetMs += estimatedSentenceDurationMs
	}

	timingJSON, err := json.Marshal(timings)
	if err != nil {
		log.Printf("Failed to marshal timings JSON: %v", err)
		w.markFailed(ctx, id)
		return
	}

	updateChunk := `UPDATE audio_chunks SET timing_metadata = $1 WHERE id = $2`
	_, err = w.db.ExecContext(ctx, updateChunk, timingJSON, chunkID)
	if err != nil {
		log.Printf("Failed to update chunk timing_metadata: %v", err)
		w.markFailed(ctx, id)
		return
	}

	w.markComplete(ctx, id)
	log.Printf("Successfully calculated and stored JSON timings for chunk %s", chunkID)
}

func splitSentences(text string) []string {
	// Dummy tokenization logic for MVP (same as DocumentProcessor)
	text = strings.ReplaceAll(text, "\n", " ")
	raw := strings.Split(text, ". ")
	var out []string
	for _, s := range raw {
		if strings.TrimSpace(s) != "" {
			out = append(out, s+".")
		}
	}
	return out
}

func (w *TimingWorker) markComplete(ctx context.Context, jobID uuid.UUID) {
	w.db.ExecContext(ctx, `UPDATE timing_extraction_queue SET status = 'completed', updated_at = NOW() WHERE id = $1`, jobID)
}

func (w *TimingWorker) markFailed(ctx context.Context, jobID uuid.UUID) {
	w.db.ExecContext(ctx, `UPDATE timing_extraction_queue SET status = 'failed', updated_at = NOW() WHERE id = $1`, jobID)
}
