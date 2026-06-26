/**
 * Settings Page
 */

import { useState } from "react";
import { MainLayout } from "../components/Layout.jsx";
import { useUIStore } from "../stores/uiStore.js";
import { Settings, Save } from "lucide-react";
import { Card, CardContent } from "../components/ui/card.jsx";
import { Button } from "../components/ui/button.jsx";

export default function SettingsPage() {
  const { theme, setTheme } = useUIStore();
  const [settings, setSettings] = useState({
    theme: theme,
    emailNotifications: true,
    twoFactorAuth: false,
    apiKeysRotation: 90,
  });
  const [saved, setSaved] = useState(false);

  const handleChange = (key, value) => {
    setSettings((prev) => ({ ...prev, [key]: value }));
    setSaved(false);
  };

  const handleSave = () => {
    setTheme(settings.theme);
    setSaved(true);
    setTimeout(() => setSaved(false), 3000);
  };

  return (
    <MainLayout>
      <div className="max-w-4xl mx-auto">
        {/* Header */}
        <div className="mb-6">
          <h1 className="text-3xl font-bold text-foreground">Settings</h1>
          <p className="text-muted-foreground">Configure admin portal preferences</p>
        </div>

        {/* Settings Form */}
        <Card>
          <CardContent className="p-6">
            {saved && (
            <div className="mb-4 p-3 bg-primary/10 border border-primary rounded-lg">
              <p className="text-sm text-primary font-medium">
                ✓ Settings saved successfully
              </p>
            </div>
          )}

          <div className="space-y-6">
            {/* Theme */}
            <div>
              <label className="block text-sm font-semibold text-foreground mb-2">
                Theme
              </label>
              <select
                value={settings.theme}
                onChange={(e) => handleChange("theme", e.target.value)}
                className="w-full px-3 py-2 bg-background border border-input rounded-md focus:outline-none focus:ring-2 focus:ring-primary"
              >
                <option value="light">Light</option>
                <option value="dark">Dark</option>
                <option value="auto">Auto (System)</option>
              </select>
              <p className="text-xs text-muted-foreground mt-1">
                Choose how the admin portal is displayed
              </p>
            </div>

            {/* Email Notifications */}
            <div>
              <label className="flex items-center gap-3 cursor-pointer">
                <input
                  type="checkbox"
                  checked={settings.emailNotifications}
                  onChange={(e) =>
                    handleChange("emailNotifications", e.target.checked)
                  }
                  className="w-4 h-4 rounded"
                />
                <span className="text-sm font-medium text-foreground">
                  Email Notifications
                </span>
              </label>
              <p className="text-xs text-muted-foreground mt-2 ml-7">
                Receive alerts for critical system events
              </p>
            </div>

            {/* Two Factor Auth */}
            <div>
              <label className="flex items-center gap-3 cursor-pointer">
                <input
                  type="checkbox"
                  checked={settings.twoFactorAuth}
                  onChange={(e) =>
                    handleChange("twoFactorAuth", e.target.checked)
                  }
                  className="w-4 h-4 rounded"
                />
                <span className="text-sm font-medium text-foreground">
                  Two-Factor Authentication
                </span>
              </label>
              <p className="text-xs text-muted-foreground mt-2 ml-7">
                Require 2FA on next login
              </p>
            </div>

            {/* API Key Rotation */}
            <div>
              <label className="block text-sm font-semibold text-foreground mb-2">
                API Key Rotation (days)
              </label>
              <input
                type="number"
                value={settings.apiKeysRotation}
                onChange={(e) =>
                  handleChange("apiKeysRotation", parseInt(e.target.value))
                }
                min="30"
                max="365"
                className="w-full px-3 py-2 bg-background border border-input rounded-md focus:outline-none focus:ring-2 focus:ring-primary"
              />
              <p className="text-xs text-muted-foreground mt-1">
                Automatically rotate API keys every X days
              </p>
            </div>
          </div>

          {/* Save Button */}
          <div className="mt-8 flex gap-2">
            <Button
              onClick={handleSave}
              className="flex items-center gap-2"
            >
              <Save size={18} />
              Save Settings
            </Button>
          </div>
          </CardContent>
        </Card>

        {/* System Info */}
        <Card className="mt-6">
          <CardContent className="p-6">
            <h3 className="text-lg font-bold text-foreground mb-4">System Info</h3>
            <div className="space-y-2 text-sm">
            <div className="flex justify-between">
              <span className="text-muted-foreground">Platform Version</span>
              <span className="font-medium text-foreground">1.0.0</span>
            </div>
            <div className="flex justify-between">
              <span className="text-muted-foreground">API Version</span>
              <span className="font-medium text-foreground">v1</span>
            </div>
            <div className="flex justify-between">
              <span className="text-muted-foreground">Last Updated</span>
              <span className="font-medium text-foreground">2026-06-24</span>
            </div>
          </div>
          </CardContent>
        </Card>
      </div>
    </MainLayout>
  );
}
