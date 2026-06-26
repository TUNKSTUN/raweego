import { Navbar } from "../components/Navbar";
import { motion } from "framer-motion";
import Footer from "../components/Footer";
import { Link } from "react-router-dom";
import {
  UploadCloud,
  Server,
  Database,
  Cpu,
  Radio,
  ArrowRight,
  ArrowDown,
} from "lucide-react";
import { useState, useEffect } from "react";

const FlowNode = ({ icon, title, desc, delay }) => (
  <motion.div
    initial={{ opacity: 0, scale: 0.9 }}
    whileInView={{ opacity: 1, scale: 1 }}
    viewport={{ once: true }}
    transition={{ duration: 0.5, delay }}
    className="flow-node"
    style={{
      background: "var(--card-bg)",
      border: "1px solid var(--border-color)",
      borderRadius: "12px",
      padding: "1.5rem",
      display: "flex",
      flexDirection: "column",
      alignItems: "center",
      textAlign: "center",
      minWidth: "220px",
      flex: 1,
      position: "relative",
      boxShadow: "0 10px 30px rgba(0,0,0,0.5)",
    }}
  >
    <div
      style={{
        width: "60px",
        height: "60px",
        borderRadius: "50%",
        background: "rgba(255,51,102,0.1)",
        color: "var(--accent-color)",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        marginBottom: "1rem",
        border: "1px solid var(--accent-color)",
      }}
    >
      {icon}
    </div>
    <h3 style={{ fontSize: "1.2rem", marginBottom: "0.5rem", fontWeight: 800 }}>
      {title}
    </h3>
    <p
      style={{
        color: "var(--text-muted)",
        fontSize: "0.9rem",
        lineHeight: 1.5,
      }}
    >
      {desc}
    </p>
  </motion.div>
);

const FlowArrow = ({ isMobile }) => (
  <motion.div
    initial={{ opacity: 0 }}
    whileInView={{ opacity: 1 }}
    viewport={{ once: true }}
    style={{
      display: "flex",
      alignItems: "center",
      justifyContent: "center",
      padding: isMobile ? "1rem 0" : "0 1rem",
      color: "var(--text-muted)",
    }}
  >
    {isMobile ? <ArrowDown size={32} /> : <ArrowRight size={32} />}
  </motion.div>
);

export default function Engine() {
  const [isMobile, setIsMobile] = useState(false);

  useEffect(() => {
    const checkMobile = () => setIsMobile(window.innerWidth < 1024);
    checkMobile();
    window.addEventListener("resize", checkMobile);
    return () => window.removeEventListener("resize", checkMobile);
  }, []);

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
        <div className="container" style={{ marginBottom: "var(--space-2xl)" }}>
          <motion.h1
            className="headline"
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            style={{ textAlign: "center" }}
          >
            The <span style={{ color: "var(--accent-color)" }}>Engine.</span>
          </motion.h1>
          <motion.p
            className="subheadline"
            style={{
              margin: "0 auto",
              textAlign: "center",
              marginBottom: "var(--space-2xl)",
            }}
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ delay: 0.1 }}
          >
            How RaweeGo transforms gigabytes of text into seamless streaming
            audio in seconds.
          </motion.p>

          {/* Node Flow Diagram */}
          <div
            style={{
              display: "flex",
              flexDirection: isMobile ? "column" : "row",
              alignItems: "stretch",
              justifyContent: "center",
              maxWidth: "1200px",
              width: "100%",
              margin: "0 auto",
              padding: "var(--space-xl) 0",
            }}
          >
            <FlowNode
              icon={<UploadCloud size={32} />}
              title="1. Client Upload"
              desc="Browser uploads massive PDF/Docx files to the edge network."
              delay={0.2}
            />

            <FlowArrow isMobile={isMobile} />

            <FlowNode
              icon={<Database size={32} />}
              title="2. Backend Parser"
              desc="Go server strips formatting and chunks text into JSON arrays."
              delay={0.4}
            />

            <FlowArrow isMobile={isMobile} />

            <FlowNode
              icon={<Cpu size={32} />}
              title="3. TTS Workers"
              desc="Concurrent neural workers generate high-fidelity audio."
              delay={0.6}
            />

            <FlowArrow isMobile={isMobile} />

            <FlowNode
              icon={<Radio size={32} />}
              title="4. Edge Stream"
              desc="Client instantly streams audio while teleprompter syncs."
              delay={0.8}
            />
          </div>

          {/* Details Section */}
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            whileInView={{ opacity: 1, y: 0 }}
            viewport={{ once: true }}
            style={{
              maxWidth: "800px",
              width: "100%",
              margin: "var(--space-xl) auto 0",
              textAlign: "center",
            }}
          >
            <h2
              style={{
                fontSize: "2rem",
                marginBottom: "1rem",
                fontWeight: 800,
              }}
            >
              Concurrent Chunking Architecture
            </h2>
            <p
              style={{
                color: "var(--text-muted)",
                fontSize: "1.1rem",
                lineHeight: 1.6,
              }}
            >
              Our proprietary ingestion pipeline doesn't wait for your book to
              finish converting. By breaking a 500-page book into 5,000
              independent chunks, we orchestrate parallel processing. We
              generate Chapter 1 audio and stream it to you immediately, while
              Chapter 10 is still being processed in the background. Zero
              latency.
            </p>
          </motion.div>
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
