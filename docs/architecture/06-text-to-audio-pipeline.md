# Text to Audio Pipeline

This documents the exact implementation of the Text to Audio generation based on actual code.

## 1. Upload & Text Processing
- **Functions:** *UNKNOWN* (Document upload routes were listed but exact sentence splitting functions are not fully audited. `github.com/ledongthuc/pdf` dependency suggests PDF parsing happens in Go backend).
- **Files:** `backend/go.mod`
- **State Changes:** Inserts document rows into `documents` and `document_sentences`. 

## 2. Queueing
- **Functions:** `PostgresQueue.EnqueueWithPriority`
- **Files:** `backend/internal/infrastructure/queue/postgres_queue.go`
- **State Changes:** Row inserted into `voice_generation_queue` with `status = 'queued'`.

## 3. Audio Generation Worker (Dequeue)
- **Functions:** `VoiceWorker.processNextJob`, `PostgresQueue.Dequeue`
- **Files:** `backend/internal/infrastructure/queue/worker.go`, `backend/internal/infrastructure/queue/postgres_queue.go`
- **Communication:** DB Polling with `FOR UPDATE SKIP LOCKED`.
- **State Changes:** Job updated to `status = 'processing'`, `attempts = attempts + 1`.

## 4. TTS Generation & Failover
- **Functions:** `FailoverProvider.GenerateAudio`
- **Files:** `backend/internal/infrastructure/queue/worker.go`, `backend/internal/infrastructure/tts/failover.go`
- **Communication:** HTTP REST or gRPC to Python Workers (F5, PiperTTS, ElevenLabs, OpenAI).
- **Audio Processing:** Uses `exec.Command` with local `./ffmpeg.exe` to convert WAV/raw PCM to Opus.
  - *Evidence:* `backend/internal/infrastructure/tts/f5.go`

## 5. Storage
- **Functions:** `StorageProvider.Upload`
- **Files:** `backend/internal/infrastructure/storage/*.go`, `backend/internal/infrastructure/queue/worker.go`
- **Dependencies:** `github.com/aws/aws-sdk-go-v2`
- **State Changes:** File uploaded to S3-compatible storage.

## 6. DB Update & Next Stage
- **State Changes:** `audio_chunks` row updated with `audio_url`, `provider_used`, `actual_duration`, `status = 'ready'`. Job marked as completed in `voice_generation_queue`.
- **Chaining:** Job is inserted into `timing_extraction_queue`.

## 7. Streaming & Playback
- **Communication:** Mobile App requests `GET /api/v1/narrations/continue`. It streams directly from the returned Storage URLs.
- **Dependencies:** `react-native-track-player`.
- **Evidence:** `mobile/package.json`, `docs/architecture.md`.
