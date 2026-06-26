package usecase

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/raweego/backend/internal/domain"
	"github.com/raweego/backend/internal/infrastructure/storage"
)

type PodcastService struct {
	db          *sql.DB
	aiAgent     *AIAgentService
	voiceSvc    *VoiceService
	storageProv storage.StorageProvider
}

func NewPodcastService(db *sql.DB, aiAgent *AIAgentService, voiceSvc *VoiceService, storageProv storage.StorageProvider) *PodcastService {
	return &PodcastService{
		db:          db,
		aiAgent:     aiAgent,
		voiceSvc:    voiceSvc,
		storageProv: storageProv,
	}
}

// GeneratePodcast starts the background job to generate AI script and synthesize audio.
func (s *PodcastService) GeneratePodcast(ctx context.Context, userID, documentID uuid.UUID, title string) (uuid.UUID, error) {
	podcastID := uuid.New()

	_, err := s.db.ExecContext(ctx,
		"INSERT INTO podcasts (id, document_id, user_id, title, status, is_public) VALUES ($1, $2, $3, $4, 'GENERATING', false)",
		podcastID, documentID, userID, title,
	)
	if err != nil {
		return uuid.Nil, err
	}

	go s.runPodcastPipeline(context.Background(), documentID, podcastID)

	return podcastID, nil
}

func (s *PodcastService) runPodcastPipeline(ctx context.Context, documentID, podcastID uuid.UUID) {
	log.Printf("[PodcastService] Starting script generation for %s", podcastID)
	err := s.aiAgent.GeneratePodcastScript(ctx, documentID, podcastID)
	if err != nil {
		log.Printf("[PodcastService] Script generation failed: %v", err)
		s.db.ExecContext(ctx, "UPDATE podcasts SET status = 'FAILED' WHERE id = $1", podcastID)
		return
	}

	log.Printf("[PodcastService] Starting audio synthesis for %s", podcastID)
	err = s.synthesizePodcastAudio(ctx, podcastID)
	if err != nil {
		log.Printf("[PodcastService] Audio synthesis failed: %v", err)
		s.db.ExecContext(ctx, "UPDATE podcasts SET status = 'FAILED' WHERE id = $1", podcastID)
		return
	}

	s.db.ExecContext(ctx, "UPDATE podcasts SET status = 'READY' WHERE id = $1", podcastID)
	log.Printf("[PodcastService] Podcast %s successfully generated", podcastID)
}

func (s *PodcastService) synthesizePodcastAudio(ctx context.Context, podcastID uuid.UUID) error {
	rows, err := s.db.QueryContext(ctx, "SELECT id, speaker_name, text_content FROM podcast_dialogues WHERE podcast_id = $1 ORDER BY line_index ASC", podcastID)
	if err != nil {
		return err
	}
	defer rows.Close()

	type DialogueRow struct {
		ID      uuid.UUID
		Speaker string
		Text    string
	}
	var lines []DialogueRow
	for rows.Next() {
		var row DialogueRow
		if err := rows.Scan(&row.ID, &row.Speaker, &row.Text); err != nil {
			continue
		}
		lines = append(lines, row)
	}

	// For MVP, assign Host A to one provider voice, Host B to another
	hostAVoice := domain.Voice{Provider: "pipertts", ProviderVoiceID: "en_US-lessac-medium"}
	hostBVoice := domain.Voice{Provider: "pipertts", ProviderVoiceID: "en_US-libritts-high"}

	provider, ok := s.voiceSvc.providers["pipertts"]
	if !ok {
		return fmt.Errorf("pipertts provider not found")
	}

	for _, line := range lines {
		voice := hostAVoice
		if line.Speaker == "Host B" || line.Speaker == "Host 2" {
			voice = hostBVoice
		}

		audioBytes, err := provider.GenerateAudio(ctx, line.Text, voice)
		if err != nil {
			log.Printf("Failed to generate voice for line %s: %v", line.ID, err)
			continue
		}

		fileName := fmt.Sprintf("podcasts/%s/line_%s.wav", podcastID, line.ID)
		url, err := s.storageProv.Upload(ctx, fileName, bytes.NewReader(audioBytes), "audio/wav")
		if err != nil {
			log.Printf("Failed to upload audio for line %s: %v", line.ID, err)
			url = fmt.Sprintf("/api/v1/podcasts/audio/%s", line.ID)
		}

		// Update DB to mark as ready
		_, err = s.db.ExecContext(ctx, "UPDATE podcast_dialogues SET status = 'ready', audio_url = $1 WHERE id = $2", url, line.ID)
		if err != nil {
			log.Printf("Failed to update dialogue line %s: %v", line.ID, err)
		}
	}

	return nil
}
