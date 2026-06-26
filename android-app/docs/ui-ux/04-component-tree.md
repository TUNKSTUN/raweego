# 04. Component Architecture

Raweego's UI architecture relies heavily on composable, reusable UI primitives located in `src/components/ui/` and complex feature-level components categorized by domain.

## Organization
The component tree strictly separates dumb presentation layers (`/ui`) from smart, data-connected layers (`/player`, `/library`).

```mermaid
graph TD
    App[Screens] --> Features[Feature Components]
    Features --> Layout[Layout Components]
    Features --> UI[UI Primitives]
    
    subgraph UI Primitives
        Button
        Card
        ProgressBar
        Typography
    end
    
    subgraph Layout
        OfflineBanner
        SafeAreaView
    end
    
    subgraph Feature Components
        MiniPlayer
        DocumentCard
        PaywallSheet
    end
```

## Prop Drilling & State
The app limits prop drilling by aggressively utilizing Zustand hooks (`usePlayerStore`, `useThemeStore`, etc.) directly inside deep children. 
For example, the `<MiniPlayer />` does not accept `isPlaying` via props from the layout; it subscribes directly to the player store.

## Design Patterns
- **Haptic Feedback:** Embedded into primitive interactive components (like generic Buttons).
- **Animation Primitives:** Heavy utilization of `react-native-reanimated` (`SlideInDown`, `FadeIn`) applied directly inside UI wrappers rather than the screen level.
- **Strict Styling:** Components rely almost entirely on NativeWind classNames mapping to `tokens.ts`.
