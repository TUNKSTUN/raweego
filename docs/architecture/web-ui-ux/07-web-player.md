# 07. Web Player Experience

The Web Player (`/player.jsx`) is significantly more advanced in its UX than the mobile app's legacy player, acting as a "Teleprompter".

## Core Mechanics
- **Audio Engine:** Uses standard HTML5 `<audio>` tags.
- **Streaming:** Instead of waiting for a massive MP3, it streams chunked audio directly from `/api/v1/narrations/stream/:id` and aggressively preloads the next 2 chunks in hidden audio tags to prevent buffering.
- **Teleprompter UI:** Instead of scrolling a static document, the text is massive (`clamp` sized) and centers vertically. Sentences are highlighted as they are spoken.

## Synchronization Hack
Unlike the mobile app which uses native OS TTS boundary events, the Web Player uses a clever mathematical approximation:
- It uses a `SentenceHighlighter` component.
- It calculates the total characters in the chunk.
- It maps the `audioTime / duration` ratio to the character index.
- *Result:* It highlights sentences roughly in sync with the audio duration without needing explicit backend word-level timestamps.

## Controls & Features
- **Speed & Font Size:** Accessible via a `<Sheet>` settings menu.
- **TOC:** A "Where are we?" drawer to jump chapters.
- **Voice Switching:** Allows users to change the narrator voice, which forces the backend to regenerate the chunk queue.

## Discrepancies vs Mobile
- **Better Reading UX:** The web player actually highlights text, whereas the legacy mobile app did not.
- **Less Robust Backgrounding:** Being HTML5, background audio on mobile browsers will suffer compared to the native `react-native-track-player`.
