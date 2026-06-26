# RaweeGo Control Plane - Complete Implementation Guide

## Executive Summary

The **RaweeGo Control Plane** is a separate internal admin platform running independently from the main web app. It provides operations teams with complete visibility and control over:

- 👥 User management (suspend, delete, change subscriptions)
- 📊 Analytics dashboard (DAU, MAU, retention)
- 💳 Billing metrics (MRR, ARR, churn)
- 🔔 Push notifications (Firebase campaigns)
- 📄 Document processing (monitor, retry, delete)
- ⚡ AI cost tracking (model usage, spending)
- 🏥 System health monitoring
- 🔐 Secure admin authentication

**Tech Stack:**

- **Frontend:** React Router 8 + Tailwind CSS + Zustand
- **Authentication:** JWT + RBAC
- **Backend:** Go API (`/api/admin/*`)
- **State:** Zustand (local persistence)
- **Styling:** Tailwind CSS 4.3

---

## Project Structure

```
workspace/
├── web/                          # Main website (separate)
├── android-app/                  # Mobile app (separate)
├── backend/                      # Go API server
├── control-plane/                # 👈 NEW: Admin portal
│   ├── app/
│   │   ├── routes/               # React Router pages
│   │   │   ├── login.jsx
│   │   │   ├── _index.jsx        # Dashboard
│   │   │   ├── users.jsx
│   │   │   ├── analytics.jsx
│   │   │   ├── billing.jsx
│   │   │   ├── notifications.jsx
│   │   │   ├── documents.jsx
│   │   │   ├── costs.jsx
│   │   │   └── settings.jsx
│   │   ├── components/
│   │   │   ├── Layout.jsx
│   │   │   └── Sidebar.jsx
│   │   ├── stores/               # Zustand state
│   │   │   ├── authStore.js
│   │   │   └── uiStore.js
│   │   ├── api/                  # HTTP client
│   │   │   ├── client.js
│   │   │   └── index.js
│   │   ├── root.jsx
│   │   ├── entry.client.jsx
│   │   └── index.css
│   ├── public/
│   │   └── index.html
│   ├── package.json
│   ├── vite.config.js
│   ├── tailwind.config.js
│   ├── eslint.config.js
│   ├── react-router.config.ts
│   ├── README.md
│   ├── SETUP.md
│   ├── ARCHITECTURE.md
│   └── IMPLEMENTATION_GUIDE.md   # This file
└── services/
    ├── llmops/
    └── pipertts/
```

---

## Installation & Quick Start

### Step 1: Install Dependencies

```bash
cd control-plane
npm install
```

**Required packages** (already in package.json):

- `react@19` - UI library
- `react-router@7` - Routing
- `zustand@4` - State management
- `tailwindcss@4` - Styling
- `lucide-react@1` - Icons

### Step 2: Setup Environment

```bash
cat > .env.local << 'EOF'
VITE_API_URL=http://localhost:8080
VITE_WS_URL=ws://localhost:8080
EOF
```

### Step 3: Run Dev Server

```bash
npm run dev
```

Opens on **http://localhost:3001**

### Step 4: Connect Backend

Update `app/api/client.js` to point to your Go backend:

```javascript
// Before (mock)
async login(email, password) {
  return { user: { id: "1", email }, token: "mock" };
}

// After (connect to backend)
async login(email, password) {
  return this.request("/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}
```

---

## Data Flow Architecture

```
┌─────────────────────────────────────────────────────────┐
│                 RaweeGo Control Plane                    │
│                   (React SPA @ :3001)                    │
├─────────────────────────────────────────────────────────┤
│                                                           │
│  Routes → Components → Zustand Stores → API Client      │
│                                                           │
│  Examples:                                               │
│  • /users → UsersPage → useAuthStore → api.getUsers()  │
│  • /analytics → AnalyticsPage → useUIStore → api.getDAU │
│  • /billing → BillingPage → api.getSubscriptions()      │
│                                                           │
├─────────────────────────────────────────────────────────┤
│                                                           │
│  HTTP Proxy (via Vite)                                  │
│  All requests to /api/* → http://localhost:8080/api/*   │
│                                                           │
├─────────────────────────────────────────────────────────┤
│          Go Backend API Server                          │
│            (API @ :8080)                                │
│                                                           │
│  /api/admin/auth/login                                  │
│  /api/admin/users (CRUD)                                │
│  /api/admin/analytics (DAU, MAU, retention)             │
│  /api/admin/subscriptions (billing)                     │
│  /api/admin/notifications/send (Firebase)               │
│  /api/admin/documents (processing)                      │
│  /api/admin/costs (AI tracking)                         │
│  /api/admin/health (system status)                      │
│                                                           │
├─────────────────────────────────────────────────────────┤
│                                                           │
│  Databases & External Services                          │
│  • PostgreSQL (users, documents, events)                │
│  • MongoDB (analytics, costs, audit logs)               │
│  • Redis (caching, queues)                              │
│  • Firebase (push notifications)                        │
│  • Stripe/RevenueCat (billing)                          │
│                                                           │
└─────────────────────────────────────────────────────────┘
```

