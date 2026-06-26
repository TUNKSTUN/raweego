# 06. Player Architecture

Raweego utilizes `react-native-track-player` combined with a central Zustand `usePlayerStore` to create a globally persistent audio session.

## State Machine

```mermaid
stateDiagram-v2
    [*] --> IDLE
    IDLE --> LOADING : Document Selected
    LOADING --> PLAYING : Chunks Buffered
    PLAYING --> PAUSED : User Pause
    PAUSED --> PLAYING : User Play
    PLAYING --> SEEKING : Tap Sentence
    PAUSED --> SEEKING : Tap Sentence
    SEEKING --> PLAYING : Seek Complete
    PLAYING --> BUFFERING : Network Lag
    BUFFERING --> PLAYING : Chunk Ready
    PLAYING --> ENDED : Document Finished
```

## Mini vs Full Player
- **Mini Player:** An absolute positioned overlay sitting right above the Tab Bar (`app/(main)/_layout.tsx`). It features a tiny scrubber, play/pause, and skip controls.
- **Full Player:** The Document Reader (`/document/[id].tsx`). Tapping the MiniPlayer transitions the user to this screen.

## Persistence & Background
The audio session runs as a bound Android/iOS background service.
- **Lock Screen:** Controls (Play, Pause, Skip) are broadcasted to the native OS via `react-native-track-player`.
- **Playback Modifiers:** `usePlayerStore` caches settings like `speechRate`, `sentenceGap`, and `repeatMode` using MMKV, persisting these between app restarts.

## Playback Model
Unlike a traditional music player (Track 1, Track 2), the store models playback as an array of `sentences` mapped to `currentSentenceIndex`. `react-native-track-player` loads audio chunks, but the UI syncs based on the exact sentence index.
