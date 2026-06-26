import { useState, useEffect } from "react";
import { Link, useNavigate } from "react-router-dom";
import { motion } from "framer-motion";
import { Navbar } from "../components/Navbar";
import { useAuth } from "../context/AuthContext";
import { api } from "../services/api";
import { DocumentInsights } from "../components/DocumentInsights";
import { VoiceSettingsModal } from "../components/VoiceSettingsModal";
import { Upload, FileText, Clock, CheckCircle, AlertCircle, Loader, Search, BookOpen, Sparkles, Trash2, Settings, X } from "lucide-react";

const STATUS_CONFIG = {
  READY: { label: "Ready", color: "var(--accent-color)", icon: CheckCircle },
  PARTIALLY_READY: { label: "Processing", color: "#ffaa00", icon: Loader },
  UPLOADING: { label: "Uploading", color: "#6688ff", icon: Loader },
  FAILED: { label: "Failed", color: "#ff3366", icon: AlertCircle },
  default: { label: "Processing", color: "var(--text-muted)", icon: Loader },
};

function StatusBadge({ status }) {
  const config = STATUS_CONFIG[status] || STATUS_CONFIG.default;
  const IconComp = config.icon;
  return (
    <span style={{
      display: "inline-flex", alignItems: "center", gap: "6px",
      fontSize: "0.75rem", fontWeight: 700, letterSpacing: "0.05em",
      textTransform: "uppercase", color: config.color,
      background: config.color + "18", borderRadius: "6px",
      padding: "4px 10px", border: `1px solid ${config.color}44`,
    }}>
      <IconComp size={11} />
      {config.label}
    </span>
  );
}

function UploadZone({ onUpload, uploading }) {
  const [dragging, setDragging] = useState(false);

  const handleFile = (file) => {
    if (!file) return;
    const allowed = ["application/pdf", "text/plain", "application/epub+zip",
      "application/vnd.openxmlformats-officedocument.wordprocessingml.document"];
    if (!allowed.includes(file.type) && !file.name.match(/\.(pdf|txt|epub|docx)$/i)) {
      alert("Unsupported file type. Please upload PDF, EPUB, DOCX, or TXT.");
      return;
    }
    onUpload(file);
  };

  return (
    <label
      htmlFor="doc-upload"
      onDragOver={(e) => { e.preventDefault(); setDragging(true); }}
      onDragLeave={() => setDragging(false)}
      onDrop={(e) => { e.preventDefault(); setDragging(false); handleFile(e.dataTransfer.files[0]); }}
      style={{
        display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center",
        gap: "16px", border: `2px dashed ${dragging ? "var(--accent-color)" : "var(--border-color)"}`,
        borderRadius: "20px", padding: "48px 32px",
        background: dragging ? "rgba(255,51,102,0.05)" : "var(--card-bg)",
        cursor: uploading ? "not-allowed" : "pointer",
        transition: "all 0.2s ease",
      }}
    >
      <input
        id="doc-upload"
        type="file"
        accept=".pdf,.txt,.epub,.docx"
        style={{ display: "none" }}
        disabled={uploading}
        onChange={(e) => handleFile(e.target.files?.[0])}
      />
      {uploading ? (
        <Loader size={40} color="var(--accent-color)" style={{ animation: "spin 1s linear infinite" }} />
      ) : (
        <Upload size={40} color={dragging ? "var(--accent-color)" : "var(--text-muted)"} />
      )}
      <div style={{ textAlign: "center" }}>
        <p style={{ fontWeight: 700, fontSize: "1.1rem", color: "var(--text-color)", marginBottom: "6px" }}>
          {uploading ? "Uploading & Processing…" : "Drop a document here"}
        </p>
        <p style={{ color: "var(--text-muted)", fontSize: "0.875rem" }}>
          PDF · EPUB · DOCX · TXT — up to 50MB
        </p>
      </div>
    </label>
  );
}

