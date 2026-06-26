# RaweeGo Backend Reference for Android Developers

Welcome to the comprehensive backend documentation for the RaweeGo Android Application. This document provides end-to-end details required to build the native Kotlin Android application against the RaweeGo backend.

---

## Table of Contents
1. [Architecture Overview](#1-architecture-overview)
2. [Project Structure](#2-project-structure)
3. [Authentication (Supabase)](#3-authentication)
4. [ConnectRPC (gRPC-Web) Integration](#4-connectrpc-integration)
5. [Navigation & Session Management](#5-navigation--session-management)
6. [Network Implementation Details](#6-network-implementation-details)
7. [REST API Reference](#7-rest-api-reference)
    - [Users & Entitlements](#users--entitlements)
    - [Documents](#documents)
    - [Narrations](#narrations)
    - [Voices & AI Features](#voices--ai-features)
8. [Push Notifications (FCM)](#8-push-notifications)
9. [Core Workflows](#9-core-workflows)
10. [Local Development & Troubleshooting](#10-local-development--troubleshooting)
11. [Common Compilation Issues & Fixes](#11-common-compilation-issues--fixes)
12. [Data Models](#12-data-models)

---

## 1. Architecture Overview

The RaweeGo backend is a hybrid API system built in Go (Gin web framework) designed for high performance audio streaming and document processing.

- **Base URL:** `https://api.raweego.com/api/v1` (Production)
- **Local Dev URLs:**
    - `http://10.0.2.2:8080` (Android Emulator)
    - `http://192.168.1.33:8080` (Physical Device on Local Network)
- **Protocols:** REST (JSON) and ConnectRPC.
- **Identity:** Supabase Auth (JWT).

---

## 2. Project Structure

The Android application follows a modular package structure:

- `com.raweego.app.data`: Contains singletons and managers for external services.
    - `ApiClient.kt`: Centralized ConnectRPC and OkHttp configuration.
    - `SupabaseManager.kt`: Supabase client initialization (Auth).
- `com.raweego.app.ui`: Compose-based UI layer.
    - `navigation/AppNavigation.kt`: Session-aware navigation routing.
    - `screens/`: Individual Compose screens (Login, Home, Player, etc.).
- `com.raweego.app.services`: Android System Services.
    - `RaweegoMessagingService.kt`: Handles FCM push notification payloads.

---

## 3. Authentication

The backend relies entirely on Supabase for identity management. The Android app uses the Supabase Kotlin SDK (`gotrue-kt`, accessed via `.auth`) to log the user in directly.

### Obtaining the Token
Using the Supabase Kotlin SDK:
```kotlin
val session = SupabaseManager.client.auth.currentSessionOrNull()
val jwt = session?.accessToken
```

---

## 4. ConnectRPC Integration

We use ConnectRPC for strictly typed, fast communication, specifically for the `ReaderService`.

### Setup in Android
1. Generate the stubs: `generate_protos.bat`.
2. Initialize the client (as implemented in `ApiClient.kt`):
```kotlin
val client = ProtocolClient(
    httpClient = ConnectOkHttpClient(okHttpClient),
    config = ProtocolClientConfig(
        host = "http://192.168.1.33:8080",
        serializationStrategy = GoogleJavaProtobufStrategy()
    )
)
```

### Available RPC Methods (ReaderService)
- `SyncReadingState`: Streams the user's current reading position (sentence ID, scroll offset) to the backend.
- `GetReadingState`: Retrieves the last known position to resume reading across devices.

---

## 5. Navigation & Session Management

The application's navigation is reactive and depends on the user's authentication state, as implemented in `AppNavigation.kt`.

### State-Driven Navigation
We use `SupabaseManager.client.auth.sessionStatus` to drive the `NavHost`.

```kotlin
val sessionStatus by SupabaseManager.client.auth.sessionStatus.collectAsState()

when (sessionStatus) {
    is SessionStatus.Authenticated -> { /* Main Navigation: Home, Player, Library */ }
    is SessionStatus.NotAuthenticated -> { /* Auth Navigation: Login, Register */ }
    is SessionStatus.LoadingFromStorage -> { /* Splash / Loading Indicator */ }
    else -> { /* Fallback to Login (Includes NetworkError, etc.) */ }
}
```

---

## 6. Network Implementation Details

### Auth Interceptor (OkHttp)
An `OkHttp` interceptor automatically injects the Supabase JWT into every outgoing request if a session is active.

```kotlin
private val authInterceptor = Interceptor { chain ->
    val requestBuilder = chain.request().newBuilder()
    val session = SupabaseManager.client.auth.currentSessionOrNull()
    session?.let {
        requestBuilder.header("Authorization", "Bearer ${it.accessToken}")
    }
    chain.proceed(requestBuilder.build())
}
```

---

## 7. REST API Reference

### Documents
- `POST /api/v1/documents/upload`: Multipart upload for PDF/EPUB.
- `GET /api/v1/documents/history`: User's library and ingestion status.
- `GET /api/v1/documents/:id/structure`: Returns TOC (Chapters) and sentence ranges.
- `GET /api/v1/documents/:id/sentences`: Returns text payload for the reader view. Supports pagination (`?page=1&limit=100`).

### Narrations
- `POST /api/v1/narrations`: Requests audio generation for a document.
- `GET /api/v1/narrations/continue/:document_id`: Retrieves the chunk ID where the user last left off.
- `GET /api/v1/narrations/stream/:chunk_id`: Streams audio binary for ExoPlayer. Returns `audio/mpeg`.

### Voices & AI Features
- `GET /api/v1/voices/providers/:provider/voices`: Lists available TTS voices.
- `POST /api/v1/ai/summary`: Generates a summary for a specific document or chapter.
- `POST /api/v1/ai/study`: Generates flashcards/quizzes based on document content.

---

## 8. Push Notifications (FCM)

The backend sends data payloads to `RaweegoMessagingService.kt` to notify the app of background processing results.

- **DOCUMENT_READY**: Notifies the app when document parsing and chunking is finished.
- **Registration**: Device tokens should be sent to `POST /api/v1/users/push-token`.

---

## 9. Core Workflows

### Document Ingestion Flow
1. **App**: Calls `POST /api/v1/documents/upload`.
2. **Backend**: Responds with `202 Accepted`. Begins async parsing.
3. **App**: Receives FCM push (`DOCUMENT_READY`) when complete.

### Audio Streaming Flow
1. **App**: Calls `GET /api/v1/narrations/continue/:id`.
2. **App**: Feeds stream URL to ExoPlayer with Auth headers.
3. **App**: Periodically syncs state via ConnectRPC `SyncReadingState`.

---

## 10. Local Development & Troubleshooting

- **Cleartext Traffic**: Ensure `android:usesCleartextTraffic="true"` is set in `AndroidManifest.xml` for local `http` connections.
- **Physical Device**: Ensure the device and backend are on the same Wi-Fi and that the machine's IP is correctly set in `ApiClient.kt`.

---

## 11. Common Compilation Issues & Fixes

### ConnectRPC Artifacts (0.3.1 vs 0.9.0)
The `com.connectrpc:connect-kotlin-google-java:0.3.1` artifact was reported missing or unstable in some repositories. 
**Fix:** Upgrade all ConnectRPC dependencies to `0.9.0` in `build.gradle.kts`.

### Supabase 2.x Migration
References to `SupabaseClient.gotrue` are deprecated or removed in newer versions.
**Fix:** Use `SupabaseClient.auth` instead.

### Exhaustive When Expressions
When using `SessionStatus` in Compose, the compiler requires the `when` block to be exhaustive.
**Fix:** Ensure `else -> {}` or specific branches like `is SessionStatus.NetworkError` are handled in `AppNavigation.kt`.

---

## 12. Data Models

```kotlin
data class Document(
    val id: String,
    val title: String,
    val status: String, // "processing", "ready", "failed"
    val progressPercent: Int,
    val coverUrl: String?
)

data class Sentence(
    val id: String,
    val text: String,
    val startTimeMs: Long,
    val endTimeMs: Long
)
```

---

## Appendix: Kotlin Ktor Setup Example

If you decide to use Ktor instead of OkHttp for specific modules:

```kotlin
val httpClient = HttpClient(CIO) {
    install(ContentNegotiation) {
        json(Json { ignoreUnknownKeys = true })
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

*End of Document*
