# RaweeGo Control Plane - Setup & Getting Started

## Project Overview

The **RaweeGo Control Plane** is a separate React Router 8 application that serves as the internal admin portal for managing the RaweeGo platform. It's an independent module alongside the mobile app and main website.

### Key Features

- **User Management** - View, search, suspend, delete users
- **Analytics Dashboard** - DAU, MAU, retention metrics
- **Billing & Subscriptions** - Track revenue, plans, failed payments
- **Push Notifications** - Create and send campaigns to user segments
- **Document Management** - Monitor processing, retry jobs
- **AI Cost Monitoring** - Track model usage and expenses
- **System Health** - Real-time status checks
- **Admin Settings** - Preferences and security

## Installation

### Prerequisites

- Node.js 18+
- npm or yarn

### Setup Steps

```bash
# Navigate to control-plane directory
cd control-plane

# Install dependencies
npm install

# Create environment file
cat > .env.local << EOF
VITE_API_URL=http://localhost:8080
VITE_WS_URL=ws://localhost:8080
EOF

# Start dev server
npm run dev
```

Dev server runs on **http://localhost:3001**

## Project Structure

```
control-plane/
├── app/
│   ├── routes/                    # Page components
│   │   ├── login.jsx              # Auth page
│   │   ├── _index.jsx             # Dashboard
│   │   ├── users.jsx
│   │   ├── analytics.jsx
│   │   ├── billing.jsx
│   │   ├── notifications.jsx
│   │   ├── documents.jsx
│   │   ├── costs.jsx
│   │   └── settings.jsx
│   ├── components/
│   │   ├── Layout.jsx             # Main wrapper
│   │   └── Sidebar.jsx            # Navigation
│   ├── stores/
│   │   ├── authStore.js           # Zustand auth
│   │   └── uiStore.js             # UI state
│   ├── api/
│   │   ├── client.js              # HTTP client
│   │   └── index.js               # Singleton
│   ├── root.jsx                   # Root component
│   └── index.css                  # Styles
├── public/
│   └── index.html
├── vite.config.js
├── tailwind.config.js
├── package.json
└── README.md
```

## Authentication

### Login Flow

1. Navigate to `/login`
2. Enter admin email & password
3. API endpoint: `POST /api/admin/auth/login`
4. Returns: `{ user, token }`
5. Token stored in Zustand + localStorage
6. Redirects to dashboard

### Test Credentials (Mock)

```
Email: admin@raweego.com
Password: demo1234
```

**Note:** Credentials are currently mocked. Update `authStore.js` login method to connect to actual backend.

## Configuration

### Environment Variables

Create `.env.local`:

```
# Backend API
VITE_API_URL=http://localhost:8080
VITE_WS_URL=ws://localhost:8080
```

### API Configuration

The app is configured to proxy requests to the backend via Vite:

```javascript
// vite.config.js
proxy: {
  "/api": {
    target: process.env.VITE_API_URL || "http://localhost:8080",
    changeOrigin: true,
  },
}
```

All API calls use the base URL `/api/admin/*`

## State Management

### Zustand Stores

**authStore.js** - Authentication

- `user`, `token`, `role`, `permissions`
- Methods: `login()`, `logout()`, `hasPermission()`
- Persisted to localStorage

**uiStore.js** - UI State

- `sidebarOpen`, `theme`, `notifications`
- Methods: `toggleSidebar()`, `setTheme()`, `addNotification()`

### Usage

```javascript
import { useAuthStore } from "../stores/authStore.js";

export default function MyComponent() {
  const { user, logout, hasPermission } = useAuthStore();

  if (!hasPermission("users:read")) {
    return <div>Access Denied</div>;
  }

  return <div>Hello, {user.email}!</div>;
}
```

## API Integration

### API Client

Located in `app/api/client.js`:

```javascript
import { getAPIClient } from "../api/index.js";

const api = getAPIClient();
const users = await api.getUsers({ plan: "pro" });
```

### Available Methods

```javascript
// Auth
await api.login(email, password);

// Users
await api.getUsers(filters);
await api.getUser(userId);
await api.suspendUser(userId);
await api.deleteUser(userId);
await api.revokeUserSessions(userId);

// Analytics
await api.getDAU();
await api.getMAU();
await api.getRetention();

// Billing
await api.getSubscriptions(filters);
await api.getBillingMetrics();

// Notifications
await api.sendNotification(payload);

// Documents
await api.getDocuments(filters);
await api.retryDocument(docId);

// System
await api.getHealth();
await api.getMetrics();
```

## Features by Page

### Dashboard (`/`)

- Key performance metrics
- System health status
- Quick action shortcuts
- Recent activity feed

### Users (`/users`)

- User list with search/filter
- Plan selector filter
- User details display
- Actions: suspend, delete

### Analytics (`/analytics`)

- DAU/MAU metrics
- Retention rates (Day 1, 7, 30)
- Top categories
- Trend indicators

### Billing (`/billing`)

- MRR/ARR display
- Active subscriptions count
- Churn rate
- Revenue by plan breakdown
- Failed payments alert

### Notifications (`/notifications`)

- Campaign composer
- Title + message input
- Segment targeting (all, free, paid, inactive)
- Platform selection (iOS, Android, both)

