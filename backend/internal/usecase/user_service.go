package usecase

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/google/uuid"
	"github.com/raweego/backend/internal/domain"
)

type UserService struct {
	db *sql.DB
}

func NewUserService(db *sql.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) GetWallet(ctx context.Context, userID uuid.UUID) (*domain.UserWallet, error) {
	var wallet domain.UserWallet
	query := `SELECT user_id, standard_credits, premium_credits, updated_at FROM user_wallets WHERE user_id = $1`
	err := s.db.QueryRowContext(ctx, query, userID).Scan(&wallet.UserID, &wallet.StandardCredits, &wallet.PremiumCredits, &wallet.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}
	return &wallet, nil
}

func (s *UserService) GetSettings(ctx context.Context, userID uuid.UUID) (*domain.UserSettings, error) {
	var settings domain.UserSettings
	query := `
		SELECT id, user_id, speech_rate, sentence_gap, paragraph_gap, widget_enabled, use_premium_narrator, elevenlabs_api_key_encrypted, created_at, updated_at
		FROM settings WHERE user_id = $1
	`
	err := s.db.QueryRowContext(ctx, query, userID).Scan(
		&settings.ID, &settings.UserID, &settings.SpeechRate, &settings.SentenceGap, &settings.ParagraphGap, &settings.WidgetEnabled,
		&settings.UsePremiumNarrator, &settings.ElevenLabsAPIKeyEncrypted, &settings.CreatedAt, &settings.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			// If settings don't exist, return defaults
			return &domain.UserSettings{UsePremiumNarrator: false}, nil
		}
		return nil, err
	}
	return &settings, nil
}

// UpdateTTSSettings updates the user's TTS preferences and encrypts their API key if provided.
func (s *UserService) UpdateTTSSettings(ctx context.Context, userID uuid.UUID, usePremium bool, apiKey *string) error {
	var err error
	if apiKey != nil && *apiKey != "" {
		// Encrypt with pgcrypto
		query := `
			INSERT INTO settings (user_id, use_premium_narrator, elevenlabs_api_key_encrypted, updated_at)
			VALUES ($1, $2, PGP_SYM_ENCRYPT($3, $4), NOW())
			ON CONFLICT (user_id) DO UPDATE SET 
				use_premium_narrator = EXCLUDED.use_premium_narrator,
				elevenlabs_api_key_encrypted = EXCLUDED.elevenlabs_api_key_encrypted,
				updated_at = NOW()
		`
		encryptionKey := os.Getenv("ENCRYPTION_KEY")
		if encryptionKey == "" {
			encryptionKey = "default-dev-key-change-in-prod"
		}
		_, err = s.db.ExecContext(ctx, query, userID, usePremium, *apiKey, encryptionKey)
	} else {
		// Update without touching key, or set key to NULL if explicitly removed?
		// For simplicity, we just update the toggle.
		query := `
			INSERT INTO settings (user_id, use_premium_narrator, updated_at)
			VALUES ($1, $2, NOW())
			ON CONFLICT (user_id) DO UPDATE SET 
				use_premium_narrator = EXCLUDED.use_premium_narrator,
				updated_at = NOW()
		`
		_, err = s.db.ExecContext(ctx, query, userID, usePremium)
	}
	return err
}

func (s *UserService) DeductCredits(ctx context.Context, userID uuid.UUID, amount int64, isPremium bool) error {
	var query string
	if isPremium {
		query = `UPDATE user_wallets SET premium_credits = premium_credits - $1 WHERE user_id = $2 AND premium_credits >= $1`
	} else {
		query = `UPDATE user_wallets SET standard_credits = standard_credits - $1 WHERE user_id = $2 AND standard_credits >= $1`
	}
	res, err := s.db.ExecContext(ctx, query, amount, userID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("insufficient credits")
	}
	return nil
}

func (s *UserService) GetDecryptedElevenLabsKey(ctx context.Context, userID uuid.UUID) (string, error) {
	query := `SELECT PGP_SYM_DECRYPT(elevenlabs_api_key_encrypted, $2) FROM settings WHERE user_id = $1`
	encryptionKey := os.Getenv("ENCRYPTION_KEY")
	if encryptionKey == "" {
		encryptionKey = "default-dev-key-change-in-prod"
	}

	var key string
	err := s.db.QueryRowContext(ctx, query, userID, encryptionKey).Scan(&key)
	if err != nil {
		return "", err
	}
	return key, nil
}
