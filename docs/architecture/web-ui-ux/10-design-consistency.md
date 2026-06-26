# 10. Design Consistency

The website demonstrates a high degree of consistency, largely due to a well-defined CSS token system in `index.css`.

## Core Elements
- **Cards:** All use `--card-bg` (`#0f0f11`) with a `1px solid var(--border-color)` (`#27272a`). They share `border-radius: 16px` or `24px`.
- **Buttons:** Sharp, non-rounded (`border-radius: 0` for primary CTA, though dashboard buttons use `8px`). This creates a slight inconsistency between marketing and app UI.
- **Typography:** Uses clamp functions (`clamp(var(--text-h1), 10vw, var(--text-hero))`) guaranteeing fluid scaling across devices.
- **Spacing:** Relies on semantic variables (`--space-sm` to `--space-3xl`), keeping margins mathematically aligned.

## Evaluation
- **Consistency Score: 8.5/10**
- **Notes:** The transition from the razor-sharp, brutalist marketing buttons (`border-radius: 0`) to the softer, rounded app buttons (`border-radius: 8px`) in the Dashboard is the only major visual break. Otherwise, the dark mode aesthetic holds perfectly.
