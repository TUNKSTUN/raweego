package usecase

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/raweego/backend/internal/domain"
	"github.com/raweego/backend/internal/infrastructure/queue"
	"github.com/raweego/backend/internal/infrastructure/storage"
)

type VoiceService struct {
	chunkService *ChunkService
	queue        *queue.PostgresQueue
	providers    map[string]domain.VoiceProvider
	storageProv  storage.StorageProvider
	notifSvc     *NotificationService
}

func NewVoiceService(chunkSvc *ChunkService, q *queue.PostgresQueue, provs map[string]domain.VoiceProvider, st storage.StorageProvider, notifSvc *NotificationService) *VoiceService {
	return &VoiceService{
		chunkService: chunkSvc,
		queue:        q,
		providers:    provs,
		storageProv:  st,
		notifSvc:     notifSvc,
	}
}

// RequestAudioChunk handles the logic of cache hits or enqueuing a miss
func (s *VoiceService) RequestAudioChunk(ctx context.Context, narrationID uuid.UUID, start, end int, sentences []string) (*domain.AudioChunk, error) {
	chunk, err := s.chunkService.GetOrCreateChunk(ctx, narrationID, start, end)
	if err != nil {
		return nil, fmt.Errorf("chunk db error: %w", err)
	}

	if chunk.Status == "ready" && chunk.AudioURL != nil {
		// Cache Hit!
		return chunk, nil
	}

	if chunk.Status == "pending" {
		// Enqueue the job
		textPayload := strings.Join(sentences, " ")
		err := s.queue.Enqueue(ctx, chunk.ID, textPayload)
		if err != nil {
			return nil, fmt.Errorf("failed to enqueue chunk generation: %w", err)
		}

		// Update to generating
		// In a real app, we'd have a small DB query here to flip status to 'generating'
		chunk.Status = "generating"
	}

	return chunk, nil
}

// StartWorker loops continuously to process audio generation jobs from PostgresQueue.
func (s *VoiceService) StartWorker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			job, err := s.queue.Dequeue(ctx)
			if err != nil {
				fmt.Printf("[VoiceService] Worker dequeue error: %v\n", err)
				time.Sleep(5 * time.Second)
				continue
			}

			if job == nil {
				// No jobs available, backoff briefly
				time.Sleep(2 * time.Second)
				continue
			}

			err = s.processJob(ctx, job)
			if err != nil {
				fmt.Printf("[VoiceService] Job %s failed: %v\n", job.ID, err)
				s.queue.MarkFailed(ctx, job.ID, job.Attempts, err.Error())
			} else {
				s.queue.MarkComplete(ctx, job.ID)
			}
		}
	}
}

func (s *VoiceService) processJob(ctx context.Context, job *domain.VoiceGenerationJob) error {
	// 1. Fetch chunk details
	chunk, err := s.chunkService.GetChunkByID(ctx, job.ChunkID)
	if err != nil { return err }

	// 2. Determine voice preference (Mocking PiperTTS as standard default)
	voice := domain.Voice{
		Provider:        "pipertts",
		ProviderVoiceID: "en_US-lessac-medium",
	}

	provider, ok := s.providers[voice.Provider]
	if !ok {
		return fmt.Errorf("provider %s not found", voice.Provider)
	}

	s.queue.TransitionToGenerating(ctx, job.ID)

	// 3. Generate Audio bytes directly
	audioBytes, err := provider.GenerateAudio(ctx, job.TextPayload, voice)
	if err != nil { return err }

	s.queue.TransitionToUploading(ctx, job.ID)

	// 4. Upload Audio to Storage
	fileName := fmt.Sprintf("narration/%s/chunk_%s.opus", chunk.NarrationID, chunk.ID)
	url, err := s.storageProv.Upload(ctx, fileName, bytes.NewReader(audioBytes), "audio/ogg")
	if err != nil { return err }

	// 5. Update Chunk State
	chunk.AudioURL = &url
	chunk.Status = "ready"
	providerUsed := provider.GetProviderName()
	chunk.ProviderUsed = &providerUsed
	err = s.chunkService.UpdateChunk(ctx, chunk)
	if err != nil { return err }

	// 6. Notify Client via WebSockets
	s.notifSvc.SendToUser(ctx, uuid.Nil, "chunk_ready", "Chunk Ready", "Audio chunk generated", map[string]interface{}{
		"chunk_id": chunk.ID,
		"narration_id": chunk.NarrationID,
	})

	return nil
}

// ProcessNextChunk simulates triggering the audio generation queue
func (s *VoiceService) ProcessNextChunk(ctx context.Context, docID uuid.UUID) error {
	// Real implementation would enqueue the next un-generated chunk for docID.
	// We rely on background workers and triggers for actual processing.
	return nil
}
