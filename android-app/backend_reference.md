# RaweeGo Backend Reference for Android Developers

Welcome to the comprehensive backend documentation for the RaweeGo Android Application. This document provides end-to-end details required to build the native Kotlin Android application against the RaweeGo backend.

---

## Table of Contents
1. [Architecture Overview](#1-architecture-overview)
2. [Authentication (Supabase)](#2-authentication)
3. [ConnectRPC (gRPC-Web) Integration](#3-connectrpc-integration)
4. [REST API Reference](#4-rest-api-reference)
   - [Users & Entitlements](#users--entitlements)
   - [Documents](#documents)
   - [Narrations (Audio Streaming)](#narrations)
   - [Voices](#voices)
   - [Bookmarks & Notes](#bookmarks--notes)
   - [AI Features](#ai-features)
   - [Payments & Subscriptions](#payments--subscriptions)
5. [Push Notifications (FCM)](#5-push-notifications)
6. [Core Workflows](#6-core-workflows)
   - [Document Ingestion Flow](#document-ingestion-flow)
   - [Audio Streaming Flow](#audio-streaming-flow)
7. [Data Models](#7-data-models)

---

## 1. Architecture Overview

The RaweeGo backend is a hybrid API system built in Go (Gin web framework) designed for high performance audio streaming and document processing.

- **Base URL:** `https://api.raweego.com/api/v1` (Production) / `http://10.0.2.2:3000/api/v1` (Local Emulator)
- **Protocols:** 
  - Standard REST (JSON) for CRUD operations.
  - ConnectRPC for high-speed bidirectional or strictly typed reading state syncing.
- **Database:** PostgreSQL (managed via Supabase).
- **Authentication:** Supabase Auth (JWT).
- **Storage:** S3-compatible object storage for audio chunks and parsed documents.

---

## 2. Authentication

The backend relies entirely on Supabase for identity management. The Android app uses `gotrue-kt` to log the user in directly against Supabase. The backend verifies the Supabase JWT.

### Obtaining the Token
Using the Supabase Kotlin SDK:
```kotlin
val session = SupabaseManager.client.auth.currentSessionOrNull()
val jwt = session?.accessToken
```

### Passing the Token
All protected routes require the `Authorization` header:
```
Authorization: Bearer <JWT>
```

### Token Expiration
The Kotlin Supabase SDK handles token refreshing automatically. Always retrieve the token via `.currentSessionOrNull()` immediately before making an HTTP request rather than caching it in memory.

---

## 3. ConnectRPC Integration

We use ConnectRPC for strictly typed, fast communication, specifically for the `ReaderService`.

### Setup in Android
The Android app uses the `connect-kotlin` SDK.

1. Generate the stubs using the provided batch script:
```bash
cd android-app && generate_protos.bat
```
2. Initialize the client:
```kotlin
val client = ProtocolClient(
    httpClient = ConnectOkHttpClient(okHttpClient),
    config = ProtocolClientConfig(
        host = "http://10.0.2.2:3000",
        // Once generated, use the appropriate strategy:
        // serializationStrategy = GoogleJavaProtobufStrategy()
    )
)
```

### Available RPC Methods (ReaderService)
- `SyncReadingState`: Streams the user's current reading position (sentence ID, scroll offset) to the backend.
- `GetReadingState`: Retrieves the last known position to resume reading across devices.

---

## 4. REST API Reference

All requests must include `Content-Type: application/json` unless otherwise specified (like file uploads).

### Users & Entitlements

#### `GET /api/v1/me`
Retrieves the current authenticated user's profile and basic subscription details.
**Response:**
```json
{
  "user_id": "uuid",
  "email": "user@example.com",
  "display_name": "John Doe",
  "trial_ends_at": "2026-12-31T23:59:59Z",
  "plan": "premium",
  "usage": { "documents": 5 },
  "limits": { "documents": -1 }
}
```

#### `GET /api/v1/entitlements`
Retrieves detailed feature gating booleans for the mobile UI.
**Response:**
```json
{
  "plan": "free",
  "is_premium": false,
  "features": {
    "premium_voices": false,
    "unlimited_uploads": false,
    "offline_download": false,
    "ai_study": true,
    "ai_ask": true,
    "ai_summary": true
  },
  "limits": {
    "documents": 5,
    "narration_minutes": 120,
    "ai_requests": 50,
    "storage_bytes": 524288000
  }
}
```

#### `GET /api/v1/users/settings`
Retrieves user app preferences (theme, default reading speed, auto-scroll).
**Response:**
```json
{
  "theme": "dark",
  "default_speed": 1.2,
  "auto_scroll": true
}
```

#### `PATCH /api/v1/users/settings`
Updates user settings.
**Request:**
```json
{
  "theme": "light",
  "default_speed": 1.0
}
```

---

### Documents

#### `POST /api/v1/documents/upload`
Uploads a document for ingestion (PDF, EPUB, TXT). This is a `multipart/form-data` request.
**Request:**
- `file`: The binary file.
- `title`: (Optional) Custom title.
**Response:**
```json
{
  "document_id": "uuid",
  "status": "processing"
}
```

#### `GET /api/v1/documents/history`
Retrieves the user's library.
**Response:**
```json
[
  {
    "id": "uuid",
    "title": "Clean Code",
    "author": "Robert C. Martin",
    "cover_url": "https://...",
    "progress_percent": 45,
    "status": "ready",
    "created_at": "2026-06-22T10:00:00Z"
  }
]
```

#### `GET /api/v1/documents/:id`
Retrieves metadata for a specific document.

#### `DELETE /api/v1/documents/:id`
Deletes a document and its associated audio chunks.

#### `GET /api/v1/documents/:id/structure`
Retrieves the table of contents (chapters) for navigation.
**Response:**
```json
{
  "chapters": [
    {
      "id": "chap_1",
      "title": "Chapter 1: Clean Code",
      "start_sentence_id": "sent_100",
      "end_sentence_id": "sent_500"
    }
  ]
}
```

#### `GET /api/v1/documents/:id/sentences`
Retrieves the text payload for the reading view. Use pagination (`?page=1&limit=100`).
**Response:**
```json
{
  "sentences": [
    {
      "id": "sent_100",
      "text": "There are two parts to learning clean code.",
      "start_time_ms": 0,
      "end_time_ms": 2500
    }
  ]
}
```

---

### Narrations

#### `POST /api/v1/narrations`
Requests the backend to generate audio for a document if it hasn't been generated yet.
**Request:**
```json
{
  "document_id": "uuid",
  "voice_id": "voice_123"
}
```

#### `GET /api/v1/narrations/stream/:chunk_id`
Streams the MP3/WAV audio binary for a specific chunk of text. This route does *not* return JSON. It returns `audio/mpeg` or `audio/wav`.
**Android Implementation:** Use ExoPlayer and provide this URL directly to the `MediaItem`, appending the Supabase JWT as a header.

#### `GET /api/v1/narrations/continue/:document_id`
Retrieves the chunk ID where the user last left off to immediately begin streaming.
**Response:**
```json
{
  "chunk_id": "chunk_999",
  "resume_position_ms": 1500
}
```

#### `POST /api/v1/narrations/sync/:narration_id`
(Fallback for ConnectRPC) Syncs listening progress.
**Request:**
```json
{
  "current_chunk_id": "chunk_999",
  "position_ms": 1500
}
```

---

### Voices

#### `GET /api/v1/voices/providers`
Lists available TTS providers (e.g., ElevenLabs, OpenAI, Google).

#### `GET /api/v1/voices/providers/:provider/voices`
Lists available voices for a provider.
**Response:**
```json
[
  {
    "id": "voice_123",
    "name": "Marcus",
    "gender": "male",
    "language": "en-US",
    "preview_url": "https://..."
  }
]
```

#### `POST /api/v1/voices/preferences`
Sets the user's default voice.
**Request:**
```json
{
  "voice_id": "voice_123"
}
```

---

### Bookmarks & Notes

#### `POST /api/v1/bookmarks`
Creates a bookmark at a specific sentence.
**Request:**
```json
{
  "document_id": "uuid",
  "sentence_id": "sent_123",
  "label": "Important Quote"
}
```

#### `POST /api/v1/bookmarks/:id/notes`
Attaches a text note to a bookmark.
**Request:**
```json
{
  "content": "This explains the factory pattern beautifully."
}
```

---

### AI Features

#### `POST /api/v1/ai/summary`
Generates an AI summary of the document or a specific chapter.
**Request:**
```json
{
  "document_id": "uuid",
  "chapter_id": "chap_1" // optional
}
```
**Response:**
```json
{
  "summary": "This chapter introduces the concept of...",
  "key_points": ["Point 1", "Point 2"]
}
```

#### `POST /api/v1/ai/study`
Generates flashcards/quiz questions based on the document.

#### `POST /api/v1/ai/ask`
Answers a question about the document using the AI agent.
**Request:**
```json
{
  "document_id": "uuid",
  "question": "What are the main themes of this chapter?"
}
```
**Response:**
```json
{
  "answer": "The main themes are..."
}
```

---

### Podcasts

#### `POST /api/v1/podcasts`
Generates an AI podcast (two-host dialogue) from a document.
**Request:**
```json
{
  "document_id": "uuid",
  "title": "My Podcast Episode"
}
```
**Response:**
```json
{
  "podcast_id": "uuid",
  "status": "GENERATING"
}
```

#### `GET /api/v1/podcasts`
Lists all podcasts for the authenticated user.

#### `GET /api/v1/podcasts/:id`
Retrieves metadata and status for a specific podcast.
**Response:**
```json
{
  "id": "uuid",
  "title": "My Podcast Episode",
  "status": "READY",
  "dialogues": [
    {
      "id": "uuid",
      "speaker_name": "Host A",
      "text_content": "Welcome to today's episode...",
      "audio_url": "https://...",
      "line_index": 0
    }
  ]
}
```

#### `DELETE /api/v1/podcasts/:id`
Deletes a podcast and its associated audio.

---

### Payments & Subscriptions

#### `GET /api/v1/payments/plans`
Lists available subscription tiers.

#### `POST /api/v1/payments/purchase`
Verifies a Google Play Store receipt.
**Request:**
```json
{
  "platform": "android",
  "receipt_token": "token_string",
  "product_id": "premium_monthly"
}
```

---

## 5. Push Notifications

The backend uses Firebase Cloud Messaging (FCM) to send asynchronous alerts (e.g., "Your document is ready to listen!").

### Registering the Device
When the app launches and the user logs in, retrieve the FCM token from Firebase and send it to the backend.

#### `POST /api/v1/users/push-token`
**Request:**
```json
{
  "token": "fcm_device_token_string",
  "platform": "android"
}
```

#### `DELETE /api/v1/users/push-token`
Call this when the user logs out so they stop receiving notifications.

### Handling Payloads in Android
The backend sends data payloads. In your `RaweegoMessagingService.kt` (`FirebaseMessagingService`), handle the `remoteMessage.data`:
```kotlin
val type = remoteMessage.data["type"]
when (type) {
    "DOCUMENT_READY" -> {
        val documentId = remoteMessage.data["document_id"]
        // Show notification to user
    }
    "SUBSCRIPTION_EXPIRED" -> {
        // Trigger UI update
    }
}
```

---

## 6. Core Workflows

### Document Ingestion Flow
1. **App**: User selects PDF.
2. **App**: Calls `POST /api/v1/documents/upload` (multipart).
3. **Backend**: Responds with `202 Accepted` and `document_id`. Begins async parsing pipeline (PDF extraction -> Markdown -> Chunking).
4. **App**: Polls `GET /api/v1/documents/:id` until `status` becomes `"ready"`. (Alternatively, waits for FCM Push Notification).
5. **App**: Navigates to `PlayerScreen`.

### Audio Streaming Flow
1. **App**: User presses "Play" on a document.
2. **App**: Calls `GET /api/v1/narrations/continue/:document_id` to find where to start.
3. **App**: Initializes ExoPlayer with the HLS playlist or direct MP3 chunk endpoint (`/api/v1/narrations/stream/:chunk_id`).
4. **Backend**: If the audio chunk exists in S3, serves it instantly. If not, streams it on-the-fly from the TTS provider (e.g., ElevenLabs), pipes it to the response, and saves it to S3 asynchronously.
5. **App**: While playing, periodically sends ConnectRPC `SyncReadingState` to save progress.

---

## 7. Data Models

### Document
```kotlin
data class Document(
    val id: String,
    val userId: String,
    val title: String,
    val author: String?,
    val coverUrl: String?,
    val status: String, // "processing", "ready", "failed"
    val progressPercent: Int,
    val totalDurationMs: Long,
    val createdAt: String
)
```

### Sentence
```kotlin
data class Sentence(
    val id: String,
    val documentId: String,
    val chapterId: String?,
    val text: String,
    val startTimeMs: Long,
    val endTimeMs: Long,
    val index: Int
)
```

### Bookmark
```kotlin
data class Bookmark(
    val id: String,
    val documentId: String,
    val sentenceId: String,
    val label: String,
    val note: String?,
    val createdAt: String
)
```

---

## Appendix: Kotlin Ktor Setup Example

If you decide to use Ktor instead of OkHttp for the REST API calls:

```kotlin
val httpClient = HttpClient(CIO) {
    install(ContentNegotiation) {
        json(Json { ignoreUnknownKeys = true })
    }
    install(DefaultRequest) {
        url("https://api.raweego.com/api/v1/")
        header(HttpHeaders.ContentType, ContentType.Application.Json)
    }
    install(Auth) {
        bearer {
            loadTokens {
                val session = SupabaseManager.client.auth.currentSessionOrNull()
                session?.accessToken?.let { BearerTokens(it, "") }
            }
        }
    }
}
```

This ensures that the Supabase JWT is injected into every outgoing request to the backend. 

*End of Document*
