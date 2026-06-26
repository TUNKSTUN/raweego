# RaweeGo Control Plane

Internal operations and administration platform for RaweeGo.

## Project Structure

```
control-plane/
├── app/
│   ├── routes/          # React Router pages
│   ├── components/      # Reusable UI components
│   ├── stores/          # Zustand state management
│   ├── api/             # API client & services
│   ├── utils/           # Helper functions
│   ├── hooks/           # Custom React hooks
│   └── context/         # React context (if needed)
├── public/              # Static assets
├── package.json
├── vite.config.js
└── tailwind.config.js
```

## Setup

```bash
cd control-plane
npm install
npm run dev
```

Dev server runs on `http://localhost:3001`

## Features

- **User Management** - View, search, suspend, delete users
- **Analytics Dashboard** - DAU, MAU, retention metrics
- **Billing** - Subscription management, MRR tracking
- **Notifications** - Push notification campaigns
- **Document Management** - Processing status, retry failed jobs
- **AI Cost Tracking** - Monitor model usage & costs
- **System Monitoring** - Health checks, metrics
- **Audit Logs** - Admin action tracking
- **Feature Flags** - Enable/disable features per segment

## Authentication

- JWT-based admin authentication
- Role-based access control (RBAC)
- Unique secure admin portal
- Session persistence

## API Integration

The Control Plane consumes Go backend APIs:

```
/api/admin/*
```

All endpoints require:

- JWT token in `Authorization` header
- Admin role
- Appropriate permissions

## State Management

Uses Zustand for:

- Authentication state
- UI state (sidebar, theme, notifications)
- Data state (users, analytics, etc.)

Local storage persistence for tokens and preferences.

## Environment Variables

Create `.env.local`:

```
VITE_API_URL=http://localhost:8080
VITE_WS_URL=ws://localhost:8080
```

## Development

### Adding New Pages

1. Create route file in `app/routes/`
2. Use `MainLayout` wrapper
3. Call API via `getAPIClient()`
4. Update sidebar menu in `Sidebar.jsx`

### Adding API Endpoints

Update `app/api/client.js` with new methods:

```javascript
async getNewData(filters = {}) {
  const params = new URLSearchParams(filters);
  return this.request(`/new-endpoint?${params}`);
}
```

### Styling

- Tailwind CSS utility classes
- Custom components in `app/index.css`
- Dark theme for professional look

## Security

- Admin panel restricted to authorized users
- CORS handling via proxy
- Secure token storage
- Auto-logout on 401
- RBAC enforcement
