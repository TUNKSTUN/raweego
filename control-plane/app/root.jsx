/**
 * Root Layout Component
 */

import { Outlet, useLocation, Navigate } from "react-router-dom";
import { useAuthStore } from "./stores/authStore.js";
import "./index.css";

export default function Root() {
  const location = useLocation();
  const { token, user } = useAuthStore();
  const isLoginPage = location.pathname === "/login";

  // AUTH BYPASS - Commented out for development
  // Redirect to login if not authenticated (except on login page)
  // if (!token && !isLoginPage) {
  //   return <Navigate to="/login" replace />;
  // }

  return (
    <div className="min-h-screen bg-background">
      <Outlet />
    </div>
  );
}
