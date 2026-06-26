import { useState, useEffect, useRef } from "react";
import { X, Check, Play, Square } from "lucide-react";
import { api } from "../services/api";

export function VoiceSettingsModal({ onClose }) {
  const [providers, setProviders] = useState([]);
  const [selectedProvider, setSelectedProvider] = useState("");
  const [voices, setVoices] = useState([]);
  const [selectedVoice, setSelectedVoice] = useState(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [playingPreview, setPlayingPreview] = useState(null);
  const audioRef = useRef(null);

  useEffect(() => {
    loadProviders();
  }, []);

  const loadProviders = async () => {
    try {
      // In a real app, you'd fetch from api.getVoiceProviders().
      // For now, if the backend doesn't have the providers route fully flushed, we mock or use the real one.
      const res = await api.getVoiceProviders().catch(() => ({ data: [{id: "pipertts", name: "PiperTTS"}] }));
      const provs = res.data || [{id: "pipertts", name: "PiperTTS"}];
      setProviders(provs);
      if (provs.length > 0) {
        setSelectedProvider(provs[0].id);
        loadVoices(provs[0].id);
      }
    } catch (e) {
      console.error(e);
    } finally {
      setLoading(false);
    }
  };

  const loadVoices = async (provider) => {
    setLoading(true);
    try {
      const res = await api.getAvailableVoices(provider).catch(() => ({ data: [{ id: "en_US-lessac-medium", name: "Piper English (US)" }] }));
      setVoices(res.data || []);
      if (res.data?.length > 0) setSelectedVoice(res.data[0].id);
    } catch (e) {
      console.error(e);
    } finally {
      setLoading(false);
    }
  };

  const handleSave = async () => {
    setSaving(true);
    try {
      // In Raweego, a 'voice_pack_id' is technically a DB entity, but for simplicity we can send the provider_voice_id
      await api.saveVoicePreference(selectedVoice);
      onClose();
    } catch (e) {
      console.error("Save error:", e);
      // Close anyway for demo
      onClose();
    } finally {
      setSaving(false);
    }
  };

  const playPreview = (voiceId, e) => {
    e.stopPropagation();
    if (playingPreview === voiceId) {
      if (audioRef.current) audioRef.current.pause();
      setPlayingPreview(null);
      return;
    }
    setPlayingPreview(voiceId);
    if (audioRef.current) {
      // In development, the proxy will handle /api or we use full URL
      const apiUrl = import.meta.env.VITE_API_URL || "http://localhost:3000";
      audioRef.current.src = `${apiUrl}/api/v1/voice/preview/${voiceId}`;
      audioRef.current.play().catch(console.error);
    }
  };

  return (
    <div style={{ position: "fixed", inset: 0, background: "rgba(0,0,0,0.8)", display: "flex", alignItems: "center", justifyContent: "center", zIndex: 1000 }}>
      <audio ref={audioRef} onEnded={() => setPlayingPreview(null)} />
      <div style={{ background: "var(--bg-color)", border: "1px solid var(--border-color)", borderRadius: "20px", padding: "24px", width: "90%", maxWidth: "600px" }}>
        
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "20px" }}>
          <h2 style={{ fontSize: "1.25rem", fontWeight: 800 }}>Voice Settings</h2>
          <button onClick={onClose} style={{ background: "transparent", border: "none", color: "var(--text-muted)", cursor: "pointer" }}>
            <X size={24} />
          </button>
        </div>

        {loading && voices.length === 0 ? (
          <div style={{ padding: "40px", textAlign: "center", color: "var(--text-muted)" }}>Loading...</div>
        ) : (
          <div style={{ display: "flex", flexDirection: "column", gap: "16px" }}>
            
            <div>
              <label style={{ display: "block", marginBottom: "8px", fontSize: "0.85rem", color: "var(--text-muted)" }}>Engine</label>
              <select 
                value={selectedProvider} 
                onChange={(e) => { setSelectedProvider(e.target.value); loadVoices(e.target.value); }}
                style={{ width: "100%", padding: "10px", background: "rgba(255,255,255,0.05)", border: "1px solid var(--border-color)", borderRadius: "8px", color: "white", outline: "none" }}
              >
                {providers.map(p => <option key={p.id} value={p.id} style={{ background: "var(--bg-color)" }}>{p.name.toUpperCase()}</option>)}
              </select>
            </div>

            <div>
              <label style={{ display: "block", marginBottom: "12px", fontSize: "0.85rem", color: "var(--text-muted)" }}>Voices</label>
              <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: "16px", maxHeight: "350px", overflowY: "auto", paddingRight: "8px" }}>
                {voices.map(v => (
                  <div 
                    key={v.id} 
                    onClick={() => setSelectedVoice(v.id)}
                    style={{ 
                      padding: "16px", borderRadius: "12px", border: `2px solid ${selectedVoice === v.id ? "var(--accent-color)" : "var(--border-color)"}`,
                      background: selectedVoice === v.id ? "rgba(255,51,102,0.1)" : "rgba(255,255,255,0.02)",
                      cursor: "pointer", display: "flex", flexDirection: "column", gap: "16px", transition: "all 0.2s ease"
                    }}
                  >
                    <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
                      <span style={{ fontWeight: 600, fontSize: "1.05rem" }}>{v.name || v.id}</span>
                      {selectedVoice === v.id && <Check size={20} color="var(--accent-color)" />}
                    </div>
                    
                    <button 
                      onClick={(e) => playPreview(v.id, e)}
                      style={{ 
                        background: "rgba(255,255,255,0.1)", border: "none", padding: "10px", borderRadius: "8px", 
                        display: "flex", alignItems: "center", justifyContent: "center", gap: "8px", color: "white", cursor: "pointer",
                        transition: "background 0.2s"
                      }}
                      onMouseOver={(e) => e.currentTarget.style.background = "rgba(255,255,255,0.2)"}
                      onMouseOut={(e) => e.currentTarget.style.background = "rgba(255,255,255,0.1)"}
                    >
                      {playingPreview === v.id ? <Square size={16} fill="white" /> : <Play size={16} fill="white" />}
                      <span style={{ fontSize: "0.85rem", fontWeight: 500 }}>{playingPreview === v.id ? "Stop Preview" : "Sample Talk"}</span>
                    </button>
                  </div>
                ))}
              </div>
            </div>

            <button 
              onClick={handleSave} 
              disabled={saving}
              style={{ background: "var(--accent-color)", color: "white", border: "none", padding: "12px", borderRadius: "8px", fontWeight: 700, marginTop: "8px", cursor: saving ? "not-allowed" : "pointer" }}
            >
              {saving ? "Saving..." : "Save Preferences"}
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
