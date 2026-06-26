# 12. Web UI Architecture

The Raweego web application lives entirely in the `web/` directory and utilizes a distinctly different stack than the mobile application, leaning heavily into high-fidelity web experiences.

## Core Stack
- **Framework:** React Router v7 (Vite)
- **Styling:** Tailwind CSS v4 (`@tailwindcss/vite`) + `clsx` / `tailwind-merge`
- **Components:** `@base-ui/react` (Headless UI)
- **Animation:** `framer-motion`
- **3D Graphics:** `@react-three/fiber` + `@react-three/drei` + `three`
- **Icons:** `lucide-react`

## Architecture Analysis
Unlike the mobile app which acts as a utilitarian dashboard/player, the Web App appears to serve dual purposes:
1. **Marketing & Landing:** High-fidelity 3D and Framer Motion animations (`_index.jsx`, `about.jsx`, `pricing.jsx`).
2. **Dashboard & Engine:** (`dashboard.jsx`, `engine.jsx`, `player.jsx`, `docs.jsx`).

### Routing
React Router file-based routing handles the hierarchy.
- `/` (`_index.jsx`) - Marketing landing page.
- `/login`, `/register` - Authentication.
- `/dashboard` - Library and management.
- `/player` - Web-based audio player.
- `/engine` - Likely an admin or diagnostics interface for the backend TTS engine.

### Missing Parity
- **State Management:** Zustand is absent from the web `package.json`, suggesting state might be managed locally via React hooks or React Router loaders/actions.
- **Player Interface:** Instead of `react-native-track-player`, the web app must rely on HTML5 Audio or Web Audio API, which significantly impacts background playback and offline capabilities compared to mobile.
