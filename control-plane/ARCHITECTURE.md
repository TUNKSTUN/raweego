# Control Plane Architecture

## Directory Structure

```
control-plane/
├── app/
│   ├── routes/
│   │   ├── _index.jsx              # Dashboard
│   │   ├── login.jsx               # Login page
│   │   ├── users.jsx               # User management
│   │   ├── analytics.jsx           # Analytics dashboard
│   │   ├── billing.jsx             # Billing & subscriptions
│   │   ├── notifications.jsx       # Push notifications
│   │   ├── documents.jsx           # Document management
│   │   ├── costs.jsx               # AI costs monitoring
│   │   └── settings.jsx            # Admin settings
│   ├── components/
│   │   ├── Layout.jsx              # Main layout wrapper
│   │   └── Sidebar.jsx             # Navigation sidebar
│   ├── stores/
│   │   ├── authStore.js            # Authentication state
│   │   └── uiStore.js              # UI state management
│   ├── api/
│   │   ├── client.js               # API client class
│   │   └── index.js                # API singleton
│   ├── root.jsx                    # Root component
│   ├── entry.client.jsx            # Client entry point
│   └── index.css                   # Tailwind CSS
├── public/
│   └── index.html                  # HTML template
├── package.json
├── vite.config.js
├── tailwind.config.js
├── react-router.config.ts
├── eslint.config.js
└── README.md
```

## Module Overview

### Authentication (`authStore.js`)

- JWT token management
- User info storage
- Role-based access control
- Permission checking
- Persistent storage via Zustand

### UI Management (`uiStore.js`)

- Sidebar toggle state
- Theme preference
- Notification system
- Modal/dialog state

### API Client (`api/client.js`)

- Centralized HTTP requests
- Auto token injection
- Error handling
- 401 logout redirect
- Typed endpoints:
  - Auth: login
  - Users: list, get, suspend, delete, revoke
  - Analytics: DAU, MAU, retention
  - Billing: subscriptions, metrics
  - Notifications: send
  - Documents: list, retry, delete
  - System: health, metrics

### Pages/Routes

#### Dashboard (`_index.jsx`)

- Key metrics overview
- System health status
- Quick action links
- Recent activity

#### Users (`users.jsx`)

- User list with search/filter
- Plan breakdown
- Usage statistics
- Action menu (suspend, delete, revoke)

#### Analytics (`analytics.jsx`)

- DAU/MAU metrics
- Retention rates
- Top categories
- Trend analysis

#### Billing (`billing.jsx`)

- MRR/ARR display
- Active subscriptions
- Churn rate
- Failed payments list

#### Notifications (`notifications.jsx`)

- Campaign composer
- Segment targeting
- Platform selection
- Character counting

#### Documents (`documents.jsx`)

- Processing status table
- Filter by status
- Retry failed jobs
- Delete documents

#### Costs (`costs.jsx`)

- Total cost display
- Tokens used
- Cost by model breakdown
- Weekly trends

#### Settings (`settings.jsx`)

- Theme preference
- Email notifications
- 2FA toggle
- API key rotation

## Security Considerations

### Authentication Flow

1. User submits email + password on `/login`
2. API returns JWT token + user data
3. Token stored in Zustand + localStorage
4. Token attached to all subsequent requests
5. On 401: redirect to login, clear state

### RBAC (Role-Based Access Control)

- Roles: super_admin, support, billing, analytics, moderator
- Permissions checked via Zustand: `hasPermission()`
- Sidebar filters menu items by permission
- Routes protected by permission checks

### Data Protection

- Tokens stored in Zustand with persistence
- No sensitive data in localStorage
- CORS handled via Vite proxy
- No API keys exposed in frontend
- Logout clears all auth state

## API Integration

All endpoints prefixed with `/api/admin/`:

```
Auth:
  POST /api/admin/auth/login

Users:
  GET /api/admin/users
  GET /api/admin/users/:id
  POST /api/admin/users/:id/suspend
  DELETE /api/admin/users/:id
  POST /api/admin/users/:id/revoke

Analytics:
  GET /api/admin/analytics/dau
  GET /api/admin/analytics/mau
  GET /api/admin/analytics/retention

Billing:
  GET /api/admin/subscriptions
  GET /api/admin/billing/metrics

Notifications:
  POST /api/admin/notifications/send

Documents:
  GET /api/admin/documents
  POST /api/admin/documents/:id/retry
  DELETE /api/admin/documents/:id

System:
  GET /api/admin/health
  GET /api/admin/metrics
```

## Styling

### Tailwind Classes

- Built with Tailwind CSS 4.3
- Custom components in `app/index.css`
- `.btn-primary`, `.input-field`, `.card` utilities
- Responsive grid system

### Theme

- Dark sidebar: `bg-gray-900`
- Light content: `bg-gray-50`
- Primary accent: `text-blue-600`
- Status colors: green (success), red (error), amber (warning)

## Development

### Adding a New Page

1. Create `app/routes/page-name.jsx`
2. Wrap with `<MainLayout>`
3. Import components and API
4. Use `getAPIClient()` for requests
5. Add to Sidebar menu in `app/components/Sidebar.jsx`

### Adding an API Endpoint

```javascript
// In app/api/client.js
async getNewData(filters = {}) {
  const params = new URLSearchParams(filters);
  return this.request(`/new-endpoint?${params}`);
}
```

### Component Template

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
        const result = await api.getNewData();
        setData(result);
      } finally {
        setIsLoading(false);
      }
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

## Environment Setup

### .env.local

```
VITE_API_URL=http://localhost:8080
VITE_WS_URL=ws://localhost:8080
```

### Dev Server

```bash
npm install
npm run dev  # http://localhost:3001
```

### Production Build

```bash
npm run build   # Creates dist/ folder
npm run preview # Preview build locally
```
