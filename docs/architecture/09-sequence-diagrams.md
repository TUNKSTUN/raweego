# Sequence Diagrams

These diagrams map out verified code flows.

## Audio Generation Sequence

```mermaid
sequenceDiagram
    participant Worker as Go VoiceWorker
    participant DB as Postgres Queue
    participant Failover as TTS Failover
    participant Provider as TTS Service (Piper/F5)
    participant FFmpeg as Local FFmpeg
    participant S3 as Object Storage

    Worker->>DB: Dequeue (SKIP LOCKED)
    DB-->>Worker: job_id, text
    Worker->>Failover: GenerateAudio(text, voice)
    
    Failover->>Provider: POST /v1/audio/speech (or gRPC)
    alt Service Down
        Provider-->>Failover: HTTP 500 / Timeout
        Failover->>Failover: Try next provider
    end
    
    Provider-->>Failover: Raw Audio Bytes (WAV/PCM)
    Failover->>FFmpeg: exec.Command(pipe:0)
    FFmpeg-->>Failover: Opus Bytes
    Failover-->>Worker: Opus Bytes
    
    Worker->>S3: Upload()
    S3-->>Worker: Audio URL
    
    Worker->>DB: Update audio_chunks (status='ready')
    Worker->>DB: Insert into timing_extraction_queue
```

## Authentication

```mermaid
sequenceDiagram
    participant User
    participant App as Mobile/Web App
    participant Backend as Go API
    participant DB as Postgres

    Note over User, DB: UNKNOWN: Precise Auth flow not fully audited. Likely JWT based (github.com/golang-jwt/jwt/v5 found in go.mod).
```
