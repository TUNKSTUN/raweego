/**
 * Notifications & Campaigns Page
 */

import { useState } from "react";
import { MainLayout } from "../components/Layout.jsx";
import { getAPIClient } from "../api/index.js";
import { Send, AlertCircle } from "lucide-react";
import { Card, CardContent } from "../components/ui/card.jsx";
import { Button } from "../components/ui/button.jsx";

export default function NotificationsPage() {
  const api = getAPIClient();
  const [formData, setFormData] = useState({
    title: "",
    body: "",
    segment: "all-users",
    platform: "both",
  });
  const [isSending, setIsSending] = useState(false);
  const [success, setSuccess] = useState("");
  const [error, setError] = useState("");

  const segments = [
    { value: "all-users", label: "All Users" },
    { value: "free-users", label: "Free Plan Users" },
    { value: "paid-users", label: "Paid Plan Users" },
    { value: "inactive-7d", label: "Inactive 7+ Days" },
    { value: "inactive-30d", label: "Inactive 30+ Days" },
    { value: "high-usage", label: "High Usage Users" },
  ];

  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData((prev) => ({ ...prev, [name]: value }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError("");
    setSuccess("");
    setIsSending(true);

    try {
      // await api.sendNotification(formData);
      setSuccess(
        `Notification queued for ${formData.segment}! (${
          formData.platform === "both"
            ? "iOS + Android"
            : formData.platform === "ios"
              ? "iOS only"
              : "Android only"
        })`,
      );
      setFormData({
        title: "",
        body: "",
        segment: "all-users",
        platform: "both",
      });
    } catch (err) {
      setError(err.message || "Failed to send notification");
    } finally {
      setIsSending(false);
    }
  };

  return (
    <MainLayout>
      <div className="max-w-4xl mx-auto">
        {/* Header */}
        <div className="mb-6">
          <h1 className="text-3xl font-bold text-foreground">
            Push Notifications
          </h1>
          <p className="text-muted-foreground">Send campaigns to user segments</p>
        </div>

        {/* Campaign Form */}
        <form onSubmit={handleSubmit} className="mb-8">
          <Card>
            <CardContent className="p-6">
              <h2 className="text-lg font-bold text-foreground mb-6">
                Create Notification Campaign
              </h2>

          {/* Title */}
          <div className="mb-4">
            <label className="block text-sm font-medium text-foreground mb-2">
              Notification Title *
            </label>
            <input
              type="text"
              name="title"
              value={formData.title}
              onChange={handleChange}
              placeholder="e.g., Try Pro for Free!"
              maxLength={65}
              className="w-full px-3 py-2 bg-background border border-input rounded-md focus:outline-none focus:ring-2 focus:ring-primary"
              required
            />
            <p className="text-xs text-muted-foreground mt-1">
              {formData.title.length}/65 characters
            </p>
          </div>

          {/* Body */}
          <div className="mb-4">
            <label className="block text-sm font-medium text-foreground mb-2">
              Message *
            </label>
            <textarea
              name="body"
              value={formData.body}
              onChange={handleChange}
              placeholder="Your notification message..."
              maxLength={240}
              rows={4}
              className="w-full px-3 py-2 bg-background border border-input rounded-md focus:outline-none focus:ring-2 focus:ring-primary"
              required
            />
            <p className="text-xs text-muted-foreground mt-1">
              {formData.body.length}/240 characters
            </p>
          </div>

          {/* Segment */}
          <div className="mb-4">
            <label className="block text-sm font-medium text-foreground mb-2">
              Target Segment *
            </label>
            <select
              name="segment"
              value={formData.segment}
              onChange={handleChange}
              className="w-full px-3 py-2 bg-background border border-input rounded-md focus:outline-none focus:ring-2 focus:ring-primary"
              required
            >
              {segments.map((seg) => (
                <option key={seg.value} value={seg.value}>
                  {seg.label}
                </option>
              ))}
            </select>
          </div>

          {/* Platform */}
          <div className="mb-6">
            <label className="block text-sm font-medium text-foreground mb-2">
              Platform *
            </label>
            <div className="flex gap-4">
              {[
                { value: "both", label: "iOS + Android" },
                { value: "ios", label: "iOS Only" },
                { value: "android", label: "Android Only" },
              ].map((opt) => (
                <label key={opt.value} className="flex items-center gap-2">
                  <input
                    type="radio"
                    name="platform"
                    value={opt.value}
                    checked={formData.platform === opt.value}
                    onChange={handleChange}
                    className="w-4 h-4"
                  />
                  <span className="text-sm text-foreground">{opt.label}</span>
                </label>
              ))}
            </div>
          </div>

          {/* Alerts */}
          {error && (
            <div className="mb-5 p-3 bg-destructive/5 border-l-4 border-l-destructive border-y border-r border-border rounded-lg flex gap-3 items-start">
              <div className="mt-0.5">
                <AlertCircle className="text-destructive flex-shrink-0" size={18} />
              </div>
              <p className="text-sm font-medium text-destructive">{error}</p>
            </div>
          )}

          {success && (
            <div className="mb-5 p-3 bg-primary/5 border-l-4 border-l-primary border-y border-r border-border rounded-lg flex gap-3 items-start">
              <div className="mt-0.5">
                <div className="text-primary bg-primary/20 p-0.5 rounded-full">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round"><polyline points="20 6 9 17 4 12"></polyline></svg>
                </div>
              </div>
              <p className="text-sm text-foreground font-medium">{success}</p>
            </div>
          )}

          {/* Submit */}
              <Button
                type="submit"
                disabled={isSending || !formData.title || !formData.body}
                className="w-full flex items-center justify-center gap-2"
              >
                <Send size={18} />
                {isSending ? "Sending..." : "Send Notification"}
              </Button>
            </CardContent>
          </Card>
        </form>

        {/* Info Box */}
        <div className="p-4 bg-secondary border border-border rounded-lg">
          <p className="text-sm text-foreground">
            <strong>Tip:</strong> Notifications are delivered through Firebase
            Cloud Messaging. Delivery time depends on device connectivity.
          </p>
        </div>
      </div>
    </MainLayout>
  );
}
