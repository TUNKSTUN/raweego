# 14. Android System Flow

This document details the complete system flow and architectural integration for the RaweeGo Android Application (`android-app/`). Built natively using Kotlin and Jetpack Compose, the application relies on the Go backend API for document ingestion, real-time updates via WebSockets, strict state-sync via ConnectRPC, and audio streaming.

## 1. Application Startup & Auth Flow

The Android application boots and determines the starting screen based on the user's authentication state via the Supabase Kotlin SDK.

```mermaid
sequenceDiagram
    participant App as Android App
    participant DB as Local Database (Room)
    participant Auth as Supabase Auth
    participant API as RaweeGo Backend
    
    App->>Auth: Check current session (currentSessionOrNull)
    alt Has Valid Session
        Auth-->>App: Return JWT
        App->>DB: Load local user preferences
        App->>API: GET /api/v1/entitlements
        API-->>App: Return feature gating and limits
        App->>App: Navigate to Main Shell (Tabs)
        App->>API: Initialize WebSocket connection (with JWT)
    else No Session / Expired
        App->>App: Navigate to Auth/Login Screen
        App->>Auth: Sign in with credentials
        Auth-->>App: Return new session + JWT
        App->>App: Navigate to Main Shell
    end
```

## 2. Document Ingestion Flow

The ingestion flow manages the process of picking a file, securely uploading it, and tracking the background generation of text and audio.

```mermaid
sequenceDiagram
    participant User
    participant App as Android App
    participant API as RaweeGo Backend
    participant WS as WebSocket Client
    
    User->>App: Selects PDF / EPUB
    App->>API: POST /api/v1/documents/upload (multipart/form-data)
    API-->>App: 202 Accepted (document_id, status: processing)
    App->>App: Add document to UI as "processing"
    
    Note right of App: App connects to WebSocket to listen for updates
    
    API-->>WS: Emit "document_ready" event (document_id)
    WS->>App: Handle event, update UI state
    App->>App: Update document status to "ready"
    User->>App: Tap document to open Player
```

## 3. Audio Streaming & Playback

RaweeGo provides a seamless audio experience. Instead of downloading full MP3 files upfront, the app streams small audio chunks (sentences/paragraphs) directly from the backend.

```mermaid
sequenceDiagram
    participant Player as Player Screen
    participant Media as Media3/ExoPlayer
    participant API as Backend (Narrations)
    participant S3 as Storage (R2)
    
    Player->>API: GET /api/v1/narrations/continue/:document_id
    API-->>Player: Return resume_chunk_id & position_ms
    
    Player->>Media: Initialize MediaItem with URL (GET /api/v1/narrations/stream/:chunk_id)
    Media->>API: Request audio stream
    
    alt Chunk Exists in Cache
        API->>S3: Fetch OPUS/MP3 bytes
        S3-->>API: Stream bytes
    else Chunk Missing (Dynamic Gen)
        API->>API: Queue TTS Generation
        API-->>Media: Stream generated audio on-the-fly
    end
    
    API-->>Media: Return Audio Stream
    Media-->>Player: Playback started
```

## 4. Reading State Sync (ConnectRPC)

To ensure the user can pick up exactly where they left off on another device (or the web app), the Android app constantly synchronizes its reading state via ConnectRPC.

```mermaid
sequenceDiagram
    participant Player as ExoPlayer/UI
    participant RPC as ConnectRPC Client
    participant API as ReaderService (gRPC)
    participant DB as PostgreSQL
    
    loop Every 5 seconds (during playback)
        Player->>RPC: SyncReadingState(document_id, sentence_id, position_ms)
        RPC->>API: gRPC-Web Request
        API->>DB: Upsert reading position
        DB-->>API: OK
        API-->>RPC: Acknowledge Sync
    end
```

## 5. Offline Capabilities & Caching

The Android app is designed for commuters who might lose connectivity. 

### Local Architecture
- **Room Database (`AppDatabase`)**: Stores local copies of the library, user preferences, and a metadata manifest of documents.
- **ExoPlayer Cache**: Configured via `AudioCacheModule.kt` to cache streamed audio chunks locally. When the user requests a previously streamed chunk, ExoPlayer loads it from disk instead of hitting the network.
- **Offline Mode Trigger**: If the network drops, the app disables TTS generation requests but allows playback of any fully downloaded or cached documents.

```mermaid
graph TD
    Network[Network Listener] -->|Offline| AppState[App State: Offline]
    AppState --> UI[Disable New Uploads/TTS]
    AppState --> Player[Player Engine]
    Player --> Cache[ExoPlayer Disk Cache]
    Cache --> |Hit| Playback[Play Audio]
    Cache --> |Miss| Error[Show Requires Internet Toast]
```

## 6. Podcast Mode Flow

The Android app supports generating and listening to AI-synthesized podcasts (two-host dialogue) based on ingested documents.

```mermaid
sequenceDiagram
    participant User
    participant App as Android App
    participant API as Backend
    participant LLM as LLMOps Service
    
    User->>App: Tap "Generate Podcast" for Document
    App->>API: POST /api/v1/podcasts (document_id)
    API-->>App: Return podcast_id (Status: GENERATING)
    
    App->>App: Show Generating UI
    
    Note right of API: Backend orchestrates LLMOps <br/> to generate script and TTS
    
    loop Polling (or FCM)
        App->>API: GET /api/v1/podcasts/:id
        API-->>App: Status (GENERATING or READY)
    end
    
    API-->>App: Status: READY with audio_url
    App->>App: Show Podcast in Library
    User->>App: Play Podcast
    App->>App: Launch ExoPlayer with single Podcast audio_url
```

## 7. Premium & Paywall Architecture

RaweeGo incorporates a freemium model. The Android app checks entitlements at startup and gracefully degrades features (or shows a paywall) if limits are reached. Note that while PiperTTS is a standard tier offering, it is self-managed on the cloud and incurs costs, so it includes a generous free limit before triggering the paywall.

```mermaid
graph TD
    API[Backend /api/v1/entitlements] --> AppState[App Entitlement State]
    
    AppState --> |is_premium: false| FreeUser[Free Tier Limits]
    AppState --> |is_premium: true| PremiumUser[Premium Tier Limits]
    
    FreeUser --> ActionA[Upload Document]
    ActionA --> CheckDocLimit{Under 5 Docs?}
    CheckDocLimit -->|Yes| UploadSuccess[Proceed with Upload]
    CheckDocLimit -->|No| ShowPaywall[Trigger PaywallScreen]
    
    FreeUser --> ActionB[Listen with PiperTTS]
    ActionB --> CheckTTSLimit{Generous limit reached?}
    CheckTTSLimit -->|Yes| ShowPaywall
    CheckTTSLimit -->|No| PlayAudio[Stream PiperTTS Audio]

    FreeUser --> ActionC[Select Premium Voice <br> e.g. ElevenLabs]
    ActionC --> ShowPaywall
    
    PremiumUser --> ActionD[Any Feature]
    ActionD --> Success[Proceed]
    
    ShowPaywall --> Billing[Google Play Billing]
    Billing --> Purchase[Purchase Subscription]
    Purchase --> APIVerify[POST /api/v1/payments/purchase]
    APIVerify --> Unlock[Unlock Premium]
```
