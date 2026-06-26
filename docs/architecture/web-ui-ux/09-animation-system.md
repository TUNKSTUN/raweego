# 09. Animation System

The website features an aggressive, high-end animation system blending CSS, Framer Motion, and WebGL (React Three Fiber/Three.js).

## Technologies Used
- **Framer Motion:** Handles all layout transitions, scroll triggers (`whileInView`), and micro-interactions (e.g., buttons scaling on hover, lists staggering in).
- **Three.js / R3F:** Powers massive, screen-filling organic effects (`FluidHourglass`, `ParticleField`, `Blobber`).

## Analysis of Effects
1. **FluidHourglass:** Used in the Hero section. It is masked with linear gradients to fade into the black background, creating depth.
2. **ScatteredBlobs:** Used as a background layer in the Player loading screen, making the waiting period feel active and high-tech.
3. **Teleprompter:** The core reading experience uses Framer Motion (`animate={{ scale: 1.02, opacity: 1 }}`) to draw the eye to the active sentence.

## Score: 9/10
The animations are not purely decorative; they serve a purpose. The teleprompter animation is functional UX. The WebGL backgrounds elevate the perceived value of the AI processing happening under the hood. However, on lower-end devices, the WebGL might cause frame drops, which could deter users before they even reach the product.
