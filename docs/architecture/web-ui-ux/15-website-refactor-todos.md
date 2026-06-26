# 15. Refinement TODOs

These are non-redesign tasks to improve the existing UX and conversion rates based on the architectural findings.

## P0: Critical Conversion Issues
- `[ ]` **Add Guest Upload/CTA to Player:** If a user lands on `/player` from the "View Demo" button, add a persistent or end-of-audio popup: "Like what you hear? Upload your own document." routing to registration.
- `[ ]` **Fix Dashboard Entry:** Ensure that if an unauthenticated user clicks "Upload Document" on the landing page, the `/login` screen explicitly says "Log in to upload your document" rather than just a generic login.

## P1: Demo Improvements
- `[ ]` **Verify Default Demo Document:** Ensure `/player` without a `doc_id` gracefully loads a hardcoded, highly optimized sample document to guarantee the 2-second "Time to Wow".
- `[ ]` **Voice Selection in Demo:** Ensure anonymous users can trigger the voice selection sheet to experience different voice models before signing up.

## P2: Consistency & Polish
- `[ ]` **Button Radius Sync:** Standardize button `border-radius`. The marketing site uses `0px` (sharp), while the dashboard uses `8px`. Decide on one to maintain the brutalist vs soft aesthetic.
- `[ ]` **Mobile WebGL Optimization:** Ensure `ParticleField` and `FluidHourglass` pause or downgrade gracefully on low-battery or mobile devices to prevent thermal throttling.

## P3: Nice to Haves
- `[ ]` **Empty State Illustrations:** Replace the simple `lucide-react` icons in the dashboard empty states with branded illustrations matching the WebGL aesthetic.
