# 01. Website Overview

The RaweeGo website acts as both a Marketing Landing Page and a functional Web Application (Dashboard/Player). It is built using React Router (Vite).

## Route Classification

| Route | Classification | Purpose |
|---|---|---|
| `/_index.jsx` | Marketing | Primary Landing Page. High visual fidelity. |
| `/pricing.jsx` | Marketing | Subscription tiers and feature breakdown. |
| `/about.jsx` | Marketing | Company/Product vision. |
| `/login.jsx`, `/register.jsx` | Authentication | Entry points to the functional application. |
| `/dashboard.jsx` | Dashboard | Document management, upload, and library access. |
| `/player.jsx` | Player | Web-based audio playback and "teleprompter" reading UI. |
| `/engine.jsx` | Engine / Admin | Diagnostics or direct interaction with the TTS backend. |
| `/docs.jsx` | Docs | Developer or user documentation. |
| `/privacy.jsx`, `/terms.jsx` | Legal | Standard compliance pages. |

## Architecture Map

```mermaid
graph TD
    Visitor[Anonymous Visitor] --> Landing[/]
    Landing --> Pricing[/pricing]
    Landing --> Auth[/login or /register]
    Landing --> Demo[/player]
    Auth --> Dashboard[/dashboard]
    Dashboard --> Player[/player]
    Dashboard --> Engine[/engine]
```

## Shared UI Components
- **Marketing Elements:** `ParticleField`, `FluidHourglass`, `FooterParticles`, `Blobber` (Heavy reliance on React Three Fiber and Framer Motion).
- **Structural:** `Navbar`, `ScrollSection`.
- **UI Primitives:** Base UI Headless components (`VoiceSettingsModal`).

## Summary
The website is a hybrid. It begins as a **Marketing Website** and transitions into a **Dashboard** and **Player**. Unlike many SaaS products that separate `www.domain.com` and `app.domain.com`, RaweeGo merges them into a single React Router application.
