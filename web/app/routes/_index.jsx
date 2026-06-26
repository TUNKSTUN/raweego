import { Link } from "react-router-dom";
import { motion } from "framer-motion";
import { BookOpen, FileAudio, PlayCircle, Zap, Globe } from "lucide-react";
import { Navbar } from "../components/Navbar";
import { ScrollSection } from "../components/ScrollSection";
import FluidHourglass from "../components/FluidHourglass";
import Footer from "../components/Footer";
// BackgroundBlob animation removed from FAQ; using static illustration instead
import FAQAccordion from "../components/FAQAccordion";
import Carousel from "../components/Carousel";
import HorizontalScroll from "../components/HorizontalScroll";

import jellyBg from "../assets/samsung-galaxy-s24-ultra-mockup/com.raweego.app-left.png";

export default function Index() {
  return (
    <div style={{ position: "relative" }}>
      <Navbar />

      <main style={{ position: "relative", zIndex: 10 }}>
        {/* HERO SECTION */}
        <section
          className="hero section"
          style={{
            minHeight: "100vh",
            position: "relative",
            display: "flex",
            alignItems: "center",
          }}
        >
          <div
            className="container"
            style={{
              position: "relative",
              zIndex: 2,
              maxWidth: "1400px",
              margin: "0 auto",
              padding: "0 var(--space-lg)",
            }}
          >
            <div style={{ width: "100%", maxWidth: "700px" }}>
              <motion.h1
                className="hero-text"
                initial={{ opacity: 0, y: 40 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ duration: 0.8, ease: [0.16, 1, 0.3, 1] }}
              >
                Listen to your documents like a podcast.
              </motion.h1>

              <motion.p
                className="subheadline"
                initial={{ opacity: 0, y: 40 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{
                  duration: 0.8,
                  delay: 0.2,
                  ease: [0.16, 1, 0.3, 1],
                }}
              >
                Upload PDF, EPUB, or DOCX and move through long reads with calm
                narration, background listening, and one place for your library.
              </motion.p>

              <motion.div
                className="hero-buttons"
                initial={{ opacity: 0, y: 40 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{
                  duration: 0.8,
                  delay: 0.4,
                  ease: [0.16, 1, 0.3, 1],
                }}
                style={{ display: "flex", gap: "var(--space-md)" }}
              >
                <Link to="/coming-soon" className="btn">
                  Start Listening
                </Link>
                {/* <Link
                  to="/player"
                  className="btn btn-outline"
                  style={{ backgroundColor: "#050505" }}
                >
                  View Demo
                </Link> */}
              </motion.div>
            </div>
          </div>

          <div
            className="hero-particles"
            style={{
              position: "absolute",
              inset: 0,
              zIndex: 1,
              pointerEvents: "none",
              maskImage: "linear-gradient(to right, transparent, black 50%)",
              WebkitMaskImage:
                "linear-gradient(to right, transparent, black 50%)",
            }}
          >
            <FluidHourglass />
          </div>
        </section>

        {/* PROBLEM SECTION */}
        <ScrollSection id="problem">
          <div className="grid-3" style={{ marginTop: "var(--space-xl)" }}>
            <div
              style={{
                padding: "var(--space-xl)",
                background: "var(--card-bg)",
                border: "1px solid var(--border-color)",
                borderRadius: "24px",
              }}
            >
              <h2 className="headline">Why reading all day feels heavy</h2>
              <p className="subheadline">
                Long documents demand focus, interrupt your routine, and make
                learning feel slow.
              </p>
            </div>

            <div className="grid-3" style={{ gap: "var(--space-lg)" }}>
              <div className="feature-card">
                <h3 className="card-title">Eye fatigue drains focus</h3>
                <p className="card-body">
                  Staring at pages and screens makes it harder to stay engaged
                  with dense reading.
                </p>
              </div>

              <div className="feature-card">
                <h3 className="card-title">Interruptions break your flow</h3>
                <p className="card-body">
                  A long article or report is easy to pause and even harder to
                  return to without losing your place.
                </p>
              </div>

              <div className="feature-card">
                <h3 className="card-title">Reading is not always convenient</h3>
                <p className="card-body">
                  You need a way to keep up with documents without being tied to
                  a desk.
                </p>
              </div>
            </div>
          </div>
        </ScrollSection>

        {/* BENEFITS SECTION */}
        <ScrollSection id="benefits" className="benefits-section">
          <h2 className="headline">Made for long-form listening</h2>
          <p className="subheadline">
            RaweeGo turns powerful documents into a listening experience that
            fits study sessions, work routines, and quiet moments.
          </p>

          <div className="grid-3 benefits-grid">
            <div className="feature-card">
              <div className="feature-icon">
                <BookOpen size={24} />
              </div>
              <h3 className="card-title">Students</h3>
              <p className="card-body">
                Listen to lecture notes, chapters, and research without losing
                time to page turning.
              </p>
            </div>

            <div className="feature-card feature-card-accent">
              <div className="feature-icon">
                <Zap size={24} />
              </div>
              <h3 className="card-title">Professionals</h3>
              <p className="card-body">
                Stay current on reports and briefings while you work, commute,
                or move between meetings.
              </p>
            </div>

            <div className="feature-card">
              <div className="feature-icon">
                <Globe size={24} />
              </div>
              <h3 className="card-title">Researchers</h3>
              <p className="card-body">
                Process long-form research with clearer audio and a consistent
                listening rhythm.
              </p>
            </div>
          </div>

          <div className="grid-3 benefits-grid">
            <div className="feature-card">
              <div className="feature-icon">
                <PlayCircle size={24} />
              </div>
              <h3 className="card-title">Accessibility users</h3>
              <p className="card-body">
                Access documents through audio instead of text, reducing screen
                strain and improving comfort.
              </p>
            </div>

            <div className="feature-card">
              <div className="feature-icon">
                <BookOpen size={24} />
              </div>
              <h3 className="card-title">Readers</h3>
              <p className="card-body">
                Turn long reads into listening sessions that fit into your daily
                routine.
              </p>
            </div>

            <div className="feature-card">
              <div className="feature-icon">
                <Zap size={24} />
              </div>
              <h3 className="card-title">Knowledge workers</h3>
              <p className="card-body">
                Keep up with complex documents without the mental fatigue of
                reading on screen.
              </p>
            </div>
          </div>
        </ScrollSection>

        {/* FEATURES SECTION */}
        <ScrollSection id="features-list">
          <h2 className="headline">Core features</h2>
          <p className="subheadline">
            A simple, focused audio workflow for your documents.
          </p>
        </ScrollSection>

        <HorizontalScroll sectionId="features-list">
          <div className="feature-card">
            <div className="feature-icon">
              <FileAudio size={24} />
            </div>
            <h3
              style={{
                fontSize: "1.5rem",
                marginBottom: "1rem",
                fontWeight: 800,
              }}
            >
              Natural narration
            </h3>
            <p
              style={{
                color: "var(--text-muted)",
                fontSize: "var(--text-base)",
                lineHeight: 1.6,
              }}
            >
              Audio that feels calm, consistent, and easy to follow from
              sentence to sentence.
            </p>
          </div>

          <div className="feature-card">
            <div className="feature-icon">
              <PlayCircle size={24} />
            </div>
            <h3
              style={{
                fontSize: "1.5rem",
                marginBottom: "1rem",
                fontWeight: 800,
              }}
            >
              Background listening
            </h3>
            <p
              style={{
                color: "var(--text-muted)",
                fontSize: "var(--text-base)",
                lineHeight: 1.6,
              }}
            >
              Continue listening while you switch apps, move around, or step
              away from the screen.
            </p>
          </div>

          <div className="feature-card">
            <div className="feature-icon">
              <BookOpen size={24} />
            </div>
            <h3
              style={{
                fontSize: "1.5rem",
                marginBottom: "1rem",
                fontWeight: 800,
              }}
            >
              Resume where you stopped
            </h3>
            <p
              style={{
                color: "var(--text-muted)",
                fontSize: "var(--text-base)",
                lineHeight: 1.6,
              }}
            >
              Return to the exact moment you left off, even after a pause.
            </p>
          </div>

          <div className="feature-card">
            <div className="feature-icon">
              <Zap size={24} />
            </div>
            <h3
              style={{
                fontSize: "1.5rem",
                marginBottom: "1rem",
                fontWeight: 800,
              }}
            >
              Bookmarks
            </h3>
            <p
              style={{
                color: "var(--text-muted)",
                fontSize: "var(--text-base)",
                lineHeight: 1.6,
              }}
            >
              Save important passages and jump back to them quickly.
            </p>
          </div>

          <div className="feature-card">
            <div className="feature-icon">
              <Globe size={24} />
            </div>
            <h3
              style={{
                fontSize: "1.5rem",
                marginBottom: "1rem",
                fontWeight: 800,
              }}
            >
              Reading history
            </h3>
            <p
              style={{
                color: "var(--text-muted)",
                fontSize: "var(--text-base)",
                lineHeight: 1.6,
              }}
            >
              See what you've listened to and track progress across your
              library.
            </p>
          </div>

          <div className="feature-card">
            <div className="feature-icon">
              <BookOpen size={24} />
            </div>
            <h3
              style={{
                fontSize: "1.5rem",
                marginBottom: "1rem",
                fontWeight: 800,
              }}
            >
              Multi-document library
            </h3>
            <p
              style={{
                color: "var(--text-muted)",
                fontSize: "var(--text-base)",
                lineHeight: 1.6,
              }}
            >
              Keep all your documents in one place and return to them when you
              need to listen again.
            </p>
          </div>
        </HorizontalScroll>

        {/* HOW IT WORKS SECTION */}
        <ScrollSection id="how-it-works">
          <h2 className="headline">How it works</h2>
          <p className="subheadline">
            A straightforward process for turning documents into listening
            sessions.
          </p>

          <div
            className="grid-3"
            style={{
              gap: "var(--space-2xl)",
              alignItems: "center",
              marginTop: "var(--space-xl)",
            }}
          >
            <div
              style={{
                display: "flex",
                flexDirection: "column",
                gap: "var(--space-xl)",
                borderLeft: "2px solid var(--grid-color)",
                paddingLeft: "var(--space-lg)",
              }}
            >
              <motion.div
                initial={{ x: -20, opacity: 0 }}
                whileInView={{ x: 0, opacity: 1 }}
                transition={{ duration: 0.5 }}
                viewport={{ once: true }}
              >
                <h3
                  style={{
                    color: "var(--accent-color)",
                    marginBottom: "0.5rem",
                  }}
                >
                  01. Upload
                </h3>
                <p
                  style={{
                    color: "var(--text-muted)",
                    maxWidth: "500px",
                    fontSize: "var(--text-base)",
                    lineHeight: 1.6,
                  }}
                >
                  Upload PDF, EPUB, or DOCX and RaweeGo prepares the document
                  for listening while you keep working.
                </p>
              </motion.div>

              <motion.div
                initial={{ x: -20, opacity: 0 }}
                whileInView={{ x: 0, opacity: 1 }}
                transition={{ duration: 0.5, delay: 0.1 }}
                viewport={{ once: true }}
              >
                <h3
                  style={{
                    color: "var(--accent-color)",
                    marginBottom: "0.5rem",
                  }}
                >
                  02. Process
                </h3>
                <p
                  style={{
                    color: "var(--text-muted)",
                    maxWidth: "500px",
                    fontSize: "var(--text-base)",
                    lineHeight: 1.6,
                  }}
                >
                  The document is prepared in the background so your first
                  listen is ready quickly, even for longer files.
                </p>
              </motion.div>

              <motion.div
                initial={{ x: -20, opacity: 0 }}
                whileInView={{ x: 0, opacity: 1 }}
                transition={{ duration: 0.5, delay: 0.2 }}
                viewport={{ once: true }}
              >
                <h3
                  style={{
                    color: "var(--accent-color)",
                    marginBottom: "0.5rem",
                  }}
                >
                  03. Listen
                </h3>
                <p
                  style={{
                    color: "var(--text-muted)",
                    maxWidth: "500px",
                    fontSize: "var(--text-base)",
                    lineHeight: 1.6,
                  }}
                >
                  Play audio immediately, pause for later, and return to the
                  same point without losing your place.
                </p>
              </motion.div>
            </div>

            <motion.div
              initial={{ opacity: 0, scale: 0.95 }}
              whileInView={{ opacity: 1, scale: 1 }}
              viewport={{ once: true, margin: "-100px" }}
              transition={{ duration: 0.8 }}
            >
              <img
                src={jellyBg}
                alt="Abstract rendering"
                style={{
                  width: "100%",
                  height: "auto",
                  borderRadius: "16px",
                  boxShadow: "0 20px 40px rgba(0,0,0,0.5)",
                  filter: "contrast(1.1) brightness(1.1)",
                }}
              />
            </motion.div>
          </div>
        </ScrollSection>

        {/* TESTIMONIALS SECTION */}
        <ScrollSection id="testimonials">
          <h2 className="headline" style={{ textAlign: "center" }}>Loved by our listeners</h2>
          <Carousel />
        </ScrollSection>

        {/* FAQ SECTION */}
        <ScrollSection id="faq">
          <div style={{ display: "flex", gap: "var(--space-2xl)", alignItems: "flex-start", flexWrap: "wrap" }}>
            <div style={{ flex: "1 1 min(100%, 560px)" }}>
              <h2 className="headline">FAQ</h2>
              <FAQAccordion
                items={[
                  {
                    question: "Do I need to wait for the whole book to generate?",
                    answer: (
                      <p>
                        No. You can start listening within 5 seconds of
                        pressing play, no matter how large the document is.
                      </p>
                    ),
                  },
                  {
                    question: "Are my documents private?",
                    answer: (
                      <p>
                        Yes. We process your documents securely, and they
                        remain completely private to your account.
                      </p>
                    ),
                  },
                ]}
              />
            </div>

            {/* FAQ - no image or animation per request */}
          </div>
        </ScrollSection>

        <Footer
          links={[
            { label: "GitHub", href: "https://github.com/raweego", external: true },
            { label: "X (Twitter)", href: "https://x.com/raweego", external: true },
            { label: "TOC", to: "/terms" },
            { label: "Privacy Policy", to: "/privacy" },
            { label: "Docs", to: "/docs" },
          ]}
        />
      </main>
    </div>
  );
}
