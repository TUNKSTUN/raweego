import { useAuthStore } from "../stores/authStore.js";
import { AdminAPIClient } from "./client.js";

let apiClient = null;

export function getAPIClient() {
  if (!apiClient) {
    apiClient = new AdminAPIClient(() => useAuthStore.getState().token);
  }
  return apiClient;
}
