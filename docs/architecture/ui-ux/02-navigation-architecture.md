# 02. Navigation Architecture

The Raweego mobile app relies on `expo-router` for file-based routing and deep linking. The navigation is heavily scoped using Route Groups `(group)` to separate authentication from the main application shell.

## Root Hierarchy

```mermaid
graph TD
    Root[app/_layout.tsx] --> AppBootstrap[AppBootstrap & Auth Guard]
    AppBootstrap --> Auth[(auth)]
    AppBootstrap --> Main[(main)]
    AppBootstrap --> DocumentStack[document/]
    AppBootstrap --> SettingsStack[settings/]
    AppBootstrap --> SubStack[subscription/]
    
    Auth --> Login[login.tsx]
    
    Main --> Tabs[Bottom Tabs]
    Tabs --> Home[index.tsx]
    Tabs --> Library[library.tsx]
    Tabs --> Search[search.tsx]
    Tabs --> Downloads[downloads.tsx]
    Tabs --> Profile[profile.tsx]
    
    Main --> MiniPlayer[MiniPlayer Overlay]
```

## Route Ownership & Protection

### Auth Flow
- Handled entirely within `app/_layout.tsx`.
- Utilizes `useAuthStore` to check `isAuthenticated`. 
- If not authenticated, redirects implicitly to `/login`.
- If authenticated, redirects implicitly to `/(main)`.

### Main Shell (Tabs)
- Lives in `app/(main)/_layout.tsx`.
- Uses a standard 5-tab layout (Home, Library, Search, Downloads, Profile).
- Injects a global `<MiniPlayer />` overlay directly above the tab bar.

### Deep Linking
- Handled natively by `expo-router` through the file system structure.
- Opening `raweego://document/123` maps directly to `app/document/[id].tsx`.
