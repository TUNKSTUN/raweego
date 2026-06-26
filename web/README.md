# RaweeGo Web App

The RaweeGo web application — document upload, management, and synchronized audio playback in the browser.

## Tech Stack

- **React Router v7** — file-based routing with SSR support
- **Vite 8** — build tooling
- **Tailwind CSS v4** — utility-first styling
- **Three.js** + `@react-three/fiber` — 3D animations on the landing page
- **Framer Motion** — page transitions and micro-animations
- **Supabase JS** — authentication and session management
- **Geist** — font

## Routes

| Route | Description |
|---|---|
| `/` | Landing page with 3D hero |
| `/login` | Supabase auth login |
| `/register` | User registration |
| `/dashboard` | Document library and management |
| `/player/:id` | Synchronized audio player / teleprompter |
| `/pricing` | Subscription plans |
| `/about` | About page |
| `/privacy` | Privacy policy |
| `/terms` | Terms of service |
| `/docs` | User-facing documentation |
| `/engine` | Technical overview page |

## Development

```bash
# Install dependencies
npm install

# Start dev server
npm run dev
# → http://localhost:5173

# Build for production
npm run build

# Preview production build
npm run preview
```

## Environment

The web app connects to the RaweeGo backend. Set the API base URL via the environments config in `environments/`.

For local development, the backend runs on `http://localhost:3000`.

## Authentication

Authentication is handled via Supabase JS (`@supabase/supabase-js`). The Supabase client is initialized in `app/supabase.ts`. All protected routes check for a valid Supabase session.
