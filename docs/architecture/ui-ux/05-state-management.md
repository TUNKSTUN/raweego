# 05. State Management

The frontend state architecture avoids React Context where possible, favoring centralized, atomic Zustand stores persisted natively via MMKV.

## Zustand Slices (`src/store/`)

| Store | Purpose | Persisted Elements |
|---|---|---|
| `useAuthStore` | Tracks auth session, tokens, and billing entitlements (`is_premium`). | `token`, `user`, `entitlements` |
| `useThemeStore` | Manages manual overrides vs system preferences (`light`/`dark`). | `preference` |
| `usePlayerStore` | Global Audio Playback State (Current sentence, speeds, gaps). | `speechRate`, `sentenceGap`, `paragraphGap`, `repeatMode` |
| `useOfflineStore` | Tracks downloaded documents and global connectivity status. | `downloadedDocs` |
| `useSettingsStore`| Tracks general app preferences (Notifications, Default voices). | `voicePackId`, `offlineOnly` |
| `useWalletStore` | Caches standard vs premium token counts. | `standard`, `premium` |

## Ownership Matrix

- **Theme Ownership:** `useThemeStore` evaluates the final `resolved` theme and injects it into the React Navigation Theme object.
- **Playback Ownership:** `usePlayerStore` completely isolates the React Native Track Player from the UI. UI components never command the track player directly; they update Zustand, and a background service syncs Zustand to the native audio thread.
- **Network / API:** Data fetching is managed via `@tanstack/react-query` (version 5) rather than storing network payloads in Zustand.

## Storage
- **Engine:** `react-native-mmkv`
- **Adapter:** Custom adapter (`mmkvStorage`) binding MMKV directly into Zustand's `persist` middleware, avoiding async bridge serialization latency on startup.
