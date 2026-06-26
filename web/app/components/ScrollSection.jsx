import { motion } from "framer-motion";

export function ScrollSection({ children, className = "", id = "", hideLine = false, style = {} }) {
  return (
    <div id={id} className={`section ${className}`} style={style}>
      {/* Animated top line */}
      {!hideLine && (
        <div className="section-line">
          <motion.div 
            className="section-line-fill"
            initial={{ scaleX: 0 }}
            whileInView={{ scaleX: 1 }}
            viewport={{ once: true, margin: "-100px" }}
            transition={{ duration: 1.5, ease: "circOut" }}
          />
        </div>
      )}

      <motion.div
        className="container"
        initial={{ opacity: 0, y: 40 }}
        whileInView={{ opacity: 1, y: 0 }}
        viewport={{ once: true, margin: "-100px" }}
        transition={{ duration: 0.8, ease: [0.16, 1, 0.3, 1], delay: 0.2 }}
        style={{ paddingTop: 'var(--space-2xl)' }}
      >
        {children}
      </motion.div>
    </div>
  );
}