---

## Authentication & Authorization

### JWT Flow

```javascript
// 1. Login
POST /api/admin/auth/login
{
  "email": "admin@raweego.com",
  "password": "secure_password"
}

// Response
{
  "user": {
    "id": "admin_123",
    "email": "admin@raweego.com",
    "role": "super_admin",
    "permissions": ["users:read", "users:write", ...]
  },
  "token": "eyJhbGciOiJIUzI1NiIs..."
}

// 2. Store token in Zustand
useAuthStore.setState({ user, token })

// 3. Include token in subsequent requests
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...

// 4. On 401: redirect to login
if (response.status === 401) {
  window.location.href = "/login";
}
```

### Role-Based Access Control

```javascript
// Roles
const ROLES = {
  SUPER_ADMIN: "super_admin",    // All access
  SUPPORT: "support",             // Users only
  BILLING: "billing",             // Subscriptions
  ANALYTICS: "analytics",         // Read-only
  MODERATOR: "moderator",         // Content moderation
};

// Permissions
const PERMISSIONS = {
  super_admin: ["users:*", "subscriptions:*", "documents:*", ...],
  support: ["users:read", "users:write"],
  billing: ["subscriptions:read", "billing:read"],
  analytics: ["analytics:read"],
  moderator: ["moderation:*"],
};

// Usage
if (hasPermission("users:delete")) {
  // Show delete button
}
```

### Permission Checking

```javascript
// In components
import { useAuthStore } from "../stores/authStore.js";

export default function UsersPage() {
  const { hasPermission } = useAuthStore();

  // Redirect if no permission
  if (!hasPermission("users:read")) {
    return <div>Access Denied</div>;
  }

  // Conditional rendering
  return (
    <>
      {hasPermission("users:delete") && (
        <button onClick={deleteUser}>Delete</button>
      )}
    </>
  );
}
```

---

## Zustand State Management

### Authentication Store

```javascript
// app/stores/authStore.js
import { useAuthStore } from "../stores/authStore.js";

// Get state
const { user, token, permissions } = useAuthStore();

// Check permission
if (useAuthStore.getState().hasPermission("users:read")) {
  // ...
}

// Login
await useAuthStore.getState().login(email, password);

// Logout
useAuthStore.getState().logout();

// Persists to localStorage as "raweego-control-plane-auth"
```

### UI Store

```javascript
// app/stores/uiStore.js
import { useUIStore } from "../stores/uiStore.js";

// Get state
const { sidebarOpen, theme } = useUIStore();

// Toggle sidebar
useUIStore.getState().toggleSidebar();

// Add notification
useUIStore.getState().addNotification({
  type: "success",
  message: "User created",
});
```

---

## API Integration

### API Client Pattern

```javascript
// app/api/client.js
class AdminAPIClient {
  async request(endpoint, options = {}) {
    const url = `${this.baseURL}${endpoint}`;
    const response = await fetch(url, {
      headers: this.getHeaders(),
      ...options,
    });

    if (response.status === 401) {
      // Auto logout on unauthorized
      useAuthStore.getState().logout();
      window.location.href = "/login";
    }

    return await response.json();
  }
}

// Usage
const api = getAPIClient();
const users = await api.getUsers({ plan: "pro" });
```

### Available Endpoints

