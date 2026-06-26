import { Navbar } from "../components/Navbar";
import { motion } from "framer-motion";
import Footer from "../components/Footer";
import { Link } from "react-router-dom";

export default function Contact() {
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
          style={{ maxWidth: "600px", width: "100%", marginBottom: "var(--space-2xl)" }}
        >
          <motion.h1
            className="headline"
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            style={{ textAlign: "center" }}
          >
            Get In <span style={{ color: "var(--accent-color)" }}>Touch.</span>
          </motion.h1>
          <motion.p
            className="subheadline"
            style={{ margin: "0 auto", textAlign: "center" }}
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ delay: 0.1 }}
          >
            Have a question or want to inquire about Enterprise? Send us a
            message.
          </motion.p>

          <motion.form
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.2 }}
            style={{
              marginTop: "var(--space-xl)",
              display: "flex",
              flexDirection: "column",
              gap: "var(--space-md)",
            }}
            onSubmit={(e) => e.preventDefault()}
          >
            <input
              type="text"
              placeholder="Name"
              style={{
                width: "100%",
                padding: "1rem",
                background: "var(--card-bg)",
                border: "1px solid var(--border-color)",
                color: "var(--text-color)",
                fontSize: "1rem",
                borderRadius: "4px",
              }}
            />
            <input
              type="email"
              placeholder="Email Address"
              style={{
                width: "100%",
                padding: "1rem",
                background: "var(--card-bg)",
                border: "1px solid var(--border-color)",
                color: "var(--text-color)",
                fontSize: "1rem",
                borderRadius: "4px",
              }}
            />
            <textarea
              placeholder="Your Message"
              rows={5}
              style={{
                width: "100%",
                padding: "1rem",
                background: "var(--card-bg)",
                border: "1px solid var(--border-color)",
                color: "var(--text-color)",
                fontSize: "1rem",
                borderRadius: "4px",
                resize: "vertical",
              }}
            />
            <button type="submit" className="btn" style={{ width: "100%" }}>
              Send Message
            </button>
          </motion.form>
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