### Documents (`/documents`)

- Processing status table
- Filter: all, processing, completed, failed
- Actions: retry, delete
- File size and status display

### Costs (`/costs`)

- Monthly cost total
- Tokens used
- Cost by model pie chart
- Weekly cost trends

### Settings (`/settings`)

- Theme preference
- Email notifications toggle
- 2FA setup
- API key rotation interval
- System info

## Styling

### Tailwind CSS

The app uses Tailwind CSS 4.3 with custom components:

```css
.btn-primary    /* Blue action button */
.btn-secondary  /* Gray secondary button */
.input-field    /* Standard form input */
.card           /* White card container */
.card-header    /* Card header section */
```

### Color Scheme

- Primary: Blue (`#3b82f6`)
- Success: Green (`#10b981`)
- Danger: Red (`#ef4444`)
- Warning: Amber (`#f59e0b`)
- Dark sidebar: Gray-900
- Light content: Gray-50

## Role-Based Access Control (RBAC)

### Roles

- `super_admin` - Full access
- `support` - User management only
- `billing` - Billing & subscriptions
- `analytics` - Read-only analytics
- `moderator` - Content & abuse moderation

### Permissions

```javascript
const ROLE_PERMISSIONS = {
  super_admin: ["users:read", "users:write", "users:delete", ...],
  support: ["users:read", "users:write", ...],
  billing: ["subscriptions:read", "billing:read", ...],
  analytics: ["analytics:read", "usage:read"],
  moderator: ["moderation:read", "moderation:write", ...],
}
```

### Permission Checking

```javascript
import { useAuthStore } from "../stores/authStore.js";

export default function MyPage() {
  const { hasPermission } = useAuthStore();

  if (!hasPermission("documents:delete")) {
    return <div>Insufficient permissions</div>;
  }

  return <button>Delete Document</button>;
}
```

## Development Workflow

### Adding a New Page

1. **Create route file** in `app/routes/page-name.jsx`:

```jsx
import { useEffect, useState } from "react";
import { MainLayout } from "../components/Layout.jsx";
import { getAPIClient } from "../api/index.js";

export default function PageName() {
  const api = getAPIClient();
  const [data, setData] = useState(null);

  useEffect(() => {
    const load = async () => {
      const result = await api.getNewData();
      setData(result);
    };
    load();
  }, []);

  return (
    <MainLayout>
      <div className="max-w-7xl mx-auto">{/* Content */}</div>
    </MainLayout>
  );
}
```

2. **Add to sidebar** in `app/components/Sidebar.jsx`:

```javascript
const menuItems = [
  // ... existing items
  {
    icon: IconComponent,
    label: "Page Name",
    path: "/page-name",
    permission: "permission:read",
  },
];
```

3. **Add API method** in `app/api/client.js`:

```javascript
async getNewData(filters = {}) {
  const params = new URLSearchParams(filters);
  return this.request(`/endpoint?${params}`);
}
```

### Connecting to Backend

Current API calls return mock data. To connect to real backend:

1. Update `app/api/client.js` endpoints with actual paths
2. Set `VITE_API_URL` to your backend server
3. Ensure JWT token is sent in Authorization header
4. Handle 401 errors (already implemented)

## Build & Deployment

### Development

```bash
npm run dev          # http://localhost:3001
```

### Production Build

```bash
npm run build        # Creates dist/ folder
npm run preview      # Preview production build
```

### Deployment Options

- Vercel / Netlify (static SPA)
- Docker container
- Any static file server

## Security Notes

- ✅ JWT-based authentication
- ✅ CORS handled via proxy
- ✅ Auto-logout on 401
- ✅ RBAC enforcement
- ✅ No API keys in frontend
- ✅ Token stored in Zustand (session)

### Recommendations

- Use HTTPS in production
- Set secure cookies for tokens
- Implement rate limiting on backend
- Add audit logging for all admin actions
- Use 2FA for admin accounts
- Rotate API keys regularly

## Troubleshooting

### Port Already in Use

```bash
# Kill process on port 3001
npx kill-port 3001
npm run dev
```

### API Connection Issues

```bash
# Check backend is running
curl http://localhost:8080/health

# Verify VITE_API_URL env var
echo $VITE_API_URL
```

### Login Not Working

- Check network tab for 401/500 errors
- Verify backend `/api/admin/auth/login` endpoint
- Mock credentials currently: admin@raweego.com / demo1234

### Module Not Found Errors

```bash
# Clear node_modules and reinstall
rm -rf node_modules package-lock.json
npm install
```

## Next Steps

1. **Connect Backend** - Update API endpoints in `app/api/client.js`
2. **Add Real Auth** - Replace mock login with actual backend auth
3. **Implement WebSockets** - Add real-time notifications
4. **Add More Modules** - Implement remaining feature pages
5. **Add Tests** - Create unit & integration tests
6. **Deploy** - Set up CI/CD and deploy to production

## Support

For questions or issues, refer to:

- `README.md` - Quick overview
- `ARCHITECTURE.md` - Technical deep-dive
- Zustand docs: https://github.com/pmndrs/zustand
- React Router docs: https://reactrouter.com
- Tailwind docs: https://tailwindcss.com
