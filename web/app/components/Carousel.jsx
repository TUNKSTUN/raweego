import React, { useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { ChevronLeft, ChevronRight, Quote } from "lucide-react";

const testimonials = [
  {
    id: 1,
    quote: "RaweeGo completely changed how I consume research papers. I can listen to complex documents while commuting without any eye strain.",
    author: "Sarah J.",
    role: "Research Scientist",
  },
  {
    id: 2,
    quote: "The background listening feature is a game changer. I keep it running while answering emails, and it perfectly resumes where I left off.",
    author: "David M.",
    role: "Product Manager",
  },
  {
    id: 3,
    quote: "As a student, getting through long PDFs used to be a chore. Now I treat my readings like a daily podcast. It feels incredibly premium.",
    author: "Elena T.",
    role: "Graduate Student",
  },
];

export default function Carousel() {
  const [currentIndex, setCurrentIndex] = useState(0);

  const handleNext = () => {
    setCurrentIndex((prevIndex) =>
      prevIndex === testimonials.length - 1 ? 0 : prevIndex + 1
    );
  };

  const handlePrev = () => {
    setCurrentIndex((prevIndex) =>
      prevIndex === 0 ? testimonials.length - 1 : prevIndex - 1
    );
  };

  return (
    <div
      style={{
        position: "relative",
        width: "100%",
        maxWidth: "800px",
        margin: "0 auto",
        overflow: "hidden",
        padding: "var(--space-xl) 0",
      }}
    >
      <div
        style={{
          display: "flex",
          justifyContent: "center",
          alignItems: "center",
        }}
      >
        <button
          onClick={handlePrev}
          className="control-btn"
          style={{ padding: "1rem", zIndex: 10 }}
          aria-label="Previous testimonial"
        >
          <ChevronLeft size={32} />
        </button>

        <div style={{ flex: 1, position: "relative", height: "300px" }}>
          <AnimatePresence mode="wait">
            <motion.div
              key={currentIndex}
              initial={{ opacity: 0, x: 50 }}
              animate={{ opacity: 1, x: 0 }}
              exit={{ opacity: 0, x: -50 }}
              transition={{ duration: 0.4, ease: "easeInOut" }}
              style={{
                position: "absolute",
                inset: 0,
                display: "flex",
                flexDirection: "column",
                alignItems: "center",
                justifyContent: "center",
                textAlign: "center",
                padding: "0 var(--space-md)",
              }}
            >
              <Quote
                size={48}
                style={{
                  color: "var(--accent-color)",
                  opacity: 0.2,
                  marginBottom: "var(--space-md)",
                }}
              />
              <p
                style={{
                  fontSize: "clamp(1.25rem, 3vw, 1.75rem)",
                  fontWeight: 600,
                  lineHeight: 1.5,
                  marginBottom: "var(--space-lg)",
                  color: "var(--text-color)",
                }}
              >
                "{testimonials[currentIndex].quote}"
              </p>
              <div>
                <h4 style={{ fontWeight: 800, fontSize: "1.125rem" }}>
                  {testimonials[currentIndex].author}
                </h4>
                <p style={{ color: "var(--text-muted)", fontSize: "0.875rem" }}>
                  {testimonials[currentIndex].role}
                </p>
              </div>
            </motion.div>
          </AnimatePresence>
        </div>

        <button
          onClick={handleNext}
          className="control-btn"
          style={{ padding: "1rem", zIndex: 10 }}
          aria-label="Next testimonial"
        >
          <ChevronRight size={32} />
        </button>
      </div>
      <div
        style={{
          display: "flex",
          justifyContent: "center",
          gap: "0.5rem",
          marginTop: "1rem",
        }}
      >
        {testimonials.map((_, index) => (
          <button
            key={index}
            onClick={() => setCurrentIndex(index)}
            style={{
              width: "10px",
              height: "10px",
              borderRadius: "50%",
              border: "none",
              backgroundColor:
                index === currentIndex
                  ? "var(--accent-color)"
                  : "var(--border-color)",
              cursor: "pointer",
              transition: "background-color 0.3s ease",
            }}
            aria-label={`Go to slide ${index + 1}`}
          />
        ))}
      </div>
    </div>
  );
}
