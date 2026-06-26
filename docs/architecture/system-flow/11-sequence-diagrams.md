# 11. Sequence Diagrams

## Canonical Generation Sequence
```mermaid
sequenceDiagram
    participant Worker as VoiceWorker
    participant PG as PostgresQueue
    participant S3 as StorageProvider
    participant TTS as FailoverProvider

    Worker->>PG: Dequeue (FOR UPDATE SKIP LOCKED)
    PG-->>Worker: job (status=processing)
    
    Worker->>Worker: ctx.Done() Check
    
    Worker->>PG: TransitionToGenerating()
    Worker->>TTS: GenerateAudio()
    TTS-->>Worker: Audio Bytes
    
    Worker->>PG: TransitionToEncoding()
    Worker->>Worker: exec.Command(ffmpeg)
    
    Worker->>PG: TransitionToUploading()
    Worker->>S3: Upload()
    S3-->>Worker: S3 URL
    
    Worker->>PG: UPDATE audio_chunks SET status='ready', audio_url=S3_URL
    Worker->>PG: UPDATE narrations SET completed_chunks = completed_chunks + 1
    Worker->>PG: TransitionToReady() (status='completed')
    
    Worker->>PG: INSERT INTO timing_extraction_queue
```
