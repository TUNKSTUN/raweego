/**
 * Billing & Subscriptions Page
 */

import { useEffect, useState } from "react";
import { MainLayout } from "../components/Layout.jsx";
import { getAPIClient } from "../api/index.js";
import { DollarSign, TrendingUp, CreditCard, AlertCircle } from "lucide-react";
import { Card, CardContent } from "../components/ui/card.jsx";
import { Button } from "../components/ui/button.jsx";

export default function BillingPage() {
  const api = getAPIClient();
  const [metrics, setMetrics] = useState({
    mrr: 24500,
    arr: 294000,
    activeSubscriptions: 4250,
    churn: 2.3,
  });
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    loadBillingMetrics();
  }, []);

  const loadBillingMetrics = async () => {
    try {
      setIsLoading(true);
      // const data = await api.getBillingMetrics();
      // setMetrics(data);

      // Already set mock data above
    } catch (error) {
      console.error("Error loading billing metrics:", error);
    } finally {
      setIsLoading(false);
    }
  };

  const MetricCard = ({ icon: Icon, label, value, trend }) => (
    <Card>
      <CardContent className="p-6">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-muted-foreground text-sm font-medium">{label}</p>
            <p className="text-3xl font-bold text-foreground mt-2">{value}</p>
            {trend && (
              <p className="text-primary text-xs font-semibold mt-2">{trend}</p>
            )}
          </div>
          <Icon className="text-primary" size={32} />
        </div>
      </CardContent>
    </Card>
  );

  return (
    <MainLayout>
      <div className="max-w-7xl mx-auto">
        {/* Header */}
        <div className="mb-6">
          <h1 className="text-3xl font-bold text-foreground">Billing</h1>
          <p className="text-muted-foreground">Revenue and subscription metrics</p>
        </div>

        {/* Key Metrics */}
        {!isLoading && (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
            <MetricCard
              icon={DollarSign}
              label="Monthly Recurring Revenue"
              value={`$${metrics.mrr.toLocaleString()}`}
              trend="+15% MoM"
            />
            <MetricCard
              icon={TrendingUp}
              label="Annual Recurring Revenue"
              value={`$${metrics.arr.toLocaleString()}`}
              trend="+18% YoY"
            />
            <MetricCard
              icon={CreditCard}
              label="Active Subscriptions"
              value={metrics.activeSubscriptions.toLocaleString()}
              trend="+42 this week"
            />
            <MetricCard
              icon={AlertCircle}
              label="Churn Rate"
              value={`${metrics.churn}%`}
              trend="-0.5% improvement"
            />
          </div>
        )}

        {/* Revenue Breakdown */}
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <Card>
            <CardContent className="p-6">
              <h3 className="text-lg font-bold text-foreground mb-4">
                Subscriptions by Plan
              </h3>
              <div className="space-y-4">
              {[
                { plan: "Free", count: 8500, revenue: 0 },
                { plan: "Basic", count: 1200, revenue: 4800 },
                { plan: "Pro", count: 2100, revenue: 12600 },
                { plan: "Enterprise", count: 50, revenue: 7100 },
              ].map((item) => (
                <div key={item.plan} className="border-b border-border pb-3">
                  <div className="flex items-center justify-between">
                    <span className="font-medium text-foreground">
                      {item.plan}
                    </span>
                    <div className="text-right">
                      <p className="font-bold text-foreground">
                        {item.count.toLocaleString()}
                      </p>
                      <p className="text-sm text-muted-foreground">
                        ${item.revenue.toLocaleString()}/mo
                      </p>
                    </div>
                  </div>
                </div>
              ))}
            </div>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6">
              <h3 className="text-lg font-bold text-foreground mb-4">
                Failed Payments
              </h3>
              <div className="space-y-3">
              <div className="p-4 bg-destructive/5 border-l-4 border-l-destructive border-y border-r border-border rounded-lg relative overflow-hidden mb-4">
                <div className="flex items-start gap-3">
                  <div className="mt-0.5">
                    <AlertCircle className="text-destructive" size={18} />
                  </div>
                  <div>
                    <p className="text-sm font-bold text-destructive">
                      24 failed payments this week
                    </p>
                    <p className="text-xs text-muted-foreground mt-1">
                      Total: $1,240 in failed charges
                    </p>
                    <button className="text-destructive hover:text-destructive/80 transition-colors text-sm font-medium mt-3 flex items-center gap-1">
                      Review details <span>→</span>
                    </button>
                  </div>
                </div>
              </div>
              <Button className="w-full">
                Send Payment Reminders
              </Button>
            </div>
            </CardContent>
          </Card>
        </div>
      </div>
    </MainLayout>
  );
}
