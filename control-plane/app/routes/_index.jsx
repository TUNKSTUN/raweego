/**
 * Dashboard Page - Main Admin Portal
 */

import { useEffect, useState } from "react";
import { MainLayout } from "../components/Layout.jsx";
import { useAuthStore } from "../stores/authStore.js";
import { getAPIClient } from "../api/index.js";
import {
  Users,
  TrendingUp,
  DollarSign,
  Zap,
  AlertCircle,
  CheckCircle,
  Bell,
  FileText,
} from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card.jsx";
import { Badge } from "../components/ui/badge.jsx";

export default function DashboardPage() {
  const { user } = useAuthStore();
  const api = getAPIClient();
  const [stats, setStats] = useState({
    totalUsers: 12450,
    dau: 3240,
    mau: 8920,
    mrr: 24500,
    activeSubscriptions: 4250,
  });
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");
  const [systemHealth, setSystemHealth] = useState(null);

  useEffect(() => {
    const loadData = async () => {
      try {
        setIsLoading(true);
        // Try to fetch real data from API
        // const health = await api.getHealth();
        // setSystemHealth(health);

        // Mock data for now
        setSystemHealth({
          status: "healthy",
          services: {
            api: "healthy",
            database: "healthy",
            queue: "healthy",
          },
        });
      } catch (err) {
        console.error("Error loading dashboard:", err);
        setError("Failed to load dashboard data");
      } finally {
        setIsLoading(false);
      }
    };

    loadData();
  }, []);

  const StatCard = ({ icon: Icon, label, value, trend }) => {
    return (
      <Card className="bg-card transition-all hover:bg-secondary/50 hover:scale-[1.02]">
        <CardContent className="p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-muted-foreground text-sm font-medium">{label}</p>
              <p className="text-3xl font-bold text-foreground mt-2">{value}</p>
              {trend && (
                <p className="text-primary text-xs font-semibold mt-2">
                  {trend}
                </p>
              )}
            </div>
            <div className="p-3 rounded-lg bg-secondary">
              <Icon className="text-primary" size={28} />
            </div>
          </div>
        </CardContent>
      </Card>
    );
  };

  return (
    <MainLayout>
      <div className="max-w-7xl mx-auto">
        {/* Header */}
        <div className="mb-8 flex items-center gap-4">
          <img src="/logo.png" alt="RaweeGo Logo" className="h-12 w-auto" />
          <div>
            <h1 className="text-4xl font-bold text-foreground">Dashboard</h1>
            <p className="text-muted-foreground mt-2">
              Welcome back, <span className="font-semibold">{user?.email}</span>
            </p>
          </div>
        </div>

        {/* Error Alert */}
        {error && (
          <div className="mb-6 p-4 bg-destructive/10 border border-destructive rounded-lg flex gap-3">
            <AlertCircle className="text-destructive flex-shrink-0" size={20} />
            <div>
              <p className="text-destructive-foreground font-semibold">
                Error loading dashboard
              </p>
              <p className="text-destructive-foreground text-sm">{error}</p>
            </div>
          </div>
        )}

        {/* Stats Grid */}
        {!isLoading && (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-5 gap-6 mb-8">
            <StatCard
              icon={Users}
              label="Total Users"
              value={stats.totalUsers.toLocaleString()}
              trend="+12% from last month"
            />
            <StatCard
              icon={TrendingUp}
              label="Daily Active"
              value={stats.dau.toLocaleString()}
              trend="+5% today"
            />
            <StatCard
              icon={TrendingUp}
              label="Monthly Active"
              value={stats.mau.toLocaleString()}
              trend="+8% this month"
            />
            <StatCard
              icon={DollarSign}
              label="Monthly Revenue"
              value={`$${stats.mrr.toLocaleString()}`}
              trend="+15% MoM"
            />
            <StatCard
              icon={Zap}
              label="Subscriptions"
              value={stats.activeSubscriptions.toLocaleString()}
              trend="+42 this week"
            />
          </div>
        )}

        {/* Loading State */}
        {isLoading && (
          <div className="flex justify-center items-center h-64">
            <div className="text-center">
              <div className="inline-block h-8 w-8 animate-spin rounded-full border-4 border-secondary border-r-primary"></div>
              <p className="mt-4 text-muted-foreground">Loading dashboard...</p>
            </div>
          </div>
        )}

        {/* Main Content Grid */}
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          {/* Quick Actions */}
          <Card>
            <CardHeader>
              <CardTitle>Quick Actions</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-3">
                <a
                  href="/users"
                  className="flex items-center gap-2 p-3 rounded-lg bg-secondary hover:bg-muted transition-colors"
                >
                  <Users size={18} className="text-primary" />
                  <div>
                    <p className="text-sm font-medium text-foreground">
                      Manage Users
                    </p>
                    <p className="text-xs text-muted-foreground">View & edit users</p>
                  </div>
                </a>
                <a
                  href="/notifications"
                  className="flex items-center gap-2 p-3 rounded-lg bg-secondary hover:bg-muted transition-colors"
                >
                  <Bell size={18} className="text-foreground" />
                  <div>
                    <p className="text-sm font-medium text-foreground">
                      Send Notification
                    </p>
                    <p className="text-xs text-muted-foreground">Broadcast message</p>
                  </div>
                </a>
                <a
                  href="/documents"
                  className="flex items-center gap-2 p-3 rounded-lg bg-secondary hover:bg-muted transition-colors"
                >
                  <FileText size={18} className="text-foreground" />
                  <div>
                    <p className="text-sm font-medium text-foreground">
                      Review Documents
                    </p>
                    <p className="text-xs text-muted-foreground">Processing status</p>
                  </div>
                </a>
              </div>
            </CardContent>
          </Card>

          {/* System Status */}
          <Card>
            <CardHeader>
              <CardTitle>System Health</CardTitle>
            </CardHeader>
            <CardContent>
              {systemHealth ? (
                <div className="space-y-3">
                  {Object.entries(systemHealth.services || {}).map(
                    ([service, status]) => (
                      <div
                        key={service}
                        className="flex items-center justify-between"
                      >
                        <span className="text-sm text-foreground capitalize">
                          {service}
                        </span>
                        <div className="flex items-center gap-1">
                          {status === "healthy" ? (
                            <>
                              <CheckCircle size={16} className="text-primary" />
                              <span className="text-xs text-primary font-medium">
                                Healthy
                              </span>
                            </>
                          ) : (
                            <>
                              <AlertCircle size={16} className="text-destructive" />
                              <span className="text-xs text-destructive font-medium">
                                Error
                              </span>
                            </>
                          )}
                        </div>
                      </div>
                    ),
                  )}
                </div>
              ) : (
                <p className="text-muted-foreground">Loading...</p>
              )}
            </CardContent>
          </Card>

          {/* Recent Activity */}
          <Card>
            <CardHeader>
              <CardTitle>Recent Activity</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-3 text-sm">
                <p className="text-muted-foreground py-4 text-center">
                  No recent admin actions
                </p>
              </div>
            </CardContent>
          </Card>
        </div>
      </div>
    </MainLayout>
  );
}
