# Phase 1: MVP & Core Functionality

## Objective
Establish the foundational infrastructure and core value proposition of RaweeGo: allowing users to upload a document and instantly begin streaming audio.

## Milestones
1. **Frontend Foundation**
   - Setup React/Remix framework.
   - Implement the minimal 3-tone color design system.
   - Build core UI components: Navbar, Hero, Audio Player, Upload Zone.

2. **Backend Document Processing**
   - Setup a Go backend with endpoints for file ingestion.
   - Implement basic PDF parsing using `pdfcpu` or similar libraries.
   - Extract raw text and structure it into JSON chunks (paragraphs, headers).

3. **Audio Synthesis Prototype**
   - Integrate with a third-party TTS API (e.g., ElevenLabs, OpenAI TTS).
   - Establish a basic queue to send chunks to the TTS provider and receive audio streams back.
   - Synchronize the frontend Player UI (teleprompter effect) with the audio stream.

## Deliverables
- A working prototype deployed locally where a user can upload a 10-page PDF and listen to the audio stream within 5 seconds.
