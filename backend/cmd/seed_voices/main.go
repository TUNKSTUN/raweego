package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("No .env file found, using OS env vars")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL not set. Run this from the backend directory.")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Clear out premium voices (OpenAI / ElevenLabs) as we are Piper-only
	_, err = db.Exec("DELETE FROM voice_packs WHERE name LIKE '%(OpenAI)%' OR name LIKE '%(ElevenLabs)%';")
	if err != nil {
		log.Printf("Failed to delete old voice packs: %v", err)
	}
	_, err = db.Exec("DELETE FROM voices WHERE provider != 'pipertts';")
	if err != nil {
		log.Printf("Failed to delete old voices: %v", err)
	}

	type VoiceSeed struct {
		ProviderVoiceID string
		DisplayName     string
		PackName        string
	}

	seeds := []VoiceSeed{
		{"en_US-amy-medium", "Piper Amy (US)", "Amy (US)"},
		{"en_GB-alan-medium", "Piper Alan (GB)", "Alan (GB)"},
		{"en_US-ryan-medium", "Piper Ryan (US)", "Ryan (US)"},
		{"en_US-libritts-high", "Piper LibriTTS (US)", "LibriTTS (US)"},
		{"en_US-lessac-medium", "Piper Lessac (US)", "Lessac (US)"},
	}

	for _, s := range seeds {
		var voiceID string
		// Upsert voice
		err := db.QueryRow(`
			INSERT INTO voices (provider, provider_voice_id, display_name)
			VALUES ($1, $2, $3)
			ON CONFLICT (provider, provider_voice_id, version) 
			DO UPDATE SET display_name = EXCLUDED.display_name
			RETURNING id
		`, "pipertts", s.ProviderVoiceID, s.DisplayName).Scan(&voiceID)

		if err != nil {
			log.Printf("Failed to insert voice %s: %v", s.DisplayName, err)
			continue
		}

		// Upsert voice pack
		_, err = db.Exec(`
			INSERT INTO voice_packs (name, default_voice_id)
			VALUES ($1, $2)
			ON CONFLICT DO NOTHING
		`, s.PackName, voiceID)

		if err != nil {
			log.Printf("Failed to insert voice pack %s: %v", s.PackName, err)
		} else {
			fmt.Printf("Successfully seeded %s\n", s.PackName)
		}
	}

	fmt.Println("PiperTTS voice seeding complete!")
}
