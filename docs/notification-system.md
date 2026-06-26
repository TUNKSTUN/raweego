# RaweeGo — Push Notification System

> **Purpose**: Complete specification and implementation guide for the RaweeGo push notification system across Android and iOS. Covers delivery architecture, notification categories, payload schemas, opt-in flows, and backend triggers.

---

## 1. Architecture Overview

```
Backend Event                     Notification Pipeline
─────────────                     ─────────────────────
Document ready       ──────────→  Backend (Go)
Narration ready                       │
Trial expiring                        ↓
Payment events                   Expo Push Service
Streak reminders                      │
                                      ├──→ FCM → Android Device
                                      └──→ APNs → iOS Device
```

### Components

| Component | Technology | Role |
|---|---|---|
| **Push Gateway** | Expo Push Notifications API | Unified FCM + APNs abstraction |
| **FCM** | Firebase Cloud Messaging | Android delivery |
| **APNs** | Apple Push Notification service | iOS delivery |
| **Backend Trigger** | Go goroutines / queue events | When to send |
| **Mobile Handler** | `expo-notifications` | Receive + display + deep-link |
| **Token Storage** | `push_tokens` PostgreSQL table | Per-device token registry |

---

## 2. Setup & Configuration

### 2.1 Expo Credentials

```bash
# Install EAS CLI
npm install -g eas-cli

# Configure push credentials
eas credentials

# This generates:
# - Google Services JSON (FCM)
# - APNs Auth Key (.p8)
# These are attached to the Expo project and embedded at build time.
```

### 2.2 Backend Environment

```bash
# .env additions
EXPO_PUSH_ACCESS_TOKEN=ExpoAccessToken[...]   # from expo.dev account settings
```

### 2.3 Mobile Permissions

```typescript
// src/providers/NotificationProvider.tsx

import * as Notifications from 'expo-notifications';
import * as Device from 'expo-device';

Notifications.setNotificationHandler({
  handleNotification: async () => ({
    shouldShowAlert: true,
    shouldPlaySound: false,
    shouldSetBadge:  true,
  }),
});

async function registerForPushNotifications(): Promise<string | null> {
  if (!Device.isDevice) return null;  // Simulator has no push token

  const { status: existing } = await Notifications.getPermissionsAsync();
  let finalStatus = existing;

  if (existing !== 'granted') {
    const { status } = await Notifications.requestPermissionsAsync();
    finalStatus = status;
  }

  if (finalStatus !== 'granted') return null;

  const { data: token } = await Notifications.getExpoPushTokenAsync({
    projectId: process.env.EXPO_PUBLIC_PROJECT_ID,
  });

  return token;
}
```

### 2.4 Token Registration Flow

```
App launches (after login)
    │
    └── NotificationProvider.registerForPushNotifications()
              │
              ├── Request permission (show OS dialog if first time)
              │
              ├── Get Expo Push Token
              │
              └── POST /api/v1/users/push-token
                        { token, platform: 'android' | 'ios', device_id }
                              │
                              └── Backend:
                                    INSERT INTO push_tokens
                                    (user_id, token, platform, device_id, created_at)
                                    ON CONFLICT (device_id) DO UPDATE SET token = EXCLUDED.token
```

---

## 3. Database Schema

```sql
-- Push token registry
CREATE TABLE push_tokens (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token       TEXT NOT NULL,
  platform    TEXT NOT NULL CHECK (platform IN ('android', 'ios')),
  device_id   TEXT NOT NULL UNIQUE,
  created_at  TIMESTAMPTZ DEFAULT NOW(),
  last_seen   TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX push_tokens_user_id_idx ON push_tokens(user_id);

-- Notification log (for deduplication + analytics)
CREATE TABLE notification_log (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  category        TEXT NOT NULL,
  title           TEXT NOT NULL,
  body            TEXT NOT NULL,
  data            JSONB,
  expo_ticket_id  TEXT,
  status          TEXT DEFAULT 'sent',  -- sent | delivered | failed
  sent_at         TIMESTAMPTZ DEFAULT NOW()
);

-- Notification preferences per user
CREATE TABLE notification_preferences (
  user_id              UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  document_ready       BOOLEAN DEFAULT TRUE,
  narration_ready      BOOLEAN DEFAULT TRUE,
  trial_reminders      BOOLEAN DEFAULT TRUE,
  streak_reminders     BOOLEAN DEFAULT TRUE,
  weekly_digest        BOOLEAN DEFAULT TRUE,
  marketing            BOOLEAN DEFAULT FALSE,
  updated_at           TIMESTAMPTZ DEFAULT NOW()
);
```

