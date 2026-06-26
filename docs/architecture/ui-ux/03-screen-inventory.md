# 03. Screen Inventory

A comprehensive catalog of all screens discovered in the `app/` directory via Expo Router.

## Authentication
| Route | Name | Purpose | Entry Points |
|---|---|---|---|
| `/login` | Login | User authentication and entry. | Boot redirect |

## Core App (Tabs)
| Route | Name | Purpose | Entry Points |
|---|---|---|---|
| `/(main)` | Home | Dashboard, recent items, generic entry. | Post-login, Tab |
| `/(main)/library` | Library | List of all user uploaded documents/audio. | Tab |
| `/(main)/search` | Search | Global search interface. | Tab |
| `/(main)/downloads` | Downloads | Offline content management. | Tab |
| `/(main)/profile` | Profile | High-level user info and links to settings. | Tab |

## Document & Playback
| Route | Name | Purpose | Entry Points |
|---|---|---|---|
| `/document/[id]` | Document Reader | Full-screen document reader and player. | Library, Home |
| `/document/ai/` | Unknown AI View | Assumed to be AI interaction or flashcards. | Document Reader |

## Settings
| Route | Name | Purpose | Entry Points |
|---|---|---|---|
| `/settings/` | Settings Menu | Main preferences list. | Profile |
| `/settings/accessibility` | Accessibility | Font size, contrast, visual tweaks. | Settings |
| `/settings/appearance` | Appearance | Light/Dark theme overrides. | Settings |
| `/settings/notifications` | Notifications | Push notification preferences. | Settings |
| `/settings/playback` | Playback | Default speed, continuous play settings. | Settings |
| `/settings/storage` | Storage | Cache clearing and local storage limits. | Settings |

## Billing
| Route | Name | Purpose | Entry Points |
|---|---|---|---|
| `/subscription/details` | Active Sub | View current subscription status. | Profile |
| `/subscription/plans` | Paywall | View and upgrade plans via IAP. | Profile, Limits |
