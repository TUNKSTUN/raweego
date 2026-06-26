package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all environment configuration for the backend.
// All fields are populated at startup — no scattered os.Getenv() calls elsewhere.
type Config struct {
	// Server
	Port        string
	Environment string // "development" | "production" | "test"

	// Database
	DatabaseURL string

	// Auth
	SupabaseJWTSecret string

	// AI
	OpenAIKey string

	// TTS
	ElevenLabsKey string
	F5APIURL      string
	F5TimeoutSecs int

	// Payments
	StripeSecretKey     string
	StripeWebhookSecret string
	StripeSuccessURL    string
	StripeCancelURL     string

	// Storage (Cloudflare R2 / S3)
	R2AccountID  string
	R2AccessKey  string
	R2SecretKey  string
	R2BucketName string
	R2Endpoint   string
	R2PublicURL  string

	// Observability
	SentryDSN string

	// Security
	EncryptionKey string

	// Features
	MaxUploadSizeMB int64

	// Notifications
	ExpoPushAccessToken string

	// CORS
	AllowedOrigins []string
}

// Load reads and validates all environment variables.
// Call once at startup. Panics on missing required vars in production.
func Load() (*Config, error) {
	env := getEnv("ENVIRONMENT", "development")

	cfg := &Config{
		Port:                getEnv("PORT", "3000"),
		Environment:         env,
		DatabaseURL:         mustEnv("DATABASE_URL"),
		SupabaseJWTSecret:   getEnv("SUPABASE_JWT_SECRET", ""),
		OpenAIKey:           os.Getenv("OPENAI_API_KEY"),
		ElevenLabsKey:       os.Getenv("ELEVENLABS_API_KEY"),
		F5APIURL:            getEnv("F5_TTS_API_URL", "http://localhost:8000"),
		F5TimeoutSecs:       getEnvInt("F5_TIMEOUT_SECONDS", 60),
		StripeSecretKey:     os.Getenv("STRIPE_SECRET_KEY"),
		StripeWebhookSecret: os.Getenv("STRIPE_WEBHOOK_SECRET"),
		StripeSuccessURL:    getEnv("STRIPE_SUCCESS_URL", "https://raweego.com/success"),
		StripeCancelURL:     getEnv("STRIPE_CANCEL_URL", "https://raweego.com/cancel"),
		R2AccountID:         os.Getenv("R2_ACCOUNT_ID"),
		R2AccessKey:         os.Getenv("R2_ACCESS_KEY_ID"),
		R2SecretKey:         os.Getenv("R2_SECRET_ACCESS_KEY"),
		R2BucketName:        os.Getenv("R2_BUCKET_NAME"),
		R2Endpoint:          os.Getenv("R2_ENDPOINT"),
		R2PublicURL:         os.Getenv("R2_PUBLIC_URL"),
		SentryDSN:           os.Getenv("SENTRY_DSN"),
		EncryptionKey:       getEnv("ENCRYPTION_KEY", "change-me-in-production"),
		MaxUploadSizeMB:     int64(getEnvInt("MAX_UPLOAD_SIZE_MB", 50)),
		ExpoPushAccessToken: os.Getenv("EXPO_PUSH_ACCESS_TOKEN"),
	}

	// CORS origins
	if env == "production" {
		cfg.AllowedOrigins = []string{
			"https://raweego.com",
			"https://app.raweego.com",
			"https://admin.raweego.com",
		}
	} else {
		cfg.AllowedOrigins = []string{"*"}
	}

	// Production guards
	if env == "production" {
		if cfg.EncryptionKey == "change-me-in-production" {
			return nil, fmt.Errorf("ENCRYPTION_KEY must be set in production")
		}
		if cfg.SupabaseJWTSecret == "" {
			return nil, fmt.Errorf("SUPABASE_JWT_SECRET must be set in production")
		}
	}

	return cfg, nil
}

// IsProduction returns true when running in production mode.
func (c *Config) IsProduction() bool { return c.Environment == "production" }

// IsDevelopment returns true in dev mode.
func (c *Config) IsDevelopment() bool { return c.Environment == "development" }

// ─── Helpers ─────────────────────────────────────────────────────────────────

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("[config] required environment variable %q is not set", key))
	}
	return v
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}
