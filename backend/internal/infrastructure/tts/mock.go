package tts

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/raweego/backend/internal/domain"
)

type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (p *MockProvider) GenerateAudio(ctx context.Context, text string, voice domain.Voice) ([]byte, error) {
	time.Sleep(500 * time.Millisecond)
	return []byte("mock audio data for: " + text), nil
}

func (p *MockProvider) GetAvailableVoices(ctx context.Context) ([]domain.Voice, error) {
	return []domain.Voice{
		{
			ID:              uuid.New(),
			Provider:        "mock",
			ProviderVoiceID: "mock-voice-1",
			DisplayName:     "Mock Voice 1",
			Language:        "en",
			Gender:          "neutral",
			IsActive:        true,
		},
	}, nil
}

func (p *MockProvider) HealthCheck(ctx context.Context) error {
	return nil
}

func (p *MockProvider) GetProviderName() string {
	return "mock"
}

func (p *MockProvider) StreamAudio(ctx context.Context, text string, voice domain.Voice, w io.Writer) error {
	return fmt.Errorf("StreamAudio not implemented for MockProvider")
}
