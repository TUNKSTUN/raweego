package tts

import (
	"io"

	"context"
	"fmt"
	"log"
	"time"

	"github.com/raweego/backend/internal/domain"
)

// FailoverProvider implements VoiceProvider and wraps multiple providers
// attempting them in a specific order until one succeeds.
type FailoverProvider struct {
	registry     *ProviderRegistry
	orderedNames []string
}

// NewFailoverProvider creates a new failover provider.
func NewFailoverProvider(registry *ProviderRegistry, orderedNames []string) *FailoverProvider {
	return &FailoverProvider{
		registry:     registry,
		orderedNames: orderedNames,
	}
}

func (p *FailoverProvider) GenerateAudio(ctx context.Context, text string, voice domain.Voice) ([]byte, error) {
	var lastErr error

	for _, name := range p.orderedNames {
		provider, err := p.registry.GetProvider(name)
		if err != nil {
			log.Printf("FailoverProvider: skipping unknown provider %s: %v", name, err)
			continue
		}

		start := time.Now()
		audio, err := provider.GenerateAudio(ctx, text, voice)
		latency := time.Since(start)

		if err == nil && len(audio) > 0 {
			log.Printf("FailoverProvider: success using provider %s (latency: %s, bytes: %d)", name, latency, len(audio))
			return audio, nil
		}

		log.Printf("FailoverProvider: provider %s failed (latency: %s): %v. Trying next...", name, latency, err)
		lastErr = err
	}

	return nil, fmt.Errorf("all TTS providers failed. Last error: %w", lastErr)
}

func (p *FailoverProvider) GetAvailableVoices(ctx context.Context) ([]domain.Voice, error) {
	// Just return from the first healthy provider for now
	for _, name := range p.orderedNames {
		provider, err := p.registry.GetProvider(name)
		if err != nil {
			continue
		}
		if err := provider.HealthCheck(ctx); err == nil {
			return provider.GetAvailableVoices(ctx)
		}
	}
	return []domain.Voice{}, fmt.Errorf("no healthy providers to fetch voices")
}

func (p *FailoverProvider) HealthCheck(ctx context.Context) error {
	// Considered healthy if AT LEAST ONE provider is healthy
	for _, name := range p.orderedNames {
		provider, err := p.registry.GetProvider(name)
		if err == nil {
			if err := provider.HealthCheck(ctx); err == nil {
				return nil
			}
		}
	}
	return fmt.Errorf("all TTS providers are unhealthy")
}

func (p *FailoverProvider) GetProviderName() string {
	return "failover"
}

func (p *FailoverProvider) StreamAudio(ctx context.Context, text string, voice domain.Voice, w io.Writer) error {
	return fmt.Errorf("StreamAudio not implemented for FailoverProvider")
}
