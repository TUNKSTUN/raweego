import { supabase } from "../supabase";

const API_URL = import.meta.env.VITE_API_URL || "http://localhost:3000";

/**
 * Helper to fetch the current Supabase session token.
 * In React Native, this identical logic will use the AsyncStorage-backed Supabase client.
 */
async function getAuthToken() {
  const { data: { session } } = await supabase.auth.getSession();
  return session?.access_token;
}

/**
 * Standardized API fetch wrapper that automatically attaches the Bearer token.
 */
async function fetchWithAuth(endpoint, options = {}) {
  const token = await getAuthToken();
  const headers = {
    ...options.headers,
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
  };

  const response = await fetch(`${API_URL}${endpoint}`, {
    ...options,
    headers,
  });

  if (!response.ok) {
    const errorData = await response.json().catch(() => ({}));
    throw new Error(errorData.message || `API Request failed with status ${response.status}`);
  }

  return response.json();
}

/**
 * ==========================================
 * API SERVICE METHODS
 * ==========================================
 */

export const api = {
  // Documents / Library
  getLibrary: () => {
    return fetchWithAuth("/api/v1/documents/history");
  },

  uploadDocument: async (file) => {
    const token = await getAuthToken();
    const formData = new FormData();
    formData.append("file", file);

    // Using fetch directly because FormData shouldn't have 'Content-Type: application/json'
    const response = await fetch(`${API_URL}/api/v1/documents/upload`, {
      method: "POST",
      headers: {
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: formData,
    });

    if (!response.ok) {
      const errorData = await response.json().catch(() => ({}));
      throw new Error(errorData.message || "Upload failed");
    }

    return response.json();
  },

  // Audio / Narrations
  generateAudio: (documentId, voicePackId) => {
    return fetchWithAuth("/api/v1/narrations", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ document_id: documentId, voice_pack_id: voicePackId }),
    });
  },

  getAudioManifest: (documentId) => {
    return fetchWithAuth(`/api/v1/narrations/continue/${documentId}`);
  },

  // AI Insights
  generateAISummary: (documentId, type = "full") => {
    return fetchWithAuth("/api/v1/ai/summary", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ document_id: documentId, type }),
    });
  },

  askAIDocument: (documentId, question) => {
    return fetchWithAuth("/api/v1/ai/ask", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ document_id: documentId, question }),
    });
  },

  getDocument: (documentId) => {
    return fetchWithAuth(`/api/v1/documents/${documentId}`);
  },

  deleteDocument: (documentId) => {
    return fetchWithAuth(`/api/v1/documents/${documentId}`, {
      method: "DELETE",
    });
  },

  // Voice Settings
  getVoiceProviders: () => {
    return fetchWithAuth("/api/v1/voice/providers");
  },

  getAvailableVoices: (provider) => {
    return fetchWithAuth(`/api/v1/voice/providers/${provider}/voices`);
  },

  saveVoicePreference: (documentId, voicePackId) => {
    return fetchWithAuth("/api/v1/voice/preferences", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ document_id: documentId, voice_pack_id: voicePackId }),
    });
  }
};
