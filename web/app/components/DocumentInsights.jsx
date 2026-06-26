import { useState, useEffect } from "react";
import { motion } from "framer-motion";
import { Sparkles, MessageSquare, Loader, Send } from "lucide-react";
import { api } from "../services/api";

export function DocumentInsights({ documentId }) {
  const [activeTab, setActiveTab] = useState("summary"); // "summary" | "chat"
  
  // Summary State
  const [summary, setSummary] = useState(null);
  const [loadingSummary, setLoadingSummary] = useState(false);
  const [summaryError, setSummaryError] = useState("");

  // Chat State
  const [messages, setMessages] = useState([]);
  const [chatInput, setChatInput] = useState("");
  const [isAsking, setIsAsking] = useState(false);

  useEffect(() => {
    if (activeTab === "summary" && !summary && !loadingSummary) {
      loadSummary();
    }
  }, [activeTab, documentId]);

  const loadSummary = async () => {
    setLoadingSummary(true);
    setSummaryError("");
    try {
      const res = await api.generateAISummary(documentId, "full");
      setSummary(res.data?.summary || res.summary || "No summary returned.");
    } catch (e) {
      setSummaryError(e.message || "Failed to generate summary.");
    } finally {
      setLoadingSummary(false);
    }
  };

  const handleAsk = async (e) => {
    e.preventDefault();
    if (!chatInput.trim()) return;

    const question = chatInput.trim();
    const newMessages = [...messages, { role: "user", content: question }];
    setMessages(newMessages);
    setChatInput("");
    setIsAsking(true);

    try {
      const res = await api.askAIDocument(documentId, question);
      setMessages([...newMessages, { role: "ai", content: res.answer || res.data?.answer }]);
    } catch (e) {
      setMessages([...newMessages, { role: "error", content: e.message || "Failed to get answer." }]);
    } finally {
      setIsAsking(false);
    }
  };

  return (
    <div style={{ background: "var(--card-bg)", borderRadius: "16px", border: "1px solid var(--border-color)", overflow: "hidden", display: "flex", flexDirection: "column", height: "400px" }}>
      
      {/* Tabs */}
      <div style={{ display: "flex", borderBottom: "1px solid var(--border-color)", background: "rgba(0,0,0,0.2)" }}>
        <button
          onClick={() => setActiveTab("summary")}
          style={{
            flex: 1, padding: "12px", background: "transparent", border: "none", cursor: "pointer",
            color: activeTab === "summary" ? "var(--accent-color)" : "var(--text-muted)",
            borderBottom: `2px solid ${activeTab === "summary" ? "var(--accent-color)" : "transparent"}`,
            fontWeight: 600, display: "flex", alignItems: "center", justifyContent: "center", gap: "8px"
          }}
        >
          <Sparkles size={16} /> Summary
        </button>
        <button
          onClick={() => setActiveTab("chat")}
          style={{
            flex: 1, padding: "12px", background: "transparent", border: "none", cursor: "pointer",
            color: activeTab === "chat" ? "var(--accent-color)" : "var(--text-muted)",
            borderBottom: `2px solid ${activeTab === "chat" ? "var(--accent-color)" : "transparent"}`,
            fontWeight: 600, display: "flex", alignItems: "center", justifyContent: "center", gap: "8px"
          }}
        >
          <MessageSquare size={16} /> Chat
        </button>
      </div>

      {/* Content */}
      <div style={{ flex: 1, overflowY: "auto", padding: "16px" }}>
        
        {/* SUMMARY TAB */}
        {activeTab === "summary" && (
          <div style={{ color: "var(--text-color)", fontSize: "0.95rem", lineHeight: 1.6 }}>
            {loadingSummary ? (
              <div style={{ display: "flex", justifyContent: "center", alignItems: "center", height: "100%", color: "var(--text-muted)" }}>
                <Loader size={24} className="spin" style={{ marginRight: "8px" }} /> Generating Insights...
              </div>
            ) : summaryError ? (
              <div style={{ color: "#ff3366", textAlign: "center" }}>{summaryError}</div>
            ) : summary ? (
              <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} style={{ whiteSpace: "pre-wrap" }}>
                {summary}
              </motion.div>
            ) : null}
          </div>
        )}

        {/* CHAT TAB */}
        {activeTab === "chat" && (
          <div style={{ display: "flex", flexDirection: "column", height: "100%" }}>
            <div style={{ flex: 1, overflowY: "auto", display: "flex", flexDirection: "column", gap: "12px", paddingBottom: "16px" }}>
              {messages.length === 0 ? (
                <div style={{ margin: "auto", color: "var(--text-muted)", textAlign: "center", fontSize: "0.9rem" }}>
                  Ask any question about this document.
                </div>
              ) : (
                messages.map((msg, i) => (
                  <motion.div
                    key={i}
                    initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }}
                    style={{
                      alignSelf: msg.role === "user" ? "flex-end" : "flex-start",
                      background: msg.role === "user" ? "var(--accent-color)" : msg.role === "error" ? "rgba(255,51,102,0.1)" : "rgba(255,255,255,0.05)",
                      color: msg.role === "error" ? "#ff3366" : "white",
                      padding: "10px 14px",
                      borderRadius: "16px",
                      borderBottomRightRadius: msg.role === "user" ? "4px" : "16px",
                      borderBottomLeftRadius: msg.role !== "user" ? "4px" : "16px",
                      maxWidth: "85%",
                      fontSize: "0.9rem",
                      lineHeight: 1.5
                    }}
                  >
                    {msg.content}
                  </motion.div>
                ))
              )}
              {isAsking && (
                <div style={{ alignSelf: "flex-start", background: "rgba(255,255,255,0.05)", padding: "10px 14px", borderRadius: "16px", borderBottomLeftRadius: "4px" }}>
                  <Loader size={16} className="spin" color="var(--accent-color)" />
                </div>
              )}
            </div>
            <form onSubmit={handleAsk} style={{ display: "flex", gap: "8px", marginTop: "auto" }}>
              <input
                type="text"
                value={chatInput}
                onChange={(e) => setChatInput(e.target.value)}
                placeholder="Ask a question..."
                disabled={isAsking}
                style={{
                  flex: 1, padding: "10px 14px", borderRadius: "8px", border: "1px solid var(--border-color)",
                  background: "rgba(0,0,0,0.3)", color: "white", outline: "none"
                }}
              />
              <button type="submit" disabled={isAsking || !chatInput.trim()} style={{
                background: "var(--accent-color)", color: "white", border: "none", borderRadius: "8px",
                padding: "0 14px", cursor: isAsking || !chatInput.trim() ? "not-allowed" : "pointer", opacity: isAsking || !chatInput.trim() ? 0.5 : 1
              }}>
                <Send size={18} />
              </button>
            </form>
          </div>
        )}

      </div>
      <style>{`
        .spin { animation: spin 1s linear infinite; }
        @keyframes spin { 100% { transform: rotate(360deg); } }
      `}</style>
    </div>
  );
}