export default function Dashboard() {
  const navigate = useNavigate();
  const { session, user, loading: authLoading, signOut } = useAuth();
  
  const [documents, setDocuments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [uploading, setUploading] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const [error, setError] = useState("");
  
  // Modals / Panels
  const [showVoiceSettings, setShowVoiceSettings] = useState(false);
  const [activeInsightsDocId, setActiveInsightsDocId] = useState(null);

  useEffect(() => {
    if (!authLoading && !session) {
      navigate("/login");
    } else if (session) {
      fetchDocuments();
    }
  }, [session, authLoading, navigate]);

  const fetchDocuments = async () => {
    setLoading(true);
    try {
      const json = await api.getLibrary();
      setDocuments(json.data?.history ?? []);
    } catch (e) {
      setError("Failed to load library.");
    } finally {
      setLoading(false);
    }
  };

  const handleUpload = async (file) => {
    if (!session) return;
    setUploading(true);
    setError("");
    try {
      await api.uploadDocument(file);
      await fetchDocuments();
    } catch (e) {
      setError(e.message || "Upload error. Check your connection.");
    } finally {
      setUploading(false);
    }
  };

  const handleDelete = async (e, id) => {
    e.stopPropagation();
    if (!confirm("Are you sure you want to delete this document?")) return;
    try {
      await api.deleteDocument(id);
      setDocuments(documents.filter(d => d.id !== id));
    } catch (e) {
      setError(e.message || "Delete failed.");
    }
  };

  const handleSignOut = async () => {
    await signOut();
    navigate("/login");
  };

  const filtered = documents.filter(d =>
    d.title?.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const formatDate = (iso) => {
    if (!iso) return "";
    return new Date(iso).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" });
  };

  return (
    <div style={{ minHeight: "100vh", background: "var(--bg-color)" }}>
      <Navbar />

      <main style={{ maxWidth: "1200px", width: "100%", margin: "0 auto", padding: "clamp(80px, 15vw, 120px) var(--space-lg) var(--space-2xl)" }}>

        {/* Page header */}
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-end", marginBottom: "var(--space-xl)", flexWrap: "wrap", gap: "var(--space-md)" }}>
          <div>
            <motion.h1
              initial={{ opacity: 0, y: 16 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.5 }}
              style={{ fontSize: "clamp(1.8rem, 4vw, 2.5rem)", fontWeight: 900, letterSpacing: "-0.03em", marginBottom: "6px" }}
            >
              Your <span style={{ color: "var(--accent-color)" }}>Library</span>
            </motion.h1>
            <p style={{ color: "var(--text-muted)", fontSize: "0.9rem" }}>
              {session?.user?.email}
            </p>
          </div>
          <div style={{ display: "flex", alignItems: "center", gap: "var(--space-sm)" }}>
            <button
              onClick={() => setShowVoiceSettings(true)}
              style={{
                background: "transparent", border: "1px solid var(--border-color)", color: "var(--text-color)",
                padding: "8px 18px", borderRadius: "8px", cursor: "pointer", fontSize: "0.875rem",
                display: "flex", alignItems: "center", gap: "6px", transition: "all 0.2s", fontFamily: "inherit",
              }}
            >
              <Settings size={16} /> Voice Settings
            </button>
          </div>
        </div>

        {/* Upload zone */}
        <motion.div initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.1 }}>
          <UploadZone onUpload={handleUpload} uploading={uploading} />
        </motion.div>

        {error && (
          <div style={{
            marginTop: "var(--space-md)", padding: "12px 16px", borderRadius: "10px",
            background: "rgba(255,51,102,0.1)", border: "1px solid rgba(255,51,102,0.3)",
            color: "#ff3366", fontSize: "0.875rem",
          }}>
            {error}
          </div>
        )}

        {activeInsightsDocId && (
          <div style={{ position: "fixed", inset: 0, background: "rgba(0,0,0,0.6)", zIndex: 900, display: "flex", alignItems: "center", justifyContent: "center" }}>
            <div style={{ width: "100%", maxWidth: "600px", position: "relative" }}>
              <button onClick={() => setActiveInsightsDocId(null)} style={{ position: "absolute", top: "-40px", right: 0, background: "transparent", border: "none", color: "white", cursor: "pointer" }}><X size={24} /></button>
              <DocumentInsights documentId={activeInsightsDocId} />
            </div>
          </div>
        )}

        {showVoiceSettings && <VoiceSettingsModal onClose={() => setShowVoiceSettings(false)} />}

        {/* Library Section */}
        <div style={{ marginTop: "var(--space-2xl)" }}>
          <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "var(--space-lg)", gap: "var(--space-md)" }}>
            <h2 style={{ fontWeight: 800, fontSize: "1.3rem" }}>Documents</h2>
            {/* Search */}
            <div style={{
              display: "flex", alignItems: "center", gap: "8px",
              background: "var(--card-bg)", border: "1px solid var(--border-color)",
              borderRadius: "10px", padding: "8px 14px", flex: "0 1 280px",
            }}>
              <Search size={15} color="var(--text-muted)" />
              <input
                type="text"
                placeholder="Filter documents…"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                style={{
                  background: "transparent", border: "none", outline: "none",
                  color: "var(--text-color)", fontSize: "0.875rem", width: "100%", fontFamily: "inherit",
                }}
              />
            </div>
          </div>

          {loading ? (
            <div style={{ display: "flex", justifyContent: "center", padding: "80px 0" }}>
              <Loader size={32} color="var(--accent-color)" style={{ animation: "spin 1s linear infinite" }} />
            </div>
          ) : filtered.length === 0 ? (
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              style={{
                textAlign: "center", padding: "80px 20px",
                border: "1px solid var(--border-color)", borderRadius: "20px",
                background: "var(--card-bg)",
              }}
            >
              <BookOpen size={48} color="var(--text-muted)" style={{ marginBottom: "16px" }} />
              <p style={{ fontWeight: 700, fontSize: "1.1rem", marginBottom: "8px" }}>
                {searchQuery ? "No matching documents" : "Your library is empty"}
              </p>
              <p style={{ color: "var(--text-muted)", fontSize: "0.875rem" }}>
                {searchQuery ? "Try a different search term" : "Upload a document above to get started"}
              </p>
            </motion.div>
          ) : (
            <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(min(100%, 260px), 1fr))", gap: "var(--space-md)" }}>
              {filtered.map((doc, i) => (
                <motion.div
                  key={doc.id}
                  initial={{ opacity: 0, y: 20 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ delay: i * 0.05 }}
                  style={{
                    background: "var(--card-bg)", border: "1px solid var(--border-color)",
                    borderRadius: "16px", padding: "24px", cursor: "pointer",
                    transition: "border-color 0.2s, transform 0.15s",
                    position: "relative", overflow: "hidden",
                  }}
                  whileHover={{ scale: 1.02, borderColor: "rgba(255,51,102,0.5)" }}
                  onClick={() => navigate(`/player?doc_id=${doc.id}`)}
                >
                  {/* Accent strip */}
                  <div style={{
                    position: "absolute", top: 0, left: 0, right: 0, height: "3px",
                    background: "linear-gradient(90deg, var(--accent-color), transparent)",
                  }} />

                  <div style={{ display: "flex", alignItems: "flex-start", gap: "14px" }}>
                    <div style={{
                      width: "44px", height: "44px", borderRadius: "12px", flexShrink: 0,
                      background: "rgba(255,51,102,0.1)", border: "1px solid rgba(255,51,102,0.2)",
                      display: "flex", alignItems: "center", justifyContent: "center",
                    }}>
                      <FileText size={20} color="var(--accent-color)" />
                    </div>
                    <div style={{ flex: 1, minWidth: 0 }}>
                      <p style={{
                        fontWeight: 700, fontSize: "0.95rem", marginBottom: "6px",
                        whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis",
                        color: "var(--text-color)",
                      }}>
                        {doc.title}
                      </p>
                      <div style={{ display: "flex", alignItems: "center", gap: "8px", flexWrap: "wrap" }}>
                        <StatusBadge status={doc.processing_state} />
                      </div>
                    </div>
                  </div>

                  <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginTop: "16px" }}>
                    <span style={{ display: "flex", alignItems: "center", gap: "5px", color: "var(--text-muted)", fontSize: "0.75rem" }}>
                      <Clock size={11} />
                      {formatDate(doc.created_at)}
                    </span>
                    <div style={{ display: "flex", gap: "8px" }}>
                      {doc.processing_state === "READY" && (
                        <>
                          <button
                            onClick={(e) => { e.stopPropagation(); setActiveInsightsDocId(doc.id); }}
                            style={{
                              background: "transparent", border: "1px solid var(--border-color)",
                              borderRadius: "6px", padding: "4px 8px", cursor: "pointer",
                              color: "var(--text-muted)", display: "flex", alignItems: "center", gap: "4px",
                              fontSize: "0.7rem", fontFamily: "inherit",
                            }}
                            title="AI Insights"
                          >
                            <Sparkles size={11} /> Insights
                          </button>
                        </>
                      )}
                      <button
                        onClick={(e) => handleDelete(e, doc.id)}
                        style={{
                          background: "transparent", border: "1px solid var(--border-color)",
                          borderRadius: "6px", padding: "4px 8px", cursor: "pointer",
                          color: "#ff3366", display: "flex", alignItems: "center", gap: "4px",
                          fontSize: "0.7rem", fontFamily: "inherit", opacity: 0.7
                        }}
                        title="Delete"
                      >
                        <Trash2 size={11} />
                      </button>
                    </div>
                  </div>
                </motion.div>
              ))}
            </div>
          )}
        </div>
      </main>

      <style>{`
        @keyframes spin { to { transform: rotate(360deg); } }
      `}</style>
    </div>
  );
}
