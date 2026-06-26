import { createBrowserRouter } from "react-router-dom";
import Root from "./root.jsx";
import { ErrorBoundary } from "./components/ErrorBoundary.jsx";
import DashboardPage from "./routes/_index.jsx";
import LoginPage from "./routes/login.jsx";
import UsersPage from "./routes/users.jsx";
import AnalyticsPage from "./routes/analytics.jsx";
import BillingPage from "./routes/billing.jsx";
import NotificationsPage from "./routes/notifications.jsx";
import DocumentsPage from "./routes/documents.jsx";
import CostsPage from "./routes/costs.jsx";
import SettingsPage from "./routes/settings.jsx";
import UsersIndexPage from "./routes/users._index.jsx";

export const router = createBrowserRouter([
  {
    path: "/",
    element: <Root />,
    errorElement: <ErrorBoundary />,
    children: [
      {
        index: true,
        element: <DashboardPage />,
      },
      {
        path: "login",
        element: <LoginPage />,
      },
      {
        path: "users",
        element: <UsersPage />,
        children: [
          {
            index: true,
            element: <UsersIndexPage />,
          },
        ],
      },
      {
        path: "analytics",
        element: <AnalyticsPage />,
      },
      {
        path: "billing",
        element: <BillingPage />,
      },
      {
        path: "notifications",
        element: <NotificationsPage />,
      },
      {
        path: "documents",
        element: <DocumentsPage />,
      },
      {
        path: "costs",
        element: <CostsPage />,
      },
      {
        path: "settings",
        element: <SettingsPage />,
      },
    ],
  },
]);