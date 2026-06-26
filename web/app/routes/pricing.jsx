import { Navbar } from "../components/Navbar";
import { Link, useNavigate } from "react-router-dom";
import { useState, useEffect } from "react";
import { motion } from "framer-motion";
import { supabase } from "../supabase";
import Footer from "../components/Footer";

export default function Pricing() {
  const [loading, setLoading] = useState(false);
  const [user, setUser] = useState(null);
  const navigate = useNavigate();

  useEffect(() => {
    supabase.auth.getSession().then(({ data: { session } }) => {
      setUser(session?.user || null);
    });
  }, []);

  const handleSubscribe = async (priceId) => {
    if (!user) {
      navigate("/login");
      return;
    }

    setLoading(true);
    try {
      const {
        data: { session },
      } = await supabase.auth.getSession();
      const token = session?.access_token;

      const response = await fetch(
        "http://localhost:3000/api/v1/payments/checkout/subscription",
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            Authorization: `Bearer ${token}`,
          },
          body: JSON.stringify({ price_id: priceId }),
        },
      );

      const data = await response.json();
      if (data.checkout_url) {
        window.location.href = data.checkout_url;
      } else {
        alert("Failed to initiate checkout");
      }
    } catch (err) {
      console.error(err);
      alert("An error occurred");
    } finally {
      setLoading(false);
    }
  };
  return (
    <div
      style={{
        position: "relative",
        minHeight: "100vh",
        display: "flex",
        flexDirection: "column",
      }}
    >
      <Navbar />

      <main
        style={{
          flex: 1,
          position: "relative",
          zIndex: 10,
          paddingTop: "clamp(80px, 15vw, 120px)",
        }}
      >
        <div
          className="container"
          style={{ textAlign: "center", marginBottom: "var(--space-2xl)" }}
        >
          <motion.h1
            className="headline"
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
          >
            Simple, Transparent{" "}
            <span style={{ color: "var(--accent-color)" }}>Pricing.</span>
          </motion.h1>
          <motion.p
            className="subheadline"
            style={{ margin: "0 auto", maxWidth: "600px", width: "100%" }}
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ delay: 0.1 }}
          >
            Choose the plan that fits your reading habits.
          </motion.p>

          <div
            className="grid-3"
            style={{ marginTop: "var(--space-xl)", textAlign: "left" }}
          >
            <div
              className="feature-card"
              style={{ display: "flex", flexDirection: "column" }}
            >
              <h3 style={{ fontSize: "1.5rem", fontWeight: 800 }}>Free</h3>
              <div
                style={{ fontSize: "3rem", fontWeight: 900, margin: "1rem 0" }}
              >
                $0
                <span style={{ fontSize: "1rem", color: "var(--text-muted)" }}>
                  /mo
                </span>
              </div>
              <ul
                style={{
                  listStyle: "none",
                  padding: 0,
                  margin: "0 0 2rem 0",
                  color: "var(--text-muted)",
                  flex: 1,
                }}
              >
                <li style={{ marginBottom: "0.5rem" }}>✓ Standard Voices</li>
                <li style={{ marginBottom: "0.5rem" }}>
                  ✓ Basic Document Insights
                </li>
                <li style={{ marginBottom: "0.5rem" }}>
                  ✓ Secure Document Storage
                </li>
              </ul>
              <Link
                to="/player"
                className="btn btn-outline"
                style={{ width: "100%", maxWidth: "100%", textAlign: "center" }}
              >
                Get Started
              </Link>
            </div>

            <div
              className="feature-card"
              style={{
                display: "flex",
                flexDirection: "column",
                borderColor: "var(--accent-color)",
              }}
            >
              <div
                style={{
                  position: "absolute",
                  top: 0,
                  right: 0,
                  background: "var(--accent-color)",
                  color: "white",
                  padding: "4px 12px",
                  fontSize: "0.8rem",
                  fontWeight: 800,
                }}
              >
                POPULAR
              </div>
              <h3 style={{ fontSize: "1.5rem", fontWeight: 800 }}>Pro</h3>
              <div
                style={{ fontSize: "3rem", fontWeight: 900, margin: "1rem 0" }}
              >
                $12.99
                <span style={{ fontSize: "1rem", color: "var(--text-muted)" }}>
                  /mo
                </span>
              </div>
              <ul
                style={{
                  listStyle: "none",
                  padding: 0,
                  margin: "0 0 2rem 0",
                  color: "var(--text-muted)",
                  flex: 1,
                }}
              >
                <li style={{ marginBottom: "0.5rem" }}>
                  ✓ Premium Neural Voices
                </li>
                <li style={{ marginBottom: "0.5rem" }}>
                  ✓ Background Audio Generation
                </li>
                <li style={{ marginBottom: "0.5rem" }}>
                  ✓ Advanced AI Document Q&amp;A
                </li>
                <li style={{ marginBottom: "0.5rem" }}>
                  ✓ Priority Processing
                </li>
              </ul>
              <button
                onClick={() => handleSubscribe("price_mock_123")}
                className="btn"
                disabled={loading}
                style={{ width: "100%", maxWidth: "100%", textAlign: "center" }}
              >
                {loading ? "Loading..." : "Subscribe"}
              </button>
            </div>

            <div
              className="feature-card"
              style={{ display: "flex", flexDirection: "column" }}
            >
              <h3 style={{ fontSize: "1.5rem", fontWeight: 800 }}>
                Enterprise
              </h3>
              <div
                style={{ fontSize: "3rem", fontWeight: 900, margin: "1rem 0" }}
              >
                Custom
              </div>
              <ul
                style={{
                  listStyle: "none",
                  padding: 0,
                  margin: "0 0 2rem 0",
                  color: "var(--text-muted)",
                  flex: 1,
                }}
              >
                <li style={{ marginBottom: "0.5rem" }}>
                  ✓ Ultra-Realistic Voices
                </li>
                <li style={{ marginBottom: "0.5rem" }}>
                  ✓ Custom Voice Cloning
                </li>
                <li style={{ marginBottom: "0.5rem" }}>
                  ✓ Dedicated Account Manager
                </li>
                <li style={{ marginBottom: "0.5rem" }}>
                  ✓ Enterprise API &amp; SSO
                </li>
              </ul>
              <Link
                to="/contact"
                className="btn btn-outline"
                style={{ width: "100%", maxWidth: "100%", textAlign: "center" }}
              >
                Contact Us
              </Link>
            </div>
          </div>
        </div>
      </main>

      <Footer
        links={[
          { label: "TOC", to: "/terms" },
          { label: "Privacy Policy", to: "/privacy" },
          { label: "Docs", to: "/docs" },
        ]}
      />
    </div>
  );
}
