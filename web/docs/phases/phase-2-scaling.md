# Phase 2: Scaling & Concurrency

## Objective
Transition from a simple synchronous prototype to a scalable edge architecture capable of handling 1,000+ page documents seamlessly.

## Milestones
1. **Edge Architecture & Concurrent Chunking**
   - Refactor the backend to split large documents into thousands of micro-chunks.
   - Implement Go routines and channels to concurrently process these chunks.
   - Ensure chronological assembly of audio streams on the client side.

2. **Advanced TTS & Voice Models**
   - Integrate multiple voice models for user selection.
   - Optimize API calls to TTS providers to minimize latency and costs.
   - Add controls for playback speed (1.0x, 1.5x, 2.0x).

3. **Database & User Sessions**
   - Implement JWT authentication for user sessions.
   - Setup PostgreSQL database (with migrations) to store user history, document metadata, and preferences.
   - Build a "Library" page where users can manage their previous uploads.

## Deliverables
- A robust system that can instantly start playback of a 1000-page textbook, with user authentication and a saved library.