---

## 4. Notification Categories

### 4.1 Document Processing Complete

**Trigger**: `DocumentProcessor.ProcessDocument()` completes successfully

```json
{
  "to": "ExpoToken[...]",
  "title": "📄 Your document is ready",
  "body": "\"The Design of Everyday Things\" is ready to listen.",
  "data": {
    "category": "document_ready",
    "document_id": "uuid",
    "action": "open_document"
  },
  "sound": "default",
  "badge": 1
}
```

**Deep link**: `/(main)/library` → auto-open document details

---

### 4.2 Narration Ready

**Trigger**: All Priority 50 chunks generated (first ~10 chunks ready)

```json
{
  "title": "🎧 Audio ready — start listening",
  "body": "Your narration for \"The Design of Everyday Things\" is ready.",
  "data": {
    "category": "narration_ready",
    "document_id": "uuid",
    "narration_id": "uuid",
    "action": "open_player"
  }
}
```

---

### 4.3 Trial Expiry Reminders

**Trigger**: Scheduled job at T-3 days, T-1 day, T-0 (day of expiry)

```json
// T-3 days
{
  "title": "⏰ 3 days left in your free trial",
  "body": "Keep unlimited listening — upgrade before your trial ends.",
  "data": { "category": "trial_reminder", "days_left": 3, "action": "open_plans" }
}

// T-0
{
  "title": "⚠️ Your trial ends today",
  "body": "Upgrade now to keep all your progress and premium voices.",
  "data": { "category": "trial_expiry", "days_left": 0, "action": "open_plans" }
}
```

---

### 4.4 Streak Reminder

**Trigger**: Scheduled at 7pm local time if no listening activity that day

```json
{
  "title": "🔥 Keep your streak alive",
  "body": "You're on a 5-day listening streak. Don't break it today!",
  "data": { "category": "streak_reminder", "streak_days": 5, "action": "open_home" }
}
```

---

### 4.5 Weekly Digest

**Trigger**: Every Sunday 10am local time

```json
{
  "title": "📊 Your week in RaweeGo",
  "body": "You listened for 3h 42m and completed 2 documents this week.",
  "data": { "category": "weekly_digest", "action": "open_profile" }
}
```

---

### 4.6 Payment Events

```json
// Successful purchase
{
  "title": "✅ Welcome to Premium!",
  "body": "Your subscription is now active. Enjoy unlimited listening.",
  "data": { "category": "payment_success", "plan": "premium_yearly" }
}

// Payment failed / grace period
{
  "title": "⚠️ Payment issue",
  "body": "We couldn't process your payment. Update your billing details.",
  "data": { "category": "payment_failed", "action": "open_subscription" }
}
```

---

## 5. Backend Notification Service (Go)

### 5.1 Service Interface

```go
// internal/usecase/notification_service.go

type NotificationService struct {
  db             *sql.DB
  expoAccessToken string
}

type NotificationPayload struct {
  UserID   uuid.UUID
  Category string
  Title    string
  Body     string
  Data     map[string]interface{}
  Sound    string  // "default" | ""
  Badge    int
}

func (s *NotificationService) Send(ctx context.Context, p NotificationPayload) error {
  // 1. Check user notification preferences
  // 2. Fetch all push_tokens for user_id
  // 3. For each token: POST to Expo Push API
  // 4. Log to notification_log
}

func (s *NotificationService) SendToUser(ctx context.Context, userID uuid.UUID, category, title, body string, data map[string]interface{}) error {
  return s.Send(ctx, NotificationPayload{
    UserID: userID, Category: category,
    Title: title, Body: body, Data: data,
    Sound: "default",
  })
}
```

### 5.2 Expo Push API Call

