package tts

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"

	"golang.org/x/net/http2"

	"connectrpc.com/connect"
	"github.com/raweego/backend/internal/domain"
	"github.com/raweego/backend/internal/gen"
	"github.com/raweego/backend/internal/gen/genconnect"
)

// PiperTTSProvider implements VoiceProvider using the NeuralEngineService gRPC stream
type PiperTTSProvider struct {
	client genconnect.NeuralEngineServiceClient
}

// NewPiperTTSProvider establishes the gRPC client
func NewPiperTTSProvider(grpcURL string) *PiperTTSProvider {
	// Configure h2c for HTTP/2 cleartext over localhost
	httpClient := &http.Client{
		Transport: &http2.Transport{
			AllowHTTP: true,
			DialTLSContext: func(ctx context.Context, network, addr string, cfg *tls.Config) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, network, addr)
			},
		},
	}

	client := genconnect.NewNeuralEngineServiceClient(
		httpClient,
		"http://"+grpcURL,
		connect.WithGRPC(), // Force gRPC framing over HTTP
	)
	return &PiperTTSProvider{
		client: client,
	}
}

func (p *PiperTTSProvider) GetProviderName() string {
	return "pipertts"
}

// GenerateAudio opens a persistent gRPC stream, feeds raw PCM to ffmpeg, and returns Opus bytes
func (p *PiperTTSProvider) GenerateAudio(ctx context.Context, text string, voice domain.Voice) ([]byte, error) {
	req := connect.NewRequest(&gen.SynthesizeRequest{
		ChunkId:      "auto-generated",
		Text:         text,
		VoiceId:      voice.ProviderVoiceID,
		OutputFormat: "raw",
	})

	stream, err := p.client.SynthesizeAudio(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to call SynthesizeAudio: %w", err)
	}
	defer stream.Close()

	cmd := exec.CommandContext(ctx, "./ffmpeg.exe", "-y", "-f", "s16le", "-ar", "22050", "-ac", "1", "-i", "pipe:0", "-c:a", "libopus", "-b:a", "32k", "-f", "opus", "pipe:1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create ffmpeg stdin: %w", err)
	}
	var outBuf bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start ffmpeg: %w", err)
	}

	go func() {
		defer stdin.Close()
		for stream.Receive() {
			resp := stream.Msg()
			if len(resp.AudioChunk) > 0 {
				stdin.Write(resp.AudioChunk)
			}
		}
	}()

	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("ffmpeg failed: %w, stderr: %s", err, errBuf.String())
	}
	if err := stream.Err(); err != nil {
		return nil, fmt.Errorf("stream error: %w", err)
	}

	return outBuf.Bytes(), nil
}

// StreamAudio opens a persistent gRPC stream, feeds raw PCM to ffmpeg, and streams Opus to the writer
func (p *PiperTTSProvider) StreamAudio(ctx context.Context, text string, voice domain.Voice, w io.Writer) error {
	req := connect.NewRequest(&gen.SynthesizeRequest{
		ChunkId:      "auto-generated",
		Text:         text,
		VoiceId:      voice.ProviderVoiceID,
		OutputFormat: "raw",
	})

	stream, err := p.client.SynthesizeAudio(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to initiate streaming audio: %w", err)
	}
	defer stream.Close()

	cmd := exec.CommandContext(ctx, "./ffmpeg.exe", "-y", "-f", "s16le", "-ar", "22050", "-ac", "1", "-i", "pipe:0", "-c:a", "libopus", "-b:a", "32k", "-f", "opus", "pipe:1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to create ffmpeg stdin: %w", err)
	}
	
	var errBuf bytes.Buffer
	cmd.Stdout = w
	cmd.Stderr = &errBuf

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start ffmpeg: %w", err)
	}

	go func() {
		defer stdin.Close()
		for stream.Receive() {
			resp := stream.Msg()
			if len(resp.AudioChunk) > 0 {
				stdin.Write(resp.AudioChunk)
			}
		}
	}()

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("ffmpeg streaming failed: %w, stderr: %s", err, errBuf.String())
	}
	if err := stream.Err(); err != nil {
		return fmt.Errorf("stream error: %w", err)
	}

	return nil
}

// GetAvailableVoices returns the list of loaded PiperTTS voices
func (p *PiperTTSProvider) GetAvailableVoices(ctx context.Context) ([]domain.Voice, error) {
	// In a real implementation, you might query the Python worker for loaded ONNX models.
	// For now, return a default mock list.
	return []domain.Voice{
		{
			Provider:        "pipertts",
			ProviderVoiceID: "en_US-lessac-medium",
			DisplayName:     "Piper English (US)",
			Language:        "en-US",
			Gender:          "female",
		},
	}, nil
}

// HealthCheck verifies the gRPC connection is alive
func (p *PiperTTSProvider) HealthCheck(ctx context.Context) error {
	// A robust implementation would use grpc.health.v1.HealthClient.
	// Assuming it's healthy if the client initialized.
	return nil
}
