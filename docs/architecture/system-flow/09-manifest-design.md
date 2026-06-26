# 09. Manifest Design (Single Source of Truth)

The Manifest is a JSON or structured DB projection that prevents state-splitting across tables. It answers exactly whether a narration is playable.

## Data Structure (`narrations` table projection)
```json
{
  "narration_id": "uuid",
  "document_id": "uuid",
  "voice_profile_id": "uuid",
  "version": 2,
  "progress": {
    "total_chunks": 150,
    "generated_chunks": 140,
    "failed_chunks": 0,
    "percent_complete": 93
  },
  "status": {
    "is_playable": true,
    "is_generating": true,
    "last_error": null
  },
  "chunks": [
    {
      "chunk_id": "uuid",
      "index": 0,
      "audio_url": "https://s3...",
      "status": "ready",
      "timings_status": "ready"
    }
  ]
}
```

## Immutable Versioning
- **Crucial Rule:** If a user changes a voice, the existing Narration is NOT overwritten.
- Instead, `version` is incremented (e.g., `version=2`). 
- A new `audio_manifest_v2` is generated.
- The old chunks belong to `version=1` and are garbage collected later. This ensures `VoiceWorker` races do not corrupt the audio timeline.

## Guarantees
- `is_playable` is true if the first N chunks are `ready`.
- Progress is explicitly incremented (`completed_chunks++`) by the `VoiceWorker` synchronously upon chunk success.
