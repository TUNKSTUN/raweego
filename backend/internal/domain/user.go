package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserWallet struct {
	UserID          uuid.UUID `json:"user_id" db:"user_id"`
	StandardCredits int64     `json:"standard_credits" db:"standard_credits"`
	PremiumCredits  int64     `json:"premium_credits" db:"premium_credits"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

type UserSettings struct {
	ID                        uuid.UUID `json:"id" db:"id"`
	UserID                    uuid.UUID `json:"user_id" db:"user_id"`
	SpeechRate                float32   `json:"speech_rate" db:"speech_rate"`
	SentenceGap               int       `json:"sentence_gap" db:"sentence_gap"`
	ParagraphGap              int       `json:"paragraph_gap" db:"paragraph_gap"`
	WidgetEnabled             bool      `json:"widget_enabled" db:"widget_enabled"`
	UsePremiumNarrator        bool      `json:"use_premium_narrator" db:"use_premium_narrator"`
	ElevenLabsAPIKeyEncrypted []byte    `json:"-" db:"elevenlabs_api_key_encrypted"`
	CreatedAt                 time.Time `json:"created_at" db:"created_at"`
	UpdatedAt                 time.Time `json:"updated_at" db:"updated_at"`
}
