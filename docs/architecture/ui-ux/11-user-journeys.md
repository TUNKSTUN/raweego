# 11. User Journeys

This document reverse-engineers the critical paths a user takes through the application based on the routing structure and screen inventory.

## 1. New User Onboarding & Auth
```mermaid
sequenceDiagram
    actor User
    participant App as App (Root Layout)
    participant AuthStore as Zustand (Auth)
    participant API as Supabase/API

    User->>App: Launch App
    App->>AuthStore: Check `isAuthenticated`
    AuthStore-->>App: false
    App->>App: Redirect to `/(auth)/login`
    User->>App: Enter Credentials
    App->>API: Authenticate
    API-->>App: Token & User Data
    App->>AuthStore: setCredentials()
    AuthStore-->>App: true
    App->>App: Redirect to `/(main)`
    App->>API: Fetch `/entitlements`
```

## 2. Document Upload & Generation
```mermaid
sequenceDiagram
    actor User
    participant Tab as Home / Library
    participant Sheet as <UploadSheet />
    participant OS as Native File Picker
    participant API as Backend API

    User->>Tab: Tap "Upload"
    Tab->>Sheet: Open BottomSheet
    Sheet->>OS: expo-document-picker
    OS-->>Sheet: File URI
    Sheet->>API: POST /documents/upload
    API-->>Sheet: Status: processing
    Sheet->>Tab: Refresh Feed
    Tab-->>User: Show Mock Processing Card
```

## 3. Playback Invocation
```mermaid
sequenceDiagram
    actor User
    participant Screen as `/document/[id]`
    participant PlayerStore as `usePlayerStore`
    participant Service as TrackPlayer Service

    User->>Screen: Tap "Listen Now"
    Screen->>Screen: Route to `/document/[id]/player`
    Screen->>PlayerStore: `setDocument(...)`
    Screen->>PlayerStore: `setPlaying(true)`
    PlayerStore->>Service: Sync native audio thread
    Service-->>User: Audio plays
```
