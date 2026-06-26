# 15. Web System Flow

This document details the complete system flow and architectural integration for the RaweeGo Web Application (`web/`). Built using React Router v7, Vite, and Tailwind CSS v4, the application serves as both a high-fidelity marketing landing page and a fully functional document management and audio playback dashboard.

## 1. Client-Side Routing & Rendering

The application utilizes React Router v7's file-based routing architecture. The entry point determines whether to render the public marketing content or the protected application shell based on the user's authentication state.

```mermaid
graph TD
    User[User Visits RaweeGo.com] --> Router[React Router v7]
    Router --> PublicRoutes[Public Routes: /, /pricing, /about]
    Router --> AuthRoutes[Auth Routes: /login, /register]
    Router --> ProtectedRoutes[Protected Routes: /dashboard, /player/:id]
    
    ProtectedRoutes --> AuthCheck{Is Authenticated?}
    AuthCheck -->|Yes| AppShell[Render Dashboard / Player]
    AuthCheck -->|No| Redirect[Redirect to /login]
```

## 2. Authentication Lifecycle

Authentication is managed entirely by Supabase JS. The web client directly communicates with the Supabase Auth API and injects the resulting JWT into all backend requests.

```mermaid
sequenceDiagram
    participant User
    participant Web as React Web App
    participant Supabase as Supabase Auth
    participant API as RaweeGo Backend
    
    User->>Web: Submits Login Form
    Web->>Supabase: signInWithPassword(email, password)
    Supabase-->>Web: Returns Session (JWT)
    Web->>Web: Store session in AuthContext
    Web->>Web: Redirect to /dashboard
    
    Note over Web, API: Subsequent API Requests
    Web->>API: GET /api/v1/me (Header: Authorization Bearer JWT)
    API-->>Web: Return user entitlements and limits
```

## 3. Document Management Flow

The web dashboard allows users to upload documents, view their library, and monitor the processing status of newly uploaded files.

```mermaid
sequenceDiagram
    participant User
    participant Dashboard as Web Dashboard
    participant API as RaweeGo Backend
    participant Storage as Cloudflare R2
    
    User->>Dashboard: Drops PDF file
    Dashboard->>API: POST /api/v1/documents/upload (multipart)
    API->>Storage: Upload raw PDF to R2
    API-->>Dashboard: 202 Accepted (document_id, status: processing)
    
    Dashboard->>Dashboard: Display "Processing..." loading state
    
    loop Polling (Fallback to WebSockets)
        Dashboard->>API: GET /api/v1/documents/:id
        API-->>Dashboard: Return status
    end
    
    Dashboard->>Dashboard: Update UI when status = "ready"
    User->>Dashboard: Click "Play"
    Dashboard->>Dashboard: Navigate to /player/:id
```

## 4. Web Player Synchronization

The web player is the core functional feature of the web app. It features a "teleprompter" style reading view that scrolls in sync with the audio playback.

```mermaid
sequenceDiagram
    participant UI as Web Player UI
    participant Audio as HTML5 Audio Context
    participant API as Backend (Narrations)
    
    UI->>API: GET /api/v1/documents/:id/sentences
    API-->>UI: Return sentence array (text, start_time_ms, end_time_ms)
    
    UI->>API: GET /api/v1/narrations/continue/:id
    API-->>UI: Return resume chunk & position
    
    UI->>Audio: Set src = /api/v1/narrations/stream/:chunk_id
    Audio->>API: Stream audio bytes
    
    loop RequestAnimationFrame (60fps)
        Audio-->>UI: emit timeupdate event
        UI->>UI: Find current sentence based on time
        UI->>UI: Highlight active sentence
        UI->>UI: Auto-scroll teleprompter view
    end
    
    UI->>API: POST /api/v1/narrations/sync (Save Progress)
```

## 5. AI Integration Flow

The web app integrates with the backend's AI services (powered by the LLMOps microservice) to generate summaries, study flashcards, and fully synthesized AI Podcasts.

```mermaid
sequenceDiagram
    participant User
    participant Web as Web Dashboard
    participant API as RaweeGo Backend
    participant LLMOps as LLMOps Service (Python)
    
    User->>Web: Clicks "Generate Podcast"
    Web->>API: POST /api/v1/podcasts
    API-->>Web: 202 Accepted (podcast_id)
    
    API->>LLMOps: Generate conversational script from document
    LLMOps-->>API: Return JSON script (Host A, Host B)
    
    API->>API: Synthesize audio for script lines
    
    Web->>API: Poll /api/v1/podcasts/:id
    API-->>Web: Return status: READY, audio_url array
    
    Web->>Web: Render Podcast Player UI
```
