# 05. User Journeys

This document maps the primary paths visitors and registered users take through the web application.

## Anonymous Visitor Flow
```mermaid
sequenceDiagram
    actor Visitor
    participant Landing
    participant AppStore
    participant Player

    Visitor->>Landing: Lands on RaweeGo.com
    Landing-->>Visitor: Sees Hero & Value Prop
    alt Clicks "Upload Document"
        Visitor->>Landing: Action: Upload (Intercepted by Auth)
        Landing-->>Visitor: Redirects to /login
    else Clicks "View Demo"
        Visitor->>Player: Renders /player
        Player-->>Visitor: Plays Demo Audio
    else Clicks App Store Button
        Visitor->>AppStore: Leaves Site
    end
```

## Dashboard / Playback Flow
```mermaid
sequenceDiagram
    actor User
    participant Dashboard
    participant API
    participant Player

    User->>Dashboard: Views uploaded documents
    Dashboard->>API: Fetch /documents
    API-->>Dashboard: Return documents array
    User->>Dashboard: Clicks Document Play Button
    Dashboard->>Player: Navigates to /player?doc_id=123
    Player->>API: Polls getAudioManifest(123)
    API-->>Player: Returns chunks[]
    Player-->>User: Starts Streaming Audio + Teleprompter
```

## Missing Journeys
- **Explicit Trial/Guest Upload:** There doesn't appear to be a drag-and-drop zone on the landing page that lets users try uploading a 1-page PDF *without* an account, which is a common SaaS growth hack.
