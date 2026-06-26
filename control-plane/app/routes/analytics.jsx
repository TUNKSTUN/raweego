/**
 * Analytics Dashboard Page
 */

import { useEffect, useState } from "react";
import { MainLayout } from "../components/Layout.jsx";
import { getAPIClient } from "../api/index.js";
import { TrendingUp, Users, BarChart3, Calendar } from "lucide-react";
import { Card, CardContent } from "../components/ui/card.jsx";

export default function AnalyticsPage() {
  const api = getAPIClient();
  const [data, setData] = useState({
    dau: [],
    mau: [],
    retention: {},
  });
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    loadAnalytics();
  }, []);

  const loadAnalytics = async () => {
    try {
      setIsLoading(true);
      // Mock data
      setData({
        dau: {
          current: 3240,
          trend: 5,
          previous: 3090,
        },
        mau: {
          current: 8920,
          trend: 8,
          previous: 8260,
        },
        retention: {
          day1: 65,
          day7: 42,
          day30: 28,
        },
      });
    } catch (error) {
      console.error("Error loading analytics:", error);
    } finally {
      setIsLoading(false);
    }
  };

  const MetricCard = ({ icon: Icon, label, value, trend }) => (
    <Card className="bg-card transition-all hover:bg-secondary/50 hover:scale-[1.02] relative overflow-hidden group">
      <div className="absolute -right-6 -top-6 text-primary/5 group-hover:text-primary/10 transition-colors pointer-events-none">
        <Icon size={120} />
      </div>
      <CardContent className="p-6 relative z-10">
        <div className="flex items-center justify-between mb-4">
          <p className="text-muted-foreground text-sm font-medium uppercase tracking-wider">{label}</p>
          <div className="p-2 bg-primary/10 rounded-lg">
            <Icon className="text-primary" size={20} />
          </div>
        </div>
        <p className="text-4xl font-bold text-foreground font-sans tracking-tight">{value}</p>
        {trend !== undefined && (
          <div className="flex items-center gap-2 mt-3">
            <span className={`text-xs font-bold px-2 py-0.5 rounded-full ${trend >= 0 ? "bg-primary/20 text-primary" : "bg-destructive/20 text-destructive"}`}>
              {trend >= 0 ? "+" : ""}{trend}%
            </span>
            <span className="text-xs text-muted-foreground">vs last period</span>
          </div>
        )}
      </CardContent>
    </Card>
  );

  return (
    <MainLayout>
      <div className="max-w-7xl mx-auto">
        {/* Header */}
        <div className="mb-6">
          <h1 className="text-3xl font-bold text-foreground">Analytics</h1>
          <p className="text-muted-foreground">User engagement and platform metrics</p>
        </div>

        {/* Main Metrics */}
        {!isLoading && (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 mb-8">
            <MetricCard
              icon={Users}
              label="Daily Active Users"
              value={data.dau.current?.toLocaleString()}
              trend={data.dau.trend}
            />
            <MetricCard
              icon={Users}
              label="Monthly Active Users"
              value={data.mau.current?.toLocaleString()}
              trend={data.mau.trend}
            />
            <MetricCard
              icon={BarChart3}
              label="New Signups"
              value="284"
              trend={12}
            />
          </div>
        )}

        {/* Retention Analysis */}
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <Card>
            <CardContent className="p-6">
              <h3 className="text-lg font-bold text-foreground mb-4">
                Retention Rates
              </h3>
              {!isLoading && (
                <div className="space-y-4">
                {[
                  { label: "Day 1", value: data.retention.day1 },
                  { label: "Day 7", value: data.retention.day7 },
                  { label: "Day 30", value: data.retention.day30 },
                ].map((item) => (
                  <div key={item.label} className="group">
                    <div className="flex items-center justify-between mb-1">
                      <span className="text-sm font-medium text-foreground group-hover:text-primary transition-colors">
                        {item.label}
                      </span>
                      <span className="text-sm font-bold text-foreground">
                        {item.value}%
                      </span>
                    </div>
                    <div className="w-full bg-secondary/50 rounded-full h-2 overflow-hidden">
                      <div
                        className="bg-primary h-full rounded-full shadow-[0_0_8px_hsl(var(--primary))]"
                        style={{ width: `${item.value}%`, transition: "width 1s ease-in-out" }}
                      ></div>
                    </div>
                  </div>
                ))}
              </div>
            )}
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6">
              <h3 className="text-lg font-bold text-foreground mb-4">
                Top Categories
              </h3>
              <div className="space-y-3">
              {["Engineering", "Medical", "Finance", "Law"].map((cat, idx) => (
                <div key={cat} className="flex items-center justify-between">
                  <span className="text-foreground">{cat}</span>
                  <div className="text-right">
                    <p className="text-lg font-bold text-foreground">
                      {(2000 - idx * 300).toLocaleString()}
                    </p>
                    <p className="text-xs text-muted-foreground">documents</p>
                  </div>
                </div>
              ))}
            </div>
            </CardContent>
          </Card>
        </div>
      </div>
    </MainLayout>
  );
}
