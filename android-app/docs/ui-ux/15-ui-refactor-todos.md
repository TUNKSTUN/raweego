# 15. UI Refactor TODOs

The following are purely actionable tasks to refine the existing UI/UX patterns without redesigning the application or introducing new frameworks.

## P0: Critical UX Fixes
- **Wire up Real Data:** Replace `const currentDoc` mocks in `index.tsx` and `document/[id].tsx` with real `@tanstack/react-query` data fetches.
- **Implement Synchronous Reading:** The `/document/[id]/player` screen must fetch the text array and map `currentSentenceIndex` to highlight the currently spoken sentence, rather than acting solely as a remote control.
- **Upload Progress:** Connect `expo-file-system` upload tasks to a real progress bar in the UI before defaulting to the generic `processing` state.

## P1: Consistency & Resilience
- **Offline Banner Wiring:** Connect `<OfflineBanner />` to `@react-native-community/netinfo` so users know when data fetching will stall.
- **Error Boundaries:** Implement generic "Failed to Load. Tap to Retry." components wrapping major feeds (Home, Library) when API calls throw.
- **Processing States:** Update `DocumentGridCard` to handle `FAILED` backend states explicitly, allowing the user to delete or retry the document.

## P2: Polish
- **MiniPlayer Gestures:** Wrap the `<MiniPlayer />` in `react-native-gesture-handler` `PanGestureHandler` to allow swiping down to dismiss.
- **BottomSheet Unification:** Ensure `UploadSheet` and generic modals use the identical `@gorhom/bottom-sheet` styling tokens.

## P3: Future Considerations
- **Web Player Parity:** Ensure the web app's `player.jsx` correctly maps the backend chunking logic since it cannot use `react-native-track-player`.
