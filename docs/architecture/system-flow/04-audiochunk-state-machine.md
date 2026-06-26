# 04. Audio Chunk State Machine

Tracks the lifecycle of the physical audio file and its metadata.

## States
1. `PENDING`: Waiting for VoiceWorker to pick up.
2. `GENERATING`: TTS provider call is active.
3. `ENCODING`: ffmpeg processing.
4. `UPLOADING`: Streaming bytes to S3.
5. `TIMING_EXTRACTING`: Aligning text to audio.
6. `READY`: Opus file in S3, length validated.
7. `FAILED`: Terminal failure (after 3 retries).
8. `CANCELLED`: Interrupted mid-flight due to `ctx.Done()`.

## Audio Metadata & Integrity Verification
Every chunk must store integrity metadata:
- `checksum`: `sha256(opus_bytes)`
- `content_length`: integer size in bytes
- `content_type`: `audio/ogg; codecs=opus`
- `provider_used`: The specific TTS provider that succeeded.

Integrity Validation: After upload, verify `S3.HeadObject` matches the DB `content_length` and `checksum` to catch truncated uploads or ffmpeg corruption.

## Timing Modifiers (Independent)
- `timings_status`: `pending` -> `processing` -> `ready` | `failed`

## Allowed Transitions
- `PENDING` -> `GENERATING` | `CANCELLED`
- `GENERATING` -> `ENCODING` | `FAILED` | `CANCELLED`
- `ENCODING` -> `UPLOADING` | `FAILED` | `CANCELLED`
- `UPLOADING` -> `TIMING_EXTRACTING` | `READY` | `FAILED` | `CANCELLED`
- `TIMING_EXTRACTING` -> `READY`

## Recovery States
- If `ENCODING` or `UPLOADING` fails, the state transitions back to `PENDING` via the Job State Machine.

## Ownership
- **VoiceWorker** owns `PENDING` -> `GENERATING` -> `ENCODING` -> `UPLOADING`. It directly inserts the Timing job upon chunk success.
- **TimingWorker** owns `TIMING_EXTRACTING`.
- **Backend** owns `READY`.
