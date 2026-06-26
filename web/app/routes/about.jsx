import { Navbar } from "../components/Navbar";
import { motion } from "framer-motion";
import Footer from "../components/Footer";
import { Link } from "react-router-dom";

export default function About() {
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
            Our <span style={{ color: "var(--accent-color)" }}>Mission.</span>
          </motion.h1>

          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ delay: 0.1 }}
            style={{
              fontSize: "1.2rem",
              color: "var(--text-muted)",
              lineHeight: 1.8,
              display: "flex",
              flexDirection: "column",
              gap: "1.5rem",
            }}
          >
            <p>
              RaweeGo was born out of a simple necessity: the modern world
              demands we consume more information than our eyes can comfortably
              handle.
            </p>
            <p>
              For students reading massive textbooks, professionals digesting
              complex whitepapers, and researchers scanning literature, screen
              fatigue is a real and constant barrier to learning.
            </p>
            <p>
              We built RaweeGo to bridge this gap. By utilizing advanced AI
              voice models and high-speed document processing, we transform
              static text into dynamic, engaging audio.
            </p>
            <p>
              We believe knowledge should be accessible, seamless, and
              completely tailored to your lifestyle.
            </p>
            <p
              style={{
                marginTop: "1rem",
              }}
            >
              Our team consists of passionate engineers, designers, and avid readers who experienced this problem firsthand. 
              We spent years working in environments where reading long-form documents was a daily requirement, yet the tools available were consistently lacking. 
              Traditional TTS systems felt robotic, unnatural, and struggled to process large documents without severe latency.
            </p>
            <p>
              By leveraging our custom "Chunk & Stream" architecture, we solved the latency problem. And by fine-tuning state-of-the-art neural voice models, we solved the quality problem. 
              The result is a platform that doesn't just read to you—it narrates your documents with the cadence and clarity of a premium audiobook.
            </p>
            <p
              style={{
                color: "var(--text-color)",
                fontWeight: 600,
                borderLeft: "4px solid var(--accent-color)",
                paddingLeft: "1rem",
                marginTop: "1rem",
              }}
            >
              We are building the future of long-form audio consumption, making every document a story waiting to be heard.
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
