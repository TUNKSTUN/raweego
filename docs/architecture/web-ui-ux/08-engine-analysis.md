# 08. Engine / Demo Experience

The `/engine.jsx` route is NOT an interactive backend dashboard or admin diagnostic tool as one might expect. 

## Purpose
It is a purely **educational marketing page** designed to build technical trust with the user by explaining how the backend operates.

## Architecture Explained to Users
The page uses a 4-step flowchart (`FlowNode` components) to explain the infrastructure:
1. **Client Upload:** Browser uploads massive PDFs to edge network.
2. **Backend Parser:** Go server strips formatting and chunks text into JSON.
3. **TTS Workers:** Concurrent neural workers generate high-fidelity audio.
4. **Edge Stream:** Client instantly streams audio.

## Target Audience
This page is aimed at:
- **Skeptics:** Users who might doubt the speed claims ("How can a 500-page book be ready in 5 seconds?").
- **Developers/Tech Enthusiasts:** Building brand affinity by "building in public" and showing off the concurrent chunking architecture.

## Conclusion
While initially appearing as a functional dashboard, it is actually a highly effective piece of technical marketing copy wrapped in a slick Framer Motion UI.
