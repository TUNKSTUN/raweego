# RaweeGo Website Content Audit

## Overview

- Current site is a dark-themed marketing/app experience built with React Router and Vite.
- Core product positioning: turn documents into audio podcasts, with a modern AI/audio UX.
- The homepage is visually strong and has a coherent feature flow, but the overall site is still in a prototype state with many placeholder elements and missing conversion / SEO infrastructure.
- The product experience is partially implemented, with key pages such as `Docs`, `Contact`, `Pricing`, and `Dashboard` using static or stubbed content.

## Primary Strengths

- Bold visual identity with strong hero typography and dark mode styling.
- Clear product concept: audio-first document learning.
- Good use of motion and imagery to make the homepage feel premium.
- Site architecture is simple and easy to follow.

## Main Weaknesses

- No page-specific metadata, title tags, or Open Graph tags beyond root layout.
- Important pages contain placeholder / incomplete content:
  - `Docs` page lacks actual documentation sections or API details.
  - `Contact` form is non-functional and lacks any submission backend.
  - `Pricing` checkout is local stubbed behavior and a mock price ID.
  - `Privacy` and `Terms` are minimal and should be expanded to real legal text.
- App store download CTA is currently linking to `#` and should either be removed or updated to actual store pages.
- The `Dashboard` page is rich, but it is not part of the public marketing flow and may require gated access messaging.
- The site currently lacks trust signals, testimonials, social proof, or press mentions.

## Page-by-Page Audit

### Home

- Hero message is strong, but could be more benefit-focused.
- Messaging currently emphasizes "Read With Your Ears" and "PDF to Podcast".
- Missing secondary statements for:
  - who the product is for (students, professionals, knowledge workers)
  - the specific problem solved (eye fatigue, passive learning, time-poor readers)
- CTA buttons are appropriate, but `View Demo` leads to a product view rather than a polished demo experience.
- App download section is visually compelling, but functionally incomplete.
- FAQ is too short; additional trust and feature FAQs are needed.

### Pricing

- Clear tier layout, but lacks nuance on features and limitations.
- Language like "Advanced AI Document Q&A" may not be accurate or backed by product content.
- `Enterprise` plan should offer a contact CTA, but the page does not reference real enterprise benefits.
- Local checkout integration uses `http://localhost:3000` and a placeholder price ID.

### Engine

- Strong product narrative for the technical audience.
- The architecture flow is a good differentiator, and the copy communicates speed and chunked processing.
- The page would benefit from stronger customer-focused outcomes rather than engineering-only language.

### Docs

- Acts like a docs hub, but currently only contains introductory content and dead navigation links.
- Needs actual content for supported formats, quick start, voice customization, and API reference.
- The sidebar and links currently do not link to separate pages or anchors.

### About

- Simple mission-based copy, but lacks detail around team, values, or roadmap.
- Could include credibility statements: founders, use cases, product vision.

### Contact

- Good layout, but no real form handling.
- Should be updated with an actual backend endpoint or replaced by email / support contact details.

### Login / Register

- Well-designed forms with modern UI.
- Login/Register behavior is functional and leverages Supabase auth.
- `Forgot?` link points to `/forgot-password`, but that route does not exist in the current route config.

### Legal (Privacy / Terms)

- Placeholder text is present, but it is too brief for public-facing policy/legal pages.
- Should be expanded with actual privacy practices, data handling, cookies, user rights, acceptable use, payment terms, and contact info.

### Player / Dashboard

- `Player` is a product component and not a standard marketing page. It should remain gated behind real use or be converted into a true demo landing experience.
- `Dashboard` is a logged-in product page; it is appropriate for authenticated users, but should not be visible in marketing IA as a primary page unless you want to emphasize a self-serve product.

## Recommended Priorities

1. Add page-level SEO metadata and Open Graph tags.
2. Clean up or remove placeholder CTAs and local dev links.
3. Build a real `Docs` experience with structured content.
4. Add actual contact form functionality or replace with email CTA.
5. Make `Pricing` accurate and align with current product feature set.
6. Replace `Forgot?` link with a working flow or remove it.
7. Expand legal pages to full content before public launch.

## Suggested Quick Wins

- Add `meta` title/description per route.
- Add a single testimonial or customer quote on the homepage.
- Replace app store badges with real URLs or a simpler "Coming soon" block.
- Improve CTA copy to focus on immediate value.

## Technical Notes

- Site uses React Router v7 with route config defined in `web/app/routes/_index.jsx`.
- Common layout defined in `web/app/root.jsx`.
- Shared styles and theme variables are in `web/app/index.css`.
- App and marketing pages share a single codebase with auth and product UI.
- No SEO schema or structured data is present.
