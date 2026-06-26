import { Link } from "react-router-dom";
import { motion } from "framer-motion";
import { Navbar } from "../components/Navbar";
import Footer from "../components/Footer";

export default function ComingSoon() {
  return (
    <div style={{ display: "flex", flexDirection: "column", minHeight: "100vh" }}>
      <Navbar />
      <main style={{ flex: 1, display: "flex", alignItems: "center", justifyContent: "center", padding: "var(--space-2xl) var(--space-lg)", textAlign: "center" }}>
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.6 }}
          style={{ maxWidth: "600px", width: "100%" }}
        >
          <h1 className="headline" style={{ color: "var(--accent-color)", marginBottom: "var(--space-md)" }}>
            Coming Soon
          </h1>
          <p className="subheadline">
            We're putting the final touches on RaweeGo to give you the best possible audio reading experience. 
            Stay tuned for our official launch!
          </p>
          <Link to="/" className="btn" style={{ marginTop: "var(--space-lg)" }}>
            Back to Home
          </Link>
        </motion.div>
      </main>
      <Footer links={[
        { label: "GitHub", href: "https://github.com/raweego", external: true },
        { label: "X (Twitter)", href: "https://x.com/raweego", external: true },
        { label: "Docs", to: "/docs" }
      ]} />
    </div>
  );
}
