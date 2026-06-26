package queue

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/raweego/backend/internal/domain"
	"github.com/raweego/backend/internal/logger"
	"github.com/raweego/backend/internal/infrastructure/storage"
	"github.com/raweego/backend/internal/infrastructure/tts"
)

type UserWalletService interface {
	GetSettings(ctx context.Context, userID uuid.UUID) (*domain.UserSettings, error)
	GetDecryptedElevenLabsKey(ctx context.Context, userID uuid.UUID) (string, error)
	DeductCredits(ctx context.Context, userID uuid.UUID, charCount int64, usePremium bool) error
}

type VoiceWorker struct {
	db          *sql.DB
	queue       *PostgresQueue
	registry    *tts.ProviderRegistry
	storageProv storage.StorageProvider
	userSvc     UserWalletService
}

func NewVoiceWorker(db *sql.DB, q *PostgresQueue, registry *tts.ProviderRegistry, storageProv storage.StorageProvider, userSvc UserWalletService) *VoiceWorker {
	return &VoiceWorker{db: db, queue: q, registry: registry, storageProv: storageProv, userSvc: userSvc}
}

func (w *VoiceWorker) Start(ctx context.Context) {
	log.Println("Starting Voice Worker...")
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Voice Worker stopping")
			return
		case <-ticker.C:
			w.processNextJob(ctx)
		}
	}
}

// RunStage atomically wraps an execution stage, enforcing state transitions, 
// tracking durations, and safely cancelling upon parent context expiration.
func (w *VoiceWorker) RunStage(ctx context.Context, jobID uuid.UUID, stageName string, timeout time.Duration, fn func(context.Context) error) error {
	// Check cancel
	if err := ctx.Err(); err != nil {
		_ = w.queue.MarkCancelled(context.Background(), jobID, "WORKER_CONTEXT_CANCELLED")
		return err
	}

	// Transition State
	var err error
	switch stageName {
	case "generating":
		err = w.queue.TransitionToGenerating(ctx, jobID)
	case "encoding":
		err = w.queue.TransitionToEncoding(ctx, jobID)
	case "uploading":
		err = w.queue.TransitionToUploading(ctx, jobID)
	}
	if err != nil {
		return fmt.Errorf("transition error: %w", err)
	}

	start := time.Now()
	stageCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- fn(stageCtx)
	}()

	var stageErr error
loop:
	for {
		select {
		case <-ctx.Done():
			stageErr = ctx.Err()
			_ = w.queue.MarkCancelled(context.Background(), jobID, "VOICE_CHANGED_OR_DELETED")
			break loop
		case <-stageCtx.Done():
			stageErr = fmt.Errorf("stage %s timeout: %w", stageName, stageCtx.Err())
			break loop
		case <-ticker.C:
			_ = w.queue.Heartbeat(ctx, jobID)
		case err := <-errCh:
			stageErr = err
			break loop
		}
	}

	durationMs := int(time.Since(start).Milliseconds())
	var errText *string
	if stageErr != nil {
		s := stageErr.Error()
		errText = &s
	}

	_ = w.queue.LogStageHistory(context.Background(), jobID, stageName, start, time.Now(), durationMs, errText)

	return stageErr
}

