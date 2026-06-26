# 12. Refactor TODOs for Atomicity & Ownership

To enforce the state machines designed in this flow, the following refactors are necessary strictly using the Go/Postgres architecture.

## 1. Unsafe Boundary: Upload -> DB Update
**Problem:** Currently `StorageProv.Upload()` executes, and then the DB `audio_chunks` is updated. If the DB update fails, the S3 file is orphaned and the job is retried, resulting in double generation.
**Refactor:** Implement S3 Key predictability. Before generating audio, check if `bucket/narration_{id}/chunk_{index}.opus` exists. If it does, skip generation and just update the DB. This makes the upload boundary idempotent.

## 2. Ownership Refactor: Eradicate Pollers
**Problem:** Polling architectures create unnecessary load and latency (e.g. TimingDispatcher, ManifestBuilder).
**Refactor:** 
- **Manifest Updates:** `VoiceWorker` increments `completed_chunks++` directly inside its success transaction. The `ManifestBuilder` daemon is removed.
- **Timing Extraction:** `VoiceWorker` inserts the job directly into `timing_extraction_queue` immediately after marking the audio `ready`. If the insert fails, the worker retries it. The `TimingDispatcher` daemon is removed.

## 3. Strict State Enforcement
**Problem:** Any routine can generically call `Update(status)`.
**Refactor:** Wrap `PostgresQueue` in a strict Go interface. Remove all generic `Update()` calls. Implement strict transition functions:
- `TransitionToGenerating()`
- `TransitionToEncoding()`
- `TransitionToUploading()`
- `TransitionToReady()`

Each function must include SQL guards: `UPDATE ... WHERE current_stage='encoding'`. This guarantees illegal transitions are impossible.

## 4. Atomic Stage Wrapper (`RunStage`)
**Problem:** Generating, Encoding, and Uploading manually update DB states, handle heartbeats, log metrics, and check `ctx.Done()`, resulting in duplicated boilerplate.
**Refactor:** Introduce an atomic wrapper:
```go
func RunStage(ctx context.Context, stageName string, timeout time.Duration, fn func() error) error
```
This wrapper automatically handles:
- Transitioning `current_stage`
- Logging to the `stage_history` table (recording durations)
- Checking `ctx.Done()` for cancellations
- Executing heartbeats
- Emitting structured logs and metrics
- Capturing errors

## 5. Encoding Output Validation
**Problem:** ffmpeg can return HTTP 200 exits but produce corrupted or zero-byte Opus files, poisoning the storage layer.
**Refactor:** After ffmpeg encoding completes (and before `RunStage` transitions to uploading), strictly validate the byte array:
```go
if len(opusBytes) < 1024 {
    return ErrInvalidAudio
}
// Optionally check opus duration headers if > 0
```
