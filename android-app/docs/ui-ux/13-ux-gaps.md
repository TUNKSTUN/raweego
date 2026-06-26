# 13. Missing UX (Gaps)

This document outlines explicitly stubbed, placeholder, or completely missing User Experience flows discovered during the static analysis of the frontend codebase.

## 1. Upload & Processing Granularity
- **Missing:** Byte-level upload progress bar.
- **Missing:** Granular states for backend processing (Extracting -> Chunking -> Generating -> Encoding). The UI only understands `processing` vs `ready`.
- **Missing:** Error/Failed state for uploaded documents in the UI cards.

## 2. Reading Synchronization
- **Missing:** There is no synchronized text-highlighting interface. The Document screen (`/document/[id].tsx`) acts as a menu to start playback, but does not display the actual sentences as they are spoken.

## 3. Mini Player Gestures
- **Missing:** The `<MiniPlayer />` lacks swipe gestures (e.g., swipe up to expand, swipe down to dismiss) relying entirely on explicit taps on the "X" or the body.

## 4. Offline Resilience
- **Partial:** The `<OfflineBanner />` exists but is hardcoded to not display.
- **Missing:** Network error fallbacks inside data-fetching lists. No "Tap to Retry" boundary components.
- **Missing:** Explicit "Download" progress indicators.

## 5. Mock Data
- **Stubbed:** Extensive mock data (`currentDoc`, `aiRecommendations`) hardcoded into `app/(main)/index.tsx` instead of consuming `@tanstack/react-query` hooks.
