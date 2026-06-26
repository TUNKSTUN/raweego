# 01. Theme System Architecture

Based on evidence from `tailwind.config.js`, `global.css`, and `src/theme/tokens.ts`, the existing Raweego mobile app employs a modern, dark-mode native aesthetics system heavily inspired by native iOS design patterns with subtle "intelligence dashboard" glassmorphism touches.

## Visual Style

- **Primary Aesthetic:** iOS Native / Minimalist Dashboard
- **Implementation Mechanism:** Tailwind CSS via `NativeWind v4`
- **Dark Mode Support:** Fully implemented via `useThemeStore` and Tailwind's `'class'` dark mode toggle.

## Token Inventory (`src/theme/tokens.ts`)

The theme is rigidly structured into semantic token buckets.

### Colors (Light & Dark Variants)

**Backgrounds:**
- `primary`: Clean white (`#FFFFFF`) / Deep black (`#050505`)
- `secondary`: Subtle gray (`#F5F5F7`) / Dark gray (`#111111`)
- `tertiary`: Soft gray (`#EBEBED`) / Elevated gray (`#1C1C1E`)
- `elevated`: White (`#FFFFFF`) / Elevated gray (`#1C1C1E`)
- `overlay`: Black with varying opacity (`40%` Light, `75%` Dark)

**Text:**
- `primary`: High contrast (`#1A1A1A` / `#FFFFFF`)
- `secondary`: Mid contrast (`#4A4A4A` / `#EBEBF5`)
- `tertiary`: Low contrast (`#8A8A8A` / `#8E8E93`)
- `inverse`: Inverted contrast for active buttons
- `accent`: Pink (`#FF3366`)

**Accent Identity:**
The brand utilizes a vibrant pink/magenta aesthetic:
- `primary`: `#FF3366`
- `secondary`: `#FF6B8A`
- `muted`: Low opacity pink for active states (`12%` / `15%`)

**Status & Semantic Colors:**
- Standard iOS semantic palette: 
  - Success: `#34C759` / `#30D158`
  - Warning: `#FF9F0A` / `#FFD60A`
  - Danger: `#FF3B30` / `#FF453A`
  - Info: `#0A84FF`

### Custom Player Tokens
There is a dedicated sub-theme exclusively for the Audio Player:
- Backgrounds are strictly dark-mode skewed even in light mode (`#1A1A1A`).
- The player slider is explicitly mapped to the primary accent (`#FF3366`).

## Typography
- **Sans Serif:** `Inter`, falling back to `SF Pro Display`.
- **Monospace:** `RobotoMono`, falling back to `SF Mono`.

## Tailwind Configuration (`tailwind.config.js`)
- Extensions perfectly map to the `tokens.ts` palette.
- No custom spacing, radius, or shadow overrides are present in the tailwind config file, suggesting reliance on Tailwind's default utility scales for structural layout.

## Theme Provider
The system utilizes `src/store/useThemeStore.ts` to manage the `'light'` vs `'dark'` explicit toggle and relies on Expo Router's `<Slot />` combined with NativeWind context to propagate styles down the tree. The status bar style explicitly flips between `light` and `dark` based on this store.
