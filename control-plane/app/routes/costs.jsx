/**
 * AI Costs Monitoring Page
 */

import { useEffect, useState } from "react";
import { MainLayout } from "../components/Layout.jsx";
import { getAPIClient } from "../api/index.js";
import { Zap, TrendingUp } from "lucide-react";
import { Card, CardContent } from "../components/ui/card.jsx";

export default function CostsPage() {
  const api = getAPIClient();
  const [costs, setCosts] = useState({
    totalCost: 1245.67,
    tokensUsed: 4250000,
    topModels: [],
    costByModel: {},
  });
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    loadCosts();
  }, []);

  const loadCosts = async () => {
    try {
      setIsLoading(true);
      // Mock data
      setCosts({
        totalCost: 1245.67,
        tokensUsed: 4250000,
        topModels: ["Qwen", "Gemini", "DeepSeek"],
        costByModel: {
          Qwen: 534.2,
          Gemini: 456.8,
          DeepSeek: 254.67,
        },
      });
    } catch (error) {
      console.error("Error loading costs:", error);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <MainLayout>
      <div className="max-w-7xl mx-auto">
        {/* Header */}
        <div className="mb-6">
          <h1 className="text-3xl font-bold text-foreground">AI Costs</h1>
          <p className="text-muted-foreground">Monitor model usage and expenses</p>
        </div>

        {/* Key Metrics */}
        {!isLoading && (
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
            <Card>
              <CardContent className="p-6">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-muted-foreground text-sm">
                      Total Cost (This Month)
                    </p>
                    <p className="text-3xl font-bold text-foreground mt-2">
                      ${costs.totalCost.toFixed(2)}
                    </p>
                    <p className="text-primary text-xs mt-2">
                      -5% vs last month
                    </p>
                  </div>
                  <Zap className="text-primary" size={32} />
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardContent className="p-6">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-muted-foreground text-sm">Tokens Used</p>
                    <p className="text-3xl font-bold text-foreground mt-2">
                      {(costs.tokensUsed / 1000000).toFixed(1)}M
                    </p>
                    <p className="text-muted-foreground text-xs mt-2">
                      +12% vs last month
                    </p>
                  </div>
                  <TrendingUp className="text-foreground" size={32} />
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardContent className="p-6">
                <div>
                <p className="text-muted-foreground text-sm">Avg Cost/1K Tokens</p>
                <p className="text-3xl font-bold text-foreground mt-2">
                  ${(costs.totalCost / (costs.tokensUsed / 1000)).toFixed(4)}
                </p>
                <p className="text-primary text-xs mt-2">Optimized</p>
              </div>
              </CardContent>
            </Card>
          </div>
        )}

        {/* Cost Breakdown */}
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <Card>
            <CardContent className="p-6">
              <h3 className="text-lg font-bold text-foreground mb-4">
                Cost by Model
              </h3>
              <div className="space-y-4">
              {costs.topModels.map((model) => {
                const modelCost = costs.costByModel[model];
                const percentage = (modelCost / costs.totalCost) * 100;
                return (
                  <div key={model}>
                    <div className="flex items-center justify-between mb-1">
                      <span className="text-sm font-medium text-foreground">
                        {model}
                      </span>
                      <span className="text-sm font-bold text-foreground">
                        ${modelCost.toFixed(2)}
                      </span>
                    </div>
                    <div className="w-full bg-secondary rounded-full h-2">
                      <div
                        className="bg-primary h-2 rounded-full"
                        style={{ width: `${percentage}%` }}
                      ></div>
                    </div>
                    <p className="text-xs text-muted-foreground mt-1">
                      {percentage.toFixed(1)}% of total
                    </p>
                  </div>
                );
              })}
            </div>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-6">
              <h3 className="text-lg font-bold text-foreground mb-4">
                Cost Trends
              </h3>
              <div className="space-y-3 text-sm">
              <div className="flex items-center justify-between pb-3 border-b border-border">
                <span className="text-foreground">Week 1</span>
                <span className="font-bold text-foreground">$285.40</span>
              </div>
              <div className="flex items-center justify-between pb-3 border-b border-border">
                <span className="text-foreground">Week 2</span>
                <span className="font-bold text-foreground">$312.15</span>
              </div>
              <div className="flex items-center justify-between pb-3 border-b border-border">
                <span className="text-foreground">Week 3</span>
                <span className="font-bold text-foreground">$298.67</span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-foreground">Week 4</span>
                <span className="font-bold text-foreground">$349.45</span>
              </div>
            </div>
            </CardContent>
          </Card>
        </div>
      </div>
    </MainLayout>
  );
}
