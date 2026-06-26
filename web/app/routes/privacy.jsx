import { Navbar } from "../components/Navbar";
import { motion } from "framer-motion";
import Footer from "../components/Footer";
import { Link } from "react-router-dom";

export default function Privacy() {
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
          style={{ maxWidth: "800px", width: "100%", marginBottom: "var(--space-2xl)" }}
        >
          <motion.h1
            className="headline"
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
          >
            Privacy{" "}
            <span style={{ color: "var(--accent-color)" }}>Policy.</span>
          </motion.h1>
          <motion.p
            className="subheadline"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ delay: 0.1 }}
          >
            Last Updated: June 2026
          </motion.p>

          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ delay: 0.2 }}
            style={{
              fontSize: "1.1rem",
              color: "var(--text-muted)",
              lineHeight: 1.8,
              display: "flex",
              flexDirection: "column",
              gap: "1.5rem",
              marginTop: "var(--space-xl)",
            }}
          >
            <h2>1. Information We Collect</h2>
            <p>
              We collect information that you provide directly to us, such as
              when you create or modify your account, request on-demand
              services, or communicate with us.
            </p>

            <h2>2. Document Privacy</h2>
            <p>
              Documents uploaded to RaweeGo are processed securely on our edge
              network. The text extraction and audio synthesis are ephemeral. We
              do not use your personal documents to train our foundation models.
            </p>

            <h2>3. Information Sharing</h2>
            <p>
              We do not share your personal information with third parties
              except as necessary to provide our services, such as payment
              processing and infrastructure providers.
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
