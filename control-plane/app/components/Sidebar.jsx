/**
 * Admin Sidebar Navigation Component
 */

import { useState } from "react";
import { Link, useLocation } from "react-router-dom";
import { useAuthStore } from "../stores/authStore.js";
import { useUIStore } from "../stores/uiStore.js";
import {
  LayoutDashboard,
  Users,
  BarChart3,
  CreditCard,
  Bell,
  FileText,
  Zap,
  Settings,
  LogOut,
  ChevronDown,
  Menu,
  X,
} from "lucide-react";

const menuItems = [
  {
    icon: LayoutDashboard,
    label: "Dashboard",
    path: "/",
    permission: "users:read",
  },
  { icon: Users, label: "Users", path: "/users", permission: "users:read" },
  {
    icon: BarChart3,
    label: "Analytics",
    path: "/analytics",
    permission: "analytics:read",
  },
  {
    icon: CreditCard,
    label: "Billing",
    path: "/billing",
    permission: "billing:read",
  },
  {
    icon: Bell,
    label: "Notifications",
    path: "/notifications",
    permission: "notifications:send",
  },
  {
    icon: FileText,
    label: "Documents",
    path: "/documents",
    permission: "documents:read",
  },
  {
    icon: Zap,
    label: "AI Costs",
    path: "/costs",
    permission: "analytics:read",
  },
  {
    icon: Settings,
    label: "Settings",
    path: "/settings",
    permission: "system:admin",
  },
];

export function Sidebar() {
  const location = useLocation();
  const { user, logout, hasPermission } = useAuthStore();
  const { sidebarOpen, toggleSidebar } = useUIStore();
  const [dropdownOpen, setDropdownOpen] = useState(false);

  const handleLogout = () => {
    logout();
    window.location.href = "/login";
  };

  return (
    <>
      {/* Mobile Toggle */}
      <div className="flex items-center justify-between border-b border-border bg-card p-4 md:hidden">
        <h1 className="text-xl font-bold text-primary">RaweeGo Admin</h1>
        <button onClick={toggleSidebar} className="p-1">
          {sidebarOpen ? <X size={24} /> : <Menu size={24} />}
        </button>
      </div>

      {/* Sidebar */}
      <aside
        className={`fixed inset-y-0 left-0 w-64 transform bg-card border-r border-border text-foreground transition-transform duration-300 md:relative md:translate-x-0 ${
          sidebarOpen ? "translate-x-0" : "-translate-x-full"
        }`}
      >
        <div className="flex h-full flex-col">
          {/* Logo */}
          <div className="border-b border-border p-6">
            <h1 className="text-2xl font-bold">RaweeGo</h1>
            <p className="text-xs text-muted-foreground uppercase tracking-wider mt-1">
              Control Plane
            </p>
          </div>

          {/* Navigation */}
          <nav className="flex-1 overflow-y-auto p-4">
            <ul className="space-y-1">
              {menuItems.map((item) =>
                hasPermission(item.permission) ? (
                  <li key={item.path}>
                    <Link
                      to={item.path}
                      className={`flex items-center gap-3 rounded-lg px-4 py-2.5 text-sm font-medium transition-all duration-200 ${
                        location.pathname === item.path
                          ? "bg-primary/10 text-primary font-semibold shadow-[inset_4px_0_0_0_hsl(var(--primary))]"
                          : "text-muted-foreground hover:bg-secondary hover:text-foreground"
                      }`}
                    >
                      <item.icon size={18} className={location.pathname === item.path ? "text-primary" : "text-muted-foreground"} />
                      {item.label}
                    </Link>
                  </li>
                ) : null,
              )}
            </ul>
          </nav>

          {/* User Menu */}
          <div className="border-t border-border">
            <button
              onClick={() => setDropdownOpen(!dropdownOpen)}
              className="w-full px-4 py-3 hover:bg-secondary transition-colors text-left flex items-center justify-between"
            >
              <div>
                <p className="text-sm font-semibold">{user?.email}</p>
                <p className="text-xs text-muted-foreground capitalize">{user?.role}</p>
              </div>
              <ChevronDown size={16} />
            </button>

            {dropdownOpen && (
              <div className="border-t border-border bg-secondary p-2">
                <button
                  onClick={handleLogout}
                  className="w-full flex items-center gap-2 rounded px-3 py-2 text-sm text-muted-foreground hover:bg-muted hover:text-foreground"
                >
                  <LogOut size={16} />
                  Logout
                </button>
              </div>
            )}
          </div>
        </div>
      </aside>
    </>
  );
}
