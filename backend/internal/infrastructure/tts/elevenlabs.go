package tts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/raweego/backend/internal/domain"
)

type ElevenLabsProvider struct {
	apiKey string
	client *http.Client
}

func NewElevenLabsProvider() *ElevenLabsProvider {
	return &ElevenLabsProvider{
		apiKey: os.Getenv("ELEVENLABS_API_KEY"),
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (p *ElevenLabsProvider) GenerateAudio(ctx context.Context, text string, voice domain.Voice) ([]byte, error) {
	apiKey := p.apiKey
	if customKey, ok := ctx.Value("custom_elevenlabs_key").(string); ok && customKey != "" {
		apiKey = customKey
	}

	if apiKey == "" {
		return nil, fmt.Errorf("ELEVENLABS_API_KEY is not set")
	}

	payload := map[string]interface{}{
		"text":     text,
		"model_id": "eleven_multilingual_v2",
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://api.elevenlabs.io/v1/text-to-speech/%s?output_format=mp3_44100_64", voice.ProviderVoiceID)

	var lastErr error
	var audioBytes []byte

	for attempt := 1; attempt <= 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
		if err != nil {
			return nil, err
		}

		req.Header.Set("xi-api-key", apiKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "audio/mpeg")

		resp, err := p.client.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("elevenlabs API returned status: %d", resp.StatusCode)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		audioBytes, err = io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		return audioBytes, nil
	}

	return nil, fmt.Errorf("elevenlabs generation failed after 3 attempts: %v", lastErr)
}

func (p *ElevenLabsProvider) GetAvailableVoices(ctx context.Context) ([]domain.Voice, error) {
	// Typically we'd call GET /v1/voices here
	return []domain.Voice{}, nil
}

func (p *ElevenLabsProvider) HealthCheck(ctx context.Context) error {
	if p.apiKey == "" {
		return fmt.Errorf("missing api key")
	}
	return nil
}

func (p *ElevenLabsProvider) GetProviderName() string {
	return "elevenlabs"
}

func (p *ElevenLabsProvider) StreamAudio(ctx context.Context, text string, voice domain.Voice, w io.Writer) error {
	audioBytes, err := p.GenerateAudio(ctx, text, voice)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, bytes.NewReader(audioBytes))
	return err
}
