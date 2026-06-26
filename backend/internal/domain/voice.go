package domain

import (
	"context"
	"io"
	"time"

	"github.com/google/uuid"
)

// AudioProfile dictates generation settings
type AudioProfile struct {
	ID               uuid.UUID `json:"id" db:"id"`
	Name             string    `json:"name" db:"name"`
	SpeechRate       float64   `json:"speech_rate" db:"speech_rate"`
	Pitch            float64   `json:"pitch" db:"pitch"`
	ProviderSettings string    `json:"provider_settings" db:"provider_settings"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
}

// Voice represents a narrator voice
type Voice struct {
	ID              uuid.UUID `json:"id" db:"id"`
	Provider        string    `json:"provider" db:"provider"`
	ProviderVoiceID string    `json:"provider_voice_id" db:"provider_voice_id"`
	Version         int       `json:"version" db:"version"`
	DisplayName     string    `json:"display_name" db:"display_name"`
	Language        string    `json:"language" db:"language"`
	Gender          string    `json:"gender" db:"gender"`
	Accent          string    `json:"accent" db:"accent"`
	Description     string    `json:"description" db:"description"`
	Capabilities    string    `json:"capabilities" db:"capabilities"` // JSONB
	IsActive        bool      `json:"is_active" db:"is_active"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

// VoicePack groups related voices and links to an AudioProfile
type VoicePack struct {
	ID             uuid.UUID  `json:"id" db:"id"`
	Name           string     `json:"name" db:"name"`
	DefaultVoiceID *uuid.UUID `json:"default_voice_id" db:"default_voice_id"`
	AudioProfileID *uuid.UUID `json:"audio_profile_id" db:"audio_profile_id"`
	Metadata       string     `json:"metadata" db:"metadata"`
	IsActive       bool       `json:"is_active" db:"is_active"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
}

// NarrationPreference stores the user's default voice pack for new uploads
type NarrationPreference struct {
	ID          uuid.UUID `json:"id" db:"id"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	VoicePackID uuid.UUID `json:"voice_pack_id" db:"voice_pack_id"`
	IsPreferred bool      `json:"is_preferred" db:"is_preferred"`
}

// AudioManifest is a versioned snapshot
type AudioManifest struct {
	ID              uuid.UUID    `json:"id" db:"id"`
	DocumentID      uuid.UUID    `json:"document_id" db:"document_id"`
	DocumentHash    string       `json:"document_hash" db:"document_hash"`
	VoicePackID     uuid.UUID    `json:"voice_pack_id" db:"voice_pack_id"`
	ManifestVersion int          `json:"manifest_version" db:"manifest_version"`
	ManifestURL     *string      `json:"manifest_url" db:"manifest_url"`
	Chunks          []AudioChunk `json:"chunks" db:"-"`
}

// Narration is the central linking entity
type Narration struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	DocumentID  uuid.UUID  `json:"document_id" db:"document_id"`
	VoicePackID uuid.UUID  `json:"voice_pack_id" db:"voice_pack_id"`
	ManifestID  *uuid.UUID `json:"manifest_id" db:"manifest_id"`
	Status      string     `json:"status" db:"status"` // CREATED, QUEUED, GENERATING, PARTIALLY_READY, READY, FAILED, ARCHIVED
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

// NarrationProgress tracks playback per user per narration
type NarrationProgress struct {
	ID                   uuid.UUID  `json:"id" db:"id"`
	UserID               uuid.UUID  `json:"user_id" db:"user_id"`
	NarrationID          uuid.UUID  `json:"narration_id" db:"narration_id"`
	CurrentSentenceIndex int        `json:"current_sentence_index" db:"current_sentence_index"`
	CurrentChunkID       *uuid.UUID `json:"current_chunk_id" db:"current_chunk_id"`
	CurrentOffsetMs      int        `json:"current_offset_ms" db:"current_offset_ms"`
	UpdatedAt            time.Time  `json:"updated_at" db:"updated_at"`
}

// SentenceTiming JSON struct
type SentenceTiming struct {
	Index    int `json:"index"`
	Offset   int `json:"offset"`
	Duration int `json:"duration"`
}

// AudioChunk represents a time-chunk of sentences
type AudioChunk struct {
	ID                uuid.UUID `json:"id" db:"id"`
	NarrationID       uuid.UUID `json:"narration_id" db:"narration_id"`
	StartSentence     int       `json:"start_sentence" db:"start_sentence"`
	EndSentence       int       `json:"end_sentence" db:"end_sentence"`
	EstimatedDuration *float64  `json:"estimated_duration" db:"estimated_duration"`
	ActualDuration    *float64  `json:"actual_duration" db:"actual_duration"`
	AudioURL          *string   `json:"audio_url" db:"audio_url"`
	ProviderUsed      *string   `json:"provider_used" db:"provider_used"`
	TimingMetadata    *string   `json:"timing_metadata" db:"timing_metadata"` // JSON
	Status            string    `json:"status" db:"status"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

// VoiceProvider defines the interface for all external and internal TTS providers
type VoiceProvider interface {
	GenerateAudio(ctx context.Context, text string, voice Voice) ([]byte, error)
	StreamAudio(ctx context.Context, text string, voice Voice, w io.Writer) error
	GetAvailableVoices(ctx context.Context) ([]Voice, error)
	HealthCheck(ctx context.Context) error
	GetProviderName() string
}

// VoiceGenerationJob represents a job queued for audio generation
type VoiceGenerationJob struct {
	ID          uuid.UUID `json:"id" db:"id"`
	ChunkID     uuid.UUID `json:"chunk_id" db:"chunk_id"`
	TextPayload string    `json:"text_payload" db:"text_payload"`
	Status      string    `json:"status" db:"status"`
	Attempts    int       `json:"attempts" db:"attempts"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}
