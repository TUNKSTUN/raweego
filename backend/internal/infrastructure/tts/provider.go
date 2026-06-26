package tts

import (
	"fmt"
	"github.com/raweego/backend/internal/domain"
)

// ProviderRegistry manages all registered TTS providers
type ProviderRegistry struct {
	providers map[string]domain.VoiceProvider
}

// NewProviderRegistry creates a new registry
func NewProviderRegistry() *ProviderRegistry {
	return &ProviderRegistry{
		providers: make(map[string]domain.VoiceProvider),
	}
}

// Register adds a provider to the registry
func (r *ProviderRegistry) Register(p domain.VoiceProvider) {
	r.providers[p.GetProviderName()] = p
}

// GetProvider retrieves a provider by name
func (r *ProviderRegistry) GetProvider(name string) (domain.VoiceProvider, error) {
	p, ok := r.providers[name]
	if !ok {
		return nil, fmt.Errorf("provider %s not found", name)
	}
	return p, nil
}

// Providers returns all registered providers
func (r *ProviderRegistry) Providers() []domain.VoiceProvider {
	providers := make([]domain.VoiceProvider, 0, len(r.providers))
	for _, p := range r.providers {
		providers = append(providers, p)
	}
	return providers
}