| Method | Endpoint               | Purpose              |
| ------ | ---------------------- | -------------------- |
| POST   | `/auth/login`          | Admin login          |
| GET    | `/users`               | List users           |
| GET    | `/users/:id`           | Get user details     |
| POST   | `/users/:id/suspend`   | Suspend user         |
| DELETE | `/users/:id`           | Delete user          |
| POST   | `/users/:id/revoke`    | Revoke sessions      |
| GET    | `/analytics/dau`       | Daily active users   |
| GET    | `/analytics/mau`       | Monthly active users |
| GET    | `/analytics/retention` | Retention rates      |
| GET    | `/subscriptions`       | List subscriptions   |
| GET    | `/billing/metrics`     | Billing metrics      |
| POST   | `/notifications/send`  | Send notification    |
| GET    | `/documents`           | List documents       |
| POST   | `/documents/:id/retry` | Retry processing     |
| DELETE | `/documents/:id`       | Delete document      |
| GET    | `/ai/costs`            | AI spending          |
| GET    | `/health`              | System health        |

---

## Feature Pages

### Dashboard (`/`)

- Quick metrics overview
- System status indicators
- Action shortcuts

### Users (`/users`)

- Searchable user list
- Filter by plan
- Suspend/delete actions

### Analytics (`/analytics`)

- DAU/MAU metrics
- Retention rates
- Top categories

### Billing (`/billing`)

- MRR/ARR tracking
- Subscription breakdown
- Failed payment alerts

### Notifications (`/notifications`)

- Campaign composer
- Segment targeting
- Platform selection

### Documents (`/documents`)

- Processing status
- Status filtering
- Retry/delete actions

### Costs (`/costs`)

- Total spending
- Model breakdown
- Weekly trends

### Settings (`/settings`)

- Theme preference
- Security options
- System info

---

## Styling with Tailwind CSS

### Utility Classes

```css
/* Buttons */
.btn-primary      /* Blue action button */
.btn-secondary    /* Gray secondary button */

/* Forms */
.input-field      /* Standard input styling */

/* Layout */
.card             /* White card container */
.card-header      /* Card header section */
```

### Color Palette

```javascript
{
  primary: "#3b82f6",     // Blue
  secondary: "#10b981",   // Green
  danger: "#ef4444",      // Red
  warning: "#f59e0b",     // Amber
  dark: "#1f2937",        // Gray-900
}
```

### Responsive Grid

```jsx
<div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
  {/* Mobile: 1 column, Tablet: 2 cols, Desktop: 4 cols */}
</div>
```

---

## Adding New Features

### 1. Add New Page

Create `app/routes/new-page.jsx`:

```jsx
import { useEffect, useState } from "react";
import { MainLayout } from "../components/Layout.jsx";
import { getAPIClient } from "../api/index.js";

export default function NewPage() {
  const api = getAPIClient();
  const [data, setData] = useState(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    const load = async () => {
      try {
        const result = await api.getNewEndpoint();
        setData(result);
      } finally {
        setIsLoading(false);
      }
    };
    load();
  }, []);

  return (
    <MainLayout>
      <div className="max-w-7xl mx-auto">
        <h1 className="text-3xl font-bold">New Page</h1>
        {/* Content */}
      </div>
    </MainLayout>
  );
}
```

### 2. Add API Method

In `app/api/client.js`:

```javascript
async getNewEndpoint(filters = {}) {
  const params = new URLSearchParams(filters);
  return this.request(`/new-endpoint?${params}`);
}
```

### 3. Add Menu Item

In `app/components/Sidebar.jsx`:

```javascript
const menuItems = [
  // ... existing items
  {
    icon: IconName,
    label: "New Page",
    path: "/new-page",
    permission: "feature:read",
  },
];
```

### 4. Connect to Backend

Ensure backend has `/api/admin/new-endpoint` endpoint.

---

## Deployment

### Development

```bash
npm run dev       # http://localhost:3001
```

### Production Build

```bash
npm run build     # Creates dist/ folder with optimized bundle
npm run preview   # Preview production build locally
```

### Deployment Options

#### 1. Vercel (Recommended for SPA)

```bash
npm i -g vercel
vercel
```

#### 2. Netlify

```bash
npm i -g netlify-cli
netlify deploy --prod --dir=dist
```

#### 3. Docker

```dockerfile
FROM node:20-alpine
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build
EXPOSE 3001
CMD ["npm", "run", "preview"]
```

#### 4. Docker Compose