func (w *VoiceWorker) processNextJob(ctx context.Context) {
	job, err := w.queue.Dequeue(ctx)
	if err != nil {
		logger.CaptureError(ctx, "Worker error dequeuing", err)
		time.Sleep(5 * time.Second)
		return
	}
	if job == nil {
		return // Queue empty
	}

	log.Printf("Processing job %s for chunk %s\n", job.ID, job.ChunkID)

	var voice domain.Voice
	var startSentenceIdx int
	var narrationID uuid.UUID
	var userID uuid.UUID

	query := `
		SELECT v.id, v.provider, v.provider_voice_id, v.version, c.start_sentence, n.id, d.user_id
		FROM audio_chunks c
		JOIN narrations n ON n.id = c.narration_id
		JOIN documents d ON d.id = n.document_id
		JOIN voice_packs vp ON vp.id = n.voice_pack_id
		JOIN voices v ON v.id = vp.default_voice_id
		WHERE c.id = $1
	`
	err = w.db.QueryRowContext(ctx, query, job.ChunkID).Scan(&voice.ID, &voice.Provider, &voice.ProviderVoiceID, &voice.Version, &startSentenceIdx, &narrationID, &userID)
	if err != nil {
		logger.CaptureError(ctx, "Failed to get voice details for job", err, "job_id", job.ID.String())
		w.queue.MarkFailed(ctx, job.ID, job.Attempts, err.Error())
		return
	}

	settings, err := w.userSvc.GetSettings(ctx, userID)
	if err != nil {
		log.Printf("Failed to get user settings: %v", err)
		w.queue.MarkFailed(ctx, job.ID, job.Attempts, err.Error())
		return
	}

	charCount := int64(len(job.TextPayload))
	usePremium := settings.UsePremiumNarrator
	hasBYOK := len(settings.ElevenLabsAPIKeyEncrypted) > 0

	if usePremium && hasBYOK {
		log.Printf("Using BYOK for user %s", userID)
		decryptedKey, err := w.userSvc.GetDecryptedElevenLabsKey(ctx, userID)
		if err == nil {
			ctx = context.WithValue(ctx, "custom_elevenlabs_key", decryptedKey)
		} else {
			log.Printf("Failed to decrypt BYOK: %v", err)
			w.queue.MarkFailed(ctx, job.ID, job.Attempts, err.Error())
			return
		}
	} else {
		err = w.userSvc.DeductCredits(ctx, userID, charCount, usePremium)
		if err != nil {
			log.Printf("Insufficient credits for user %s. Expected %d. Error: %v", userID, charCount, err)
			w.db.ExecContext(ctx, "UPDATE audio_chunks SET status = 'failed' WHERE id = $1", job.ChunkID)
			w.queue.MarkFailed(ctx, job.ID, 3, "INSUFFICIENT_CREDITS")
			return
		}
	}

	var providersToTry []string
	if usePremium {
		providersToTry = []string{"elevenlabs", "openai", "mock"}
	} else {
		providersToTry = []string{"pipertts", "f5", "mock"}
	}

	failoverProvider := tts.NewFailoverProvider(w.registry, providersToTry)

	// S3 Idempotency Check
	objectKey := fmt.Sprintf("narrations/%s/%s/chunk_%s.opus", narrationID, voice.ID, job.ChunkID)
	exists, err := w.storageProv.Exists(ctx, objectKey)
	if err != nil {
		log.Printf("Warning: failed to check S3 idempotency: %v", err)
	}

	var audioBytes []byte
	var successProvider string
	audioURL := w.storageProv.GetPublicURL(objectKey)

	if exists {
		log.Printf("Idempotency hit: audio chunk %s already exists in S3. Skipping generation.", job.ChunkID)
		successProvider = "cached"
	} else {
		err = w.RunStage(ctx, job.ID, "generating", 60*time.Second, func(stageCtx context.Context) error {
			var genErr error
			audioBytes, genErr = failoverProvider.GenerateAudio(stageCtx, job.TextPayload, voice)
			if genErr == nil {
				successProvider = failoverProvider.GetProviderName()
			}
			return genErr
		})

		if err != nil {
			log.Printf("Generation failed for chunk %s: %v", job.ChunkID, err)
			w.queue.MarkFailed(ctx, job.ID, job.Attempts, err.Error())
			return
		}

		err = w.RunStage(ctx, job.ID, "encoding", 15*time.Second, func(stageCtx context.Context) error {
			if len(audioBytes) < 1024 {
				return fmt.Errorf("invalid audio output: %d bytes (too small)", len(audioBytes))
			}
			return nil
		})

		if err != nil {
			log.Printf("Encoding validation failed for chunk %s: %v", job.ChunkID, err)
			w.queue.MarkFailed(ctx, job.ID, job.Attempts, err.Error())
			return
		}

		err = w.RunStage(ctx, job.ID, "uploading", 30*time.Second, func(stageCtx context.Context) error {
			uploadedURL, uploadErr := w.storageProv.Upload(stageCtx, objectKey, bytes.NewReader(audioBytes), "audio/ogg; codecs=opus")
			if uploadErr == nil {
				audioURL = uploadedURL
			}
			return uploadErr
		})

		if err != nil {
			log.Printf("Upload failed for chunk %s: %v", job.ChunkID, err)
			w.queue.MarkFailed(ctx, job.ID, job.Attempts, err.Error())
			return
		}
	}

	// Checksum calculation
	var checksumHex string
	contentLen := int64(0)
	if audioBytes != nil {
		hash := sha256.Sum256(audioBytes)
		checksumHex = hex.EncodeToString(hash[:])
		contentLen = int64(len(audioBytes))
	}

	audioDurationMs := len(job.TextPayload) * 50

	// Atomic update block: Commit audio ready, increment narration, spawn timing
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("Failed to begin tx: %v", err)
		w.queue.MarkFailed(ctx, job.ID, job.Attempts, "DB_TX_ERROR")
		return
	}
	defer tx.Rollback()

	updateChunk := `UPDATE audio_chunks SET audio_url = $1, provider_used = $2, actual_duration = $3, status = 'ready', checksum = $4, content_length = $5 WHERE id = $6`
	_, err = tx.ExecContext(ctx, updateChunk, audioURL, successProvider, float64(audioDurationMs)/1000.0, checksumHex, contentLen, job.ChunkID)
	if err != nil {
		w.queue.MarkFailed(ctx, job.ID, job.Attempts, "DB_CHUNK_UPDATE_ERROR")
		return
	}

	_, err = tx.ExecContext(ctx, `UPDATE narrations SET completed_chunks = completed_chunks + 1 WHERE id = $1`, narrationID)
	if err != nil {
		w.queue.MarkFailed(ctx, job.ID, job.Attempts, "DB_NARRATION_UPDATE_ERROR")
		return
	}

	insertTimingQueue := `
		INSERT INTO timing_extraction_queue (chunk_id, text_payload, audio_duration_ms, start_sentence_index, status)
		VALUES ($1, $2, $3, $4, 'queued')
	`
	_, err = tx.ExecContext(ctx, insertTimingQueue, job.ChunkID, job.TextPayload, audioDurationMs, startSentenceIdx)
	if err != nil {
		w.queue.MarkFailed(ctx, job.ID, job.Attempts, "DB_TIMING_QUEUE_ERROR")
		return
	}

	if err = tx.Commit(); err != nil {
		w.queue.MarkFailed(ctx, job.ID, job.Attempts, "DB_COMMIT_ERROR")
		return
	}

	w.queue.MarkComplete(ctx, job.ID)
	log.Printf("Successfully completed audio job %s using %s", job.ID, successProvider)
}
