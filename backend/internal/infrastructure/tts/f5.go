package tts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/raweego/backend/internal/domain"
)

// F5Provider implements the VoiceProvider interface for a local F5-TTS inference server.
type F5Provider struct {
	apiURL string
	client *http.Client
}

func NewF5Provider() *F5Provider {
	apiURL := os.Getenv("F5_TTS_API_URL")
	if apiURL == "" {
		apiURL = "http://localhost:8000"
	}

	timeoutStr := os.Getenv("F5_TIMEOUT_SECONDS")
	timeoutSecs := 60
	if timeoutStr != "" {
		if val, err := strconv.Atoi(timeoutStr); err == nil {
			timeoutSecs = val
		}
	}

	return &F5Provider{
		apiURL: apiURL,
		client: &http.Client{Timeout: time.Duration(timeoutSecs) * time.Second},
	}
}

// GenerateAudio sends a request to the local F5-TTS server to generate audio.
func (p *F5Provider) GenerateAudio(ctx context.Context, text string, voice domain.Voice) ([]byte, error) {
	reqBody := map[string]interface{}{
		"text":  text,
		"voice": voice.ProviderVoiceID,
	}

	// Parse capabilities JSON string into a map for safe key lookup
	caps := map[string]string{}
	if voice.Capabilities != "" {
		_ = json.Unmarshal([]byte(voice.Capabilities), &caps)
	}

	if refAudio, ok := caps["ref_audio"]; ok {
		reqBody["ref_audio"] = refAudio
	}
	if refText, ok := caps["ref_text"]; ok {
		reqBody["ref_text"] = refText
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("f5: failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/v1/audio/speech", p.apiURL), bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("f5: failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("f5: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("f5: generation failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	audioBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("f5: failed to read response audio: %w", err)
	}

	// Convert WAV to OPUS via ffmpeg to ensure unified output
	cmd := exec.CommandContext(ctx, "./ffmpeg.exe", "-y", "-i", "pipe:0", "-c:a", "libopus", "-b:a", "32k", "-f", "opus", "pipe:1")
	cmd.Stdin = bytes.NewReader(audioBytes)

	var outBuf bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("f5: failed to encode to opus: %v (stderr: %s)", err, errBuf.String())
	}

	return outBuf.Bytes(), nil
}

func (p *F5Provider) GetAvailableVoices(ctx context.Context) ([]domain.Voice, error) {
	// For local F5, you might hardcode or query an endpoint for available reference voices.
	return []domain.Voice{
		{
			Provider:        "f5",
			ProviderVoiceID: "default",
			DisplayName:     "F5 Default",
			IsActive:        true,
		},
	}, nil
}

func (p *F5Provider) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/health", p.apiURL), nil)
	if err != nil {
		return err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("f5 health check failed: %d", resp.StatusCode)
	}
	return nil
}

func (p *F5Provider) GetProviderName() string {
	return "f5"
}

func (p *F5Provider) StreamAudio(ctx context.Context, text string, voice domain.Voice, w io.Writer) error {
	audioBytes, err := p.GenerateAudio(ctx, text, voice)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, bytes.NewReader(audioBytes))
	return err
}
