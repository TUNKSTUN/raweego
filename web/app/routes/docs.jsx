import { Navbar } from "../components/Navbar";
import { motion } from "framer-motion";
import Footer from "../components/Footer";
import { Link } from "react-router-dom";

export default function Docs() {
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
          style={{
            display: "flex",
            gap: "var(--space-2xl)",
            marginBottom: "var(--space-2xl)",
          }}
        >
          {/* Sidebar */}
          <aside
            style={{
              width: "100%",
              maxWidth: "250px",
              flexShrink: 0,
              display: "flex",
              flexDirection: "column",
              gap: "var(--space-md)",
              position: "sticky",
              top: "clamp(80px, 15vw, 120px)",
              height: "max-content",
            }}
          >
            <h3
              style={{
                fontSize: "1.2rem",
                color: "var(--text-muted)",
                textTransform: "uppercase",
                letterSpacing: "0.05em",
              }}
            >
              Documentation
            </h3>
            <div
              style={{
                display: "flex",
                flexDirection: "column",
                gap: "0.5rem",
              }}
            >
              <Link
                to="/docs"
                style={{
                  color: "var(--accent-color)",
                  textDecoration: "none",
                  fontWeight: 600,
                }}
              >
                Introduction
              </Link>
              <Link
                to="/docs"
                style={{ color: "var(--text-muted)", textDecoration: "none" }}
              >
                Quick Start
              </Link>
              <Link
                to="/docs"
                style={{ color: "var(--text-muted)", textDecoration: "none" }}
              >
                Supported Formats
              </Link>
              <Link
                to="/docs"
                style={{ color: "var(--text-muted)", textDecoration: "none" }}
              >
                Voice Customization
              </Link>
              <Link
                to="/docs"
                style={{ color: "var(--text-muted)", textDecoration: "none" }}
              >
                API Reference
              </Link>
            </div>
          </aside>

          {/* Content */}
          <motion.div
            initial={{ opacity: 0, x: 20 }}
            animate={{ opacity: 1, x: 0 }}
            style={{ flex: 1, maxWidth: "800px", width: "100%" }}
          >
            <h1
              className="headline"
              style={{ marginBottom: "var(--space-md)" }}
            >
              Documentation
            </h1>
            <p className="subheadline">
              Welcome to the RaweeGo Documentation. Here you will find
              everything you need to know about processing and streaming your
              documents.
            </p>

            <div
              style={{
                background: "var(--card-bg)",
                border: "1px solid var(--border-color)",
                padding: "var(--space-lg)",
                borderRadius: "8px",
                marginBottom: "var(--space-lg)",
              }}
            >
              <h2 style={{ fontSize: "1.5rem", marginBottom: "1rem" }}>
                What is RaweeGo?
              </h2>
              <p style={{ color: "var(--text-muted)", lineHeight: 1.6, marginBottom: "1rem" }}>
                RaweeGo is an advanced text-to-speech engine optimized for very
                large documents. Unlike traditional TTS platforms, our edge
                architecture splits documents into concurrent chunks, ensuring
                near-instant playback regardless of the original file size.
              </p>
              <p style={{ color: "var(--text-muted)", lineHeight: 1.6 }}>
                Our system uses a sophisticated control plane that queues and distributes 
                workloads across multiple cloud functions. This guarantees that whether 
                you're processing a 10-page article or a 500-page book, your time-to-first-audio 
                (TTFA) is consistently under 5 seconds.
              </p>
            </div>

            <h2
              style={{
                fontSize: "1.5rem",
                marginTop: "var(--space-xl)",
                marginBottom: "1rem",
              }}
            >
              The Engine Architecture
            </h2>
            <p
              style={{
                color: "var(--text-muted)",
                lineHeight: 1.6,
                marginBottom: "1rem",
              }}
            >
              At the heart of RaweeGo lies our asynchronous audio generation engine. It consists of three primary layers:
            </p>
            <ul style={{ color: "var(--text-muted)", lineHeight: 1.6, marginBottom: "var(--space-xl)", paddingLeft: "var(--space-lg)" }}>
              <li style={{ marginBottom: "0.5rem" }}><strong>The Orchestrator:</strong> Manages document splitting, metadata extraction, and tracks state across distributed nodes.</li>
              <li style={{ marginBottom: "0.5rem" }}><strong>The Streaming Gateway:</strong> A highly optimized edge network that serves audio chunks dynamically as they become available.</li>
              <li style={{ marginBottom: "0.5rem" }}><strong>The Neural Synthesizer:</strong> Leverages state-of-the-art transformer models to generate natural, human-like cadence tailored for long-form listening.</li>
            </ul>

            <h2
              style={{
                fontSize: "1.5rem",
                marginBottom: "1rem",
              }}
            >
              Getting Started
            </h2>
            <p
              style={{
                color: "var(--text-muted)",
                lineHeight: 1.6,
                marginBottom: "1rem",
              }}
            >
              To get started, navigate to our web player, upload a supported document (PDF, EPUB, DOCX), and hit play. 
              For developers integrating RaweeGo, initialize the client SDK:
            </p>

            <div
              style={{
                padding: "1rem",
                background: "#000",
                border: "1px solid var(--grid-color)",
                fontFamily: "monospace",
                color: "var(--accent-color)",
                borderRadius: "4px",
              }}
            >
              npm install @raweego/sdk
            </div>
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
