import React, { useEffect, useRef, useState } from "react";
import { motion } from "framer-motion";
import gsap from "gsap";
import { ScrollTrigger } from "gsap/ScrollTrigger";

gsap.registerPlugin(ScrollTrigger);

export default function HorizontalScroll({ children, sectionId }) {
  const containerRef = useRef(null);
  const wrapperRef = useRef(null);
  const [progress, setProgress] = useState(0);
  const [isMobile, setIsMobile] = useState(false);
  const [prefersReducedMotion, setPrefersReducedMotion] = useState(false);

  useEffect(() => {
    // Check for reduced motion preference
    const reducedMotionQuery = window.matchMedia("(prefers-reduced-motion: reduce)");
    setPrefersReducedMotion(reducedMotionQuery.matches);

    // Check for mobile
    const checkMobile = () => setIsMobile(window.innerWidth < 768);
    checkMobile();
    window.addEventListener("resize", checkMobile);

    return () => window.removeEventListener("resize", checkMobile);
  }, []);

  useEffect(() => {
    if (prefersReducedMotion || isMobile || !wrapperRef.current || !containerRef.current) {
      return;
    }

    const wrapper = wrapperRef.current;
    const container = containerRef.current;
    const sections = gsap.utils.toArray(container.children);
    const scrollTween = gsap.to(sections, {
      xPercent: -100 * (sections.length - 1),
      ease: "none",
      scrollTrigger: {
        trigger: wrapper,
        pin: true,
        scrub: 1,
        snap: 1 / (sections.length - 1),
        end: () => "+=" + container.offsetWidth,
        invalidateOnRefresh: true,
        onUpdate: (self) => {
          setProgress(self.progress);
        },
      },
    });

    return () => {
      scrollTween.kill();
      ScrollTrigger.getAll().forEach((trigger) => trigger.kill());
    };
  }, [isMobile, prefersReducedMotion]);

  const cardVariants = {
    hidden: { opacity: 0, y: 50, scale: 0.96, filter: "blur(10px)" },
    visible: {
      opacity: 1,
      y: 0,
      scale: 1,
      filter: "blur(0px)",
      transition: {
        duration: 0.6,
        ease: [0.16, 1, 0.3, 1],
      },
    },
  };

  const cardHoverVariants = {
    hover: {
      y: -8,
      scale: 1.02,
      boxShadow: "0 20px 40px -10px rgba(255, 51, 102, 0.3)",
      transition: {
        duration: 0.3,
        ease: [0.16, 1, 0.3, 1],
      },
    },
  };

  if (prefersReducedMotion) {
    // Fallback for reduced motion - standard vertical scroll
    return (
      <div ref={wrapperRef} className="section">
        <div ref={containerRef} className="container">
          {children}
        </div>
      </div>
    );
  }

  if (isMobile) {
    // Mobile fallback with CSS scroll-snap
    return (
      <div ref={wrapperRef} className="section">
        <div
          ref={containerRef}
          style={{
            display: "flex",
            overflowX: "auto",
            scrollSnapType: "x mandatory",
            scrollBehavior: "smooth",
            gap: "var(--space-lg)",
            padding: "0 var(--space-lg)",
            WebkitOverflowScrolling: "touch",
            scrollbarWidth: "none",
            msOverflowStyle: "none",
          }}
        >
          <style>{`
            ${containerRef.current ? `#${containerRef.current.id}::-webkit-scrollbar { display: none; }` : ""}
          `}</style>
          {children}
        </div>
      </div>
    );
  }

  // Desktop horizontal scroll with GSAP
  const cardCount = React.Children.count(children);

  return (
    <div ref={wrapperRef} className="section" style={{ overflow: "hidden" }}>
      {/* Progress Indicator */}
      <div
        style={{
          position: "fixed",
          top: "50%",
          right: "2rem",
          transform: "translateY(-50%)",
          zIndex: 100,
          display: "flex",
          flexDirection: "column",
          gap: "0.5rem",
        }}
      >
        {Array.from({ length: cardCount }).map((_, i) => (
          <div
            key={i}
            style={{
              width: "4px",
              height: "4px",
              borderRadius: "50%",
              background: i / (cardCount - 1) <= progress ? "var(--accent-color)" : "var(--border-color)",
              transition: "background 0.3s ease",
            }}
          />
        ))}
      </div>

      {/* Progress Bar */}
      <div
        style={{
          position: "fixed",
          bottom: "2rem",
          left: "50%",
          transform: "translateX(-50%)",
          width: "200px",
          height: "2px",
          background: "var(--border-color)",
          borderRadius: "1px",
          zIndex: 100,
        }}
      >
        <div
          style={{
            width: `${progress * 100}%`,
            height: "100%",
            background: "var(--accent-color)",
            borderRadius: "1px",
            transition: "width 0.1s linear",
          }}
        />
      </div>

      <div
        ref={containerRef}
        style={{
          display: "flex",
          width: "fit-content",
          height: "100vh",
          gap: 0,
        }}
      >
        {React.Children.map(children, (child, i) => (
          <motion.div
            key={i}
            variants={cardVariants}
            initial="hidden"
            whileInView="visible"
            viewport={{ once: true, margin: "-100px" }}
            whileHover="hover"
            style={{
              flex: "0 0 auto",
              width: "100vw",
              height: "100vh",
              position: "relative",
              overflow: "hidden",
            }}
          >
            {React.cloneElement(child, {
              style: {
                ...child.props.style,
                position: "absolute",
                top: "50%",
                left: "50%",
                transform: "translate(-50%, -50%)",
                maxWidth: "900px",
                width: "95%",
                minHeight: "70vh",
                padding: "var(--space-3xl)",
                transition: "all 0.3s cubic-bezier(0.16, 1, 0.3, 1)",
              },
            })}
          </motion.div>
        ))}
      </div>
    </div>
  );
}
