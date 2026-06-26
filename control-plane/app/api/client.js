/**
 * Admin API Client
 */

const API_BASE_URL = import.meta.env.VITE_API_URL || "http://localhost:8080";

export class AdminAPIClient {
  constructor(getToken) {
    this.baseURL = `${API_BASE_URL}/api/admin`;
    this.getToken = getToken;
  }

  getHeaders() {
    const token = this.getToken();
    return {
      "Content-Type": "application/json",
      ...(token && { Authorization: `Bearer ${token}` }),
    };
  }

  async request(endpoint, options = {}) {
    const url = `${this.baseURL}${endpoint}`;
    const response = await fetch(url, {
      headers: this.getHeaders(),
      ...options,
    });

    if (response.status === 401) {
      window.location.href = "/login";
    }

    const data = await response.json().catch(() => ({}));

    if (!response.ok) {
      throw new Error(data.message || `API request failed: ${response.status}`);
    }

    return data;
  }

  // Auth
  async login(email, password) {
    return this.request("/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    });
  }

  // Users
  async getUsers(filters = {}) {
    const params = new URLSearchParams(filters);
    return this.request(`/users?${params}`);
  }

  async getUser(userId) {
    return this.request(`/users/${userId}`);
  }

  async suspendUser(userId) {
    return this.request(`/users/${userId}/suspend`, { method: "POST" });
  }

  async deleteUser(userId) {
    return this.request(`/users/${userId}`, { method: "DELETE" });
  }

  async revokeUserSessions(userId) {
    return this.request(`/users/${userId}/revoke`, { method: "POST" });
  }

  // Analytics
  async getDAU() {
    return this.request("/analytics/dau");
  }

  async getMAU() {
    return this.request("/analytics/mau");
  }

  async getRetention() {
    return this.request("/analytics/retention");
  }

  // Billing
  async getSubscriptions(filters = {}) {
    const params = new URLSearchParams(filters);
    return this.request(`/subscriptions?${params}`);
  }

  async getBillingMetrics() {
    return this.request("/billing/metrics");
  }

  // Notifications
  async sendNotification(payload) {
    return this.request("/notifications/send", {
      method: "POST",
      body: JSON.stringify(payload),
    });
  }

  // Documents
  async getDocuments(filters = {}) {
    const params = new URLSearchParams(filters);
    return this.request(`/documents?${params}`);
  }

  async retryDocument(documentId) {
    return this.request(`/documents/${documentId}/retry`, { method: "POST" });
  }

  // System
  async getHealth() {
    return this.request("/health");
  }

  async getMetrics() {
    return this.request("/metrics");
  }
}
