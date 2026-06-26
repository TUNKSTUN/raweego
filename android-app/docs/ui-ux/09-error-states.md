# 09. Error & Loading States

The app utilizes aggressive Skeleton loading to prevent layout shift, but is relatively immature regarding offline and error states.

## Loading States (Implemented)
- **Aggressive Skeletons:** `ScreenSkeletons.tsx` contains bespoke, pixel-perfect skeleton compositions for Home, Library, Search, and Downloads.
- **Data Fetching:** When `isLoading` is true, the screen renders `<HomeScreenSkeleton />` wrapped in the standard `Screen` layout, ensuring navigation tabs remain visible and interactive while content loads.

## Empty States (Implemented)
- **`<EmptyState />` primitive:** Exists in `src/components/ui/`. It accepts a Lucide icon, title, subtitle, and optional Call to Action button.

## Error & Offline States (Missing or Partial)
- **Offline Banner:** `<OfflineBanner />` exists in the Root Layout but is currently mocked to always be hidden. The `useOfflineStore` exists but isn't wired to `@react-native-community/netinfo` aggressively enough to trigger UI locks.
- **Retry Mechanisms:** If a feed fails to load, there are no "Tap to retry" fallbacks. The user must manually trigger a pull-to-refresh (which is implemented on the `HomeScreen`).
- **Media Failures:** If `track-player` stalls due to network loss, there is no generic toast or spinner informing the user of the stall.
