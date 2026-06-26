package tts

import (
	"context"
	"fmt"
	"io"
	"os"

	openai "github.com/sashabaranov/go-openai"
	"github.com/raweego/backend/internal/domain"
)

// OpenAITTSProvider implements VoiceProvider for OpenAI TTS
type OpenAITTSProvider struct {
	client *openai.Client
}

// NewOpenAITTSProvider initializes the OpenAI client
func NewOpenAITTSProvider() *OpenAITTSProvider {
	apiKey := os.Getenv("OPENAI_API_KEY")
	client := openai.NewClient(apiKey)
	return &OpenAITTSProvider{
		client: client,
	}
}

func (p *OpenAITTSProvider) GetProviderName() string {
	return "openai"
}

// GenerateAudio requests an MP3 from OpenAI's TTS service
func (p *OpenAITTSProvider) GenerateAudio(ctx context.Context, text string, voice domain.Voice) ([]byte, error) {
	// Map provider_voice_id to actual model and voice strings.
	// For simplicity, assume voice.ProviderVoiceID = "tts-1:alloy"
	// In production, you'd parse this or store them separately.
	model := openai.TTSModel1HD
	reqVoice := openai.VoiceAlloy

	// Example parsing, defaulting to TTS-1-HD and Alloy
	// Real implementation would look at voice metadata.

	req := openai.CreateSpeechRequest{
		Model: model,
		Input: text,
		Voice: reqVoice,
		ResponseFormat: openai.SpeechResponseFormatMp3,
	}

	res, err := p.client.CreateSpeech(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("openai CreateSpeech error: %w", err)
	}
	defer res.Close()

	return io.ReadAll(res)
}

// StreamAudio is not directly supported natively as a byte stream in go-openai without reading fully,
// but we simulate it by reading the response body.
func (p *OpenAITTSProvider) StreamAudio(ctx context.Context, text string, voice domain.Voice, w io.Writer) error {
	req := openai.CreateSpeechRequest{
		Model: openai.TTSModel1HD,
		Input: text,
		Voice: openai.VoiceAlloy,
		ResponseFormat: openai.SpeechResponseFormatMp3,
	}

	res, err := p.client.CreateSpeech(ctx, req)
	if err != nil {
		return fmt.Errorf("openai CreateSpeech error: %w", err)
	}
	defer res.Close()

	_, err = io.Copy(w, res)
	return err
}

// GetAvailableVoices returns the static list of OpenAI voices
func (p *OpenAITTSProvider) GetAvailableVoices(ctx context.Context) ([]domain.Voice, error) {
	return []domain.Voice{
		{
			Provider:        "openai",
			ProviderVoiceID: "tts-1:alloy",
			DisplayName:     "OpenAI Alloy",
			Language:        "en-US",
			Gender:          "neutral",
		},
		{
			Provider:        "openai",
			ProviderVoiceID: "tts-1:echo",
			DisplayName:     "OpenAI Echo",
			Language:        "en-US",
			Gender:          "male",
		},
	}, nil
}

// HealthCheck verifies the API key is present
func (p *OpenAITTSProvider) HealthCheck(ctx context.Context) error {
	if os.Getenv("OPENAI_API_KEY") == "" {
		return fmt.Errorf("OPENAI_API_KEY not set")
	}
	return nil
}
