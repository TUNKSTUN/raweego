import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { motion } from "framer-motion";
import { LogIn, Mail, Lock, AlertCircle } from "lucide-react";
import { supabase } from "../supabase";

export default function Login() {
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState(null);
  const [loading, setLoading] = useState(false);

  const handleLogin = async (e) => {
    e.preventDefault();
    setLoading(true);
    setError(null);

    const { error } = await supabase.auth.signInWithPassword({
      email,
      password,
    });

    if (error) {
      setError(error.message);
      setLoading(false);
    } else {
      navigate("/dashboard");
    }
  };

  return (
    <div style={{ 
      minHeight: "100vh", 
      display: "flex", 
      alignItems: "center", 
      justifyContent: "center",
      background: "var(--bg-color)",
      position: "relative",
      overflow: "hidden"
    }}>
      {/* Background Decor */}
      <div style={{
        position: "absolute",
        top: "-20%",
        right: "-10%",
        width: "60vw",
        height: "60vw",
        background: "radial-gradient(circle, rgba(255,51,102,0.1) 0%, rgba(0,0,0,0) 70%)",
        zIndex: 0
      }} />

      <motion.div 
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        style={{
          width: "100%",
          maxWidth: "400px",
          padding: "clamp(var(--space-lg), 5vw, var(--space-xl))",
          background: "rgba(15, 15, 17, 0.7)",
          backdropFilter: "blur(20px)",
          border: "1px solid var(--border-color)",
          borderRadius: "16px",
          zIndex: 10,
          boxShadow: "0 25px 50px -12px rgba(0, 0, 0, 0.5)"
        }}
      >
        <Link to="/" style={{ color: "var(--text-muted)", textDecoration: "none", fontSize: "0.9rem", display: "inline-block", marginBottom: "var(--space-lg)" }}>
          ← Back to home
        </Link>
        
        <h1 style={{ fontSize: "2rem", fontWeight: 800, marginBottom: "var(--space-sm)" }}>Welcome back</h1>
        <p style={{ color: "var(--text-muted)", marginBottom: "var(--space-lg)" }}>Sign in to continue to RaweeGo.</p>

        {error && (
          <div style={{ 
            background: "rgba(255, 51, 102, 0.1)", 
            border: "1px solid rgba(255, 51, 102, 0.3)", 
            padding: "var(--space-md)", 
            borderRadius: "8px", 
            color: "var(--accent-color)",
            display: "flex",
            alignItems: "center",
            gap: "0.5rem",
            marginBottom: "var(--space-lg)"
          }}>
            <AlertCircle size={18} />
            <span style={{ fontSize: "0.9rem" }}>{error}</span>
          </div>
        )}

        <form onSubmit={handleLogin} style={{ display: "flex", flexDirection: "column", gap: "var(--space-md)" }}>
          <div>
            <label style={{ display: "block", fontSize: "0.85rem", color: "var(--text-muted)", marginBottom: "0.5rem" }}>Email</label>
            <div style={{ position: "relative" }}>
              <Mail size={18} style={{ position: "absolute", left: "1rem", top: "50%", transform: "translateY(-50%)", color: "var(--text-muted)" }} />
              <input 
                type="email" 
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
                placeholder="you@example.com"
                style={{
                  width: "100%",
                  background: "rgba(0,0,0,0.5)",
                  border: "1px solid var(--border-color)",
                  color: "white",
                  padding: "1rem 1rem 1rem 3rem",
                  borderRadius: "8px",
                  outline: "none",
                  transition: "border-color 0.2s"
                }}
                onFocus={(e) => e.target.style.borderColor = "var(--accent-color)"}
                onBlur={(e) => e.target.style.borderColor = "var(--border-color)"}
              />
            </div>
          </div>

          <div>
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "0.5rem" }}>
              <label style={{ fontSize: "0.85rem", color: "var(--text-muted)" }}>Password</label>
              <Link to="/forgot-password" style={{ fontSize: "0.85rem", color: "var(--accent-color)", textDecoration: "none" }}>Forgot?</Link>
            </div>
            <div style={{ position: "relative" }}>
              <Lock size={18} style={{ position: "absolute", left: "1rem", top: "50%", transform: "translateY(-50%)", color: "var(--text-muted)" }} />
              <input 
                type="password" 
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                placeholder="••••••••"
                style={{
                  width: "100%",
                  background: "rgba(0,0,0,0.5)",
                  border: "1px solid var(--border-color)",
                  color: "white",
                  padding: "1rem 1rem 1rem 3rem",
                  borderRadius: "8px",
                  outline: "none",
                  transition: "border-color 0.2s"
                }}
                onFocus={(e) => e.target.style.borderColor = "var(--accent-color)"}
                onBlur={(e) => e.target.style.borderColor = "var(--border-color)"}
              />
            </div>
          </div>

          <button type="submit" className="btn" disabled={loading} style={{ width: "100%", marginTop: "var(--space-sm)", borderRadius: "8px" }}>
            {loading ? "Signing in..." : <><LogIn size={18} style={{ marginRight: "0.5rem" }} /> Sign In</>}
          </button>
        </form>

        <p style={{ textAlign: "center", marginTop: "var(--space-lg)", color: "var(--text-muted)", fontSize: "0.9rem" }}>
          Don't have an account? <Link to="/register" style={{ color: "var(--accent-color)", textDecoration: "none" }}>Sign up</Link>
        </p>
      </motion.div>
    </div>
  );
}
