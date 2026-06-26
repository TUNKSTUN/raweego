# 11. Error Handling & Empty States

The dashboard and player are equipped with explicit empty states, preventing "white screen of death" scenarios.

## Dashboard States (`/dashboard.jsx`)
- **Empty Library:** Displays a `BookOpen` icon with "Your library is empty" / "Upload a document above to get started".
- **Empty Search:** "No matching documents" / "Try a different search term".
- **Upload Errors:** Renders a red error banner (`#ff3366`) below the dropzone if network/validation fails.
- **Document Statuses:** Uses a `StatusBadge` system (`READY`, `PARTIALLY_READY`, `UPLOADING`, `FAILED`) to communicate backend pipeline progress.

## Player States (`/player.jsx`)
- **Loading State:** A full-screen `<AnimatePresence>` loader that uses a `ScatteredBlobs` background and displays specific string statuses (e.g., "Extracting text...", "Triggering Narration Generation...").
- **Fallback Generation:** If the player polls for an audio manifest and receives a 404, it *automatically* triggers `generateAudio()` to recover, rather than just crashing.

## Conclusion
The error handling is robust for a front-end application, heavily relying on polling and auto-recovery rather than throwing raw errors to the user.