```go
type ExpoPushMessage struct {
  To       string                 `json:"to"`
  Title    string                 `json:"title"`
  Body     string                 `json:"body"`
  Data     map[string]interface{} `json:"data,omitempty"`
  Sound    string                 `json:"sound,omitempty"`
  Badge    int                    `json:"badge,omitempty"`
  Priority string                 `json:"priority"` // "default" | "normal" | "high"
}

func (s *NotificationService) sendViaExpo(ctx context.Context, token string, msg ExpoPushMessage) error {
  msg.To = token
  msg.Priority = "high"

  body, _ := json.Marshal(msg)
  req, _ := http.NewRequestWithContext(ctx, "POST",
    "https://exp.host/--/api/v2/push/send", bytes.NewReader(body))

  req.Header.Set("Content-Type", "application/json")
  req.Header.Set("Authorization", "Bearer "+s.expoAccessToken)
  req.Header.Set("Accept-Encoding", "gzip, deflate")

  resp, err := http.DefaultClient.Do(req)
  // Handle Expo receipt validation...
  return err
}
```

### 5.3 Trigger Points in Codebase

| Location | Event | Notification Sent |
|---|---|---|
| `DocumentProcessor.ProcessDocument()` → success | Document ready | `document_ready` |
| `VoiceWorker` → first 10 chunks ready | Narration ready | `narration_ready` |
| `ScheduledJobs.CheckTrialExpiry()` | T-3, T-1, T-0 | `trial_reminder` / `trial_expiry` |
| `ScheduledJobs.StreakReminder()` | No activity by 7pm | `streak_reminder` |
| `PaymentWebhookHandler` → success | Purchase | `payment_success` |
| `PaymentWebhookHandler` → failure | Billing failure | `payment_failed` |

### 5.4 Scheduled Jobs (Go Cron)

```go
// internal/jobs/scheduler.go
func StartScheduler(db *sql.DB, notifSvc *NotificationService) {
  c := cron.New(cron.WithLocation(time.UTC))

  // Trial expiry check — runs daily at 9am UTC
  c.AddFunc("0 9 * * *", func() {
    checkTrialExpiry(db, notifSvc)
  })

  // Streak reminder — runs daily at 2pm UTC (≈7pm IST)
  c.AddFunc("0 14 * * *", func() {
    sendStreakReminders(db, notifSvc)
  })

  // Weekly digest — every Sunday 5am UTC
  c.AddFunc("0 5 * * 0", func() {
    sendWeeklyDigests(db, notifSvc)
  })

  c.Start()
}
```

---

## 6. Mobile Notification Handler

```typescript
// src/providers/NotificationProvider.tsx

export function NotificationProvider({ children }: { children: React.ReactNode }) {
  const router = useRouter();

  useEffect(() => {
    // Register token on mount
    registerForPushNotifications().then(token => {
      if (token) api.post('/users/push-token', { token, platform: Platform.OS });
    });

    // Handle notification tap while app is foregrounded
    const foregroundSub = Notifications.addNotificationReceivedListener(notification => {
      const { category } = notification.request.content.data as any;
      // Optionally show in-app toast instead of system notification
    });

    // Handle notification tap (background or killed)
    const responseSub = Notifications.addNotificationResponseReceivedListener(response => {
      const data = response.notification.request.content.data as NotificationData;
      handleDeepLink(data, router);
    });

    return () => {
      foregroundSub.remove();
      responseSub.remove();
    };
  }, []);

  return <>{children}</>;
}

function handleDeepLink(data: NotificationData, router: Router) {
  switch (data.action) {
    case 'open_document':
      router.push(`/document/${data.document_id}`);
      break;
    case 'open_player':
      router.push(`/document/${data.document_id}/player`);
      break;
    case 'open_plans':
      router.push('/subscription/plans');
      break;
    case 'open_home':
      router.push('/(main)');
      break;
    case 'open_profile':
      router.push('/(main)/profile');
      break;
    case 'open_subscription':
      router.push('/subscription/details');
      break;
  }
}
```

---

## 7. User Preferences UI

The Notifications settings screen (`app/settings/notifications.tsx`) exposes per-category toggles:

| Toggle | Category | Default |
|---|---|---|
| Document Processing | `document_ready` | ON |
| Audio Ready | `narration_ready` | ON |
| Trial Reminders | `trial_reminders` | ON |
| Streak Reminders | `streak_reminders` | ON |
| Weekly Digest | `weekly_digest` | ON |
| Marketing & Offers | `marketing` | OFF |

Changes → `PATCH /api/v1/users/notification-preferences`

---

## 8. New Backend Endpoints Required

| Endpoint | Method | Description |
|---|---|---|
| `/users/push-token` | POST | Register/update push token |
| `/users/push-token` | DELETE | Deregister (on logout) |
| `/users/notification-preferences` | GET | Get preferences |
| `/users/notification-preferences` | PATCH | Update preferences |
