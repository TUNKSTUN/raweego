# 06. Conversion Funnel Analysis

The web application's primary purpose is to acquire users and convert them to paid subscriptions or drive them to the mobile app.

## Funnel Stages

1. **Top of Funnel (Entry):** `/_index.jsx` heavily relies on visual wow-factor.
2. **Middle of Funnel (Evaluation):** `/player.jsx` acts as the demo.
3. **Bottom of Funnel (Action):** `/login.jsx` and `/pricing.jsx`.

## Conversion Strengths
- **Instant Demo:** Allowing users to jump straight into `/player` without creating an account is a massive friction reducer. The user experiences the TTS quality immediately.
- **Mobile Push:** The landing page explicitly dedicates a section to App Store downloads, acknowledging that mobile is the better venue for audio consumption.

## Leaks & Friction Points
- **Dead End Demo:** If the user enjoys the demo on `/player`, there is no explicit floating "Sign Up Now to Upload Your Own" button layered over the demo player. The only exit is the "Dashboard" back button.
- **Pricing Visibility:** While `/pricing.jsx` exists, the landing page does not clearly communicate the transition from free/demo to paid.
- **Upload Wall:** The primary CTA "Upload Document" likely hits an auth wall instantly. If a user expects an immediate drag-and-drop tool, hitting a login screen creates high drop-off.

## Conclusion
The funnel relies heavily on the "Wow" factor of the demo, but fails to capitalize on that excitement with contextual signup triggers inside the Player itself.
