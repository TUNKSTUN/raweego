# 04. Demo Experience

The demo experience is the critical "Magic Moment" for the application. According to the landing page, clicking "View Demo" routes the visitor directly to `/player.jsx`.

## Demo Flow Sequence
```mermaid
sequenceDiagram
    actor Visitor
    participant Landing as /_index
    participant Player as /player

    Visitor->>Landing: Clicks "View Demo"
    Landing->>Player: Route transition
    Player-->>Visitor: Renders Player Interface
    Visitor->>Player: Interacts with sample audio
```

## Observations on the Web Player (`/player.jsx`)
Based on `index.css`, the player features a "teleprompter-area" with massive typography (`clamp(...)`) that highlights the currently spoken text (`teleprompter-active` vs `teleprompter-inactive`).

### What is missing/Unknown
- **Guest Upload:** UNKNOWN if an anonymous user can upload their own PDF to try the demo, or if they are forced to listen to a hardcoded "Sample Document".
- **Voice Changing:** UNKNOWN if the demo allows switching AI voices to experience the quality difference without signing up.

## Conclusion
The presence of a direct "View Demo" button leading to `/player` is a phenomenal growth tactic. It allows users to bypass the registration wall to hear the TTS quality, which is the product's primary selling point.
