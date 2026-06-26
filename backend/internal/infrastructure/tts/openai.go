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

type OpenAIProvider struct {
	apiKey string
	client *http.Client
}

func NewOpenAIProvider() *OpenAIProvider {
	return &OpenAIProvider{
		apiKey: os.Getenv("OPENAI_API_KEY"),
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (p *OpenAIProvider) GenerateAudio(ctx context.Context, text string, voice domain.Voice) ([]byte, error) {
	if p.apiKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY is not set")
	}

	model := "tts-1"
	// Parse capabilities JSON string into a map for safe key lookup
	caps := map[string]string{}
	if voice.Capabilities != "" {
		_ = json.Unmarshal([]byte(voice.Capabilities), &caps)
	}
	if m, ok := caps["model"]; ok {
		model = m
	}

	payload := map[string]interface{}{
		"model":           model,
		"input":           text,
		"voice":           voice.ProviderVoiceID,
		"response_format": "opus",
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	var lastErr error
	var audioBytes []byte

	for attempt := 1; attempt <= 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/audio/speech", bytes.NewBuffer(body))
		if err != nil {
			return nil, err
		}

		req.Header.Set("Authorization", "Bearer "+p.apiKey)
		req.Header.Set("Content-Type", "application/json")

		resp, err := p.client.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("openai API returned status: %d", resp.StatusCode)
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

	return nil, fmt.Errorf("openai generation failed after 3 attempts: %v", lastErr)
}

func (p *OpenAIProvider) GetAvailableVoices(ctx context.Context) ([]domain.Voice, error) {
	// OpenAI voices are static for now
	return []domain.Voice{}, nil
}

func (p *OpenAIProvider) HealthCheck(ctx context.Context) error {
	if p.apiKey == "" {
		return fmt.Errorf("missing api key")
	}
	return nil
}

func (p *OpenAIProvider) GetProviderName() string {
	return "openai"
}

func (p *OpenAIProvider) StreamAudio(ctx context.Context, text string, voice domain.Voice, w io.Writer) error {
	return fmt.Errorf("StreamAudio not implemented for OpenAIProvider")
}
