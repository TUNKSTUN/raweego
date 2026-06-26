# 03. Narration State Machine

A Narration represents a Document bound to a specific Voice Version.

## States
1. `QUEUING`: Generating `audio_chunks` DB rows.
2. `IN_PROGRESS`: Audio is actively being generated across the queue.
3. `PARTIAL_READY`: Enough chunks exist for playback to begin, but generation is still ongoing.
4. `COMPLETED`: All chunks are `READY`.
5. `FAILED`: Critical failure (e.g., insufficient credits).
6. `CANCELLED`: User deleted the document or changed the voice.

## Allowed Transitions
- `QUEUING` -> `IN_PROGRESS` | `FAILED` | `CANCELLED`
- `IN_PROGRESS` -> `PARTIAL_READY` | `COMPLETED` | `FAILED` | `CANCELLED`
- `PARTIAL_READY` -> `COMPLETED` | `FAILED` | `CANCELLED`

## Ownership
- **NarrationBuilder** owns `QUEUING`.
- **VoiceWorker** implicitly drives `IN_PROGRESS` -> `PARTIAL_READY` -> `COMPLETED` by incrementing `completed_chunks++` upon each successful upload.

## Illegal States
- A `COMPLETED` narration with `total_chunks != ready_chunks`. This represents a DB synchronization anomaly.
