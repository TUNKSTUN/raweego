# 02. Brand System & Theme

The website employs a highly custom, minimal, dark-mode-first aesthetic defined primarily in `index.css`.

## Core Variables
- **Background:** `#050505` (Deep Black)
- **Text:** `#fafafa` (Off-white)
- **Muted Text:** `#a1a1aa` (Zinc 400)
- **Accent Color:** `#ff3366` (Vibrant Magenta/Pink)
- **Card Background:** `#0f0f11`

## Typography
- **Primary Font:** Geist / Inter.
- **Characteristics:** Extremely tight tracking on heroes (`letter-spacing: -0.05em`), heavy weights (`fontWeight: 800-900`), and massive responsive clamp sizing for impact (`clamp(var(--text-h1), 10vw, var(--text-hero))`).

## Visual Identity & Personality
The brand personality heavily mirrors highly polished, developer-focused or modern consumer SaaS tools like **Linear** or **Vercel**, mixed with the dark aesthetics of **Spotify**. 

**Key Traits:**
- **High Contrast:** Neon magenta popping off deep black.
- **Glassmorphism:** Use of `backdrop-filter: blur(20px)` for panels and navbars.
- **Organic Tech:** The inclusion of WebGL shaders (`Blobber.jsx`, `FluidHourglass.jsx`) adds an organic, almost alien or deeply technological vibe, contrasting the sharp typographic grids.

## Conclusion
The design system feels extremely premium. It is optimized for maximum "wow" factor upon initial load, prioritizing aesthetic appeal to communicate product sophistication.