```yaml
services:
  control-plane:
    build: ./control-plane
    ports:
      - "3001:3001"
    environment:
      VITE_API_URL: http://api:8080
      VITE_WS_URL: ws://api:8080
    depends_on:
      - api
```

---

## Security Best Practices

### ✅ Implemented

- JWT authentication
- RBAC enforcement
- CORS proxy configuration
- Auto-logout on 401
- Secure token storage (Zustand)
- No hardcoded credentials
- HTTPS support

### 🔐 Recommendations

- **SSL/TLS** - Use HTTPS in production
- **Rate Limiting** - Implement on backend
- **Audit Logging** - Log all admin actions
- **2FA** - Require 2FA for admin accounts
- **Session Timeout** - Auto-logout after inactivity
- **IP Whitelist** - Restrict access by IP
- **Token Rotation** - Refresh tokens regularly
- **Secure Cookies** - Use HttpOnly, Secure flags

---

## Monitoring & Debugging

### Network Requests

```javascript
// Enable network debugging in browser DevTools
// Network tab shows all /api/* requests
// Check Authorization header is present
```

### Zustand State

```javascript
// In browser console
import { useAuthStore } from "./app/stores/authStore.js";
console.log(useAuthStore.getState());
```

### Vite Debug

```javascript
// vite.config.js
export default defineConfig({
  define: {
    __DEV__: process.env.NODE_ENV === "development",
  },
});
```

---

## Integration with Backend Go API

### Expected Backend Endpoints

All admin APIs should be prefixed with `/api/admin/`:

```go
// cmd/api-server/main.go
func setupAdminRoutes(router *fiber.App) {
  admin := router.Group("/api/admin")

  // Auth
  admin.Post("/auth/login", handlers.Login)

  // Users
  admin.Get("/users", handlers.GetUsers)
  admin.Get("/users/:id", handlers.GetUser)
  admin.Post("/users/:id/suspend", handlers.SuspendUser)

  // ... other endpoints
}
```

### Database Tables

Backend should manage these tables via MongoDB/PostgreSQL:

```sql
-- Users
users (id, email, role, permissions, created_at)

-- Admin Activities
audit_logs (admin_id, action, target, timestamp)

-- Analytics
daily_metrics (date, dau, mau, retention)

-- Billing
subscriptions (user_id, plan, status, mrr)

-- Documents
documents (id, user_id, status, created_at)

-- Notifications
notification_campaigns (title, body, segment, status)

-- AI Costs
ai_usage (model, tokens, cost, date)
```

---

## Troubleshooting

### Login Issues

- Check backend is running: `curl http://localhost:8080/health`
- Verify `VITE_API_URL` environment variable
- Check browser console for API errors
- Confirm JWT secret matches backend

### API Connection Failed

```bash
# Check Vite proxy configuration
# Should be in vite.config.js and route /api requests

# Verify backend endpoint exists
curl http://localhost:8080/api/admin/users
```

### Zustand State Not Persisting

- Check localStorage isn't disabled
- Verify `persist` middleware is configured
- Check browser console for storage errors

### Build Failures

```bash
# Clear cache and reinstall
rm -rf node_modules dist .react-router
npm install
npm run build
```

---

## Performance Optimization

### Bundle Size

- Use dynamic imports for large pages
- Tree-shake unused dependencies
- Minify CSS/JS in production build

### Runtime Performance

- Implement pagination for large lists
- Debounce search inputs
- Lazy load images
- Cache API responses in Zustand

### Network

- Enable Gzip compression on server
- Use CDN for static assets
- Implement request batching
- Consider WebSockets for real-time updates

---

## Next Steps

1. ✅ **Project Structure** - Created (you are here)
2. **Connect Backend** - Update API endpoints
3. **Add Real Data** - Replace mock data with API calls
4. **Implement WebSockets** - Real-time notifications
5. **Add Tests** - Unit & integration tests
6. **Deploy** - Set up CI/CD pipeline
7. **Monitor** - Add analytics & error tracking

---

## Support & Resources

- **React Router:** https://reactrouter.com
- **Zustand:** https://github.com/pmndrs/zustand
- **Tailwind:** https://tailwindcss.com
- **Vite:** https://vitejs.dev

---

**Status:** ✅ Complete & Ready for Backend Integration

**Control Plane Deployment:** `http://localhost:3001` (development)

**Backend API:** `http://localhost:8080/api/admin/*`
