# 01. Canonical Processing Pipeline

This is the single source of truth for the end-to-end audio processing flow.

| Stage | Purpose | Input | Output | Owner | Failure Modes | Retry/Recovery Strategy | Timeouts |
|---|---|---|---|---|---|---|---|
| **DOCUMENT_UPLOADED** | Initial state of raw file | PDF/Text bytes | `documents` row | Go Backend (API) | Storage fail, DB fail | Client retry on HTTP 500 | 10s API timeout |
| **TEXT_EXTRACTING** | Parsing raw doc to text | `documents.id` | Raw Text String | DocumentWorker | Corrupt PDF | Fatal after 3 tries | 60s timeout |
| **SENTENCES_CREATED** | NLP splitting | Raw Text | `document_sentences` rows | Go Backend | DB transaction fail | Retry API request | 15s timeout |
| **NARRATION_CREATED** | Linking sentences to Voice | `sentences` + `voice_id` | `narrations` row | Go Backend (API) | DB fail | Transaction Rollback | 5s DB timeout |
| **CHUNKS_QUEUED** | Inserting jobs into PG Queue | `narrations.id` | `voice_generation_queue` rows | Go Backend (Queue) | Transaction failure | Dead-letter if enqueue fails | N/A |
| **GENERATING_AUDIO** | TTS API call | Job ID, Text | Audio Bytes (Memory) | VoiceWorker | Provider hang/500, 0-byte audio | Try next fallback provider | Provider-specific context |
| **ENCODING_AUDIO** | ffmpeg conversion to Opus | Audio Bytes | Opus Bytes (Memory) | VoiceWorker | ffmpeg crash/corruption | Retry full job | 30s timeout |
| **UPLOADING_AUDIO** | Pushing Opus to S3 | Opus Bytes | S3 Object URL | VoiceWorker | S3 rate limit/network drop | Retry upload (Idempotent) | 15s timeout |
| **MANIFEST_UPDATE** | Updating narration progress | Job Completion | DB State | VoiceWorker | DB transaction fail | Retry within worker | 5s timeout |
| **TIMING_EXTRACTION** | Generating word-level timings| Audio URL | Timing JSON | TimingWorker | FFmpeg filter fail | Skip and mark `timings_failed` | 45s timeout |
| **READY** | Usable chunk/narration | Status | Client playable | Go Backend | None (Terminal state) | None | N/A |

*Note: LLMOps Python Service exclusively owns generating summaries, flashcards, and insights asynchronously. It does not block or own core sentence splitting.*
