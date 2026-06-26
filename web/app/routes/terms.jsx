import { Navbar } from "../components/Navbar";
import { motion } from "framer-motion";
import Footer from "../components/Footer";
import { Link } from "react-router-dom";

export default function Terms() {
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
            Terms of{" "}
            <span style={{ color: "var(--accent-color)" }}>Service.</span>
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
            <h2>1. Acceptance of Terms</h2>
            <p>
              By accessing and using RaweeGo, you accept and agree to be bound
              by the terms and provision of this agreement.
            </p>

            <h2>2. User Content</h2>
            <p>
              You retain all your ownership rights in your User Content.
              However, by submitting User Content to RaweeGo, you hereby grant
              us a worldwide, non-exclusive, royalty-free, sublicensable and
              transferable license to use, reproduce, and process the User
              Content in connection with the Service.
            </p>

            <h2>3. Acceptable Use</h2>
            <p>
              You agree not to use the Service to upload any content that is
              illegal, abusive, or violates the intellectual property rights of
              others.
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
